package handler

import (
	"context"
	journalpb "my-wallet/pkg/pb/journal"
	"my-wallet/services/accounting-service/internal/model"
	"my-wallet/services/accounting-service/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type JournalGRPCHandler struct {
	journalpb.UnimplementedJournalServiceServer
	service       service.JournalService
	ledgerService service.LedgerService
}

func NewJournalGRPCHandler(s service.JournalService, ls service.LedgerService) *JournalGRPCHandler {
	return &JournalGRPCHandler{
		service:       s,
		ledgerService: ls,
	}
}

func (h *JournalGRPCHandler) CreateAndPostJV(
	ctx context.Context,
	req *journalpb.CreateAndPostJVRequest,
) (*journalpb.CreateAndPostJVResponse, error) {
	if len(req.Entries) == 0 {
		return nil, status.Error(codes.InvalidArgument, "journal entries cannot be empty")
	}

	entries := make([]model.JournalEntry, len(req.Entries))
	for i, entry := range req.Entries {
		entries[i] = model.JournalEntry{
			AccountID: uint(entry.AccountId),
			Debit:     entry.Debit,
			Credit:    entry.Credit,
		}
	}

	voucher, err := h.service.CreateAndPostJV(ctx, req.Reference, req.Description, entries)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &journalpb.CreateAndPostJVResponse{
		Voucher: mapJournalVoucher(voucher),
	}, nil
}

func (h *JournalGRPCHandler) GetJournalVoucher(
	ctx context.Context,
	req *journalpb.GetJournalVoucherRequest,
) (*journalpb.GetJournalVoucherResponse, error) {
	var voucher *model.JournalVoucher
	var err error

	switch identifier := req.Identifier.(type) {
	case *journalpb.GetJournalVoucherRequest_Id:
		voucher, err = h.service.GetJournalVoucher(ctx, uint(identifier.Id))
	case *journalpb.GetJournalVoucherRequest_Reference:
		voucher, err = h.service.GetJournalVoucherByReference(ctx, identifier.Reference)
	default:
		return nil, status.Error(codes.InvalidArgument, "must provide either id or reference")
	}

	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &journalpb.GetJournalVoucherResponse{
		Voucher: mapJournalVoucher(voucher),
	}, nil
}

func (h *JournalGRPCHandler) ListJournalVouchers(
	ctx context.Context,
	req *journalpb.ListJournalVouchersRequest,
) (*journalpb.ListJournalVouchersResponse, error) {
	page := int(req.Page)
	limit := int(req.Limit)

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	voucherStatus := mapProtoJournalVoucherStatus(req.Status)

	vouchers, total, err := h.service.ListJournalVouchers(ctx, voucherStatus, page, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	pbvouchers := make([]*journalpb.JournalVoucher, len(vouchers))
	for i, voucher := range vouchers {
		pbvouchers[i] = mapJournalVoucher(&voucher)
	}

	return &journalpb.ListJournalVouchersResponse{
		Vouchers: pbvouchers,
		Total:    int32(total),
	}, nil
}

func (h *JournalGRPCHandler) GetJournalEntries(
	ctx context.Context,
	req *journalpb.GetJournalEntriesRequest,
) (*journalpb.GetJournalEntriesResponse, error) {
	entries, err := h.service.GetJournalEntries(ctx, uint(req.VoucherId))
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	pbentries := make([]*journalpb.JournalEntry, len(entries))
	for i, entry := range entries {
		pbentries[i] = mapJournalEntry(&entry)
	}

	return &journalpb.GetJournalEntriesResponse{
		Entries: pbentries,
	}, nil
}

func mapJournalVoucher(v *model.JournalVoucher) *journalpb.JournalVoucher {
	entries := make([]*journalpb.JournalEntry, len(v.Entries))
	for i, entry := range v.Entries {
		entries[i] = mapJournalEntry(&entry)
	}

	var postedAt *timestamppb.Timestamp
	if v.PostedAt != nil {
		postedAt = timestamppb.New(*v.PostedAt)
	}

	return &journalpb.JournalVoucher{
		Id:            uint64(v.ID),
		Reference:     v.Reference,
		Description:   v.Description,
		Status:        mapJournalVoucherStatus(v.Status),
		PostedAt:      postedAt,
		TransactionId: getTransactionId(v.TransactionID),
		Entries:       entries,
	}
}

func mapJournalEntry(e *model.JournalEntry) *journalpb.JournalEntry {
	return &journalpb.JournalEntry{
		Id:        uint64(e.ID),
		VoucherId: uint64(e.VoucherID),
		AccountId: uint64(e.AccountID),
		Debit:     e.Debit,
		Credit:    e.Credit,
	}
}

func mapJournalVoucherStatus(status model.JournalVoucherStatus) journalpb.JournalVoucherStatus {
	switch status {
	case model.JVStatusDraft:
		return journalpb.JournalVoucherStatus_DRAFT
	case model.JVStatusPosted:
		return journalpb.JournalVoucherStatus_POSTED
	case model.JVStatusReversed:
		return journalpb.JournalVoucherStatus_REVERSED
	default:
		return journalpb.JournalVoucherStatus_JOURNAL_VOUCHER_STATUS_UNSPECIFIED
	}
}

func getTransactionId(transactionID *uint) uint64 {
	if transactionID != nil {
		return uint64(*transactionID)
	}
	return 0
}

func mapProtoJournalVoucherStatus(status journalpb.JournalVoucherStatus) model.JournalVoucherStatus {
	switch status {
	case journalpb.JournalVoucherStatus_DRAFT:
		return model.JVStatusDraft
	case journalpb.JournalVoucherStatus_POSTED:
		return model.JVStatusPosted
	case journalpb.JournalVoucherStatus_REVERSED:
		return model.JVStatusReversed
	default:
		return model.JVStatusDraft // Default to draft
	}
}
