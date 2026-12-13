//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package templates

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/notification-service/pkg/port/inbound/templates"
	"go.microcore.dev/notification-service/pkg/port/outbound/templates/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		Repository repository.Repository
	}
)

func Init(opts *Options) (templates.Templates, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/templates")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) templates.Templates {
	return NewService(
		&ServiceConfig{
			Logger:     logger,
			Repository: opts.Repository,
		},
	)
}
