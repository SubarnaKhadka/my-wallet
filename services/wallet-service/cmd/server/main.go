package main

import (
	"context"
	"fmt"
	"log"
	walletpb "my-wallet/pkg/pb/wallet"
	"my-wallet/services/wallet-service/internal/config"
	"my-wallet/services/wallet-service/internal/database"
	"my-wallet/services/wallet-service/internal/handler"
	"my-wallet/services/wallet-service/internal/repository"
	"my-wallet/services/wallet-service/internal/scheduler"
	"my-wallet/services/wallet-service/internal/service"
	"net"
	"time"

	"google.golang.org/grpc"
)

func main() {

	cfg := config.Load()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Server.Port))
	if err != nil {
		log.Fatal(err)
	}

	database.Connect()
	if err := database.AutoMigrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	walletRepository := repository.NewWalletRepository(database.DB)
	walletHoldRepository := repository.NewWalletHoldRepository(database.DB)

	walletService := service.NewWalletService(walletRepository, walletHoldRepository)
	walletHandler := handler.NewWalletHandler(walletService)

	scheduler := scheduler.NewHoldExpirySchedular(
		walletHoldRepository,
		walletService,
		60*10*time.Second,
	)

	go scheduler.Start(ctx)

	grpcServer := grpc.NewServer()
	walletpb.RegisterWalletServiceServer(grpcServer, walletHandler)

	log.Printf("Wallet Service gRPC running on :%s", cfg.Server.Port)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal("failed to serve:", err)
	}
}
