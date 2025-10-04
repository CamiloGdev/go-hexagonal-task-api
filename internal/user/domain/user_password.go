package domain

import "errors"

// UserPassword representa la contraseña hasheada de un usuario.
type UserPassword struct {
	hash string
}

// NewUserPassword crea un UserPassword a partir de un hash existente.
// La validación de la contraseña (complejidad, etc.) y el hashing
// deben ocurrir fuera del dominio, típicamente en la capa de aplicación.
func NewUserPassword(hash string) (UserPassword, error) {
	if hash == "" {
		return UserPassword{}, errors.New("password hash cannot be empty")
	}
	return UserPassword{hash: hash}, nil
}

// Value devuelve el hash de la contraseña.
func (p UserPassword) Value() string {
	return p.hash
}

// NOTA: La comparación de contraseñas (texto plano vs hash) debe ser manejada 
// por un servicio de hashing externo (ej: bcrypt.CompareHashAndPassword).
// No incluimos método Equals aquí porque los hashes bcrypt nunca son iguales
// para la misma contraseña debido al salt único en cada hash.
