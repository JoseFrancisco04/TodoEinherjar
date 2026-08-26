package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/JoseFrancisco04/internal/todos/dto"
	"github.com/JoseFrancisco04/internal/todos/service"
	"github.com/go-chi/chi/v5"

	"code.nochebuena.dev/einherjar/contracts/logging"
	"code.nochebuena.dev/einherjar/core/valid"
	"code.nochebuena.dev/einherjar/core/xerrors"
	"code.nochebuena.dev/einherjar/web/httputil"
)

type Todo interface {
	Create(w http.ResponseWriter, r *http.Request)
	List(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	Update(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type todo struct {
	logger    logging.Logger
	validator valid.Validator
	svc       service.Todo
}

var _ Todo = (*todo)(nil)

func NewTodo(logger logging.Logger, validator valid.Validator, svc service.Todo) Todo {
	return &todo{
		logger:    logger,
		validator: validator,
		svc:       svc,
	}
}

func (h *todo) Create(w http.ResponseWriter, r *http.Request) {
	httputil.Handle(h.validator, h.logger, func(ctx context.Context, in dto.CreateTodo) (dto.Todo, error) {
		t, err := h.svc.Create(ctx, in.ToModel())
		if err != nil {
			return dto.Todo{}, err
		}
		return dto.FromTodo(t), nil
	}, httputil.WithStatus(http.StatusCreated))(w, r)
}

func (h *todo) List(w http.ResponseWriter, r *http.Request) {
	httputil.HandleNoBody(h.logger, func(ctx context.Context) (dto.TodoList, error) {
		ts, err := h.svc.List(ctx)
		if err != nil {
			return dto.TodoList{}, err
		}
		return dto.FromTodos(ts), nil
	})(w, r)
}

func (h *todo) Get(w http.ResponseWriter, r *http.Request) {
	t, err := h.svc.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, dto.FromTodo(t))
}

func (h *todo) Update(w http.ResponseWriter, r *http.Request) {
	var in dto.UpdateTodo
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.Error(h.logger, w, r, xerrors.Wrap(xerrors.ErrInvalidInput, "JSON inválido", err))
		return
	}
	if err := h.validator.Struct(in); err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}

	t, err := h.svc.Update(r.Context(), in.ToModel(chi.URLParam(r, "id")))
	if err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, dto.FromTodo(t))
}

func (h *todo) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		httputil.Error(h.logger, w, r, err)
		return
	}
	httputil.NoContent(w)
}
