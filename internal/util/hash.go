package util

import "golang.org/x/crypto/bcrypt"

//Hasshear contraseñas de usuarios
func HashPassword(password string) (string, error) {

	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}


//Comparar contraseñas hasheadas con lo que manda el usuario en el login
func CheckPassword(password string, hashPassword string) bool{
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
	return err == nil
}