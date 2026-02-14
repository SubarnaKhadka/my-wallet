package main

import (
	"fmt"
	"log"
	"net"

	accountpb "my-wallet/pkg/pb/account"
	journalpb "my-wallet/pkg/pb/journal"
	transactionpb "my-wallet/pkg/pb/transaction"
	walletpb "my-wallet/pkg/pb/wallet"
	"my-wallet/services/transaction-service/internal/app"
	"my-wallet/services/transaction-service/internal/config"
	"my-wallet/services/transaction-service/internal/database"
	grpcRegistry "my-wallet/services/transaction-service/internal/grpc"
	"my-wallet/services/transaction-service/internal/handler"
	kafka "my-wallet/services/transaction-service/internal/producer"
	"my-wallet/services/transaction-service/internal/repository"
	"my-wallet/services/transaction-service/internal/service"

	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()

	lis, listenErr := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Server.Port))
	if listenErr != nil {
		log.Fatal(listenErr)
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
		JournalClient: journalpb.NewJournalServiceClient(registry.Accounting),
		COAClient:     accountpb.NewAccountServiceClient(registry.Accounting),
	}

	producer := kafka.NewProducer(cfg)
	defer producer.Close()

	grpcServer := grpc.NewServer()

	transactionRepo := repository.NewTransactionRepository(database.DB)

	transactionHelper := service.NewTransactionHelperService(
		producer,
		appContainer.COAClient,
		appContainer.JournalClient,
	)

	transactionService := service.NewTransactionService(
		transactionRepo,
		appContainer.WalletClient,
		appContainer.JournalClient,
		appContainer.COAClient,
		producer,
		transactionHelper,
	)

	transactionpb.RegisterTransactionServiceServer(
		grpcServer,
		handler.NewTransactionGRPCServer(transactionService),
	)

	log.Printf("Transaction Service gRPC running on :%s", cfg.Server.Port)
	grpcServer.Serve(lis)
}
