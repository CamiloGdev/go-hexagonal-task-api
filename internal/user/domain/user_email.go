package domain

import (
	"errors"
	"net/mail"
)

// UserEmail representa el email de un usuario.
type UserEmail struct {
	value string
}

// NewUserEmail es la única forma de crear un UserEmail válido.
func NewUserEmail(value string) (UserEmail, error) {
	if _, err := mail.ParseAddress(value); err != nil {
		return UserEmail{}, errors.New("invalid email format")
	}
	return UserEmail{value: value}, nil
}

// Value devuelve el valor primitivo del UserEmail.
func (u UserEmail) Value() string {
	return u.value
}
