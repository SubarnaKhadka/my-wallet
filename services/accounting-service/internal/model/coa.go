package model

import (
	"gorm.io/gorm"
)

type AccountType string

const (
	Asset     AccountType = "ASSET"
	Liability AccountType = "LIABILITY"
	Income    AccountType = "INCOME"
	Expense   AccountType = "EXPENSE"
	Equity    AccountType = "EQUITY"
)

type Account struct {
	gorm.Model
	Name       string      `gorm:"not null"`
	Code       string      `gorm:"uniqueIndex;not null"`
	Type       AccountType `gorm:"not null"`
	ParentID   *uint       `gorm:"index"`
	Parent     *Account    `gorm:"foreignKey:ParentID"`
	IsLeafNode bool
}
