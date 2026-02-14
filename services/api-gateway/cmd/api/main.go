package main

import (
	"log"
	"my-wallet/services/api-gateway/internal/app"
	"my-wallet/services/api-gateway/internal/client"
	"my-wallet/services/api-gateway/internal/config"
	"my-wallet/services/api-gateway/internal/grpc"
	"my-wallet/services/api-gateway/internal/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if cfg.App.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	registry, err := grpc.Init(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer registry.Close()

	appContainer := &app.App{
		AuthClient:        client.NewAuthClient(registry.User),
		UserClient:        client.NewUserClient(registry.User),
		TransactionClient: client.NewTransactionClient(registry.Transaction),
		AccountClient:     client.NewAccountClient(registry.Account),
		JournalClient:     client.NewJournalClient(registry.Account),
		LedgerClient:      client.NewLedgerClient(registry.Account),
	}

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
	}))

	router.Static("/assets", "./assets")

	addr := cfg.Server.Host + ":" + cfg.Server.Port
	log.Printf("Server starting on %s", addr)

	routes.RegisterRoutes(router, appContainer)
 	if err := router.Run(addr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
	
}
