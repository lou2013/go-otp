package server

import "github.com/gin-gonic/gin"

func WithUserRoutes(ah userHandler) HTTPServerConfiguration {
	return func(h *HTTPServer) error {
		registerUserPrivateRoutes(h.privateGroup, ah)
		registerUserPublicRoutes(h.publicGroup, ah)
		return nil
	}
}

func registerUserPrivateRoutes(r *gin.RouterGroup, handler userHandler) {
	r.GET("/user/:id", handler.GetUserByID)
	r.GET("/user", handler.GetUsers)
}

func registerUserPublicRoutes(r *gin.RouterGroup, handler userHandler) {
}

type userHandler interface {
	GetUserByID(ctx *gin.Context)
	GetUsers(ctx *gin.Context)
}
