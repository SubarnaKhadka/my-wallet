package handler

import (
	"context"
	transactionpb "my-wallet/pkg/pb/transaction"
	"my-wallet/services/api-gateway/internal/dto"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactionClient transactionpb.TransactionServiceClient
}

func NewTransactionHandler(client transactionpb.TransactionServiceClient) *TransactionHandler {
	return &TransactionHandler{
		transactionClient: client,
	}
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req dto.CreateTransactionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userIdHeader := c.GetHeader("X-User-Id")
	if userIdHeader == "" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Missing X-User-Id header from gateway",
		})
		return
	}

	userIdUint, err := strconv.ParseUint(userIdHeader, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	if req.SenderID != uint(userIdUint) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "User ID mismatch: You are not authorized to create this transaction.",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	res, err := h.transactionClient.CreateTransaction(ctx, &transactionpb.CreateTransactionRequest{
		SenderId:   uint32(req.SenderID),
		ReceiverId: uint32(req.RecieverID),
		Amount:     req.Amount,
		Reference:  req.Reference,
	})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *TransactionHandler) GetAllTransaction(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	res, err := h.transactionClient.GetAllTransaction(ctx, &transactionpb.GetAllTransactionRequest{})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}
