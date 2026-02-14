package processor

import (
	"fmt"
	"log"
	"strings"
	"time"

	"my-wallet/services/notification-service/internal/model"
)

type NotificationProcessor struct {
	notificationTypes map[model.NotificationType]NotificationConfig
}

type NotificationConfig struct {
	Priority    model.NotificationPriority
	Channels    []model.NotificationChannel
	MaxRetries  int
	TTL         time.Duration
	Template    string
	SubjectFunc func(event interface{}) string
	ContentFunc func(event interface{}) model.Content
}

func NewNotificationProcessor() *NotificationProcessor {
	processor := &NotificationProcessor{
		notificationTypes: make(map[model.NotificationType]NotificationConfig),
	}

	processor.initializeNotificationConfigs()
	return processor
}

func (p *NotificationProcessor) createTransferConfig(
	action, template string,
	priority model.NotificationPriority,
	channels []model.NotificationChannel,
) NotificationConfig {
	return NotificationConfig{
		Priority:   priority,
		Channels:   channels,
		MaxRetries: 3,
		TTL:        24 * time.Hour,
		Template:   template,
		SubjectFunc: func(event interface{}) string {
			if txEvent, ok := event.(*model.TransactionEvent); ok {
				return fmt.Sprintf("%s: %.2f %s", action, txEvent.Transaction.Amount, txEvent.Transaction.Currency)
			}
			return action
		},
		ContentFunc: func(event interface{}) model.Content {
			if txEvent, ok := event.(*model.TransactionEvent); ok {
				body := fmt.Sprintf("Your transfer of %.2f %s to user %d has been %s. Reference: %s",
					txEvent.Transaction.Amount,
					txEvent.Transaction.Currency,
					txEvent.Transaction.ReceiverID,
					strings.ToLower(action),
					txEvent.Transaction.Reference)

				if action == "Transfer Failed" {
					body = fmt.Sprintf("Your transfer of %.2f %s to user %d has failed. Please check your account and try again. Reference: %s",
						txEvent.Transaction.Amount,
						txEvent.Transaction.Currency,
						txEvent.Transaction.ReceiverID,
						txEvent.Transaction.Reference)
				}

				return model.Content{
					Title: action,
					Body:  body,
					TemplateData: map[string]interface{}{
						"amount":    txEvent.Transaction.Amount,
						"currency":  txEvent.Transaction.Currency,
						"receiver":  txEvent.Transaction.ReceiverID,
						"reference": txEvent.Transaction.Reference,
						"timestamp": txEvent.Timestamp,
					},
				}
			}
			return model.Content{Title: action, Body: fmt.Sprintf("A transfer has been %s", strings.ToLower(action))}
		},
	}
}

func (p *NotificationProcessor) createWalletConfig(
	action, template string,
	priority model.NotificationPriority,
	channels []model.NotificationChannel,
) NotificationConfig {
	return NotificationConfig{
		Priority:   priority,
		Channels:   channels,
		MaxRetries: 3,
		TTL:        24 * time.Hour,
		Template:   template,
		SubjectFunc: func(event interface{}) string {
			if txEvent, ok := event.(*model.TransactionEvent); ok {
				return fmt.Sprintf("%s: %.2f %s", action, txEvent.Transaction.Amount, txEvent.Transaction.Currency)
			}
			return action
		},
		ContentFunc: func(event interface{}) model.Content {
			if txEvent, ok := event.(*model.TransactionEvent); ok {
				actionType := "credited with"
				if action == "Wallet Debited" {
					actionType = "debited with"
				}

				return model.Content{
					Title: action,
					Body: fmt.Sprintf("Your wallet has been %s %.2f %s for transfer %s",
						actionType,
						txEvent.Transaction.Amount,
						txEvent.Transaction.Currency,
						txEvent.Transaction.Reference),
					TemplateData: map[string]interface{}{
						"amount":    txEvent.Transaction.Amount,
						"currency":  txEvent.Transaction.Currency,
						"reference": txEvent.Transaction.Reference,
						"timestamp": txEvent.Timestamp,
					},
				}
			}
			return model.Content{Title: action, Body: fmt.Sprintf("Your wallet has been %s", strings.ToLower(strings.Split(action, " ")[1]))}
		},
	}
}

