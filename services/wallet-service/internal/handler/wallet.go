package handler

import (
	"context"
	walletpb "my-wallet/pkg/pb/wallet"
	"my-wallet/services/wallet-service/internal/dto"
	"my-wallet/services/wallet-service/internal/model"
	"my-wallet/services/wallet-service/internal/service"
)

type WalletHandler struct {
	walletpb.UnimplementedWalletServiceServer
	walletService service.WalletService
}

func NewWalletHandler(walletService service.WalletService) *WalletHandler {
	return &WalletHandler{
		walletService: walletService,
	}
}

func (h *WalletHandler) CreateWallet(
	ctx context.Context,
	req *walletpb.CreateWalletRequest,
) (*walletpb.CreateWalletResponse, error) {
	createdWallet, err := h.walletService.CreateWallet(ctx, model.Wallet{
		UserID:   uint(req.UserId),
		Currency: req.Currency,
	})
	if err != nil {
		return nil, err
	}

	return &walletpb.CreateWalletResponse{
		WalletId: uint32(createdWallet.ID),
		UserId:   uint32(req.UserId),
		Status:   "created",
	}, nil
}

func (h *WalletHandler) GetWallet(
	ctx context.Context,
	req *walletpb.GetWalletRequest,
) (*walletpb.GetWalletResponse, error) {
	wallet, err := h.walletService.GetWallet(ctx, uint(req.UserId))

	if err != nil {
		return nil, err
	}

	return &walletpb.GetWalletResponse{
		WalletId: uint32(wallet.ID),
		UserId:   uint32(wallet.UserID),
		Balance:  wallet.Balance,
		Currency: wallet.Currency,
	}, nil

}

func (h *WalletHandler) Credit(
	ctx context.Context,
	req *walletpb.CreditRequest,
) (*walletpb.CreditResponse, error) {
	data, err := h.walletService.Credit(ctx, dto.CreditRequest{
		UserId:   uint(req.UserId),
		Currency: req.Currency,
		Amount:   int64(req.Amount),
	})

	if err != nil {
		return nil, err
	}

	return &walletpb.CreditResponse{
		WalletId:         uint32(data.ID),
		UserId:           uint32(data.UserID),
		Balance:          data.Balance,
		Currency:         data.Currency,
		AvailableBalance: data.AvailableBalance,
	}, nil
}

func (h *WalletHandler) Debit(
	ctx context.Context,
	req *walletpb.DebitRequest,
) (*walletpb.DebitResponse, error) {
	data, err := h.walletService.Debit(ctx, dto.DebitRequest{
		UserId:   uint(req.UserId),
		Currency: req.Currency,
		Amount:   int64(req.Amount),
	})

	if err != nil {
		return nil, err
	}

	return &walletpb.DebitResponse{
		WalletId:         uint32(data.ID),
		UserId:           uint32(data.UserID),
		Balance:          data.Balance,
		Currency:         data.Currency,
		AvailableBalance: data.AvailableBalance,
	}, nil
}

func (h *WalletHandler) PlaceHold(
	ctx context.Context,
	req *walletpb.PlaceHoldRequest,
) (*walletpb.PlaceHoldResponse, error) {
	data, err := h.walletService.PlaceHold(ctx, dto.HoldRequest{
		UserId:   uint(req.UserId),
		Currency: req.Currency,
		Amount:   int64(req.Amount),
	})

	if err != nil {
		return nil, err
	}

	return &walletpb.PlaceHoldResponse{
		HoldReference: data.HoldReference,
		Amount:        data.Amount,
		Status:        string(data.Status),
	}, nil
}

func (h *WalletHandler) Capture(
	ctx context.Context,
	req *walletpb.CaptureRequest,
) (*walletpb.CaptureResponse, error) {
	data, err := h.walletService.Capture(ctx, dto.CaptureRequest{
		HoldReference: req.HoldReference,
	})

	if err != nil {
		return nil, err
	}

	return &walletpb.CaptureResponse{
		WalletId:         uint32(data.ID),
		UserId:           uint32(data.UserID),
		Balance:          data.Balance,
		Currency:         data.Currency,
		AvailableBalance: data.AvailableBalance,
	}, nil
}

func (h *WalletHandler) Release(
	ctx context.Context,
	req *walletpb.ReleaseRequest,
) (*walletpb.ReleaseResponse, error) {
	data, err := h.walletService.Release(ctx, dto.ReleaseRequest{
		HoldReference: req.HoldReference,
	})

	if err != nil {
		return nil, err
	}

	return &walletpb.ReleaseResponse{
		HoldReference: data.HoldReference,
		Amount:        data.Amount,
		Status:        string(data.Status),
	}, nil

}
