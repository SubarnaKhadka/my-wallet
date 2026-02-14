package repository

import (
	"context"
	"my-wallet/services/transaction-service/internal/model"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(ctx context.Context, transaction model.Transaction) (model.Transaction, error)
	Update(ctx context.Context, transaction model.Transaction) (model.Transaction, error)
	FindAll(ctx context.Context) ([]model.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{
		db: db,
	}
}

func (r *transactionRepository) Create(ctx context.Context, transaction model.Transaction) (model.Transaction, error) {
	result := r.db.WithContext(ctx).Create(&transaction)
	return transaction, result.Error
}

func (r *transactionRepository) Update(ctx context.Context, transaction model.Transaction) (model.Transaction, error) {
	result := r.db.WithContext(ctx).Save(&transaction)
	return transaction, result.Error
}

func (r *transactionRepository) FindAll(ctx context.Context) ([]model.Transaction, error) {
	var transactions []model.Transaction
	result := r.db.WithContext(ctx).Find(&transactions)
	return transactions, result.Error
}
