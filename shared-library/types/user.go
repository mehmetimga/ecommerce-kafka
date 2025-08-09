package types

import "time"

type UserRole string

const (
	RoleSuperAdmin UserRole = "SUPER_ADMIN"
	RoleAdmin      UserRole = "ADMIN"
	RoleSeller     UserRole = "SELLER"
	RoleUser       UserRole = "USER"
	RoleGuest      UserRole = "GUEST"
)

type User struct {
	ID        int        `json:"id" db:"id"`
	Email     string     `json:"email" db:"email"`
	Password  string     `json:"-" db:"password"`
	Name      string     `json:"name" db:"name"`
	Role      UserRole   `json:"role" db:"role"`
	Birthdate *time.Time `json:"birthdate,omitempty" db:"birthdate"`
	Phone     *string    `json:"phone,omitempty" db:"phone"`
	Address   *string    `json:"address,omitempty" db:"address"`
	IsActive  bool       `json:"is_active" db:"is_active"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type LoginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      User      `json:"user"`
}

type RegisterRequest struct {
	Email     string    `json:"email" validate:"required,email"`
	Password  string    `json:"password" validate:"required,min=6"`
	Name      string    `json:"name" validate:"required"`
	Birthdate *time.Time `json:"birthdate,omitempty"`
	Phone     *string    `json:"phone,omitempty"`
}

type UpdateUserRequest struct {
	Name      *string    `json:"name,omitempty"`
	Birthdate *time.Time `json:"birthdate,omitempty"`
	Phone     *string    `json:"phone,omitempty"`
	Address   *string    `json:"address,omitempty"`
}