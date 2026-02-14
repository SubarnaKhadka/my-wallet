package client

import (
	"context"
	accountpb "my-wallet/pkg/pb/account"

	"google.golang.org/grpc"
)

type COAClient struct {
	client accountpb.AccountServiceClient
}

func NewCOAClient(conn *grpc.ClientConn) *COAClient {
	return &COAClient{
		client: accountpb.NewAccountServiceClient(conn),
	}
}

func (c *COAClient) GetByCode(
	ctx context.Context,
	req *accountpb.GetByCodeRequest,
	opts ...grpc.CallOption,
) (*accountpb.AccountResponse, error) {
	return c.client.GetByCode(ctx, req, opts...)
}
