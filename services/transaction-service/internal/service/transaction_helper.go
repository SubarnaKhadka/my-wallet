package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"my-wallet/pkg/constants"
	accountpb "my-wallet/pkg/pb/account"
	journalpb "my-wallet/pkg/pb/journal"
	"my-wallet/services/transaction-service/internal/helper"
	"my-wallet/services/transaction-service/internal/model"
	kafka "my-wallet/services/transaction-service/internal/producer"
)

type TransactionHelperService struct {
	kafkaProducer *kafka.Producer
	coaClient     accountpb.AccountServiceClient
	journalClient journalpb.JournalServiceClient
}

func NewTransactionHelperService(kafkaProducer *kafka.Producer, coaClient accountpb.AccountServiceClient, journalClient journalpb.JournalServiceClient) *TransactionHelperService {
	return &TransactionHelperService{
		kafkaProducer: kafkaProducer,
		coaClient:     coaClient,
		journalClient: journalClient,
	}
}

func (h *TransactionHelperService) SendTransactionEvent(transaction model.Transaction, eventType string) error {
	transactionEvent := map[string]interface{}{
		"event_id":   fmt.Sprintf("tx_%d_%d", transaction.ID, time.Now().Unix()),
		"event_type": eventType,
		"timestamp":  time.Now().Format(time.RFC3339),
		"source":     "transaction-service",
		"transaction": map[string]interface{}{
			"id":          transaction.ID,
			"sender_id":   transaction.SenderId,
			"receiver_id": transaction.ReceiverId,
			"amount":      float64(transaction.Amount) / 100,
			"reference":   transaction.Reference,
			"type":        transaction.Type,
			"status":      transaction.Status,
			"timestamp":   transaction.Timestamp.Format(time.RFC3339),
			"currency":    "NPR",
		},
		"metadata": map[string]interface{}{
			"service": "transaction-service",
			"version": "1.0",
		},
	}

	eventBytes, err := json.Marshal(transactionEvent)
	if err != nil {
		return fmt.Errorf("failed to marshal transaction event: %w", err)
	}

	if err := h.kafkaProducer.SendMessage(
		"notification-topics",
		fmt.Sprintf("transaction_%d", transaction.ID),
		eventBytes,
	); err != nil {
		log.Printf("failed to send kafka message: %v", err)
	}

	return nil
}

func (h *TransactionHelperService) CreateJournalEntryFromTransaction(ctx context.Context, transaction model.Transaction) error {
	senderAccountCode := helper.CustomerAccountCode(constants.CustomerAvailableBaseCode, transaction.SenderId)
	receiverAccountCode := helper.CustomerAccountCode(constants.CustomerAvailableBaseCode, transaction.ReceiverId)

	senderAccount, err := h.coaClient.GetByCode(ctx, &accountpb.GetByCodeRequest{
		Code: senderAccountCode,
	})
	if err != nil {
		return fmt.Errorf("failed to get sender account for code %s: %w", senderAccountCode, err)
	}

	receiverAccount, err := h.coaClient.GetByCode(ctx, &accountpb.GetByCodeRequest{
		Code: receiverAccountCode,
	})
	if err != nil {
		return fmt.Errorf("failed to get receiver account for code %s: %w", receiverAccountCode, err)
	}

	entries := []*journalpb.CreateJournalEntry{
		{
			AccountId: senderAccount.Account.Id,
			Debit:     transaction.Amount,
			Credit:    0,
		},
		{
			AccountId: receiverAccount.Account.Id,
			Debit:     0,
			Credit:    transaction.Amount,
		},
	}

	_, err = h.journalClient.CreateAndPostJV(ctx, &journalpb.CreateAndPostJVRequest{
		Reference:   fmt.Sprintf("TXN-%d", transaction.ID),
		Description: fmt.Sprintf("Transaction from %s to %s", senderAccount.Account.Code, receiverAccount.Account.Code),
		Entries:     entries,
	})

	return err
}
