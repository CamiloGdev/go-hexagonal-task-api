package domain

import "time"

// User es el agregado raíz para el dominio de usuario.
type User struct {
	id        UserID
	name      UserName
	email     UserEmail
	password  *UserPassword // Pointer para permitir nil (usuarios sin contraseña)
	createdAt time.Time
	updatedAt time.Time
}

// NewUserForRegistration crea un nuevo usuario con contraseña para el contexto de autenticación.
// La contraseña que se pasa aquí ya debería estar hasheada por un servicio externo.
// Usado cuando un usuario se registra en el sistema.
func NewUserForRegistration(name UserName, email UserEmail, password UserPassword) *User {
	now := time.Now().UTC()
	return &User{
		name:      name,
		email:     email,
		password:  &password,
		createdAt: now,
		updatedAt: now,
	}
}

// NewUserForManagement crea un nuevo usuario sin contraseña para el contexto de gestión.
// Usado cuando se crea un usuario desde el panel de administración o importación.
func NewUserForManagement(name UserName, email UserEmail) *User {
	now := time.Now().UTC()
	return &User{
		name:      name,
		email:     email,
		password:  nil, // Sin contraseña inicialmente
		createdAt: now,
		updatedAt: now,
	}
}

// HydrateUser es una fábrica para reconstruir un usuario existente desde la base de datos.
// Usado por los repositorios cuando hidratan objetos de dominio.
func HydrateUser(id UserID, name UserName, email UserEmail, password *UserPassword, createdAt time.Time, updatedAt time.Time) *User {
	return &User{
		id:        id,
		name:      name,
		email:     email,
		password:  password,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

// ID devuelve el UserID del usuario.
func (u *User) ID() UserID {
	return u.id
}

// Name devuelve el UserName del usuario.
func (u *User) Name() UserName {
	return u.name
}

// Email devuelve el UserEmail del usuario.
func (u *User) Email() UserEmail {
	return u.email
}

// Password devuelve el UserPassword (hash) del usuario.
// Devuelve nil si el usuario no tiene contraseña configurada.
func (u *User) Password() *UserPassword {
	return u.password
}

// HasPassword verifica si el usuario tiene una contraseña configurada.
func (u *User) HasPassword() bool {
	return u.password != nil
}

// CreatedAt devuelve la fecha de creación.
func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

// UpdatedAt devuelve la fecha de la última actualización.
func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}

// ChangeName actualiza el nombre del usuario.
func (u *User) ChangeName(newName UserName) {
	if u.name.Value() != newName.Value() {
		u.name = newName
		u.updatedAt = time.Now().UTC()
	}
}

// ChangeEmail actualiza el email del usuario.
func (u *User) ChangeEmail(newEmail UserEmail) {
	if u.email.Value() != newEmail.Value() {
		u.email = newEmail
		u.updatedAt = time.Now().UTC()
	}
}

// SetPassword establece una nueva contraseña para el usuario.
// La contraseña debe estar ya hasheada.
func (u *User) SetPassword(password UserPassword) {
	u.password = &password
	u.updatedAt = time.Now().UTC()
}

// RemovePassword elimina la contraseña del usuario.
// Útil para usuarios que se autentican por otros medios (OAuth, etc.).
func (u *User) RemovePassword() {
	u.password = nil
	u.updatedAt = time.Now().UTC()
}

// NameAndEmail devuelve una representación string del usuario.
// Equivalente al método nameAndEmail() de la versión Node.js.
func (u *User) NameAndEmail() string {
	return u.name.Value() + " - " + u.email.Value()
}
