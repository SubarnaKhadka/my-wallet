package dto

type AccountNode struct {
	ID         uint          `json:"id"`
	Name       string        `json:"name"`
	Code       string        `json:"code"`
	Type       string        `json:"type"`
	IsLeafNode bool          `json:"isLeafNode"`
	Children   []AccountNode `json:"children,omitempty"`
}
