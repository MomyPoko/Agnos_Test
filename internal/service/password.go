package service

import "golang.org/x/crypto/bcrypt"

func HashPassword(passworg string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(passworg), 10)

	return string(hashed), err
}

func VerifyHashPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}