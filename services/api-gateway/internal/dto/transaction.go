package dto

type CreateTransactionRequest struct {
	SenderID   uint   `json:"senderId" binding:"required"`
	RecieverID uint   `json:"receiverId" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
	Reference  string `json:"reference"`
}
