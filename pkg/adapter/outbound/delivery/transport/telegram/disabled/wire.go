//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package disabled

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/telegram"
	"go.microcore.dev/runtime/log"
)

func Init() (telegram.Telegram, error) {
	wire.Build(
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/delivery/transport/telegram/disabled")
}

func newAdapter(
	logger *slog.Logger,
) telegram.Telegram {
	return NewAdapter(
		&AdapterConfig{
			Logger: logger,
		},
	)
}
