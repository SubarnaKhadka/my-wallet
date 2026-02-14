package service

import (
	"context"
	"my-wallet/services/accounting-service/internal/dto"
	"my-wallet/services/accounting-service/internal/repository"
)

type LedgerService interface {
	GetLedger(ctx context.Context, filter dto.LedgerFilter) ([]dto.LedgerRow, error)
}

type ledgerService struct {
	ledgerRepository repository.LedgerRepository
}

func NewLedgerService(ledgerRepository repository.LedgerRepository) LedgerService {
	return &ledgerService{ledgerRepository: ledgerRepository}
}

func (s *ledgerService) GetLedger(
	ctx context.Context,
	filter dto.LedgerFilter,
) ([]dto.LedgerRow, error) {
	openingBalance, err := s.ledgerRepository.GetOpeningBalance(
		ctx, filter.AccountID,
		filter.FromDate,
	)

	if err != nil {
		return nil, err
	}

	entries, err := s.ledgerRepository.FindEntries(ctx, filter)
	if err != nil {
		return nil, err
	}

	balance := openingBalance
	ledger := make([]dto.LedgerRow, 0, len(entries))

	for _, e := range entries {
		balance += e.Credit - e.Debit

		ledger = append(ledger, dto.LedgerRow{
			Date:      e.CreatedAt,
			Reference: e.Voucher.Reference,
			AccountID: e.AccountID,
			Account:   e.Account.Code,
			Debit:     e.Debit,
			Credit:    e.Credit,
			Balance:   balance,
		})
	}

	return ledger, nil
}
