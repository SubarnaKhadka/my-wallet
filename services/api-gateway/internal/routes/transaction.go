package routes

import (
	"my-wallet/services/api-gateway/internal/app"
	"my-wallet/services/api-gateway/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterTransactionRoutes(r *gin.Engine, appContainer *app.App) {
	transactionHandler := handler.NewTransactionHandler(appContainer.TransactionClient)
	api := r.Group("/api/transactions")
	{
		api.POST("/create", transactionHandler.CreateTransaction)
		api.POST("/all", transactionHandler.GetAllTransaction)
	}
}
