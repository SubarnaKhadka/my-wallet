package main

import (
	"fmt"
	"log"
	accountpb "my-wallet/pkg/pb/account"
	authpb "my-wallet/pkg/pb/auth"
	userpb "my-wallet/pkg/pb/user"
	walletpb "my-wallet/pkg/pb/wallet"
	"my-wallet/services/user-service/internal/app"
	"my-wallet/services/user-service/internal/config"
	"my-wallet/services/user-service/internal/database"
	"my-wallet/services/user-service/internal/handler"
	"my-wallet/services/user-service/internal/repository"
	"my-wallet/services/user-service/internal/service"

	"net"

	grpcRegistry "my-wallet/services/user-service/internal/grpc"

	grpc "google.golang.org/grpc"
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

	registry, err := grpcRegistry.Init(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer registry.Close()

	appContainer := &app.App{
		WalletClient:  walletpb.NewWalletServiceClient(registry.Wallet),
		AccountClient: accountpb.NewAccountServiceClient(registry.Account),
	}

	grpcServer := grpc.NewServer()

	userRepo := repository.NewUserRepository(database.DB)
	userService := service.NewUserService(userRepo, appContainer.WalletClient, appContainer.AccountClient)

	userpb.RegisterUserServiceServer(
		grpcServer,
		handler.NewUserGRPCServer(userService),
	)

	authpb.RegisterAuthServiceServer(
		grpcServer,
		handler.NewAuthGRPCServer(service.NewAuthService(userRepo, userService)),
	)

	log.Printf("User Service gRPC running on :%s", cfg.Server.Port)
	grpcServer.Serve(lis)
}
