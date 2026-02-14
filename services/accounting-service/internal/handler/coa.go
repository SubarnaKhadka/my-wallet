package handler

import (
	"context"
	accountpb "my-wallet/pkg/pb/account"
	"my-wallet/services/accounting-service/internal/dto"
	"my-wallet/services/accounting-service/internal/model"
	"my-wallet/services/accounting-service/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AccountGRPCHandler struct {
	accountpb.UnimplementedAccountServiceServer
	service service.AccountService
}

func NewAccountGRPCHandler(s service.AccountService) *AccountGRPCHandler {
	return &AccountGRPCHandler{service: s}
}

func (h *AccountGRPCHandler) CreateAccount(
	ctx context.Context,
	req *accountpb.CreateAccountRequest,
) (*accountpb.AccountResponse, error) {

	var parentID *uint
	if req.HasParent {
		pid := uint(req.ParentId)
		parentID = &pid
	}

	acc := model.Account{
		Name:       req.Name,
		Code:       req.Code,
		Type:       model.AccountType(req.Type.String()),
		ParentID:   parentID,
		IsLeafNode: true,
	}

	created, err := h.service.CreateAccount(ctx, acc)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &accountpb.AccountResponse{
		Account: mapAccount(created),
	}, nil
}

func (h *AccountGRPCHandler) CreateCustomerAccount(
	ctx context.Context,
	req *accountpb.CreateCustomerAccountRequest,
) (*accountpb.CreateCustomerAccountResponse, error) {
	createdAccounts, err := h.service.CreateCustomerAccount(ctx, uint(req.UserId))

	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	res := make([]*accountpb.AccountResponse, 0, len(*createdAccounts))
	for _, acc := range *createdAccounts {
		a := acc
		res = append(res, &accountpb.AccountResponse{Account: mapAccount(&a)})
	}

	return &accountpb.CreateCustomerAccountResponse{Account: res}, nil
}

func (h *AccountGRPCHandler) GetAccount(
	ctx context.Context,
	req *accountpb.GetAccountRequest,
) (*accountpb.AccountResponse, error) {

	acc, err := h.service.GetAccount(ctx, uint(req.Id))
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &accountpb.AccountResponse{
		Account: mapAccount(acc),
	}, nil
}

func (h *AccountGRPCHandler) GetByCode(
	ctx context.Context,
	req *accountpb.GetByCodeRequest,
) (*accountpb.AccountResponse, error) {

	acc, err := h.service.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &accountpb.AccountResponse{
		Account: mapAccount(acc),
	}, nil
}

func (h *AccountGRPCHandler) ListAccounts(
	ctx context.Context,
	_ *accountpb.ListAccountsRequest,
) (*accountpb.ListAccountsResponse, error) {

	accounts, err := h.service.ListAccounts(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	res := make([]*accountpb.Account, 0, len(accounts))
	for _, acc := range accounts {
		a := acc
		res = append(res, mapAccount(&a))
	}

	return &accountpb.ListAccountsResponse{Accounts: res}, nil
}

func (h *AccountGRPCHandler) DeleteAccount(
	ctx context.Context,
	req *accountpb.DeleteAccountRequest,
) (*accountpb.DeleteAccountResponse, error) {

	if err := h.service.DeleteAccount(ctx, uint(req.Id)); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}

	return &accountpb.DeleteAccountResponse{}, nil
}
func mapAccount(acc *model.Account) *accountpb.Account {
	var parentID uint64
	hasParent := false

	if acc.ParentID != nil {
		parentID = uint64(*acc.ParentID)
		hasParent = true
	}

	return &accountpb.Account{
		Id:         uint64(acc.ID),
		Name:       acc.Name,
		Code:       acc.Code,
		Type:       accountpb.AccountType(accountpb.AccountType_value[string(acc.Type)]),
		ParentId:   parentID,
		HasParent:  hasParent,
		IsLeafNode: acc.IsLeafNode,
	}
}

func (h *AccountGRPCHandler) GetCOATree(
	ctx context.Context,
	req *accountpb.GetCOATreeRequest,
) (*accountpb.GetCOATreeResponse, error) {

	tree, err := h.service.GetCOATree(ctx)
	if err != nil {
		return nil, err
	}

	return &accountpb.GetCOATreeResponse{
		Roots: mapToProto(tree),
	}, nil
}

func mapToProto(nodes []*dto.AccountNode) []*accountpb.AccountNode {
	var result []*accountpb.AccountNode

	for _, n := range nodes {
		children := make([]*dto.AccountNode, len(n.Children))
		for i, child := range n.Children {
			children[i] = &child
		}

		result = append(result, &accountpb.AccountNode{
			Id:         uint64(n.ID),
			Name:       n.Name,
			Code:       n.Code,
			Type:       n.Type,
			IsLeafNode: n.IsLeafNode,
			Children:   mapToProto(children),
		})
	}

	return result
}
