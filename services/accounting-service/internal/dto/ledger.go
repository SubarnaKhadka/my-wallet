package dto

import "time"

type LedgerRow struct {
	Date      time.Time `json:"date"`
	Reference string    `json:"reference"`
	AccountID uint      `json:"accountId"`
	Account   string    `json:"account"`
	Debit     int64     `json:"debit"`
	Credit    int64     `json:"credit"`
	Balance   int64     `json:"balance"`
}

type LedgerFilter struct {
	AccountID uint
	FromDate  *time.Time
	ToDate    *time.Time
	Limit     int
	Offset    int
}
