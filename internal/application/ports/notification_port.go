package ports

import "context"

type NotificationPort interface {
	SendEmail(ctx context.Context, to []string, subject, body string) error
	SendPushNotification(ctx context.Context, userID uint, title, message string) error
}