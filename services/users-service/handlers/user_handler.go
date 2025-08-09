package handlers

import (
	"net/http"
	"strconv"

	"github.com/ecommerce/shared/types"
	"github.com/ecommerce/users-service/repository"
	"github.com/ecommerce/users-service/services"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid user ID"))
		return
	}

	user, err := h.userService.GetUser(id)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "User not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get user"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(user))
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	filter := &repository.UserFilter{
		Page:      1,
		Limit:     20,
		SortBy:    "id",
		SortOrder: "asc",
	}

	// Parse query parameters
	if page := c.Query("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			filter.Page = p
		}
	}

	if limit := c.Query("limit"); limit != "" {
		if l, err := strconv.Atoi(limit); err == nil && l > 0 && l <= 100 {
			filter.Limit = l
		}
	}

	if role := c.Query("role"); role != "" {
		filter.Role = &role
	}

	if search := c.Query("search"); search != "" {
		filter.Search = &search
	}

	if isActive := c.Query("is_active"); isActive != "" {
		if active, err := strconv.ParseBool(isActive); err == nil {
			filter.IsActive = &active
		}
	}

	if sortBy := c.Query("sort_by"); sortBy != "" {
		filter.SortBy = sortBy
	}

	if sortOrder := c.Query("sort_order"); sortOrder != "" {
		filter.SortOrder = sortOrder
	}

	users, total, err := h.userService.ListUsers(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to list users"))
		return
	}

	c.JSON(http.StatusOK, types.PaginatedResponse(users, filter.Page, filter.Limit, total))
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req services.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	user, err := h.userService.CreateUser(&req)
	if err != nil {
		if err.Error() == "email already registered" {
			c.JSON(http.StatusConflict, types.ErrorResponse("DUPLICATE_ERROR", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to create user"))
		return
	}

	c.JSON(http.StatusCreated, types.SuccessResponse(user))
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid user ID"))
		return
	}

	var req services.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	// Get current user info from context
	currentUserID := c.GetInt("userID")
	currentUserRole := c.GetString("role")

	user, err := h.userService.UpdateUser(id, &req, currentUserID, currentUserRole)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "User not found"))
			return
		}
		if err.Error() == "insufficient permissions" {
			c.JSON(http.StatusForbidden, types.ErrorResponse("FORBIDDEN", err.Error()))
			return
		}
		if err.Error() == "email already in use" {
			c.JSON(http.StatusConflict, types.ErrorResponse("DUPLICATE_ERROR", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to update user"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(user))
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid user ID"))
		return
	}

	currentUserRole := c.GetString("role")

	err = h.userService.DeleteUser(id, currentUserRole)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "User not found"))
			return
		}
		if err.Error() == "insufficient permissions" || err.Error() == "cannot delete super admin" {
			c.JSON(http.StatusForbidden, types.ErrorResponse("FORBIDDEN", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to delete user"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message": "User deleted successfully",
	}))
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetInt("userID")
	
	user, err := h.userService.GetUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get profile"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(user))
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetInt("userID")
	userRole := c.GetString("role")

	var req services.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	// Don't allow role or active status changes through profile update
	req.Role = nil
	req.IsActive = nil

	user, err := h.userService.UpdateUser(userID, &req, userID, userRole)
	if err != nil {
		if err.Error() == "email already in use" {
			c.JSON(http.StatusConflict, types.ErrorResponse("DUPLICATE_ERROR", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to update profile"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(user))
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := c.GetInt("userID")

	var req services.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	err := h.userService.ChangePassword(userID, &req)
	if err != nil {
		if err.Error() == "incorrect current password" {
			c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to change password"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message": "Password changed successfully",
	}))
}