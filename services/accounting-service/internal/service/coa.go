package service

import (
	"context"
	"errors"
	"fmt"

	"my-wallet/pkg/constants"
	"my-wallet/services/accounting-service/internal/dto"
	"my-wallet/services/accounting-service/internal/helper"
	"my-wallet/services/accounting-service/internal/model"
	"my-wallet/services/accounting-service/internal/repository"
)

type AccountService interface {
	CreateAccount(ctx context.Context, acc model.Account) (*model.Account, error)
	CreateCustomerAccount(ctx context.Context, userId uint) (*[]model.Account, error)
	UpdateAccount(ctx context.Context, acc model.Account) (*model.Account, error)
	DeleteAccount(ctx context.Context, id uint) error
	GetAccount(ctx context.Context, id uint) (*model.Account, error)
	GetByCode(ctx context.Context, code string) (*model.Account, error)
	ListAccounts(ctx context.Context) ([]model.Account, error)
	GetCOATree(ctx context.Context) ([]*dto.AccountNode, error)
}

type accountService struct {
	repo repository.AccountRepository
}

func NewAccountService(repo repository.AccountRepository) AccountService {
	return &accountService{repo: repo}
}

func (s *accountService) CreateAccount(ctx context.Context, acc model.Account) (*model.Account, error) {
	if _, err := s.repo.FindByCode(ctx, acc.Code); err == nil {
		return nil, errors.New("account code already exists")
	}

	if acc.ParentID == nil {
		acc.IsLeafNode = false
	}

	if err := s.repo.Create(ctx, &acc); err != nil {
		return nil, err
	}
	return &acc, nil
}

func (s *accountService) CreateCustomerAccount(ctx context.Context, userId uint) (*[]model.Account, error) {
	parentAccounts, err := s.repo.FindCustomerAccountParent(ctx)

	if err != nil {
		return nil, err
	}

	if len(*parentAccounts) == 0 {
		return nil, errors.New("customer parent accounts not found")
	}

	var createdAccounts []model.Account

	// Create Available Account
	availableParent := findParentByCode(*parentAccounts, constants.CustomerAvailableBaseCode)
	availableAcc, err := s.CreateAccount(ctx, model.Account{
		Name:       fmt.Sprintf("CUSTOMER %d AVAILABLE", userId),
		Code:       helper.CustomerAccountCode(constants.CustomerAvailableBaseCode, userId),
		Type:       model.Liability,
		ParentID:   &availableParent.ID,
		IsLeafNode: true,
	})
	if err != nil {
		return nil, err
	}
	createdAccounts = append(createdAccounts, *availableAcc)

	// Create Held Account
	heldParent := findParentByCode(*parentAccounts, constants.CustomerHeldBaseCode)
	heldAcc, err := s.CreateAccount(ctx, model.Account{
		Name:       fmt.Sprintf("CUSTOMER %d HELD", userId),
		Code:       helper.CustomerAccountCode(constants.CustomerHeldBaseCode, userId),
		Type:       model.Liability,
		ParentID:   &heldParent.ID,
		IsLeafNode: true,
	})
	if err != nil {
		return nil, err
	}
	createdAccounts = append(createdAccounts, *heldAcc)

	// Create Pending Account
	pendingParent := findParentByCode(*parentAccounts, constants.CustomerPendingBaseCode)
	pendingAcc, err := s.CreateAccount(ctx, model.Account{
		Name:       fmt.Sprintf("CUSTOMER %d PENDING", userId),
		Code:       helper.CustomerAccountCode(constants.CustomerPendingBaseCode, userId),
		Type:       model.Liability,
		ParentID:   &pendingParent.ID,
		IsLeafNode: true,
	})
	if err != nil {
		return nil, err
	}
	createdAccounts = append(createdAccounts, *pendingAcc)

	return &createdAccounts, nil
}

func findParentByCode(accounts []model.Account, code string) model.Account {
	for _, acc := range accounts {
		if acc.Code == code {
			return acc
		}
	}
	return model.Account{}
}

func (s *accountService) UpdateAccount(ctx context.Context, acc model.Account) (*model.Account, error) {
	if err := s.repo.Update(ctx, &acc); err != nil {
		return nil, err
	}
	return &acc, nil
}

func (s *accountService) DeleteAccount(ctx context.Context, id uint) error {
	children, _ := s.repo.ListByParent(ctx, id)
	if len(children) > 0 {
		return errors.New("cannot delete account with child accounts")
	}
	return s.repo.Delete(ctx, id)
}

func (s *accountService) GetAccount(ctx context.Context, id uint) (*model.Account, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *accountService) GetByCode(ctx context.Context, code string) (*model.Account, error) {
	return s.repo.FindByCode(ctx, code)
}

func (s *accountService) ListAccounts(ctx context.Context) ([]model.Account, error) {
	return s.repo.List(ctx)
}

func (s *accountService) GetCOATree(ctx context.Context) ([]*dto.AccountNode, error) {
	accounts, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	treeNodes := helper.BuildCOATreeRecursive(accounts)
	return treeNodes, nil
}
