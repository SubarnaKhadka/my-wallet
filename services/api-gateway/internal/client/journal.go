package client

import (
	"context"
	journalpb "my-wallet/pkg/pb/journal"

	"google.golang.org/grpc"
)

type JournalClient struct {
	client journalpb.JournalServiceClient
}

func NewJournalClient(conn *grpc.ClientConn) *JournalClient {
	return &JournalClient{
		client: journalpb.NewJournalServiceClient(conn),
	}
}

func (c *JournalClient) CreateAndPostJV(
	ctx context.Context,
	in *journalpb.CreateAndPostJVRequest,
	opts ...grpc.CallOption,
) (*journalpb.CreateAndPostJVResponse, error) {
	return c.client.CreateAndPostJV(ctx, in, opts...)
}

func (c *JournalClient) GetJournalVoucher(
	ctx context.Context,
	in *journalpb.GetJournalVoucherRequest,
	opts ...grpc.CallOption,
) (*journalpb.GetJournalVoucherResponse, error) {
	return c.client.GetJournalVoucher(ctx, in, opts...)
}

func (c *JournalClient) ListJournalVouchers(
	ctx context.Context,
	in *journalpb.ListJournalVouchersRequest,
	opts ...grpc.CallOption,
) (*journalpb.ListJournalVouchersResponse, error) {
	return c.client.ListJournalVouchers(ctx, in, opts...)
}

func (c *JournalClient) GetJournalEntries(
	ctx context.Context,
	in *journalpb.GetJournalEntriesRequest,
	opts ...grpc.CallOption,
) (*journalpb.GetJournalEntriesResponse, error) {
	return c.client.GetJournalEntries(ctx, in, opts...)
}
