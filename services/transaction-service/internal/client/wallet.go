package client

import (
	"context"

	walletpb "my-wallet/pkg/pb/wallet"

	"google.golang.org/grpc"
)

type WalletClient struct {
	client walletpb.WalletServiceClient
}

func NewWalletClient(conn *grpc.ClientConn) *WalletClient {
	return &WalletClient{
		client: walletpb.NewWalletServiceClient(conn),
	}
}

func (c *WalletClient) Credit(
	ctx context.Context,
	req *walletpb.CreditRequest,
	opts ...grpc.CallOption,
) (*walletpb.CreditResponse, error) {
	return c.client.Credit(ctx, req, opts...)
}

func (c *WalletClient) Debit(
	ctx context.Context,
	req *walletpb.DebitRequest,
	opts ...grpc.CallOption,
) (*walletpb.DebitResponse, error) {
	return c.client.Debit(ctx, req, opts...)
}

func (c *WalletClient) PlaceHold(
	ctx context.Context,
	req *walletpb.PlaceHoldRequest,
	opts ...grpc.CallOption,
) (*walletpb.PlaceHoldResponse, error) {
	return c.client.PlaceHold(ctx, req, opts...)
}

func (c *WalletClient) Capture(
	ctx context.Context,
	req *walletpb.CaptureRequest,
	opts ...grpc.CallOption,
) (*walletpb.CaptureResponse, error) {
	return c.client.Capture(ctx, req, opts...)
}

func (c *WalletClient) Release(
	ctx context.Context,
	req *walletpb.ReleaseRequest,
	opts ...grpc.CallOption,
) (*walletpb.ReleaseResponse, error) {
	return c.client.Release(ctx, req, opts...)
}

func (c *WalletClient) GetWallet(
	ctx context.Context,
	req *walletpb.GetWalletRequest,
	opts ...grpc.CallOption,
) (*walletpb.GetWalletResponse, error) {
	return c.client.GetWallet(ctx, req, opts...)
}
