package model

import (
	"time"

	"gorm.io/gorm"
)

type JournalVoucherStatus string

const (
	JVStatusDraft    JournalVoucherStatus = "DRAFT"
	JVStatusPosted   JournalVoucherStatus = "POSTED"
	JVStatusReversed JournalVoucherStatus = "REVERSED"
)

type JournalVoucher struct {
	gorm.Model
	Reference     string               `json:"reference" gorm:"not null;uniqueIndex"`
	Description   string               `json:"description" gorm:"size:255"`
	Status        JournalVoucherStatus `json:"status" gorm:"not null"`
	PostedAt      *time.Time           `json:"postedAt"`      // set when status = POSTED
	TransactionID *uint                `json:"transactionId"` // optional link to transaction
	Entries       []JournalEntry       `json:"entries" gorm:"foreignKey:VoucherID"`
}
