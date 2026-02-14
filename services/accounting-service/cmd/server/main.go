package main

import (
	"fmt"
	"log"
	accountpb "my-wallet/pkg/pb/account"
	journalpb "my-wallet/pkg/pb/journal"
	ledgerpb "my-wallet/pkg/pb/ledger"
	"my-wallet/services/accounting-service/internal/config"
	"my-wallet/services/accounting-service/internal/database"
	"my-wallet/services/accounting-service/internal/database/seed"
	"my-wallet/services/accounting-service/internal/handler"
	"my-wallet/services/accounting-service/internal/repository"
	"my-wallet/services/accounting-service/internal/service"
	"net"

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

	if err := seed.SeedStaticCOA(database.DB); err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	// Initialize Account service
	accountRepository := repository.NewAccountRepository(database.DB)
	accountService := service.NewAccountService(accountRepository)

	accountpb.RegisterAccountServiceServer(
		grpcServer,
		handler.NewAccountGRPCHandler(accountService),
	)

	// Initialize Journal service
	journalVoucherRepo := repository.NewJournalVoucherRepository(database.DB)
	journalEntryRepo := repository.NewJournalEntryRepository(database.DB)
	ledgerRepo := repository.NewLedgerRepository(database.DB)
	journalService := service.NewJournalService(journalVoucherRepo, journalEntryRepo)
	ledgerService := service.NewLedgerService(ledgerRepo)

	journalpb.RegisterJournalServiceServer(
		grpcServer,
		handler.NewJournalGRPCHandler(journalService, ledgerService),
	)

	ledgerpb.RegisterLedgerServiceServer(
		grpcServer,
		handler.NewLedgerGRPCHandler(ledgerService),
	)

	log.Printf("Accounting Service gRPC running on :%s", cfg.Server.Port)
	grpcServer.Serve(lis)
}
