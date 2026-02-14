package database

import "my-wallet/services/user-service/internal/model"

func AutoMigrate() error {
	if err := DB.AutoMigrate(&model.User{}); err != nil {
		return err
	}
	return nil
}
