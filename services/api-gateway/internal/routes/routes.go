package routes

import (
	"my-wallet/services/api-gateway/internal/app"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, appContainer *app.App) {
	RegisterAuthRoutes(r, appContainer)
	RegisterUserRoutes(r, appContainer)
	RegisterTransactionRoutes(r, appContainer)
	RegisterAccountRoutes(r, appContainer)
	RegisterJournalRoutes(r, appContainer)
	RegisterLedgerRoutes(r, appContainer)
}
