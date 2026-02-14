package service

import (
	"context"
	"errors"
	"my-wallet/services/wallet-service/internal/database"
	"my-wallet/services/wallet-service/internal/dto"
	"my-wallet/services/wallet-service/internal/model"
	"my-wallet/services/wallet-service/internal/repository"
	"strconv"
	"time"
)

type WalletService interface {
	GetWallet(ctx context.Context, userId uint) (model.Wallet, error)
	CreateWallet(ctx context.Context, wallet model.Wallet) (model.Wallet, error)
	Credit(ctx context.Context, payload dto.CreditRequest) (model.Wallet, error)
	Debit(ctx context.Context, payload dto.DebitRequest) (model.Wallet, error)
	PlaceHold(ctx context.Context, payload dto.HoldRequest) (model.WalletHold, error)
	Capture(ctx context.Context, payload dto.CaptureRequest) (model.Wallet, error)
	Release(ctx context.Context, payload dto.ReleaseRequest) (model.WalletHold, error)
}

type walletService struct {
	walletRepository     repository.WalletRepository
	walletHoldRepository repository.WalletHoldRepository
}

func NewWalletService(walletRepository repository.WalletRepository, walletHoldRepository repository.WalletHoldRepository) WalletService {
	return &walletService{
		walletRepository:     walletRepository,
		walletHoldRepository: walletHoldRepository,
	}
}

func (s *walletService) GetWallet(ctx context.Context, userId uint) (model.Wallet, error) {
	return s.walletRepository.FindByUserId(ctx, userId)
}

func (s *walletService) CreateWallet(ctx context.Context, wallet model.Wallet) (model.Wallet, error) {
	return s.walletRepository.Create(ctx, wallet)
}

func (s *walletService) Credit(ctx context.Context, payload dto.CreditRequest) (model.Wallet, error) {
	if payload.Amount <= 0 {
		return model.Wallet{}, errors.New("amount must be positive")
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		return model.Wallet{}, tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	wallet, err := s.walletRepository.FindByUserIdAndCurrency(ctx, tx, payload.UserId, payload.Currency)
	if err != nil {
		tx.Rollback()
		return model.Wallet{}, errors.New("wallet not found" + err.Error())
	}

	wallet.AddAmount(payload.Amount)

	updatedWallet, err := s.walletRepository.Update(ctx, tx, wallet)
	if err != nil {
		tx.Rollback()
		return model.Wallet{}, err

	}

	if err = tx.Commit().Error; err != nil {
		return model.Wallet{}, err
	}

	tx.Commit()

	return updatedWallet, nil
}

func (s *walletService) Debit(ctx context.Context, payload dto.DebitRequest) (model.Wallet, error) {
	if payload.Amount <= 0 {
		return model.Wallet{}, errors.New("amount must be positive")
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		return model.Wallet{}, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	wallet, err := s.walletRepository.FindByUserIdAndCurrency(
		ctx,
		tx,
		payload.UserId,
		payload.Currency,
	)
	if err != nil {
		tx.Rollback()
		return model.Wallet{}, errors.New("wallet not found" + err.Error())
	}

	if wallet.AvailableBalance < payload.Amount {
		tx.Rollback()
		return model.Wallet{}, errors.New("insufficient balance")
	}

	wallet.SubtractAmount(payload.Amount)

	updatedWallet, err := s.walletRepository.Update(ctx, tx, wallet)
	if err != nil {
		tx.Rollback()
		return model.Wallet{}, err
	}
	tx.Commit()
	return updatedWallet, err
}

func (s *walletService) PlaceHold(ctx context.Context, payload dto.HoldRequest) (model.WalletHold, error) {
	tx := database.DB.Begin()
	if tx.Error != nil {
		return model.WalletHold{}, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	wallet, err := s.walletRepository.FindByUserIdAndCurrency(
		ctx,
		tx,
		payload.UserId,
		payload.Currency,
	)

	if err != nil {
		tx.Rollback()
		return model.WalletHold{}, errors.New("wallet not found" + err.Error())
	}

	if wallet.AvailableBalance < payload.Amount {
		tx.Rollback()
		return model.WalletHold{}, errors.New("insufficient balance")
	}

	wallet.AvailableBalance = wallet.AvailableBalance - payload.Amount

	walletHold := model.WalletHold{
		Wallet:        wallet,
		Amount:        payload.Amount,
		HoldReference: "HOLD-" + strconv.FormatInt(time.Now().UnixNano()/int64(time.Millisecond), 10),
		Status:        model.ActiveWalletHold,
	}

	if _, err := s.walletRepository.Update(ctx, tx, wallet); err != nil {
		tx.Rollback()
		return model.WalletHold{}, nil
	}

	walletHold, walletHoldErr := s.walletHoldRepository.Create(ctx, tx, walletHold)
	if walletHoldErr != nil {
		tx.Rollback()
		return model.WalletHold{}, walletHoldErr
	}

	tx.Commit()

	return model.WalletHold{
		HoldReference: walletHold.HoldReference,
		Amount:        walletHold.Amount,
		Status:        walletHold.Status,
	}, nil

}

func (s *walletService) Capture(ctx context.Context, payload dto.CaptureRequest) (model.Wallet, error) {
	tx := database.DB.Begin()
	if tx.Error != nil {
		return model.Wallet{}, tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	walletHold, err := s.walletHoldRepository.FindByHoldReference(ctx, tx, payload.HoldReference)
	if err != nil {
		tx.Rollback()
		return model.Wallet{}, err
	}

	if walletHold.Status != model.ActiveWalletHold {
		return model.Wallet{}, errors.New("Hold is not active")
	}

	wallet := walletHold.Wallet
	wallet.Balance = wallet.Balance - walletHold.Amount
	walletHold.Status = model.CAPTUREDWalletHold

	if _, err := s.walletRepository.Update(ctx, tx, wallet); err != nil {
		tx.Rollback()
		return model.Wallet{}, err
	}
	if _, err := s.walletHoldRepository.Update(ctx, tx, walletHold); err != nil {
		tx.Rollback()
		return model.Wallet{}, err
	}
	tx.Commit()
	return wallet, nil
}

func (s *walletService) Release(ctx context.Context, payload dto.ReleaseRequest) (model.WalletHold, error) {
	tx := database.DB.Begin()
	if tx.Error != nil {
		return model.WalletHold{}, tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	walletHold, err := s.walletHoldRepository.FindByHoldReference(ctx, tx, payload.HoldReference)
	if err != nil {
		tx.Rollback()
		return model.WalletHold{}, err
	}

	if walletHold.Status != model.ActiveWalletHold {
		return model.WalletHold{}, errors.New("Hold is not active")
	}

	wallet := walletHold.Wallet
	wallet.Balance = wallet.Balance + walletHold.Amount
	walletHold.Status = model.RELEASEDWalletHold

	if _, err := s.walletRepository.Update(ctx, tx, wallet); err != nil {
		tx.Rollback()
		return model.WalletHold{}, err
	}
	if _, err := s.walletHoldRepository.Update(ctx, tx, walletHold); err != nil {
		tx.Rollback()
		return model.WalletHold{}, err
	}
	tx.Commit()
	return walletHold, nil
}
