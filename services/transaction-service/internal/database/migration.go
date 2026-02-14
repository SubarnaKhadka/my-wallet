package database

import "my-wallet/services/transaction-service/internal/model"

func AutoMigrate() error {
	if err := DB.AutoMigrate(&model.Transaction{}); err != nil {
		return err
	}
	return nil
}
