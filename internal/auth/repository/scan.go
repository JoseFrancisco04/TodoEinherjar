package repository

import "github.com/JoseFrancisco04/internal/auth/model"

type scanner interface {
	Scan(dest ...any) error
}

// Esanear usuario
func scanUser(s scanner) (model.User, error) {
	var u model.User

	if err := s.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name); err != nil {
		return model.User{}, err
	}
	return u, nil
}