package ports

import "context"

// Notifier sends alerts to external systems (Discord, Slack, etc.).
type Notifier interface {
	Send(ctx context.Context, key, message string, color int)
}
