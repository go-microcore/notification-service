//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package telegram

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery/worker/strategy"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/telegram"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		Transport telegram.Telegram
	}
)

func Init(opts *Options) (strategy.Strategy, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/delivery/worker/strategy/telegram")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) strategy.Strategy {
	return NewService(
		&ServiceConfig{
			Logger:    logger,
			Transport: opts.Transport,
		},
	)
}
