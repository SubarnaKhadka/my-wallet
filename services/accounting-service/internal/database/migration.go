package database

import "my-wallet/services/accounting-service/internal/model"

func AutoMigrate() error {
	if err := DB.AutoMigrate(&model.Account{}, &model.JournalVoucher{}, &model.JournalEntry{}); err != nil {
		return err
	}
	return nil
}
