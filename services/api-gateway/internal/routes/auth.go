package routes

import (
	"my-wallet/services/api-gateway/internal/app"
	"my-wallet/services/api-gateway/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(r *gin.Engine, appContainer *app.App) {
	authHandler := handler.NewAuthHandler(appContainer.AuthClient)
	api := r.Group("/api/auth")
	{
		api.POST("/signup", authHandler.Signup)
		api.POST("/login", authHandler.Login)
	}
}
