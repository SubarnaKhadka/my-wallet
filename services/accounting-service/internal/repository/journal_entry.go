package repository

import (
	"context"
	"my-wallet/services/accounting-service/internal/model"

	"gorm.io/gorm"
)

type JournalEntryRepository interface {
	Create(ctx context.Context, entry *model.JournalEntry) error
	CreateBatch(ctx context.Context, entries []model.JournalEntry) error
	CreateWithTx(ctx context.Context, tx *gorm.DB, entry *model.JournalEntry) error
	CreateBatchWithTx(ctx context.Context, tx *gorm.DB, entries []model.JournalEntry) error
	GetByVoucherID(ctx context.Context, voucherID uint) ([]model.JournalEntry, error)
	GetByID(ctx context.Context, id uint) (*model.JournalEntry, error)
	Update(ctx context.Context, entry *model.JournalEntry) error
	Delete(ctx context.Context, id uint) error
}

type journalEntryRepository struct {
	db *gorm.DB
}

func NewJournalEntryRepository(db *gorm.DB) JournalEntryRepository {
	return &journalEntryRepository{
		db: db,
	}
}

func (r *journalEntryRepository) Create(ctx context.Context, entry *model.JournalEntry) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *journalEntryRepository) CreateBatch(ctx context.Context, entries []model.JournalEntry) error {
	return r.db.WithContext(ctx).Create(&entries).Error
}

func (r *journalEntryRepository) GetByVoucherID(ctx context.Context, voucherID uint) ([]model.JournalEntry, error) {
	var entries []model.JournalEntry
	err := r.db.WithContext(ctx).Where("voucher_id = ?", voucherID).Find(&entries).Error
	return entries, err
}

func (r *journalEntryRepository) GetByID(ctx context.Context, id uint) (*model.JournalEntry, error) {
	var entry model.JournalEntry
	err := r.db.WithContext(ctx).First(&entry, id).Error
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *journalEntryRepository) Update(ctx context.Context, entry *model.JournalEntry) error {
	return r.db.WithContext(ctx).Save(entry).Error
}

func (r *journalEntryRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.JournalEntry{}, id).Error
}

func (r *journalEntryRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, entry *model.JournalEntry) error {
	return tx.WithContext(ctx).Create(entry).Error
}

func (r *journalEntryRepository) CreateBatchWithTx(ctx context.Context, tx *gorm.DB, entries []model.JournalEntry) error {
	return tx.WithContext(ctx).Create(&entries).Error
}
