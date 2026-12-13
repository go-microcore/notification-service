// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package email

import (
	"context"
	"fmt"
	"log/slog"

	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery/worker/strategy"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/email"
)

type (
	// ServiceConfig configures the email delivery strategy.
	ServiceConfig struct {
		Logger    *slog.Logger
		Transport email.Email
	}

	service struct {
		logger    *slog.Logger
		transport email.Email
	}
)

// NewService creates a new email delivery strategy.
func NewService(config *ServiceConfig) strategy.Strategy {
	return &service{
		logger:    config.Logger,
		transport: config.Transport,
	}
}

func (s *service) SendNotification(
	ctx context.Context,
	notification domain.Delivery,
) (map[string]any, error) {
	res, err := s.transport.SendEmail(
		ctx,
		email.SendEmailData{
			FromEmail: notification.Message.Email.FromEmail,
			FromName:  notification.Message.Email.FromName,
			Subject:   notification.Message.Email.Subject,
			ToEmail:   notification.Recipient.Email.ToEmail,
			HTML:      notification.Message.Email.HTMLBody,
			Text:      notification.Message.Email.TextBody,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("send email: %w", err)
	}

	return res, nil
}
