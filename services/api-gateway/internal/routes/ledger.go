package routes

import (
	"my-wallet/services/api-gateway/internal/app"
	"my-wallet/services/api-gateway/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterLedgerRoutes(router *gin.Engine, appContainer *app.App) {
	ledgerHandler := handler.NewLedgerHandler(appContainer.LedgerClient)

	api := router.Group("/api/ledger")
	{
		api.GET("", ledgerHandler.GetLedger)
	}
}
