package handler

import (
	"context"
	accountpb "my-wallet/pkg/pb/account"
	"my-wallet/services/api-gateway/internal/dto"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	accountClient accountpb.AccountServiceClient
}

func NewAccountHandler(client accountpb.AccountServiceClient) *AccountHandler {
	return &AccountHandler{
		accountClient: client,
	}
}

func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req dto.CreateAccountRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	var parentID uint64
	if req.HasParent && req.ParentID != nil {
		parentID = uint64(*req.ParentID)
	}

	res, err := h.accountClient.CreateAccount(ctx, &accountpb.CreateAccountRequest{
		Name:      req.Name,
		Code:      req.Code,
		Type:      accountpb.AccountType(accountpb.AccountType_value[req.Type]),
		ParentId:  parentID,
		HasParent: req.HasParent,
	})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AccountHandler) GetAccount(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid account ID",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	res, err := h.accountClient.GetAccount(ctx, &accountpb.GetAccountRequest{
		Id: id,
	})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AccountHandler) GetByCode(c *gin.Context) {
	code := c.Param("code")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	res, err := h.accountClient.GetByCode(ctx, &accountpb.GetByCodeRequest{
		Code: code,
	})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AccountHandler) ListAccounts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	res, err := h.accountClient.ListAccounts(ctx, &accountpb.ListAccountsRequest{})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AccountHandler) DeleteAccount(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid account ID",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	res, err := h.accountClient.DeleteAccount(ctx, &accountpb.DeleteAccountRequest{
		Id: id,
	})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AccountHandler) GetCOATree(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	res, err := h.accountClient.GetCOATree(ctx, &accountpb.GetCOATreeRequest{})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}
