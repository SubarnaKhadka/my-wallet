package repository

import (
	"context"

	"my-wallet/pkg/constants"
	"my-wallet/services/accounting-service/internal/model"

	"gorm.io/gorm"
)

type AccountRepository interface {
	Create(ctx context.Context, account *model.Account) error
	Update(ctx context.Context, account *model.Account) error
	Delete(ctx context.Context, id uint) error
	FindByID(ctx context.Context, id uint) (*model.Account, error)
	FindByCode(ctx context.Context, code string) (*model.Account, error)
	List(ctx context.Context) ([]model.Account, error)
	ListByParent(ctx context.Context, parentID uint) ([]model.Account, error)
	FindCustomerAccountParent(ctx context.Context) (*[]model.Account, error)
}

type accountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &accountRepository{
		db: db,
	}
}

func (r *accountRepository) Create(ctx context.Context, account *model.Account) error {
	return r.db.WithContext(ctx).Create(account).Error
}

func (r *accountRepository) Update(ctx context.Context, account *model.Account) error {
	return r.db.WithContext(ctx).Save(account).Error
}

func (r *accountRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Account{}, id).Error
}

func (r *accountRepository) FindByID(ctx context.Context, id uint) (*model.Account, error) {
	var acc model.Account
	if err := r.db.WithContext(ctx).First(&acc, id).Error; err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *accountRepository) FindByCode(ctx context.Context, code string) (*model.Account, error) {
	var acc model.Account
	if err := r.db.WithContext(ctx).
		Where("code = ?", code).
		First(&acc).Error; err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *accountRepository) FindCustomerAccountParent(ctx context.Context) (*[]model.Account, error) {
	var accounts []model.Account
	codes := []string{constants.CustomerAvailableBaseCode, constants.CustomerHeldBaseCode, constants.CustomerPendingBaseCode}
	if err := r.db.WithContext(ctx).
		Where("code IN ?", codes).
		Find(&accounts).Error; err != nil {
		return nil, err
	}
	return &accounts, nil
}

func (r *accountRepository) List(ctx context.Context) ([]model.Account, error) {
	var accounts []model.Account
	err := r.db.WithContext(ctx).Order("code ASC").Find(&accounts).Error
	return accounts, err
}

func (r *accountRepository) ListByParent(ctx context.Context, parentID uint) ([]model.Account, error) {
	var accounts []model.Account
	err := r.db.WithContext(ctx).
		Where("parent_id = ?", parentID).
		Order("code ASC").
		Find(&accounts).Error
	return accounts, err
}
