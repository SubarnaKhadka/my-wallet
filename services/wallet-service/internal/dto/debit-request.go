package dto

type DebitRequest struct {
	UserId   uint
	Currency string
	Amount   int64
}
