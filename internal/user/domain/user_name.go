package domain

import (
	"errors"
	"unicode/utf8"
)

// UserName representa el nombre de un usuario.
type UserName struct {
	value string
}

// NewUserName es la única forma de crear un UserName válido.
func NewUserName(value string) (UserName, error) {
	if utf8.RuneCountInString(value) < 3 {
		return UserName{}, errors.New("user name must have at least 3 characters")
	}
	if utf8.RuneCountInString(value) > 50 {
		return UserName{}, errors.New("user name must have at most 50 characters")
	}
	return UserName{value: value}, nil
}

// Value devuelve el valor primitivo del UserName.
func (u UserName) Value() string {
	return u.value
}
