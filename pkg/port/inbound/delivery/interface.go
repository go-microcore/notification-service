// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package delivery

import (
	"context"

	"go.microcore.dev/notification-service/pkg/domain"
)

type (
	// Delivery defines the delivery use case contract.
	Delivery interface {
		SendEmail(
			ctx context.Context,
			data SendEmailData,
		) (*domain.Delivery, error)

		SendTelegram(
			ctx context.Context,
			data SendTelegramData,
		) (*domain.Delivery, error)

		SearchDeliveries(
			ctx context.Context,
			data SearchDeliveriesData,
		) (*SearchDeliveriesResult, error)
	}
)
