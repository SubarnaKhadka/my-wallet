package dto

type CreateJournalVoucherRequest struct {
	Reference   string                  `json:"reference" binding:"required"`
	Description string                  `json:"description" binding:"required"`
	Entries     []CreateJournalEntryDTO `json:"entries" binding:"required,min=2"`
}

type CreateJournalEntryDTO struct {
	AccountID uint64 `json:"accountId" binding:"required"`
	Debit     int64  `json:"debit" binding:"required,min=0"`
	Credit    int64  `json:"credit" binding:"required,min=0"`
}

type GetJournalVoucherRequest struct {
	ID        *uint64 `json:"id,omitempty"`
	Reference *string `json:"reference,omitempty"`
}

type ListJournalVouchersRequest struct {
	Page   int    `form:"page" binding:"min=1"`
	Limit  int    `form:"limit" binding:"min=1,max=100"`
	Status string `form:"status"`
}

type GetJournalEntriesRequest struct {
	VoucherID uint64 `uri:"voucherId" binding:"required"`
}
