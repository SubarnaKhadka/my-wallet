package dto

type CreateAccountRequest struct {
	Name      string `json:"name" binding:"required"`
	Code      string `json:"code" binding:"required"`
	Type      string `json:"type" binding:"required"`
	ParentID  *uint  `json:"parentId,omitempty"`
	HasParent bool   `json:"hasParent"`
}

type GetAccountRequest struct {
	ID uint64 `json:"id" binding:"required"`
}

type GetByCodeRequest struct {
	Code string `json:"code" binding:"required"`
}

type ListAccountsRequest struct{}

type DeleteAccountRequest struct {
	ID uint64 `json:"id" binding:"required"`
}

type GetCOATreeRequest struct{}
