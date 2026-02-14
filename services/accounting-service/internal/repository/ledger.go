package repository

import (
	"context"
	"my-wallet/services/accounting-service/internal/dto"
	"my-wallet/services/accounting-service/internal/model"
	"time"

	"gorm.io/gorm"
)

type LedgerRepository interface {
	FindEntries(ctx context.Context, filter dto.LedgerFilter) ([]model.JournalEntry, error)
	GetOpeningBalance(ctx context.Context, accountID uint, beforeDate *time.Time) (int64, error)
}

type ledgerRepository struct {
	db *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) LedgerRepository {
	return &ledgerRepository{
		db: db,
	}
}

func (r *ledgerRepository) FindEntries(
	ctx context.Context,
	filter dto.LedgerFilter,
) ([]model.JournalEntry, error) {
	var entries []model.JournalEntry
	q := r.db.WithContext(ctx).
		Joins("JOIN journal_vouchers jv ON jv.id = journal_entries.voucher_id").
		Where("journal_entries.account_id = ?", filter.AccountID).
		Preload("Account").
		Preload("Voucher").
		Order("journal_entries.created_at ASC")

	if filter.FromDate != nil {
		q = q.Where("journal_entries.created_at >= ?", *filter.FromDate)
	}
	if filter.ToDate != nil {
		q = q.Where("journal_entries.created_at <= ?", *filter.ToDate)
	}

	if filter.Limit > 0 {
		q = q.Limit(filter.Limit).Offset(filter.Offset)
	}

	err := q.Find(&entries).Error

	return entries, err
}

func (r *ledgerRepository) GetOpeningBalance(
	ctx context.Context,
	accountID uint,
	beforeDate *time.Time,
) (int64, error) {
	var balance int64
	q := r.db.
		WithContext(ctx).
		Model(&model.JournalEntry{}).
		Select("COALESCE(SUM(credit-debit),0)").
		Where("account_id = ?", accountID)

	if beforeDate != nil {
		q = q.Where("created_at < ?", beforeDate)
	}
	err := q.Scan(&balance).Error
	return balance, err
}
