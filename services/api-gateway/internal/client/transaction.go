package client

import (
	"context"
	transactionpb "my-wallet/pkg/pb/transaction"

	"google.golang.org/grpc"
)

type TransactionClient struct {
	client transactionpb.TransactionServiceClient
}

func NewTransactionClient(conn *grpc.ClientConn) *TransactionClient {
	return &TransactionClient{
		client: transactionpb.NewTransactionServiceClient(conn),
	}
}

func (c *TransactionClient) CreateTransaction(
	ctx context.Context,
	in *transactionpb.CreateTransactionRequest,
	opts ...grpc.CallOption,
) (*transactionpb.CreateTransactionResponse, error) {
	return c.client.CreateTransaction(ctx, in, opts...)
}

func (c *TransactionClient) GetAllTransaction(ctx context.Context,
	in *transactionpb.GetAllTransactionRequest,
	opts ...grpc.CallOption,
) (*transactionpb.GetAllTransactionResponse, error) {
	return c.client.GetAllTransaction(ctx, in, opts...)
}
