package repository

import (
	"context"
	"my-wallet/services/wallet-service/internal/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WalletHoldRepository interface {
	Create(ctx context.Context, db *gorm.DB, walletHold model.WalletHold) (model.WalletHold, error)
	Update(ctx context.Context, db *gorm.DB, walletHold model.WalletHold) (model.WalletHold, error)
	FindByHoldReference(ctx context.Context, db *gorm.DB, holdReference string) (model.WalletHold, error)
	FindByStatusAndExpiresAtBefore(ctx context.Context, status model.WalletHoldStatus, now time.Time) ([]model.WalletHold, error)
}

type walletHoldRepository struct {
	db *gorm.DB
}

func NewWalletHoldRepository(db *gorm.DB) WalletHoldRepository {
	return &walletHoldRepository{
		db: db,
	}
}

func (r *walletHoldRepository) Create(ctx context.Context, db *gorm.DB, walletHold model.WalletHold) (model.WalletHold, error) {
	result := db.WithContext(ctx).Create(&walletHold)
	return walletHold, result.Error
}

func (r *walletHoldRepository) Update(ctx context.Context, db *gorm.DB, walletHold model.WalletHold) (model.WalletHold, error) {
	result := db.WithContext(ctx).Save(&walletHold)
	return walletHold, result.Error
}

func (r *walletHoldRepository) FindByHoldReference(ctx context.Context, db *gorm.DB, holdReference string) (model.WalletHold, error) {
	var walletHold model.WalletHold
	result := db.WithContext(ctx).Preload("Wallet", func(db *gorm.DB) *gorm.DB {
		return db.Clauses(clause.Locking{Strength: "UPDATE"})
	}).Where("hold_reference = ?", holdReference).First(&walletHold)
	return walletHold, result.Error
}

func (r *walletHoldRepository) FindByStatusAndExpiresAtBefore(ctx context.Context,
	status model.WalletHoldStatus,
	now time.Time,
) ([]model.WalletHold, error) {
	var walletHolds []model.WalletHold
	result := r.db.WithContext(ctx).Where("status = ?", status).Where("expires_at < ?", now).Find(&walletHolds)
	return walletHolds, result.Error
}
