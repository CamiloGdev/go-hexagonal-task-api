package domain

// PasswordService define las operaciones para el manejo de contraseñas.
// Esta interfaz debe ser implementada en la capa de infraestructura
// usando bibliotecas como bcrypt, argon2, etc.
// Equivalente a PasswordHasher en la versión Node.js.
type PasswordService interface {
	// Hash convierte una contraseña en texto plano a su hash correspondiente.
	Hash(plainPassword string) (string, error)

	// Compare verifica si una contraseña en texto plano coincide con un hash.
	// Devuelve true si coinciden, false en caso contrario.
	Compare(plainPassword, hashedPassword string) (bool, error)
}
