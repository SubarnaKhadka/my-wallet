package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	ledgerpb "my-wallet/pkg/pb/ledger"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type LedgerHandler struct {
	ledgerClient ledgerpb.LedgerServiceClient
}

func NewLedgerHandler(ledgerClient ledgerpb.LedgerServiceClient) *LedgerHandler {
	return &LedgerHandler{
		ledgerClient: ledgerClient,
	}
}

func (h *LedgerHandler) GetLedger(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	accountIDStr := c.Query("account_id")
	if accountIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "account_id is required",
		})
		return
	}

	accountID, err := strconv.ParseUint(accountIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid account_id",
		})
		return
	}

	req := &ledgerpb.GetLedgerRequest{
		AccountId: accountID,
	}

	if fromDateStr := c.Query("from_date"); fromDateStr != "" {
		fromDate, err := time.Parse(time.RFC3339, fromDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid from_date format, use RFC3339",
			})
			return
		}
		req.FromDate = timestamppb.New(fromDate)
	}

	if toDateStr := c.Query("to_date"); toDateStr != "" {
		toDate, err := time.Parse(time.RFC3339, toDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid to_date format, use RFC3339",
			})
			return
		}
		req.ToDate = timestamppb.New(toDate)
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid limit",
			})
			return
		}
		req.Limit = int32(limit)
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid offset",
			})
			return
		}
		req.Offset = int32(offset)
	}

	resp, err := h.ledgerClient.GetLedger(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}
