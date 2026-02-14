package grpc

import (
	"my-wallet/services/transaction-service/internal/config"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Registry struct {
	Wallet     *grpc.ClientConn
	Accounting *grpc.ClientConn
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

	accountingConn, err := grpc.NewClient(
		cfg.GRPCServiceConfig.AccountingAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			MinConnectTimeout: 3 * time.Second,
		}),
	)

	if err != nil {
		return nil, err
	}

	return &Registry{
		Wallet:     walletConn,
		Accounting: accountingConn,
	}, nil
}

func (r *Registry) Close() {
	if r.Wallet != nil {
		_ = r.Wallet.Close()
	}
	if r.Accounting != nil {
		_ = r.Accounting.Close()
	}
}
