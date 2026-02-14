package handler

import (
	"context"
	userpb "my-wallet/pkg/pb/user"
	"my-wallet/services/user-service/internal/model"
	"my-wallet/services/user-service/internal/service"
)

type UserGRPCServer struct {
	userpb.UnimplementedUserServiceServer
	service service.UserService
}

func NewUserGRPCServer(s service.UserService) *UserGRPCServer {
	return &UserGRPCServer{
		service: s,
	}
}

func (s *UserGRPCServer) FindByEmail(
	ctx context.Context,
	req *userpb.FindByEmailRequest,
) (*userpb.FindByEmailResponse, error) {

	user, err := s.service.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	return &userpb.FindByEmailResponse{
		Id:    uint32(user.ID),
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func (s *UserGRPCServer) FindById(
	ctx context.Context,
	req *userpb.FindByIdRequest,
) (*userpb.FindByIdResponse, error) {

	user, err := s.service.FindById(ctx, uint32(req.Id))
	if err != nil {
		return nil, err
	}

	return &userpb.FindByIdResponse{
		Id:    uint32(user.ID),
		Name:  user.Name,
		Email: user.Email,
		Role:  string(user.Role),
	}, nil
}

func (s *UserGRPCServer) FindAll(
	ctx context.Context,
	req *userpb.FindAllRequest,
) (*userpb.FindAllResponse, error) {

	users, err := s.service.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	pbUsers := make([]*userpb.User, len(users))
	for i, user := range users {
		pbUsers[i] = &userpb.User{
			Id:    uint32(user.ID),
			Name:  user.Name,
			Email: user.Email,
		}
	}

	return &userpb.FindAllResponse{
		Users: pbUsers,
	}, nil
}

func (s *UserGRPCServer) CreateUser(
	ctx context.Context,
	req *userpb.CreateUserRequest,
) (*userpb.CreateUserResponse, error) {

	user, err := s.service.Create(ctx, model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}

	return &userpb.CreateUserResponse{
		Id:    uint32(user.ID),
		Name:  user.Name,
		Email: user.Email,
		Role:  string(user.Role),
	}, nil
}
