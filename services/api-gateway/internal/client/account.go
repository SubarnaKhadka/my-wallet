package client

import (
	"context"
	accountpb "my-wallet/pkg/pb/account"

	"google.golang.org/grpc"
)

type AccountClient struct {
	client accountpb.AccountServiceClient
}

func NewAccountClient(conn *grpc.ClientConn) *AccountClient {
	return &AccountClient{
		client: accountpb.NewAccountServiceClient(conn),
	}
}

func (c *AccountClient) CreateAccount(
	ctx context.Context,
	in *accountpb.CreateAccountRequest,
	opts ...grpc.CallOption,
) (*accountpb.AccountResponse, error) {
	return c.client.CreateAccount(ctx, in, opts...)
}

func (c *AccountClient) CreateCustomerAccount(
	ctx context.Context,
	in *accountpb.CreateCustomerAccountRequest,
	opts ...grpc.CallOption,
) (*accountpb.CreateCustomerAccountResponse, error) {
	return c.client.CreateCustomerAccount(ctx, in, opts...)
}

func (c *AccountClient) GetAccount(
	ctx context.Context,
	in *accountpb.GetAccountRequest,
	opts ...grpc.CallOption,
) (*accountpb.AccountResponse, error) {
	return c.client.GetAccount(ctx, in, opts...)
}

func (c *AccountClient) GetByCode(
	ctx context.Context,
	in *accountpb.GetByCodeRequest,
	opts ...grpc.CallOption,
) (*accountpb.AccountResponse, error) {
	return c.client.GetByCode(ctx, in, opts...)
}

func (c *AccountClient) ListAccounts(
	ctx context.Context,
	in *accountpb.ListAccountsRequest,
	opts ...grpc.CallOption,
) (*accountpb.ListAccountsResponse, error) {
	return c.client.ListAccounts(ctx, in, opts...)
}

func (c *AccountClient) DeleteAccount(
	ctx context.Context,
	in *accountpb.DeleteAccountRequest,
	opts ...grpc.CallOption,
) (*accountpb.DeleteAccountResponse, error) {
	return c.client.DeleteAccount(ctx, in, opts...)
}

func (c *AccountClient) GetCOATree(
	ctx context.Context,
	in *accountpb.GetCOATreeRequest,
	opts ...grpc.CallOption,
) (*accountpb.GetCOATreeResponse, error) {
	return c.client.GetCOATree(ctx, in, opts...)
}
