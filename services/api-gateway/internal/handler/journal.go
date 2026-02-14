package handler

import (
	"context"
	journalpb "my-wallet/pkg/pb/journal"
	"my-wallet/services/api-gateway/internal/dto"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type JournalHandler struct {
	journalClient journalpb.JournalServiceClient
}

func NewJournalHandler(client journalpb.JournalServiceClient) *JournalHandler {
	return &JournalHandler{
		journalClient: client,
	}
}

func (h *JournalHandler) CreateAndPostJV(c *gin.Context) {
	var req dto.CreateJournalVoucherRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	entries := make([]*journalpb.CreateJournalEntry, len(req.Entries))
	for i, entry := range req.Entries {
		entries[i] = &journalpb.CreateJournalEntry{
			AccountId: entry.AccountID,
			Debit:     entry.Debit,
			Credit:    entry.Credit,
		}
	}

	pbReq := &journalpb.CreateAndPostJVRequest{
		Reference:   req.Reference,
		Description: req.Description,
		Entries:     entries,
	}

	resp, err := h.journalClient.CreateAndPostJV(ctx, pbReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *JournalHandler) GetJournalVoucher(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	var req *journalpb.GetJournalVoucherRequest

	if idStr := c.Param("id"); idStr != "" {
		if id, err := strconv.ParseUint(idStr, 10, 64); err == nil {
			req = &journalpb.GetJournalVoucherRequest{
				Identifier: &journalpb.GetJournalVoucherRequest_Id{
					Id: id,
				},
			}
		}
	}

	if req == nil {
		if reference := c.Query("reference"); reference != "" {
			req = &journalpb.GetJournalVoucherRequest{
				Identifier: &journalpb.GetJournalVoucherRequest_Reference{
					Reference: reference,
				},
			}
		}
	}

	if req == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "must provide either id or reference parameter",
		})
		return
	}

	resp, err := h.journalClient.GetJournalVoucher(ctx, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *JournalHandler) ListJournalVouchers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	req := &journalpb.ListJournalVouchersRequest{
		Page:  int32(page),
		Limit: int32(limit),
	}

	if statusStr := c.Query("status"); statusStr != "" {
		if status, ok := journalpb.JournalVoucherStatus_value[statusStr]; ok {
			req.Status = journalpb.JournalVoucherStatus(status)
		}
	}

	resp, err := h.journalClient.ListJournalVouchers(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *JournalHandler) GetJournalEntries(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	voucherIDStr := c.Param("id")
	voucherID, err := strconv.ParseUint(voucherIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid voucher ID",
		})
		return
	}

	req := &journalpb.GetJournalEntriesRequest{
		VoucherId: voucherID,
	}

	resp, err := h.journalClient.GetJournalEntries(ctx, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}
