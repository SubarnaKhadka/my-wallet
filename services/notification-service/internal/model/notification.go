package model

import "time"

type NotificationType string

const (
	NotificationTypeTransferCreated   NotificationType = "TRANSFER_CREATED"
	NotificationTypeTransferCompleted NotificationType = "TRANSFER_COMPLETED"
	NotificationTypeTransferFailed    NotificationType = "TRANSFER_FAILED"
	NotificationTypeWalletCredited    NotificationType = "WALLET_CREDITED"
	NotificationTypeWalletDebited     NotificationType = "WALLET_DEBITED"
	NotificationTypeAccountCreated    NotificationType = "ACCOUNT_CREATED"
	NotificationTypeUserRegistered    NotificationType = "USER_REGISTERED"
)

type NotificationPriority string

const (
	PriorityLow    NotificationPriority = "LOW"
	PriorityMedium NotificationPriority = "MEDIUM"
	PriorityHigh   NotificationPriority = "HIGH"
	PriorityUrgent NotificationPriority = "URGENT"
)

type NotificationChannel string

const (
	ChannelEmail   NotificationChannel = "EMAIL"
	ChannelSMS     NotificationChannel = "SMS"
	ChannelPush    NotificationChannel = "PUSH"
	ChannelInApp   NotificationChannel = "IN_APP"
	ChannelWebhook NotificationChannel = "WEBHOOK"
)

type Notification struct {
	ID          string                 `json:"id"`
	Type        NotificationType       `json:"type"`
	Priority    NotificationPriority   `json:"priority"`
	Channels    []NotificationChannel  `json:"channels"`
	Recipient   Recipient              `json:"recipient"`
	Subject     string                 `json:"subject"`
	Content     Content                `json:"content"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty"`
	RetryCount  int                    `json:"retry_count"`
	MaxRetries  int                    `json:"max_retries"`
	Status      NotificationStatus     `json:"status"`
}

type Recipient struct {
	UserID   uint   `json:"user_id,omitempty"`
	Email    string `json:"email,omitempty"`
	Phone    string `json:"phone,omitempty"`
	DeviceID string `json:"device_id,omitempty"`
}

type Content struct {
	Title        string                 `json:"title"`
	Body         string                 `json:"body"`
	HTMLBody     string                 `json:"html_body,omitempty"`
	Template     string                 `json:"template,omitempty"`
	TemplateData map[string]interface{} `json:"template_data,omitempty"`
	Attachments  []Attachment           `json:"attachments,omitempty"`
}

type Attachment struct {
	Type string `json:"type"`
	URL  string `json:"url"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type NotificationStatus string

const (
	StatusPending    NotificationStatus = "PENDING"
	StatusProcessing NotificationStatus = "PROCESSING"
	StatusSent       NotificationStatus = "SENT"
	StatusFailed     NotificationStatus = "FAILED"
	StatusExpired    NotificationStatus = "EXPIRED"
	StatusCancelled  NotificationStatus = "CANCELLED"
)

type TransactionEvent struct {
	EventID     string                 `json:"event_id"`
	EventType   NotificationType       `json:"event_type"`
	Timestamp   time.Time              `json:"timestamp"`
	Transaction TransactionPayload     `json:"transaction"`
	Source      string                 `json:"source"`
	Metadata    map[string]interface{} `json:"metadata"`
}

type TransactionPayload struct {
	ID          uint    `json:"id"`
	SenderID    uint    `json:"sender_id"`
	ReceiverID  uint    `json:"receiver_id"`
	Amount      float64 `json:"amount"`
	Reference   string  `json:"reference"`
	Type        string  `json:"type"`
	Status      string  `json:"status"`
	Timestamp   string  `json:"timestamp"`
	Description string  `json:"description,omitempty"`
	Currency    string  `json:"currency,omitempty"`
}

type UserEvent struct {
	EventID   string                 `json:"event_id"`
	EventType NotificationType       `json:"event_type"`
	Timestamp time.Time              `json:"timestamp"`
	User      UserPayload            `json:"user"`
	Source    string                 `json:"source"`
	Metadata  map[string]interface{} `json:"metadata"`
}

type UserPayload struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}
