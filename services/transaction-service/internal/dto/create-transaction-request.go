package dto

type CreateTransactionRequest struct {
	SenderID   uint
	RecieverID uint
	Amount     int64
	Reference  string
}
