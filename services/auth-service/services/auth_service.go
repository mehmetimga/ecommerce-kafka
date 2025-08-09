package services

import (
	"context"
	"fmt"
	"time"

	"github.com/ecommerce/auth-service/repository"
	"github.com/ecommerce/shared/types"
	"github.com/ecommerce/shared/utils"
	"github.com/redis/go-redis/v9"
)

type AuthService struct {
	userRepo   *repository.UserRepository
	jwtManager *utils.JWTManager
	redis      *redis.Client
}

func NewAuthService(userRepo *repository.UserRepository, jwtManager *utils.JWTManager, redis *redis.Client) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
		redis:      redis,
	}
}

func (s *AuthService) Login(req *types.LoginRequest) (*types.LoginResponse, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	if err := utils.CheckPassword(req.Password, user.Password); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	token, expiresAt, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Store token in Redis with expiration
	ctx := context.Background()
	key := fmt.Sprintf("auth:token:%d", user.ID)
	s.redis.Set(ctx, key, token, time.Until(expiresAt))

	// Clear password from response
	user.Password = ""

	return &types.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      *user,
	}, nil
}

func (s *AuthService) Register(req *types.RegisterRequest) (*types.User, error) {
	// Check if email already exists
	exists, err := s.userRepo.EmailExists(req.Email)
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
		Role:      types.RoleUser,
		Birthdate: req.Birthdate,
		Phone:     req.Phone,
		IsActive:  true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Clear password from response
	user.Password = ""

	return user, nil
}

func (s *AuthService) ValidateToken(token string) (*utils.JWTClaims, error) {
	claims, err := s.jwtManager.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Check if token exists in Redis
	ctx := context.Background()
	key := fmt.Sprintf("auth:token:%d", claims.UserID)
	storedToken, err := s.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, fmt.Errorf("token not found or expired")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	if storedToken != token {
		return nil, fmt.Errorf("token mismatch")
	}

	return claims, nil
}

func (s *AuthService) RefreshToken(oldToken string) (*types.LoginResponse, error) {
	claims, err := s.ValidateToken(oldToken)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	// Generate new token
	newToken, expiresAt, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Update token in Redis
	ctx := context.Background()
	key := fmt.Sprintf("auth:token:%d", user.ID)
	s.redis.Set(ctx, key, newToken, time.Until(expiresAt))

	// Clear password from response
	user.Password = ""

	return &types.LoginResponse{
		Token:     newToken,
		ExpiresAt: expiresAt,
		User:      *user,
	}, nil
}

func (s *AuthService) Logout(userID int) error {
	ctx := context.Background()
	key := fmt.Sprintf("auth:token:%d", userID)
	return s.redis.Del(ctx, key).Err()
}