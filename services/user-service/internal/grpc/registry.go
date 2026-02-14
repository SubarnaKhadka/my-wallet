package grpc

import (
	"my-wallet/services/user-service/internal/config"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Registry struct {
	Wallet  *grpc.ClientConn
	Account *grpc.ClientConn
}

func Init(cfg *config.Config) (*Registry, error) {
	walletConn, err := grpc.NewClient(
		cfg.GRPCServiceConfig.WalletAddr,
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
		Wallet:  walletConn,
		Account: accountConn,
	}, nil
}

func (r *Registry) Close() {
	if r.Wallet != nil {
		_ = r.Wallet.Close()
	}
	if r.Account != nil {
		_ = r.Account.Close()
	}
}
