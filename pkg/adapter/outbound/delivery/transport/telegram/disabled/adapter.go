// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package disabled

import (
	"context"
	"errors"
	"log/slog"

	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/telegram"
)

type (
	// AdapterConfig provides delivery repository adapter configuration.
	AdapterConfig struct {
		Logger *slog.Logger
	}

	adapter struct {
		logger *slog.Logger
	}
)

// NewAdapter returns a disabled Telegram transport adapter.
func NewAdapter(config *AdapterConfig) telegram.Telegram {
	return &adapter{
		logger: config.Logger,
	}
}

func (a *adapter) SendMessage(
	ctx context.Context,
	data telegram.SendMessageData,
) (map[string]any, error) {
	return nil, errors.New("transport disabled")
}
