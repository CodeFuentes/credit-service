package events

import (
	"context"
	"encoding/json"
	"log/slog"
)

type Publisher interface {
	Publish(ctx context.Context, eventName string, payload any) error
}

type LogPublisher struct {
	logger *slog.Logger
}

func NewLogPublisher(logger *slog.Logger) *LogPublisher {
	return &LogPublisher{logger: logger}
}

func (p *LogPublisher) Publish(_ context.Context, eventName string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	p.logger.Info("event published", "name", eventName, "payload", string(raw))
	return nil
}
