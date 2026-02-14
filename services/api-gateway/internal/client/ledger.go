package client

import (
	"context"
	ledgerpb "my-wallet/pkg/pb/ledger"

	"google.golang.org/grpc"
)

type LedgerClient struct {
	client ledgerpb.LedgerServiceClient
}

func NewLedgerClient(conn *grpc.ClientConn) *LedgerClient {
	return &LedgerClient{
		client: ledgerpb.NewLedgerServiceClient(conn),
	}
}

func (c *LedgerClient) GetLedger(
	ctx context.Context,
	in *ledgerpb.GetLedgerRequest,
	opts ...grpc.CallOption,
) (*ledgerpb.GetLedgerResponse, error) {
	return c.client.GetLedger(ctx, in, opts...)
}
