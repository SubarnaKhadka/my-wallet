package service

import (
	"context"
	"errors"
	"fmt"
	"log"

	accountpb "my-wallet/pkg/pb/account"
	journalpb "my-wallet/pkg/pb/journal"
	walletpb "my-wallet/pkg/pb/wallet"
	"my-wallet/services/transaction-service/internal/dto"
	"my-wallet/services/transaction-service/internal/model"
	kafka "my-wallet/services/transaction-service/internal/producer"
	"my-wallet/services/transaction-service/internal/repository"
)

type TransactionService interface {
	CreateTransaction(ctx context.Context, transactionPayload dto.CreateTransactionRequest) (model.Transaction, error)
	GetAllTransaction(ctx context.Context) ([]model.Transaction, error)
}

type transactionService struct {
	transactionRepo          repository.TransactionRepository
	walletClient             walletpb.WalletServiceClient
	journalClient            journalpb.JournalServiceClient
	coaClient                accountpb.AccountServiceClient
	kafkaProducer            *kafka.Producer
	transactionHelperService *TransactionHelperService
}

func NewTransactionService(
	transactionRepo repository.TransactionRepository,
	walletClient walletpb.WalletServiceClient,
	journalClient journalpb.JournalServiceClient,
	coaClient accountpb.AccountServiceClient,
	kafkaProducer *kafka.Producer,
	transactionHelperService *TransactionHelperService,
) TransactionService {
	return &transactionService{
		transactionRepo:          transactionRepo,
		walletClient:             walletClient,
		journalClient:            journalClient,
		coaClient:                coaClient,
		kafkaProducer:            kafkaProducer,
		transactionHelperService: transactionHelperService,
	}
}

func (h *transactionService) CreateTransaction(
	ctx context.Context,
	transactionPayload dto.CreateTransactionRequest,
) (model.Transaction, error) {
	transaction := model.Transaction{
		SenderId:   transactionPayload.SenderID,
		ReceiverId: transactionPayload.RecieverID,
		Amount:     transactionPayload.Amount,
		Status:     model.TransactionStatusPending,
		Reference:  transactionPayload.Reference,
	}

	// Create transaction
	transaction, err := h.transactionRepo.Create(ctx, transaction)
	if err != nil {
		return model.Transaction{}, err
	}

	markFailed := func() {
		transaction.Status = model.TransactionStatusFailed
		h.transactionRepo.Update(ctx, transaction)
	}

	// Place hold on sender wallet
	placeHold, err := h.walletClient.PlaceHold(ctx, &walletpb.PlaceHoldRequest{
		UserId:   uint32(transactionPayload.SenderID),
		Currency: "NPR",
		Amount:   transaction.Amount,
	})
	if err != nil {
		markFailed()
		return transaction, fmt.Errorf("place hold failed: %w", err)
	}

	if placeHold.HoldReference == "" {
		markFailed()
		return transaction, errors.New("Hold response missing holdReference")
	}

	fmt.Print(placeHold.HoldReference)

	defer func() {
		if transaction.Status != model.TransactionStatusSuccess {
			h.tryReleaseHold(ctx, placeHold.HoldReference)
		}
	}()

	// Validate Receiver Wallet
	if _, err = h.walletClient.GetWallet(ctx, &walletpb.GetWalletRequest{
		UserId: uint32(transactionPayload.RecieverID),
	}); err != nil {
		markFailed()
		return transaction, fmt.Errorf("receiver wallet not found: %w", err)
	}

	// Capture Hold
	if _, err := h.walletClient.Capture(ctx, &walletpb.CaptureRequest{
		HoldReference: placeHold.HoldReference,
	}); err != nil {
		markFailed()
		return transaction, fmt.Errorf("capture failed for hold %s: %w", placeHold.HoldReference, err)
	}

	// Credit Receiver Wallet
	if _, err := h.walletClient.Credit(ctx, &walletpb.CreditRequest{
		UserId:   uint32(transactionPayload.RecieverID),
		Currency: "NPR",
		Amount:   transactionPayload.Amount,
	}); err != nil {
		markFailed()

		// Refund Sender
		if _, refundErr := h.walletClient.Credit(ctx, &walletpb.CreditRequest{
			UserId:   uint32(transactionPayload.SenderID),
			Currency: "NPR",
			Amount:   transactionPayload.Amount,
		}); refundErr != nil {
			return transaction, fmt.Errorf("receiver credit failed and refund failed: %w", refundErr)
		}

		return transaction, fmt.Errorf("failed to credit receiver: %w", err)
	}

	transaction.Status = model.TransactionStatusSuccess
	if _, err := h.transactionRepo.Update(ctx, transaction); err != nil {
		return transaction, err
	}

	// Create journal entry for successful transaction
	if err := h.transactionHelperService.CreateJournalEntryFromTransaction(ctx, transaction); err != nil {
		log.Printf("Failed to create journal entry for transaction %d: %v", transaction.ID, err)
	}

	// Kafka Event - Send  notification event
	if err := h.transactionHelperService.SendTransactionEvent(transaction, "TRANSFER_CREATED"); err != nil {
		log.Printf("Failed to send transaction event: %v", err)
	}

	return transaction, nil
}

func (h *transactionService) tryReleaseHold(ctx context.Context, holdReference string) error {
	if holdReference == "" {
		return errors.New("holdReference not found")
	}

	if _, err := h.walletClient.Release(ctx, &walletpb.ReleaseRequest{
		HoldReference: holdReference,
	}); err != nil {
		return errors.New("Failed to release hold" + holdReference)
	}
	return nil
}

func (h *transactionService) GetAllTransaction(ctx context.Context) ([]model.Transaction, error) {
	transactions, err := h.transactionRepo.FindAll(ctx)
	if err != nil {
		return []model.Transaction{}, err
	}
	return transactions, nil
}
