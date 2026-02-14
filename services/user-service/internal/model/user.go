package model

import (
	"encoding/json"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

type Account struct {
	ID   uint64 `json:"id"`
	Code string `json:"code"`
}

type UserAccounts struct {
	AvailableAccount Account `json:"availableAccount"`
	HoldAccount      Account `json:"holdAccount"`
	PendingAccount   Account `json:"pendingAccount"`
}

type User struct {
	gorm.Model
	Name     string         `json:"name" gorm:"not null; size:255"`
	Email    string         `json:"email" gorm:"uniqueIndex;not null;size:255"`
	Password string         `-json:"password"`
	Role     UserRole       `json:"role" gorm:"default:user"`
	Accounts []UserAccounts `json:"-" gorm:"type:jsonb"`
}

func (User) TableName() string {
	return "app_user"
}

func (u *User) SetRole(role UserRole) {
	u.Role = role
}

func (u *User) SetPassword(password string) {
	u.Password = password
}

func (u *User) MarshalJSON() ([]byte, error) {
	type Alias User
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(u),
	})
}
