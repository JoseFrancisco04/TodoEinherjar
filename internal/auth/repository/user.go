package repository

import (
	"context"

	postgres "code.nochebuena.dev/einherjar/db-postgres"
	"github.com/JoseFrancisco04/internal/auth/model"
)

// El contrato
type User interface {
	Create(ctx context.Context, u model.User) error
	FindByEmail(ctx context.Context, email string) (model.User, error)
	FindById(ctx context.Context, id string) (model.User, error)
}

type user struct {
	db postgres.Provider
}

var _ User = (*user)(nil)

func NewUser(db postgres.Provider) User {
	return &user{db: db}
}

// Crear un usuario
func (r *user) Create(ctx context.Context, u model.User) error {
	query := `INSERT INTO users(id, email, password_hash, name, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.GetExecutor(ctx).Exec(ctx, query, u.ID, u.Email, u.PasswordHash, u.Name, u.CreatedAT, u.UpdateAt)

	if err != nil {
		return postgres.HandleError(err)
	}

	return nil
}

// Buscar un usuario por su email
func (r *user) FindByEmail(ctx context.Context, email string) (model.User, error) {
	query := `SELECT id, email, password_hash, name FROM users WHERE email = $1 `

	u, err := scanUser(r.db.GetExecutor(ctx).QueryRow(ctx, query, email))

	if err != nil {
		return model.User{}, postgres.HandleError(err)
	}

	return u, nil
}

// Buscar un usuario por su ID
func (r *user) FindById(ctx context.Context, id string) (model.User, error) {
	query := `SELECT id, email, password_hash, name FROM users WHERE id = $1 `

	u, err := scanUser(r.db.GetExecutor(ctx).QueryRow(ctx, query, id))

	if err != nil {
		return model.User{}, postgres.HandleError(err)
	}

	return u, nil
}
