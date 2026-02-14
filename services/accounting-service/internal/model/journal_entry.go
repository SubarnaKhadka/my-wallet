package model

import "gorm.io/gorm"

type JournalEntry struct {
	gorm.Model
	VoucherID uint           `gorm:"not null;index:idx_journal_entries_voucher"`
	Voucher   JournalVoucher `gorm:"foreignKey:VoucherID"`
	AccountID uint           `gorm:"not null;index:idx_journal_entries_account_date"`
	Account   Account        `gorm:"foreignKey:AccountID"`
	Debit     int64          `json:"debit" gorm:"not null;default:0;check:debit >= 0"`
	Credit    int64          `json:"credit" gorm:"not null;default:0;check:credit >= 0"`
}
