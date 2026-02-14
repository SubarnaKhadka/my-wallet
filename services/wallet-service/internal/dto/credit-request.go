package dto

type CreditRequest struct {
	UserId   uint
	Currency string
	Amount   int64
}
