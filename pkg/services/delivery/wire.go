//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package delivery

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery"
	deliveryrepo "go.microcore.dev/notification-service/pkg/port/outbound/delivery/repository"
	templatesrepo "go.microcore.dev/notification-service/pkg/port/outbound/templates/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		TemplatesRepository templatesrepo.Repository
		DeliveryRepository  deliveryrepo.Repository
	}
)

func Init(opts *Options) (delivery.Delivery, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/delivery")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) delivery.Delivery {
	return NewService(
		&ServiceConfig{
			Logger:              logger,
			TemplatesRepository: opts.TemplatesRepository,
			DeliveryRepository:  opts.DeliveryRepository,
		},
	)
}
