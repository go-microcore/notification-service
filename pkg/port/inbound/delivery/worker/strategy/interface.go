// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package strategy

import (
	"context"

	"go.microcore.dev/notification-service/pkg/domain"
)

type (
	// Strategy defines the worker strategy contract.
	Strategy interface {
		SendNotification(
			ctx context.Context,
			delivery domain.Delivery,
		) (map[string]any, error)
	}
)
