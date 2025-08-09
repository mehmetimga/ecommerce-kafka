package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/ecommerce/shared/types"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByID(id int) (*types.User, error) {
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

func (r *UserRepository) GetByEmail(email string) (*types.User, error) {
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

func (r *UserRepository) List(filter *UserFilter) ([]*types.User, int, error) {
	// Build query with filters
	query := `
		SELECT id, email, password, name, role, birthdate, phone, address, 
		       is_active, created_at, updated_at, deleted_at
		FROM users 
		WHERE deleted_at IS NULL
	`
	countQuery := `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`
	
	var conditions []string
	var args []interface{}
	argCount := 1

	if filter.Role != nil && *filter.Role != "" {
		conditions = append(conditions, fmt.Sprintf("role = $%d", argCount))
		args = append(args, *filter.Role)
		argCount++
	}

	if filter.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argCount))
		args = append(args, *filter.IsActive)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR email ILIKE $%d)", argCount, argCount))
		args = append(args, "%"+*filter.Search+"%")
		argCount++
	}

	if len(conditions) > 0 {
		whereClause := " AND " + strings.Join(conditions, " AND ")
		query += whereClause
		countQuery += whereClause
	}

	// Get total count
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Add sorting
	switch filter.SortBy {
	case "name":
		query += " ORDER BY name"
	case "email":
		query += " ORDER BY email"
	case "created_at":
		query += " ORDER BY created_at"
	default:
		query += " ORDER BY id"
	}

	if filter.SortOrder == "desc" {
		query += " DESC"
	} else {
		query += " ASC"
	}

	// Add pagination
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, filter.Limit, (filter.Page-1)*filter.Limit)

	// Execute query
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*types.User
	for rows.Next() {
		var user types.User
		err := rows.Scan(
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
		if err != nil {
			return nil, 0, err
		}
		users = append(users, &user)
	}

	return users, total, nil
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
		    role = $6, is_active = $7, updated_at = CURRENT_TIMESTAMP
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
		user.Role,
		user.IsActive,
	).Scan(&user.UpdatedAt)
	
	if err == sql.ErrNoRows {
		return fmt.Errorf("user not found")
	}
	
	return err
}

func (r *UserRepository) UpdatePassword(userID int, hashedPassword string) error {
	query := `
		UPDATE users 
		SET password = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND deleted_at IS NULL
	`
	
	result, err := r.db.Exec(query, userID, hashedPassword)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}
	
	return nil
}

func (r *UserRepository) Delete(id int) error {
	query := `
		UPDATE users 
		SET deleted_at = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND deleted_at IS NULL
	`
	
	result, err := r.db.Exec(query, id, time.Now())
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}
	
	return nil
}

func (r *UserRepository) EmailExists(email string, excludeID *int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL`
	args := []interface{}{email}
	
	if excludeID != nil {
		query += ` AND id != $2`
		args = append(args, *excludeID)
	}
	
	query += `)`
	
	var exists bool
	err := r.db.QueryRow(query, args...).Scan(&exists)
	return exists, err
}

type UserFilter struct {
	Role      *string `json:"role,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
	Search    *string `json:"search,omitempty"`
	Page      int     `json:"page"`
	Limit     int     `json:"limit"`
	SortBy    string  `json:"sort_by"`
	SortOrder string  `json:"sort_order"`
}