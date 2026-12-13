//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package disabled

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/email"
	"go.microcore.dev/runtime/log"
)

func Init() (email.Email, error) {
	wire.Build(
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/delivery/transport/email/disabled")
}

func newAdapter(
	logger *slog.Logger,
) email.Email {
	return NewAdapter(
		&AdapterConfig{
			Logger: logger,
		},
	)
}
