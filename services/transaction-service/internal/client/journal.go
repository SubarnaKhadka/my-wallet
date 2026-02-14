package client

import (
	"context"
	journalpb "my-wallet/pkg/pb/journal"

	"google.golang.org/grpc"
)

type JournalClient struct {
	client journalpb.JournalServiceClient
}

func NewJournalClient(journalConn *grpc.ClientConn, accountConn *grpc.ClientConn) *JournalClient {
	return &JournalClient{
		client: journalpb.NewJournalServiceClient(journalConn),
	}
}

func (c *JournalClient) CreateAndPostJV(
	ctx context.Context,
	req *journalpb.CreateAndPostJVRequest,
	opts ...grpc.CallOption,
) (*journalpb.CreateAndPostJVResponse, error) {
	return c.client.CreateAndPostJV(ctx, req, opts...)
}
