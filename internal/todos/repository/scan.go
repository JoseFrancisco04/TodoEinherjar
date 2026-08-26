package repository

import (
	"code.nochebuena.dev/einherjar/core/xerrors"
	"github.com/JoseFrancisco04/internal/todos/model"
	"github.com/jackc/pgx/v5/pgconn"
)

type scanner interface {
	Scan(dest ...any) error
}

func scanTodo(s scanner) (model.Todo, error){
	var t model.Todo

	if err := s.Scan(&t.ID, &t.Title, &t.Done, &t.Content, &t.CreatedAt, &t.UpdateAt, &t.UserID); err != nil{
		return model.Todo{}, err
	}

	return t, nil
}

func requireOneRow(pgc pgconn.CommandTag, id string) error{
	t := pgc.RowsAffected()
	if t == 0{
		return xerrors.NotFound("La nota %s no existe", id)
	}

	return nil
}

