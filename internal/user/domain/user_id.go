package domain

import (
	"errors"

	"github.com/google/uuid"
)

// UserID representa el identificador único de un usuario.
type UserID struct {
	value string
}

// NewUserID crea un nuevo UserID a partir de un string.
// Valida que el string no esté vacío y que sea un UUID válido.
func NewUserID(value string) (UserID, error) {
	if value == "" {
		return UserID{}, errors.New("user id cannot be empty")
	}
	v, err := uuid.Parse(value)
	if err != nil {
		return UserID{}, errors.New("invalid user id format")
	}
	return UserID{value: v.String()}, nil
}

// NOTA: Los IDs se generan automáticamente en la base de datos usando UUID v4.
// No necesitamos generar IDs en la capa de dominio ya que PostgreSQL/Prisma 
// maneja esto con @default(uuid()) en el schema.

// Value devuelve el valor primitivo del UserID.
func (id UserID) Value() string {
	return id.value
}

// Equals compara dos UserID.
func (id UserID) Equals(other UserID) bool {
	return id.value == other.value
}
