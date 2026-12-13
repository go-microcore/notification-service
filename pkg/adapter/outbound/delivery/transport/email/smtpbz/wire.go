//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package smtpbz

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/email"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/transport/http/client"
)

type (
	Options struct {
		HTTPClientManager client.Manager
	}
)

func Init(opts *Options) (email.Email, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/outbound/delivery/transport/email/smtpbz")
}

func newAdapter(
	opts *Options,
	config *Config,
	logger *slog.Logger,
) email.Email {
	return NewAdapter(
		&AdapterConfig{
			Config:            config,
			Logger:            logger,
			HTTPClientManager: opts.HTTPClientManager,
		},
	)
}
