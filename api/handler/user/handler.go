package handler

import (
	"context"

	"go-otp/api/dto"
	"go-otp/internal/user"
	"go-otp/internal/validator"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ... (Your handler constructor and configuration functions) ...
// The following code remains unchanged
type HandlerConfigurationFunction func(u *UserHandler) error

type UserHandler struct {
	service    userServiceInterface
	validation *validator.Validation
}

type userServiceInterface interface {
	FetchPaginatedUsers(context.Context, int64, int64, string) ([]user.User, error)
	FindById(context.Context, string) (*user.User, error)
}

func NewUserHandler(configs ...HandlerConfigurationFunction) (*UserHandler, error) {
	userHandler := &UserHandler{}
	for _, config := range configs {
		if err := config(userHandler); err != nil {
			return nil, err
		}
	}

	return userHandler, nil
}

func WithService(userService userServiceInterface) HandlerConfigurationFunction {
	return func(u *UserHandler) error {
		u.service = userService
		return nil
	}
}

func WithValidation(validation *validator.Validation) HandlerConfigurationFunction {
	return func(u *UserHandler) error {
		u.validation = validation
		return nil
	}
}

// GetUsers godoc
// @Summary      Get a paginated list of users
// @Description  Retrieves users from the database with optional search and pagination. Requires authentication.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        page   query      int    false  "Page number for pagination" default(1) validate(gte=1)
// @Param        limit  query      int    false  "Number of items per page" default(10) validate(gte=1,lte=100)
// @Param        q      query      string false  "Search query string for name or phone number"
// @Success      200    {array}   dto.UserDto "A list of users"
// @Failure      400    {object}  map[string]interface{}  "Invalid query parameters"
// @Failure      401    {object}  map[string]interface{}  "Unauthorized"
// @Failure      500    {object}  map[string]interface{}  "Internal server error"
// @Security     BearerAuth
// @Router       /api/v1/users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	var req dto.PaginationRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		slog.Error("error Binding query parameters :", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if err := h.validation.Validate(req); err != nil {
		slog.Error("error validating users", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"errors": err})
		return
	}

	users, err := h.service.FetchPaginatedUsers(c.Request.Context(), req.Page, req.Limit, req.Search)
	if err != nil {
		slog.Error("error getting users", "error", err)
		c.Error(err)
		return
	}
	userDtos := []dto.UserDto{}
	for _, user := range users {
		userDtos = append(userDtos, *dto.ToUserResponseDto(&user))
	}
	c.JSON(http.StatusOK, userDtos)
}

// GetUserByID godoc
// @Summary      Get a user by their ID
// @Description  Retrieves the details of a single user by their unique ID. Requires authentication.
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  dto.UserDto "The requested user's details"
// @Failure      401  {object}  map[string]interface{}  "Unauthorized"
// @Failure      404  {object}  map[string]interface{}  "User not found"
// @Failure      500  {object}  map[string]interface{}  "Internal server error"
// @Security     BearerAuth
// @Router       /api/v1/users/{id} [get]
func (h *UserHandler) GetUserByID(c *gin.Context) {
	usr, err := h.service.FindById(c, c.Param("id"))
	if err != nil {
		slog.Error("error getting user by id", "error", err)
		c.Error(err)
		return
	}
	c.JSON(200, dto.ToUserResponseDto(usr))
}
