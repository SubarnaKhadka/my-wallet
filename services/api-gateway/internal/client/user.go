package client

import (
	"context"
	userpb "my-wallet/pkg/pb/user"

	"google.golang.org/grpc"
)

type UserClient struct {
	client userpb.UserServiceClient
}

func NewUserClient(conn *grpc.ClientConn) *UserClient {
	return &UserClient{
		client: userpb.NewUserServiceClient(conn),
	}
}

func (c *UserClient) FindByEmail(ctx context.Context,
	req *userpb.FindByEmailRequest,
	opts ...grpc.CallOption,
) (*userpb.FindByEmailResponse, error) {
	return c.client.FindByEmail(ctx, req, opts...)
}

func (c *UserClient) FindById(ctx context.Context,
	req *userpb.FindByIdRequest,
	opts ...grpc.CallOption,
) (*userpb.FindByIdResponse, error) {
	return c.client.FindById(ctx, req, opts...)
}

func (c *UserClient) FindAll(ctx context.Context,
	req *userpb.FindAllRequest,
	opts ...grpc.CallOption,
) (*userpb.FindAllResponse, error) {
	return c.client.FindAll(ctx, req, opts...)
}

func (c *UserClient) CreateUser(ctx context.Context,
	req *userpb.CreateUserRequest,
	opts ...grpc.CallOption,
) (*userpb.CreateUserResponse, error) {
	return c.client.CreateUser(ctx, req, opts...)
}
