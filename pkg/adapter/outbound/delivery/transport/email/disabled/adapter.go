// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package disabled

import (
	"context"
	"errors"
	"log/slog"

	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/email"
)

type (
	// AdapterConfig provides delivery repository adapter configuration.
	AdapterConfig struct {
		Logger *slog.Logger
	}

	adapter struct {
		logger *slog.Logger
	}
)

// NewAdapter returns a disabled email transport adapter.
func NewAdapter(config *AdapterConfig) email.Email {
	return &adapter{
		logger: config.Logger,
	}
}

func (a *adapter) SendEmail(
	ctx context.Context,
	data email.SendEmailData,
) (map[string]any, error) {
	return nil, errors.New("transport disabled")
}
