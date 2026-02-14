package handler

import (
	"context"
	transactionpb "my-wallet/pkg/pb/transaction"
	"my-wallet/services/transaction-service/internal/dto"
	"my-wallet/services/transaction-service/internal/service"
)

type TransactionGRPCServer struct {
	transactionpb.UnimplementedTransactionServiceServer
	service service.TransactionService
}

func NewTransactionGRPCServer(s service.TransactionService) *TransactionGRPCServer {
	return &TransactionGRPCServer{service: s}
}

func (s *TransactionGRPCServer) CreateTransaction(
	ctx context.Context,
	req *transactionpb.CreateTransactionRequest,
) (*transactionpb.CreateTransactionResponse, error) {
	res, err := s.service.CreateTransaction(ctx, dto.CreateTransactionRequest{
		SenderID:   uint(req.SenderId),
		RecieverID: uint(req.ReceiverId),
		Amount:     req.Amount,
		Reference:  req.Reference,
	})
	if err != nil {
		return nil, err
	}
	return &transactionpb.CreateTransactionResponse{
		Id:         uint32(res.ID),
		Amount:     res.Amount,
		SenderId:   uint32(res.SenderId),
		ReceiverId: uint32(res.ReceiverId),
		Timestamp:  res.Timestamp.String(),
		Status:     string(res.Status),
		Reference:  res.Reference,
	}, nil
}

func (s *TransactionGRPCServer) GetAllTransaction(
	ctx context.Context,
	req *transactionpb.GetAllTransactionRequest,
) (*transactionpb.GetAllTransactionResponse, error) {
	transactions, err := s.service.GetAllTransaction(ctx)
	if err != nil {
		return nil, err
	}

	pbTransactions := make([]*transactionpb.Transaction, len(transactions))
	for i, user := range transactions {
		pbTransactions[i] = &transactionpb.Transaction{
			Id:         uint32(user.ID),
			SenderId:   uint32(user.SenderId),
			ReceiverId: uint32(user.ReceiverId),
			Amount:     user.Amount,
			Timestamp:  user.Timestamp.String(),
			Status:     string(user.Status),
			Reference:  user.Reference,
		}
	}

	return &transactionpb.GetAllTransactionResponse{
		Transactions: pbTransactions,
	}, nil
}
