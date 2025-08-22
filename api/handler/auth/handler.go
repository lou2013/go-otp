package handler

import (
	"go-otp/api/dto"
	"go-otp/internal/otp"
	"go-otp/internal/user"
	"go-otp/internal/validator"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ... (Your handler constructor and configuration functions) ...
// The following code remains unchanged
type HandlerConfigurationFunction func(u *AuthHandler) error

type AuthHandler struct {
	UserService  userServiceInterface
	OtpService   otpServiceInterface
	validation   *validator.Validation
	tokenService tokenServiceInterface
}

func NewAuthHandler(configs ...HandlerConfigurationFunction) (*AuthHandler, error) {
	h := &AuthHandler{}
	for _, config := range configs {
		if err := config(h); err != nil {
			return nil, err
		}
	}

	return h, nil
}

func WithUserService(userService userServiceInterface) HandlerConfigurationFunction {
	return func(u *AuthHandler) error {
		u.UserService = userService
		return nil
	}
}

func WithTokenService(tokenService tokenServiceInterface) HandlerConfigurationFunction {
	return func(u *AuthHandler) error {
		u.tokenService = tokenService
		return nil
	}
}

func WithOtpService(otpService otpServiceInterface) HandlerConfigurationFunction {
	return func(u *AuthHandler) error {
		u.OtpService = otpService
		return nil
	}
}

func WithValidation(validation *validator.Validation) HandlerConfigurationFunction {
	return func(u *AuthHandler) error {
		u.validation = validation
		return nil
	}
}

// RegisterOtpRequest godoc
// @Summary      Request OTP for Registration
// @Description  Initiates the registration process by sending an OTP to a new user's phone number.
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request body dto.RegistrationOtp true "Phone Number"
// @Success      201  {object}  map[string]interface{} "OTP sent successfully"
// @Failure      400  {object}  map[string]interface{} "Invalid input"
// @Failure      409  {object}  map[string]interface{} "User with this phone number already exists"
// @Failure      500  {object}  map[string]interface{} "Internal server error"
// @Router       /api/v1/register/otp [post]
func (h *AuthHandler) RegisterOtpRequest(c *gin.Context) {
	var req dto.RegistrationOtp

	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("error Binding query parameters :", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if err := h.validation.Validate(req); err != nil {
		slog.Error("error validating", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"errors": err})
		return
	}

	err := h.UserService.CheckUserNotExist(c, req.Phone)
	if err != nil {
		c.Error(err)
		return
	}

	_, err = h.OtpService.GenerateAndStoreOTP(c, otp.RegistrationPrefix, req.Phone)

	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{})
}

// RegisterOtpVerify godoc
// @Summary      Verify OTP and Complete Registration
// @Description  Verifies the OTP and creates a new user, returning a JWT token upon success.
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request body dto.RegistrationVerify true "Phone Number and OTP"
// @Success      201  {object}  dto.AuthVerifyResponse "User registered and token returned"
// @Failure      400  {object}  map[string]interface{} "Invalid input"
// @Failure      401  {object}  map[string]interface{} "Invalid or expired OTP"
// @Failure      500  {object}  map[string]interface{} "Internal server error"
// @Router       /api/v1/register/verify [post]
func (h *AuthHandler) RegisterOtpVerify(c *gin.Context) {
	var req dto.RegistrationVerify

	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("error Binding query parameters :", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if err := h.validation.Validate(req); err != nil {
		slog.Error("error validating", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"errors": err})
		return
	}

	err := h.UserService.CheckUserNotExist(c, req.Phone)
	if err != nil {
		c.Error(err)
		return
	}

	v, err := h.OtpService.VerifyOTP(c, otp.RegistrationPrefix, req.Phone, req.Otp)
	if err != nil {
		c.Error(err)
		return
	}

	if !v {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid otp"})
		return
	}

	user, err := h.UserService.CreateUser(c, &user.User{Phone: req.Phone})
	if err != nil {
		c.Error(err)
		return
	}

	jwt, err := h.tokenService.GenerateToken(user.ID.String())
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, dto.AuthVerifyResponse{Jwt: jwt})
}

// LoginOtpRequest godoc
// @Summary      Request OTP for Login
// @Description  Sends an OTP to an existing user's phone number to initiate login.
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginDto true "Phone Number"
// @Success      201  {object}  map[string]interface{} "OTP sent successfully"
// @Failure      400  {object}  map[string]interface{} "Invalid input"
// @Failure      404  {object}  map[string]interface{} "User with this phone number not found"
// @Failure      500  {object}  map[string]interface{} "Internal server error"
// @Router       /api/v1/login/otp [post]
func (h *AuthHandler) LoginOtpRequest(c *gin.Context) {
	var req dto.LoginDto

	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("error Binding query parameters :", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if err := h.validation.Validate(req); err != nil {
		slog.Error("error validating", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"errors": err})
		return
	}

	_, err := h.UserService.GetUserByPhone(c, req.Phone)
	if err != nil {
		c.Error(err)
		return
	}

	_, err = h.OtpService.GenerateAndStoreOTP(c, otp.LoginPrefix, req.Phone)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{})
}

// LoginOtpValidation godoc
// @Summary      Verify OTP and Complete Login
// @Description  Verifies the OTP for an existing user and returns a JWT token upon success.
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginVerify true "Phone Number and OTP"
// @Success      201  {object}  dto.AuthVerifyResponse "Login successful and token returned"
// @Failure      400  {object}  map[string]interface{} "Invalid input"
// @Failure      401  {object}  map[string]interface{} "Invalid or expired OTP"
// @Failure      404  {object}  map[string]interface{} "User with this phone number not found"
// @Failure      500  {object}  map[string]interface{} "Internal server error"
// @Router       /api/v1/login/verify [post]
func (h *AuthHandler) LoginOtpValidation(c *gin.Context) {
	var req dto.LoginVerify

	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("error Binding query parameters :", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	if err := h.validation.Validate(req); err != nil {
		slog.Error("error validating", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"errors": err})
		return
	}

	v, err := h.OtpService.VerifyOTP(c, otp.LoginPrefix, req.Phone, req.Otp)
	if err != nil {
		c.Error(err)
		return
	}

	if !v {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid otp"})
		return
	}

	user, err := h.UserService.GetUserByPhone(c, req.Phone)
	if err != nil {
		c.Error(err)
		return
	}

	jwt, err := h.tokenService.GenerateToken(user.ID.String())
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, dto.AuthVerifyResponse{Jwt: jwt})
}
