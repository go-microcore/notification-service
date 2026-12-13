// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"
	"time"

	"go.microcore.dev/notification-service/pkg/domain"
)

type (
	// Repository defines the delivery repository contract.
	Repository interface {
		Transaction(
			ctx context.Context,
			transaction func(Repository) error,
		) error

		// Delivery

		CreateDelivery(
			ctx context.Context,
			data CreateDeliveryData,
		) (*domain.Delivery, error)

		GetDelivery(
			ctx context.Context,
			id string,
		) (*domain.Delivery, error)

		SearchDeliveries(
			ctx context.Context,
			data SearchDeliveriesData,
		) (*SearchDeliveriesResult, error)

		UpdateDelivery(
			ctx context.Context,
			id string,
			data UpdateDeliveryData,
		) error

		DeleteDelivery(
			ctx context.Context,
			id string,
		) error

		ClaimPendingDeliveries(
			ctx context.Context,
			limit int,
		) ([]domain.Delivery, error)

		RecoverStaleDeliveries(
			ctx context.Context,
			timeout time.Duration,
			limit int,
			maxAttempts int,
		) (int64, error)

		// Events

		CreateDeliveryEvent(
			ctx context.Context,
			data CreateDeliveryEventData,
		) (*domain.DeliveryEvent, error)
	}
)
