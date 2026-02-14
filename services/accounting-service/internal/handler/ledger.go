package handler

import (
	"context"
	ledgerpb "my-wallet/pkg/pb/ledger"
	"my-wallet/services/accounting-service/internal/dto"
	"my-wallet/services/accounting-service/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type LedgerGRPCHandler struct {
	ledgerpb.UnimplementedLedgerServiceServer
	ledgerService service.LedgerService
}

func NewLedgerGRPCHandler(ls service.LedgerService) *LedgerGRPCHandler {
	return &LedgerGRPCHandler{
		ledgerService: ls,
	}
}

func (h *LedgerGRPCHandler) GetLedger(
	ctx context.Context,
	req *ledgerpb.GetLedgerRequest,
) (*ledgerpb.GetLedgerResponse, error) {
	filter := dto.LedgerFilter{
		AccountID: uint(req.AccountId),
		Limit:     int(req.Limit),
		Offset:    int(req.Offset),
	}

	if req.FromDate != nil {
		fromDate := req.FromDate.AsTime()
		filter.FromDate = &fromDate
	}

	if req.ToDate != nil {
		toDate := req.ToDate.AsTime()
		filter.ToDate = &toDate
	}

	rows, err := h.ledgerService.GetLedger(ctx, filter)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	ledgerRows := make([]*ledgerpb.LedgerRow, 0, len(rows))
	for _, row := range rows {
		ledgerRows = append(ledgerRows, &ledgerpb.LedgerRow{
			Date:      timestamppb.New(row.Date),
			Reference: row.Reference,
			AccountId: uint64(row.AccountID),
			Account:   row.Account,
			Debit:     row.Debit,
			Credit:    row.Credit,
			Balance:   row.Balance,
		})
	}

	return &ledgerpb.GetLedgerResponse{
		Rows: ledgerRows,
	}, nil
}
