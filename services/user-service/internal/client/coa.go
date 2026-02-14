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

func (c *COAClient) CreateCustomerAccount(
	ctx context.Context,
	req *accountpb.CreateCustomerAccountRequest,
	opts ...grpc.CallOption,
) (*accountpb.CreateCustomerAccountResponse, error) {
	return c.client.CreateCustomerAccount(ctx, req, opts...)
}
