package model

import (
	"time"

	"gorm.io/gorm"
)

type TransactionStatus string
type TransactionType string

const (
	TransactionStatusPending TransactionStatus = "PENDING"
	TransactionStatusFailed  TransactionStatus = "FAILED"
	TransactionStatusSuccess TransactionStatus = "SUCCESS"
)

const (
	TopupTransactionType      TransactionType = "TOPUP"
	TransferTransactionType   TransactionType = "TRANSFER"
	WithdrawalTransactionType TransactionType = "WITHDRAWAL"
)

// TODO: Add ProcessedAt on success
// transistion for schedular fine processing
type Transaction struct {
	gorm.Model
	SenderId   uint              `json:"senderId" gorm:"not null"`
	ReceiverId uint              `json:"receiverId" gorm:"not null"`
	Amount     int64             `json:"amount" gorm:"not null;check:amount > 0"`
	Reference  string            `json:"reference"`
	Type       TransactionType   `json:"type" gorm:"not null;default:'TRANSFER'"`
	Status     TransactionStatus `json:"status" gorm:"not null;default:'PENDING'"`
	Timestamp  time.Time         `json:"timestamp" gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (Transaction) TableName() string {
	return "transaction"
}
