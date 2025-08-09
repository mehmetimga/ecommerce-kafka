package services

import (
	"fmt"

	"github.com/ecommerce/shared/types"
	"github.com/ecommerce/shared/utils"
	"github.com/ecommerce/users-service/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) GetUser(id int) (*types.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	
	// Don't return password
	user.Password = ""
	return user, nil
}

func (s *UserService) GetUserByEmail(email string) (*types.User, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	
	// Don't return password
	user.Password = ""
	return user, nil
}

func (s *UserService) ListUsers(filter *repository.UserFilter) ([]*types.User, int, error) {
	// Set defaults
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}
	
	users, total, err := s.userRepo.List(filter)
	if err != nil {
		return nil, 0, err
	}
	
	// Clear passwords
	for _, user := range users {
		user.Password = ""
	}
	
	return users, total, nil
}

func (s *UserService) CreateUser(req *CreateUserRequest) (*types.User, error) {
	// Check if email already exists
	exists, err := s.userRepo.EmailExists(req.Email, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("email already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &types.User{
		Email:     req.Email,
		Password:  hashedPassword,
		Name:      req.Name,
		Role:      req.Role,
		Birthdate: req.Birthdate,
		Phone:     req.Phone,
		Address:   req.Address,
		IsActive:  true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Clear password from response
	user.Password = ""
	return user, nil
}

func (s *UserService) UpdateUser(id int, req *UpdateUserRequest, currentUserID int, currentUserRole string) (*types.User, error) {
	// Get existing user
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check permissions
	if currentUserID != id && currentUserRole != "ADMIN" && currentUserRole != "SUPER_ADMIN" {
		return nil, fmt.Errorf("insufficient permissions")
	}

	// Update fields if provided
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Birthdate != nil {
		user.Birthdate = req.Birthdate
	}
	if req.Phone != nil {
		user.Phone = req.Phone
	}
	if req.Address != nil {
		user.Address = req.Address
	}
	
	// Only admins can change roles and active status
	if currentUserRole == "ADMIN" || currentUserRole == "SUPER_ADMIN" {
		if req.Role != nil {
			user.Role = *req.Role
		}
		if req.IsActive != nil {
			user.IsActive = *req.IsActive
		}
	}

	// Check email uniqueness if email is being changed
	if req.Email != nil && *req.Email != user.Email {
		exists, err := s.userRepo.EmailExists(*req.Email, &id)
		if err != nil {
			return nil, fmt.Errorf("failed to check email: %w", err)
		}
		if exists {
			return nil, fmt.Errorf("email already in use")
		}
		user.Email = *req.Email
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Clear password from response
	user.Password = ""
	return user, nil
}

func (s *UserService) ChangePassword(userID int, req *ChangePasswordRequest) error {
	// Get user to verify old password
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}

	// Verify old password
	if err := utils.CheckPassword(req.OldPassword, user.Password); err != nil {
		return fmt.Errorf("incorrect current password")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	if err := s.userRepo.UpdatePassword(userID, hashedPassword); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

func (s *UserService) DeleteUser(id int, currentUserRole string) error {
	// Only admins can delete users
	if currentUserRole != "ADMIN" && currentUserRole != "SUPER_ADMIN" {
		return fmt.Errorf("insufficient permissions")
	}

	// Check if user exists
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return err
	}

	// Prevent deleting super admin
	if user.Role == types.RoleSuperAdmin && currentUserRole != "SUPER_ADMIN" {
		return fmt.Errorf("cannot delete super admin")
	}

	return s.userRepo.Delete(id)
}

type CreateUserRequest struct {
	Email     string           `json:"email" binding:"required,email"`
	Password  string           `json:"password" binding:"required,min=6"`
	Name      string           `json:"name" binding:"required"`
	Role      types.UserRole   `json:"role" binding:"required"`
	Birthdate *string          `json:"birthdate,omitempty"`
	Phone     *string          `json:"phone,omitempty"`
	Address   *string          `json:"address,omitempty"`
}

type UpdateUserRequest struct {
	Email     *string          `json:"email,omitempty"`
	Name      *string          `json:"name,omitempty"`
	Role      *types.UserRole  `json:"role,omitempty"`
	Birthdate *string          `json:"birthdate,omitempty"`
	Phone     *string          `json:"phone,omitempty"`
	Address   *string          `json:"address,omitempty"`
	IsActive  *bool            `json:"is_active,omitempty"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}