// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package telegram

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery/worker/strategy"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/telegram"
)

type (
	// ServiceConfig configures the Telegram delivery strategy.
	ServiceConfig struct {
		Logger    *slog.Logger
		Transport telegram.Telegram
	}

	service struct {
		logger    *slog.Logger
		transport telegram.Telegram
	}
)

// NewService creates a new Telegram delivery strategy.
func NewService(config *ServiceConfig) strategy.Strategy {
	return &service{
		logger:    config.Logger,
		transport: config.Transport,
	}
}

func (s *service) SendNotification(
	ctx context.Context,
	notification domain.Delivery,
) (map[string]any, error) {
	res, err := s.transport.SendMessage(
		ctx,
		telegram.SendMessageData{
			ChatID:      notification.Recipient.Telegram.ChatID,
			ParseMode:   notification.Message.Telegram.ParseMode,
			MessageText: notification.Message.Telegram.MessageText,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("send telegram message: %w", err)
	}

	return res, nil
}
