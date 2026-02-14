package model

import (
	"time"

	"gorm.io/gorm"
)

type WalletHoldStatus string

const (
	ActiveWalletHold   WalletHoldStatus = "ACTIVE"
	CAPTUREDWalletHold WalletHoldStatus = "CAPTURED"
	RELEASEDWalletHold WalletHoldStatus = "RELEASED"
)

type WalletHold struct {
	gorm.Model
	WalletID      uint
	Wallet        Wallet
	HoldReference string           `json:"holdReference" gorm:"not null"`
	Amount        int64            `json:"amount" gorm:"not null;check:amount>0"`
	Status        WalletHoldStatus `json:"status" gorm:"index;not null;default:ACTIVE"`
	ExpiresAt     time.Time        `json:"expiresAt" gorm:"index;not null;default:CURRENT_TIMESTAMP"`
}

func (WalletHold) TableName() string {
	return "wallet_holds"
}
