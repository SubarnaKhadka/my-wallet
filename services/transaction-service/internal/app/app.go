package app

import (
	accountpb "my-wallet/pkg/pb/account"
	journalpb "my-wallet/pkg/pb/journal"
	walletpb "my-wallet/pkg/pb/wallet"
)

type App struct {
	WalletClient  walletpb.WalletServiceClient
	JournalClient journalpb.JournalServiceClient
	COAClient     accountpb.AccountServiceClient
}
