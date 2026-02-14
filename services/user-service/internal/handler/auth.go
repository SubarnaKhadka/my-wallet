package handler

import (
	"context"
	authpb "my-wallet/pkg/pb/auth"
	"my-wallet/services/user-service/internal/model"
	"my-wallet/services/user-service/internal/service"
)

type AuthGRPCServer struct {
	authpb.UnimplementedAuthServiceServer
	service service.AuthService
}

func NewAuthGRPCServer(s service.AuthService) *AuthGRPCServer {
	return &AuthGRPCServer{service: s}
}

func (s *AuthGRPCServer) Signup(
	ctx context.Context,
	req *authpb.SignupRequest,
) (*authpb.SignupResponse, error) {
	if err := s.service.Signup(ctx, model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}); err != nil {
		return nil, err
	}

	return &authpb.SignupResponse{
		Message: "User registered successfully",
	}, nil
}

func (s *AuthGRPCServer) Login(
	ctx context.Context,
	req *authpb.LoginRequest,
) (*authpb.LoginResponse, error) {

	token, err := s.service.Login(ctx, model.User{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}
	return &authpb.LoginResponse{
		Token: token,
	}, nil
}
