package service

import (
	"context"
	"errors"
	"my-wallet/services/accounting-service/internal/database"
	"my-wallet/services/accounting-service/internal/model"
	"my-wallet/services/accounting-service/internal/repository"
	"time"

	"gorm.io/gorm"
)

type JournalService interface {
	CreateAndPostJV(ctx context.Context, reference, description string, entries []model.JournalEntry) (*model.JournalVoucher, error)
	GetJournalVoucher(ctx context.Context, id uint) (*model.JournalVoucher, error)
	GetJournalVoucherByReference(ctx context.Context, reference string) (*model.JournalVoucher, error)
	ListJournalVouchers(ctx context.Context, status model.JournalVoucherStatus, page, limit int) ([]model.JournalVoucher, int, error)
	GetJournalEntries(ctx context.Context, voucherID uint) ([]model.JournalEntry, error)
}

type journalService struct {
	voucherRepo repository.JournalVoucherRepository
	entryRepo   repository.JournalEntryRepository
}

func NewJournalService(voucherRepo repository.JournalVoucherRepository, entryRepo repository.JournalEntryRepository) JournalService {
	return &journalService{
		voucherRepo: voucherRepo,
		entryRepo:   entryRepo,
	}
}

func (s *journalService) CreateAndPostJV(ctx context.Context,
	reference, description string,
	entries []model.JournalEntry,
) (*model.JournalVoucher, error) {
	if len(entries) == 0 {
		return nil, errors.New("journal entries cannot be empty")
	}

	var totalDebit, totalCredit int64
	for _, e := range entries {
		if err := validateJournalEntry(e); err != nil {
			return nil, err
		}

		totalDebit += e.Debit
		totalCredit += e.Credit
	}

	if totalDebit != totalCredit {
		return nil, errors.New("total debit must equal total credit")
	}

	var voucher *model.JournalVoucher
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		/* Posted Status for Journal Voucher, instead we can also manually
		* trigger from draft ->  posted
		 */
		v := model.JournalVoucher{
			Reference:   reference,
			Description: description,
			Status:      model.JVStatusPosted,
			PostedAt:    ptrTime(time.Now()),
		}

		if err := s.voucherRepo.CreateWithTx(ctx, tx, &v); err != nil {
			return err
		}
		voucher = &v

		for i := range entries {
			entries[i].VoucherID = v.ID
		}

		if err := s.entryRepo.CreateBatchWithTx(ctx, tx, entries); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return voucher, nil
}

func validateJournalEntry(entry model.JournalEntry) error {
	if entry.Debit > 0 && entry.Credit > 0 {
		return errors.New("journal entry cannot have both debit and credit")
	}
	if entry.Debit == 0 && entry.Credit == 0 {
		return errors.New("journal entry must have either debit or credit")
	}
	return nil
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

func (s *journalService) GetJournalVoucher(ctx context.Context, id uint) (*model.JournalVoucher, error) {
	return s.voucherRepo.GetByID(ctx, id)
}

func (s *journalService) GetJournalVoucherByReference(ctx context.Context, reference string) (*model.JournalVoucher, error) {
	return s.voucherRepo.GetByReference(ctx, reference)
}

func (s *journalService) ListJournalVouchers(ctx context.Context, status model.JournalVoucherStatus, page, limit int) ([]model.JournalVoucher, int, error) {
	vouchers, total, err := s.voucherRepo.GetByStatusWithPagination(ctx, status, page, limit)
	if err != nil {
		return nil, 0, err
	}

	return vouchers, int(total), nil
}

func (s *journalService) GetJournalEntries(ctx context.Context, voucherID uint) ([]model.JournalEntry, error) {
	return s.entryRepo.GetByVoucherID(ctx, voucherID)
}
