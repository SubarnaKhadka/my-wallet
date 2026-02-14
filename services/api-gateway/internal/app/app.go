package app

import (
	accountpb "my-wallet/pkg/pb/account"
	authpb "my-wallet/pkg/pb/auth"
	journalpb "my-wallet/pkg/pb/journal"
	ledgerpb "my-wallet/pkg/pb/ledger"
	transactionpb "my-wallet/pkg/pb/transaction"
	userpb "my-wallet/pkg/pb/user"
)

type App struct {
	UserClient        userpb.UserServiceClient
	AuthClient        authpb.AuthServiceClient
	TransactionClient transactionpb.TransactionServiceClient
	AccountClient     accountpb.AccountServiceClient
	JournalClient     journalpb.JournalServiceClient
	LedgerClient      ledgerpb.LedgerServiceClient
}
