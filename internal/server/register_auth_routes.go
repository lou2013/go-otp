package server

import (
	"github.com/gin-gonic/gin"
)

func WithAuthRoutes(ah authHandler) HTTPServerConfiguration {
	return func(h *HTTPServer) error {
		registerPrivateAuthRoutes(h.privateGroup, ah)
		registerPublicAuthRoutes(h.publicGroup, ah)
		return nil
	}
}

func registerPrivateAuthRoutes(r *gin.RouterGroup, handler authHandler) {

}

func registerPublicAuthRoutes(r *gin.RouterGroup, handler authHandler) {
	r.POST("/register/otp", handler.RegisterOtpRequest)
	r.POST("/register/verify", handler.RegisterOtpVerify)
	r.POST("/login/otp", handler.LoginOtpRequest)
	r.POST("/login/verify", handler.LoginOtpValidation)
}

type authHandler interface {
	RegisterOtpRequest(c *gin.Context)
	RegisterOtpVerify(c *gin.Context)
	LoginOtpRequest(c *gin.Context)
	LoginOtpValidation(c *gin.Context)
}
