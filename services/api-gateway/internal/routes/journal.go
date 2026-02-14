package routes

import (
	"my-wallet/services/api-gateway/internal/app"
	"my-wallet/services/api-gateway/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterJournalRoutes(r *gin.Engine, appContainer *app.App) {
	journalHandler := handler.NewJournalHandler(appContainer.JournalClient)

	journalGroup := r.Group("/api/v1/journal")
	{
		journalGroup.POST("/vouchers", journalHandler.CreateAndPostJV)

		journalGroup.GET("/vouchers/list", journalHandler.ListJournalVouchers)
		journalGroup.GET("/vouchers", journalHandler.GetJournalVoucher)

		journalGroup.GET("/vouchers/:id", journalHandler.GetJournalVoucher)
		journalGroup.GET("/vouchers/:id/entries", journalHandler.GetJournalEntries)
	}
}
