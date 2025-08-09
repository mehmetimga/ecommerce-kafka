package repository

import (
	"database/sql"
	"fmt"

	"github.com/ecommerce/shared/types"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByEmail(email string) (*types.User, error) {
	query := `
		SELECT id, email, password, name, role, birthdate, phone, address, 
		       is_active, created_at, updated_at, deleted_at
		FROM users 
		WHERE email = $1 AND deleted_at IS NULL
	`
	
	var user types.User
	err := r.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.Role,
		&user.Birthdate,
		&user.Phone,
		&user.Address,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

func (r *UserRepository) FindByID(id int) (*types.User, error) {
	query := `
		SELECT id, email, password, name, role, birthdate, phone, address, 
		       is_active, created_at, updated_at, deleted_at
		FROM users 
		WHERE id = $1 AND deleted_at IS NULL
	`
	
	var user types.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.Role,
		&user.Birthdate,
		&user.Phone,
		&user.Address,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

func (r *UserRepository) Create(user *types.User) error {
	query := `
		INSERT INTO users (email, password, name, role, birthdate, phone, address, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	
	err := r.db.QueryRow(
		query,
		user.Email,
		user.Password,
		user.Name,
		user.Role,
		user.Birthdate,
		user.Phone,
		user.Address,
		user.IsActive,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	
	return err
}

func (r *UserRepository) Update(user *types.User) error {
	query := `
		UPDATE users 
		SET name = $2, birthdate = $3, phone = $4, address = $5, 
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING updated_at
	`
	
	err := r.db.QueryRow(
		query,
		user.ID,
		user.Name,
		user.Birthdate,
		user.Phone,
		user.Address,
	).Scan(&user.UpdatedAt)
	
	return err
}

func (r *UserRepository) EmailExists(email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)`
	
	var exists bool
	err := r.db.QueryRow(query, email).Scan(&exists)
	return exists, err
}