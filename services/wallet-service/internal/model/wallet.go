package model

import "gorm.io/gorm"

type Wallet struct {
	gorm.Model
	WalletHolds      []WalletHold `gorm:"foreignKey:WalletID"`
	UserID           uint         `json:"userId" gorm:"not null;uniqueIndex:idx_user_currency"`
	Currency         string       `json:"currency" gorm:"not null;default:NPR;uniqueIndex:idx_user_currency"`
	Balance          int64        `json:"balance" gorm:"not null;default:0;check:balance >= 0"`                    // paisa
	AvailableBalance int64        `json:"availableBalance" gorm:"not null;default:0;check:available_balance >= 0"` // paisa
}

func (Wallet) TableName() string {
	return "wallets"
}

func (w *Wallet) AddAmount(amount int64) {
	if amount < 0 {
		return
	}
	w.Balance += amount
	w.AvailableBalance += amount
}

func (w *Wallet) SubtractAmount(amount int64) {
	if amount <= 0 ||
		w.AvailableBalance <= 0 ||
		amount > w.AvailableBalance {
		return
	}

	w.Balance -= amount
	w.AvailableBalance -= amount
}
