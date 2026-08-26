package repository

import (
	"context"

	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JoseFrancisco04/internal/todos/model"
)

type Todo interface {
	Create(ctx context.Context, t model.Todo) error
	List(ctx context.Context, userId string) ([]model.Todo, error)
	Get(ctx context.Context, id string, userId string) (model.Todo, error)
	Update(ctx context.Context, t model.Todo, userId string) error
	Delete(ctx context.Context, id string, userId string) error
}

type todo struct {
	db postgres.Provider
}

var _ Todo = (*todo)(nil)

func NewTodo(db postgres.Provider) Todo {
	return &todo{db: db}
}

func (r *todo) Create(ctx context.Context, t model.Todo) error {
	const q = `INSERT INTO todos (id, title, done, content, created_at, updated_at, user_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.GetExecutor(ctx).Exec(ctx, q, t.ID, t.Title, t.Done, t.Content, t.CreatedAt, t.UpdateAt, t.UserID)

	if err != nil {
		return postgres.HandleError(err)
	}

	return nil

}

func (r *todo) List(ctx context.Context, userId string) ([]model.Todo, error) {
	const q = `SELECT id, title, done, content, created_at, updated_at, user_id FROM todos WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.GetExecutor(ctx).Query(ctx, q, userId)
	if err != nil {
		return nil, postgres.HandleError(err)
	}

	defer rows.Close()

	out := []model.Todo{}
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, postgres.HandleError(err)
		}
		out = append(out, t)
	}

	if err := rows.Err(); err != nil {
		return nil, postgres.HandleError(err)
	}

	return out, nil
}

func (r *todo) Get(ctx context.Context, id string, userId string) (model.Todo, error) {

	const q = `SELECT id, title, done, content, created_at, updated_at, user_id FROM todos WHERE id = $1 AND user_id = $2`

	t, err := scanTodo(r.db.GetExecutor(ctx).QueryRow(ctx, q, id, userId))

	if err != nil {
		return model.Todo{}, postgres.HandleError(err)
	}

	return t, nil

}

func (r *todo) Update(ctx context.Context, t model.Todo, userId string) error {
	const q = `UPDATE todos SET title = $1, done = $2, content = $3, updated_at = $4 WHERE id = $5 AND user_id = $6 `

	res, err := r.db.GetExecutor(ctx).Exec(ctx, q, t.Title, t.Done, t.Content, t.UpdateAt, t.ID, userId)

	if err != nil {
		return postgres.HandleError(err)
	}

	return requireOneRow(res, t.ID)
}

func (r *todo) Delete(ctx context.Context, id string, userId string) error {
	const q = `DELETE FROM todos WHERE id = $1 AND user_id = $2`

	res, err := r.db.GetExecutor(ctx).Exec(ctx, q, id, userId)

	if err != nil {
		return postgres.HandleError(err)
	}

	return requireOneRow(res, id)

}
