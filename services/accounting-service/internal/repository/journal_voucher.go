package repository

import (
	"context"
	"my-wallet/services/accounting-service/internal/model"

	"gorm.io/gorm"
)

type JournalVoucherRepository interface {
	Create(ctx context.Context, voucher *model.JournalVoucher) error
	CreateWithTx(ctx context.Context, tx *gorm.DB, voucher *model.JournalVoucher) error
	GetByID(ctx context.Context, id uint) (*model.JournalVoucher, error)
	GetByReference(ctx context.Context, reference string) (*model.JournalVoucher, error)
	Update(ctx context.Context, voucher *model.JournalVoucher) error
	Delete(ctx context.Context, id uint) error
	GetByStatus(ctx context.Context, status model.JournalVoucherStatus) ([]model.JournalVoucher, error)
	GetByStatusWithPagination(ctx context.Context, status model.JournalVoucherStatus, page, limit int) ([]model.JournalVoucher, int64, error)
}

type journalVoucherRepository struct {
	db *gorm.DB
}

func NewJournalVoucherRepository(db *gorm.DB) JournalVoucherRepository {
	return &journalVoucherRepository{
		db: db,
	}
}

func (r *journalVoucherRepository) Create(ctx context.Context, voucher *model.JournalVoucher) error {
	return r.db.WithContext(ctx).Create(voucher).Error
}

func (r *journalVoucherRepository) GetByID(ctx context.Context, id uint) (*model.JournalVoucher, error) {
	var voucher model.JournalVoucher
	err := r.db.WithContext(ctx).First(&voucher, id).Error
	if err != nil {
		return nil, err
	}
	return &voucher, nil
}

func (r *journalVoucherRepository) GetByReference(ctx context.Context, reference string) (*model.JournalVoucher, error) {
	var voucher model.JournalVoucher
	err := r.db.WithContext(ctx).Where("reference = ?", reference).First(&voucher).Error
	if err != nil {
		return nil, err
	}
	return &voucher, nil
}

func (r *journalVoucherRepository) Update(ctx context.Context, voucher *model.JournalVoucher) error {
	return r.db.WithContext(ctx).Save(voucher).Error
}

func (r *journalVoucherRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.JournalVoucher{}, id).Error
}

func (r *journalVoucherRepository) GetByStatus(ctx context.Context, status model.JournalVoucherStatus) ([]model.JournalVoucher, error) {
	var vouchers []model.JournalVoucher
	err := r.db.WithContext(ctx).Where("status = ?", status).Find(&vouchers).Error
	return vouchers, err
}

func (r *journalVoucherRepository) GetByStatusWithPagination(ctx context.Context, status model.JournalVoucherStatus, page, limit int) ([]model.JournalVoucher, int64, error) {
	var vouchers []model.JournalVoucher
	var total int64

	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	if err := r.db.WithContext(ctx).Model(&model.JournalVoucher{}).Where("status = ?", status).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.WithContext(ctx).Where("status = ?", status).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&vouchers).Error

	return vouchers, total, err
}

func (r *journalVoucherRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, voucher *model.JournalVoucher) error {
	return tx.WithContext(ctx).Create(voucher).Error
}
