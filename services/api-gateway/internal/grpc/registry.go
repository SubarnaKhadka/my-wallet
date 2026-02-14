package grpc

import (
	"my-wallet/services/api-gateway/internal/config"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Registry struct {
	User        *grpc.ClientConn
	Auth        *grpc.ClientConn
	Transaction *grpc.ClientConn
	Account     *grpc.ClientConn
}

func Init(cfg *config.Config) (*Registry, error) {
	userConn, err := grpc.NewClient(
		cfg.GRPCServiceConfig.UserAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			MinConnectTimeout: 3 * time.Second,
		}),
	)

	if err != nil {
		return nil, err
	}

	authConn, err := grpc.NewClient(
		cfg.GRPCServiceConfig.UserAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			MinConnectTimeout: 3 * time.Second,
		}),
	)

	if err != nil {
		return nil, err
	}

	transactionConn, err := grpc.NewClient(
		cfg.GRPCServiceConfig.TransactionAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			MinConnectTimeout: 3 * time.Second,
		}),
	)

	if err != nil {
		return nil, err
	}

	accountConn, err := grpc.NewClient(
		cfg.GRPCServiceConfig.AccountAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			MinConnectTimeout: 3 * time.Second,
		}),
	)

	if err != nil {
		return nil, err
	}

	return &Registry{
		User:        userConn,
		Auth:        authConn,
		Transaction: transactionConn,
		Account:     accountConn,
	}, nil
}

func (r *Registry) Close() {
	if r.User != nil {
		_ = r.User.Close()
	}
	if r.Auth != nil {
		_ = r.Auth.Close()
	}
	if r.Transaction != nil {
		_ = r.Transaction.Close()
	}
	if r.Account != nil {
		_ = r.Account.Close()
	}
}
