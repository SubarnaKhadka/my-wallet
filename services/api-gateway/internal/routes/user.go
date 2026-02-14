package routes

import (
	"my-wallet/services/api-gateway/internal/app"
	"my-wallet/services/api-gateway/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(r *gin.Engine, appContainer *app.App) {
	userHandler := handler.NewUserHandler(appContainer.UserClient)
	api := r.Group("/api/users")
	{
		api.POST("", userHandler.CreateUser)
		api.GET("/:id", userHandler.GetUser)
		api.GET("/all", userHandler.GetAllUser)
	}
}
