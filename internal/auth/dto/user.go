package dto

import "github.com/JoseFrancisco04/internal/auth/model"

//Creación de formulario que se deben de mandar y como se deben responder

//Para registrarse
type RegisterUser struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required"`
}

func (r RegisterUser) ToModel() model.User {
	return model.User{
		Email: r.Email,
		Name:  r.Name,
	}
}

//Para iniciar sesión
type LoginUser struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

//Lo que le respondemos
type UserResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func FromUser(u model.User) UserResponse {
	return UserResponse{
		ID:    u.ID,
		Email: u.Email,
		Name:  u.Name,
	}

}
