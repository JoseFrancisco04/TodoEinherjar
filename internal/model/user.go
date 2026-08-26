package model

import "time"

//Creación del molde de como es un usuario
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	CreatedAT    time.Time
	UpdateAt     time.Time
}
