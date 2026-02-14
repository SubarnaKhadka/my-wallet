package service

import (
	"context"
	"fmt"
	"my-wallet/pkg/constants"
	accountpb "my-wallet/pkg/pb/account"
	walletpb "my-wallet/pkg/pb/wallet"
	"my-wallet/services/user-service/internal/model"
	"my-wallet/services/user-service/internal/repository"
	"strings"
)

type UserService interface {
	FindByEmail(ctx context.Context, email string) (model.User, error)
	FindById(ctx context.Context, id uint32) (model.User, error)
	FindAll(ctx context.Context) ([]model.User, error)
	Create(ctx context.Context, user model.User) (model.User, error)
}

type userService struct {
	repo          repository.UserRepository
	walletClient  walletpb.WalletServiceClient
	accountClient accountpb.AccountServiceClient
}

func NewUserService(
	repo repository.UserRepository,
	walletClient walletpb.WalletServiceClient,
	accountClient accountpb.AccountServiceClient,
) UserService {
	return &userService{
		repo:          repo,
		walletClient:  walletClient,
		accountClient: accountClient,
	}
}

func (s *userService) FindByEmail(ctx context.Context, email string) (model.User, error) {
	return s.repo.FindByEmail(ctx, email)
}

func (s *userService) FindById(ctx context.Context, id uint32) (model.User, error) {
	return s.repo.FindById(ctx, id)
}

func (s *userService) FindAll(ctx context.Context) ([]model.User, error) {
	return s.repo.FindAll(ctx)
}

/*
* Create creates a user and initializes a wallet
* If wallet creation fails, the user is rolled back (Saga pattern)
 */
func (s *userService) Create(ctx context.Context, user model.User) (model.User, error) {
	createdUser, err := s.repo.Create(ctx, user)
	if err != nil {
		return model.User{}, err
	}

	_, err = s.walletClient.CreateWallet(ctx, &walletpb.CreateWalletRequest{
		UserId:   uint32(createdUser.ID),
		Currency: "NPR",
	})

	if err != nil {
		if _, err := s.repo.DeleteById(ctx, uint32(createdUser.ID)); err != nil {
			fmt.Println("User deletion Failed after wallet creation failed")
		}
		return model.User{}, err
	}

	// Create User COA Account
	createdCustomerAccount, err := s.accountClient.CreateCustomerAccount(ctx,
		&accountpb.CreateCustomerAccountRequest{
			UserId: uint32(createdUser.ID),
		})
	if err != nil {
		fmt.Printf("User Account Creation Failed after user creation")
	}

	var accounts []model.UserAccounts

	if createdCustomerAccount != nil && len(createdCustomerAccount.Account) > 0 {
		userAccounts := model.UserAccounts{}
		for _, accountResp := range createdCustomerAccount.Account {
			account := accountResp.Account

			if account.Code != "" {
				accountModel := model.Account{
					ID:   account.Id,
					Code: account.Code,
				}

				switch {
				case strings.Contains(account.Code, constants.CustomerAvailableBaseCode):
					userAccounts.AvailableAccount = accountModel
				case strings.Contains(account.Code, constants.CustomerHeldBaseCode):
					userAccounts.HoldAccount = accountModel
				case strings.Contains(account.Code, constants.CustomerPendingBaseCode):
					userAccounts.PendingAccount = accountModel
				}
			}
		}
		accounts = append(accounts, userAccounts)
	}
	createdUser.Accounts = accounts

	if _, err = s.repo.Update(ctx, createdUser); err != nil {
		fmt.Printf("Failed to update user with accounts: %v", err)
	}

	return createdUser, nil
}