func (p *NotificationProcessor) initializeNotificationConfigs() {
	p.notificationTypes[model.NotificationTypeTransferCreated] = p.createTransferConfig(
		"Transfer Initiated", "transfer_created",
		model.PriorityMedium,
		[]model.NotificationChannel{model.ChannelEmail, model.ChannelInApp},
	)
	p.notificationTypes[model.NotificationTypeTransferCompleted] = p.createTransferConfig(
		"Transfer Completed", "transfer_completed", model.PriorityMedium,
		[]model.NotificationChannel{model.ChannelEmail, model.ChannelInApp, model.ChannelSMS})

	p.notificationTypes[model.NotificationTypeTransferFailed] = p.createTransferConfig(
		"Transfer Failed", "transfer_failed", model.PriorityHigh,
		[]model.NotificationChannel{model.ChannelEmail, model.ChannelInApp, model.ChannelSMS})

	p.notificationTypes[model.NotificationTypeWalletCredited] = p.createWalletConfig(
		"Wallet Credited", "wallet_credited", model.PriorityMedium,
		[]model.NotificationChannel{model.ChannelEmail, model.ChannelInApp})

	p.notificationTypes[model.NotificationTypeWalletDebited] = p.createWalletConfig(
		"Wallet Debited", "wallet_debited", model.PriorityMedium,
		[]model.NotificationChannel{model.ChannelEmail, model.ChannelInApp})

	p.notificationTypes[model.NotificationTypeUserRegistered] = NotificationConfig{
		Priority:   model.PriorityMedium,
		Channels:   []model.NotificationChannel{model.ChannelEmail},
		MaxRetries: 3,
		TTL:        7 * 24 * time.Hour, // 7 days
		Template:   "welcome_email",
		SubjectFunc: func(event interface{}) string {
			if userEvent, ok := event.(*model.UserEvent); ok {
				return fmt.Sprintf("Welcome to MyWallet, %s!", userEvent.User.Name)
			}
			return "Welcome to MyWallet!"
		},
		ContentFunc: func(event interface{}) model.Content {
			if userEvent, ok := event.(*model.UserEvent); ok {
				return model.Content{
					Title: "Welcome to MyWallet!",
					Body: fmt.Sprintf("Dear %s, welcome to MyWallet! Your account has been successfully created. You can now start using our services.",
						userEvent.User.Name),
					TemplateData: map[string]interface{}{
						"name":      userEvent.User.Name,
						"email":     userEvent.User.Email,
						"userId":    userEvent.User.ID,
						"createdAt": userEvent.User.CreatedAt,
					},
				}
			}
			return model.Content{Title: "Welcome to MyWallet!", Body: "Your account has been created successfully"}
		},
	}
}

func (p *NotificationProcessor) ProcessTransactionEvent(event *model.TransactionEvent) ([]*model.Notification, error) {
	config, exists := p.notificationTypes[event.EventType]
	if !exists {
		return nil, fmt.Errorf("unknown notification type: %s", event.EventType)
	}

	notifications := make([]*model.Notification, 0)

	senderNotification := p.createNotificationForUser(event, event.Transaction.SenderID, config)
	if senderNotification != nil {
		notifications = append(notifications, senderNotification)
	}

	if event.Transaction.ReceiverID != event.Transaction.SenderID {
		receiverNotification := p.createNotificationForUser(event, event.Transaction.ReceiverID, config)
		if receiverNotification != nil {
			notifications = append(notifications, receiverNotification)
		}
	}

	return notifications, nil
}

func (p *NotificationProcessor) ProcessUserEvent(event *model.UserEvent) ([]*model.Notification, error) {

	config, exists := p.notificationTypes[event.EventType]
	if !exists {
		return nil, fmt.Errorf("unknown notification type: %s", event.EventType)
	}

	notification := p.createNotificationForUserEvent(event, config)
	if notification == nil {
		return nil, fmt.Errorf("failed to create notification for user event")
	}

	return []*model.Notification{notification}, nil
}

func (p *NotificationProcessor) createNotificationForUser(
	event *model.TransactionEvent, userID uint,
	config NotificationConfig,
) *model.Notification {
	notificationID := fmt.Sprintf("notif_%d_%s_%d", userID, event.Transaction.Reference, time.Now().Unix())

	expiresAt := time.Now().Add(config.TTL)

	notification := &model.Notification{
		ID:       notificationID,
		Type:     event.EventType,
		Priority: config.Priority,
		Channels: config.Channels,
		Recipient: model.Recipient{
			UserID: userID,
		},
		Subject: config.SubjectFunc(event),
		Content: config.ContentFunc(event),
		Metadata: map[string]interface{}{
			"event_id":    event.EventID,
			"source":      event.Source,
			"transaction": event.Transaction,
		},
		CreatedAt:  time.Now(),
		ExpiresAt:  &expiresAt,
		RetryCount: 0,
		MaxRetries: config.MaxRetries,
		Status:     model.StatusPending,
	}

	return notification
}

func (p *NotificationProcessor) createNotificationForUserEvent(
	event *model.UserEvent,
	config NotificationConfig,
) *model.Notification {
	notificationID := fmt.Sprintf("notif_%d_%s_%d", event.User.ID, event.EventType, time.Now().Unix())

	expiresAt := time.Now().Add(config.TTL)

	notification := &model.Notification{
		ID:       notificationID,
		Type:     event.EventType,
		Priority: config.Priority,
		Channels: config.Channels,
		Recipient: model.Recipient{
			UserID: event.User.ID,
			Email:  event.User.Email,
		},
		Subject: config.SubjectFunc(event),
		Content: config.ContentFunc(event),
		Metadata: map[string]interface{}{
			"event_id": event.EventID,
			"source":   event.Source,
			"user":     event.User,
		},
		CreatedAt:  time.Now(),
		ExpiresAt:  &expiresAt,
		RetryCount: 0,
		MaxRetries: config.MaxRetries,
		Status:     model.StatusPending,
	}

	return notification
}

func (p *NotificationProcessor) LogNotification(notification *model.Notification) {
	log.Printf("NOTIFICATION: %s - %s  send notification to user %d",
		notification.Type,
		notification.Subject,
		notification.Recipient.UserID)
}
