package database

import "my-wallet/services/wallet-service/internal/model"

func AutoMigrate() error {
	if err := DB.AutoMigrate(&model.Wallet{}, &model.WalletHold{}); err != nil {
		return err
	}
	return nil
}
