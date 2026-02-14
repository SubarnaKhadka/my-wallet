package repository

import (
	"context"
	"my-wallet/services/wallet-service/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WalletRepository interface {
	Create(ctx context.Context, wallet model.Wallet) (model.Wallet, error)
	FindByUserId(ctx context.Context, userId uint) (model.Wallet, error)
	FindByUserIdAndCurrency(ctx context.Context, db *gorm.DB, userId uint, currency string) (model.Wallet, error)
	Update(ctx context.Context, db *gorm.DB, wallet model.Wallet) (model.Wallet, error)
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletRepository{
		db: db,
	}
}

func (r *walletRepository) Create(ctx context.Context, wallet model.Wallet) (model.Wallet, error) {
	result := r.db.WithContext(ctx).Create(&wallet)
	return wallet, result.Error
}

func (r *walletRepository) FindByUserId(ctx context.Context, userId uint) (model.Wallet, error) {
	var wallet model.Wallet
	result := r.db.WithContext(ctx).Where("user_id = ?", userId).First(&wallet)
	return wallet, result.Error
}

// Pessimistic write
func (r *walletRepository) FindByUserIdAndCurrency(ctx context.Context, db *gorm.DB, userId uint, currency string) (model.Wallet, error) {
	var wallet model.Wallet
	result := db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND currency = ?", userId, currency).First(&wallet)
	return wallet, result.Error
}

func (r *walletRepository) Update(ctx context.Context, db *gorm.DB, wallet model.Wallet) (model.Wallet, error) {
	result := db.WithContext(ctx).Save(&wallet)
	return wallet, result.Error
}
