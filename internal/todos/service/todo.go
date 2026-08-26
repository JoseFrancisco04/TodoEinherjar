package service

import (
	"context"
	"strings"
	"time"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/contracts/security"
	"code.nochebuena.dev/einherjar/core/xerrors"
	postgres "code.nochebuena.dev/einherjar/db-postgres"

	
	"github.com/JoseFrancisco04/internal/todos/model"
	"github.com/JoseFrancisco04/internal/todos/repository"
	"github.com/JoseFrancisco04/internal/util"
)

type Todo interface {
	Create(ctx context.Context, t model.Todo) (model.Todo, error)
	List(ctx context.Context) ([]model.Todo, error)
	Get(ctx context.Context, id string) (model.Todo, error)
	Update(ctx context.Context, t model.Todo) (model.Todo, error)
	Delete(ctx context.Context, id string) error
}

type todo struct {
	logger logging.Logger
	repo   repository.Todo
	uow    postgres.UnitOfWork
}

var _ Todo = (*todo)(nil)

func NewTodo(logger logging.Logger, repo repository.Todo, uow postgres.UnitOfWork) Todo {
	return &todo{
		logger: logger,
		repo:   repo,
		uow:    uow,
	}
}

func (s *todo) Create(ctx context.Context, in model.Todo) (model.Todo, error) {

	indentity, ok := security.FromContext(ctx)
	if !ok {
		return model.Todo{}, xerrors.Unauthorized("No se encontro identidad en el contextp")
	}

	title, err := cleanTitle(in.Title)
	if err != nil {
		return model.Todo{}, err
	}

	now := time.Now().UTC()
	t := model.Todo{
		ID:        util.NewID(),
		Title:     title,
		Done:      false,
		Content:   in.Content,
		CreatedAt: now,
		UpdateAt:  now,
		UserID:    indentity.UID,
	}

	if err := s.repo.Create(ctx, t); err != nil {
		return model.Todo{}, err
	}

	s.logger.WithContext(ctx).Info("Nota creada exitosamente", "todo_id", t.ID)
	return t, nil

}

func (s *todo) List(ctx context.Context) ([]model.Todo, error) {
	identity, _ := security.FromContext(ctx)
	return s.repo.List(ctx, identity.UID)
}

func (s *todo) Get(ctx context.Context, id string) (model.Todo, error) {
	identity, _ := security.FromContext(ctx)
	return s.repo.Get(ctx, id, identity.UID)
}

func (s *todo) Update(ctx context.Context, in model.Todo) (model.Todo, error) {
	identity, _ := security.FromContext(ctx)

	title, err := cleanTitle(in.Title)

	if err != nil {
		return model.Todo{}, err
	}

	var out model.Todo
	if err := s.uow.Do(ctx, func(ctx context.Context) error {
		updated := model.Todo{
			ID:       in.ID,
			Title:    title,
			Done:     in.Done,
			Content:  in.Content,
			UpdateAt: time.Now().UTC(),
		}

		if err := s.repo.Update(ctx, updated, identity.UID); err != nil {
			return err
		}

		var err error
		out, err = s.repo.Get(ctx, in.ID, identity.UID)
		return err
	}); err != nil {
		return model.Todo{}, err
	}

	s.logger.WithContext(ctx).Info("Nota Actualiza", "todo_id", in.ID)
	return out, nil

}

func (s *todo) Delete(ctx context.Context, id string) error {
	identity, _ := security.FromContext(ctx)
	if err := s.repo.Delete(ctx, id, identity.UID); err != nil {
		return err
	}

	s.logger.WithContext(ctx).Info("Nota elimada", "todo_id", id)
	return nil
}

func cleanTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)
	if title == "" {
		return "", xerrors.InvalidInput("title no puede ser solo espacios")
	}

	return title, nil
}
