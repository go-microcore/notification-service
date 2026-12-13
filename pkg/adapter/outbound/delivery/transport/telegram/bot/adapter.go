// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package bot

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/telegram"
	"go.microcore.dev/runtime/transport/http"
	"go.microcore.dev/runtime/transport/http/client"
)

type (
	// AdapterConfig provides delivery repository adapter configuration.
	AdapterConfig struct {
		Config            *Config
		Logger            *slog.Logger
		HTTPClientManager client.Manager
	}

	adapter struct {
		config            *Config
		logger            *slog.Logger
		httpClientManager client.Manager
	}
)

// NewAdapter returns a new Telegram bot transport adapter.
func NewAdapter(config *AdapterConfig) telegram.Telegram {
	return &adapter{
		config:            config.Config,
		logger:            config.Logger,
		httpClientManager: config.HTTPClientManager,
	}
}

func (a *adapter) SendMessage(
	ctx context.Context,
	data telegram.SendMessageData,
) (map[string]any, error) {
	// Send HTTP request
	res, err := a.httpClientManager.Request(
		fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", a.config.BotToken),
		client.WithRequestMethod(http.MethodPost),
		client.WithRequestJsonBody(struct {
			ChatID    int64  `json:"chat_id"` //nolint:tagliatelle // spec
			Text      string `json:"text"`
			ParseMode string `json:"parse_mode"` //nolint:tagliatelle // spec
		}{
			data.ChatID,
			data.MessageText,
			data.ParseMode,
		}),
		client.WithRequestContext(ctx),
		client.WithRequestHeaders(
			client.NewRequestHeader("Content-Type", "application/json"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("service telegram unavailable: %w", err)
	}

	// Success response
	if res.StatusCode() == int(http.StatusOK) {
		response, err := client.ParseJSONResponse[map[string]any](res)
		if err != nil {
			return nil, fmt.Errorf("parse success response: %w", err)
		}

		return response, nil
	}

	return nil, fmt.Errorf("service telegram error: %s", res.Body())
}
