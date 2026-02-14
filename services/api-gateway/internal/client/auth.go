package client

import (
	"context"

	authpb "my-wallet/pkg/pb/auth"

	"google.golang.org/grpc"
)

type AuthClient struct {
	client authpb.AuthServiceClient
}

func NewAuthClient(conn *grpc.ClientConn) *AuthClient {
	return &AuthClient{
		client: authpb.NewAuthServiceClient(conn),
	}
}

func (c *AuthClient) Signup(
	ctx context.Context,
	in *authpb.SignupRequest,
	opts ...grpc.CallOption,
) (*authpb.SignupResponse, error) {
	return c.client.Signup(ctx, in, opts...)
}

func (c *AuthClient) Login(ctx context.Context,
	in *authpb.LoginRequest,
	opts ...grpc.CallOption,
) (*authpb.LoginResponse, error) {
	return c.client.Login(ctx, in, opts...)
}
