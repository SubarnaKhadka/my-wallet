package routes

import (
	"my-wallet/services/api-gateway/internal/app"
	"my-wallet/services/api-gateway/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterAccountRoutes(r *gin.Engine, appContainer *app.App) {
	accountHandler := handler.NewAccountHandler(appContainer.AccountClient)
	api := r.Group("/api/accounts")
	{
		api.POST("/create", accountHandler.CreateAccount)
		api.GET("/:id", accountHandler.GetAccount)
		api.GET("/code/:code", accountHandler.GetByCode)
		api.GET("/list", accountHandler.ListAccounts)
		api.DELETE("/:id", accountHandler.DeleteAccount)
		api.GET("/coa-tree", accountHandler.GetCOATree)
	}
}
