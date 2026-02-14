package app

import (
	accountpb "my-wallet/pkg/pb/account"
	walletpb "my-wallet/pkg/pb/wallet"
)

type App struct {
	WalletClient  walletpb.WalletServiceClient
	AccountClient accountpb.AccountServiceClient
}
