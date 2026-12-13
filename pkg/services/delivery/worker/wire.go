//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package worker

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery/worker"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery/worker/strategy"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		Repository repository.Repository
		Strategies map[domain.DeliveryChannel]strategy.Strategy
	}
)

func Init(opts *Options) (worker.Worker, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/delivery/worker")
}

func newService(
	opts *Options,
	config *Config,
	logger *slog.Logger,
) worker.Worker {
	return NewService(
		&ServiceConfig{
			Config:     config,
			Logger:     logger,
			Repository: opts.Repository,
			Strategies: opts.Strategies,
		},
	)
}
