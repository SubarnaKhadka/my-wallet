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

func (c *WalletClient) CreateWallet(
	ctx context.Context,
	req *walletpb.CreateWalletRequest,
	opts ...grpc.CallOption,
) (*walletpb.CreateWalletResponse, error) {
	return c.client.CreateWallet(ctx, req, opts...)
}
