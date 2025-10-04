package domain

import "context"

// UserRepository define las operaciones de persistencia para el agregado User.
// El contexto se pasa para permitir cancelaciones, timeouts y pasar valores
// a través de los límites de la API y entre procesos.
type UserRepository interface {
	// Create crea un nuevo usuario en la base de datos.
	// Devuelve ErrUserAlreadyExists si ya existe un usuario con el mismo email.
	Create(ctx context.Context, user *User) (*User, error)

	// Update actualiza un usuario existente en la base de datos.
	// Devuelve ErrUserNotFound si el usuario no existe.
	Update(ctx context.Context, user *User) (*User, error)

	// Save guarda un usuario. Puede ser para crear o actualizar según si tiene ID.
	// Método de conveniencia que internamente decide entre Create o Update.
	Save(ctx context.Context, user *User) (*User, error)

	// FindAll devuelve todos los usuarios del sistema.
	// Útil para operaciones administrativas y listados.
	FindAll(ctx context.Context) ([]*User, error)

	// FindByID busca un usuario por su ID.
	// Devuelve ErrUserNotFound si no se encuentra.
	FindByID(ctx context.Context, id UserID) (*User, error)

	// FindByEmail busca un usuario por su email.
	// Devuelve ErrUserNotFound si no se encuentra.
	FindByEmail(ctx context.Context, email UserEmail) (*User, error)

	// FindAuthDataByEmail busca un usuario por email incluyendo datos de autenticación.
	// Específicamente usado para procesos de login donde se necesita la contraseña.
	// Equivalente a findAuthDataByEmail en la versión Node.js.
	FindAuthDataByEmail(ctx context.Context, email UserEmail) (*User, error)

	// ExistsByEmail verifica si existe un usuario con el email dado.
	// Útil para validaciones de duplicados sin cargar el objeto completo.
	ExistsByEmail(ctx context.Context, email UserEmail) (bool, error)

	// Delete elimina un usuario por su ID.
	// Devuelve ErrUserNotFound si el usuario no existe.
	Delete(ctx context.Context, id UserID) error
}
