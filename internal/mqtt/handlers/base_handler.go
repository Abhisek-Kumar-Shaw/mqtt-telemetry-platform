package handlers

import "context"

// Handler interface for all MQTT message handlers
type Handler interface {
	Handle(ctx context.Context, payload []byte) error
}