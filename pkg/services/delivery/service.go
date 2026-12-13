// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package delivery

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"text/template"

	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery"
	deliveryrepo "go.microcore.dev/notification-service/pkg/port/outbound/delivery/repository"
	templatesrepo "go.microcore.dev/notification-service/pkg/port/outbound/templates/repository"
)

type (
	// ServiceConfig configures the delivery service.
	ServiceConfig struct {
		Logger              *slog.Logger
		TemplatesRepository templatesrepo.Repository
		DeliveryRepository  deliveryrepo.Repository
	}

	service struct {
		logger              *slog.Logger
		templatesRepository templatesrepo.Repository
		deliveryRepository  deliveryrepo.Repository
	}
)

// NewService creates a new delivery service.
func NewService(config *ServiceConfig) delivery.Delivery {
	return &service{
		logger:              config.Logger,
		templatesRepository: config.TemplatesRepository,
		deliveryRepository:  config.DeliveryRepository,
	}
}

func (s *service) SendEmail(
	ctx context.Context,
	data delivery.SendEmailData,
) (*domain.Delivery, error) {
	// Validation
	if strings.TrimSpace(data.ID) == "" {
		return nil, delivery.ErrInvalidDeliveryID
	}

	if strings.TrimSpace(data.TemplateID) == "" {
		return nil, delivery.ErrInvalidTemplateID
	}

	if !s.validateEmail(data.ToEmail) {
		return nil, delivery.ErrInvalidToEmail
	}

	if data.Scheduled.IsZero() {
		return nil, delivery.ErrInvalidScheduled
	}

	// Get email template
	tpl, err := s.templatesRepository.GetEmailTemplate(
		ctx,
		data.TemplateID,
	)
	if err != nil {
		return nil, fmt.Errorf("get email template: %w", err)
	}

	// Render templates
	fromEmail, err := s.renderTemplate(
		tpl.FromEmail,
		data.Variables,
	)
	if err != nil {
		return nil, fmt.Errorf("render template: from email: %w", err)
	}

	fromName, err := s.renderTemplate(
		tpl.FromName,
		data.Variables,
	)
	if err != nil {
		return nil, fmt.Errorf("render template: from name: %w", err)
	}

	subject, err := s.renderTemplate(
		tpl.Subject,
		data.Variables,
	)
	if err != nil {
		return nil, fmt.Errorf("render template: subject: %w", err)
	}

	htmlBody, err := s.renderTemplate(
		tpl.HTMLBody,
		data.Variables,
	)
	if err != nil {
		return nil, fmt.Errorf("render template: html body: %w", err)
	}

	textBody, err := s.renderTemplate(
		tpl.TextBody,
		data.Variables,
	)
	if err != nil {
		return nil, fmt.Errorf("render template: text body: %w", err)
	}

	var del *domain.Delivery

	if err := s.deliveryRepository.Transaction(
		ctx,
		func(repo deliveryrepo.Repository) error {
			// Create delivery
			res, err := repo.CreateDelivery(
				ctx,
				deliveryrepo.CreateDeliveryData{
					ID:         data.ID,
					TemplateID: data.TemplateID,
					Channel:    domain.DeliveryChannelEmail,
					Status:     domain.DeliveryStatusPending,
					Recipient: domain.DeliveryRecipient{
						Email: &domain.DeliveryRecipientEmail{
							ToEmail: data.ToEmail,
						},
					},
					Message: domain.DeliveryMessage{
						Email: &domain.DeliveryMessageEmail{
							FromEmail: fromEmail,
							FromName:  fromName,
							Subject:   subject,
							HTMLBody:  htmlBody,
							TextBody:  textBody,
						},
					},
					Variables: data.Variables,
					Metadata:  data.Metadata,
					Attempts:  0,
					Scheduled: data.Scheduled,
				},
			)
			if err != nil {
				return fmt.Errorf("create delivery: %w", err)
			}

			// Create delivery event
			if _, err := repo.CreateDeliveryEvent(
				ctx,
				deliveryrepo.CreateDeliveryEventData{
					DeliveryID: res.ID,
					Action:     domain.DeliveryActionCreated,
					Details: map[string]any{
						"source": data.Source,
					},
				},
			); err != nil {
				return fmt.Errorf("create delivery event: %w", err)
			}

			del = res

			return nil
		},
	); err != nil {
		if errors.Is(err, deliveryrepo.ErrDeliveryAlreadyExists) {
			del, err := s.deliveryRepository.GetDelivery(
				ctx,
				data.ID,
			)
			if err != nil {
				return nil, fmt.Errorf("get delivery after duplicate: %w", err)
			}

			return del, nil
		}

		return nil, fmt.Errorf("create email delivery: %w", err)
	}

	return del, nil
}

func (s *service) SendTelegram(
	ctx context.Context,
	data delivery.SendTelegramData,
) (*domain.Delivery, error) {
	// Validation
	if strings.TrimSpace(data.ID) == "" {
		return nil, delivery.ErrInvalidDeliveryID
	}

	if strings.TrimSpace(data.TemplateID) == "" {
		return nil, delivery.ErrInvalidTemplateID
	}

	if data.ChatID == 0 {
		return nil, delivery.ErrInvalidTelegramChatID
	}

	if data.Scheduled.IsZero() {
		return nil, delivery.ErrInvalidScheduled
	}

	// Get telegram template
	tpl, err := s.templatesRepository.GetTelegramTemplate(
		ctx,
		data.TemplateID,
	)
	if err != nil {
		return nil, fmt.Errorf("get telegram template: %w", err)
	}

	// Render templates
	messageText, err := s.renderTemplate(
		tpl.MessageText,
		data.Variables,
	)
	if err != nil {
		return nil, fmt.Errorf("render template: message text: %w", err)
	}

	var out *domain.Delivery

	if err := s.deliveryRepository.Transaction(
		ctx,
		func(repo deliveryrepo.Repository) error {
			// Create delivery
			res, err := repo.CreateDelivery(
				ctx,
				deliveryrepo.CreateDeliveryData{
					ID:         data.ID,
					TemplateID: data.TemplateID,
					Channel:    domain.DeliveryChannelTelegram,
					Status:     domain.DeliveryStatusPending,
					Recipient: domain.DeliveryRecipient{
						Telegram: &domain.DeliveryRecipientTelegram{
							ChatID: data.ChatID,
						},
					},
					Message: domain.DeliveryMessage{
						Telegram: &domain.DeliveryMessageTelegram{
							ParseMode:   tpl.ParseMode,
							MessageText: messageText,
						},
					},
					Variables: data.Variables,
					Metadata:  data.Metadata,
					Attempts:  0,
					Scheduled: data.Scheduled,
				},
			)
			if err != nil {
				return fmt.Errorf("create delivery: %w", err)
			}

			// Create delivery event
			if _, err := repo.CreateDeliveryEvent(
				ctx,
				deliveryrepo.CreateDeliveryEventData{
					DeliveryID: res.ID,
					Action:     domain.DeliveryActionCreated,
					Details: map[string]any{
						"source": data.Source,
					},
				},
			); err != nil {
				return fmt.Errorf("create delivery event: %w", err)
			}

			out = res

			return nil
		},
	); err != nil {
		if errors.Is(err, deliveryrepo.ErrDeliveryAlreadyExists) {
			del, err := s.deliveryRepository.GetDelivery(
				ctx,
				data.ID,
			)
			if err != nil {
				return nil, fmt.Errorf("get delivery after duplicate: %w", err)
			}

			return del, nil
		}

		return nil, fmt.Errorf("create telegram delivery: %w", err)
	}

	return out, nil
}

func (s *service) SearchDeliveries(
	ctx context.Context,
	data delivery.SearchDeliveriesData,
) (*delivery.SearchDeliveriesResult, error) {
	// Search deliveries
	res, err := s.deliveryRepository.SearchDeliveries(
		ctx,
		deliveryrepo.SearchDeliveriesData{
			Filter:     deliveryrepo.SearchDeliveriesFilterData(data.Filter),
			Pagination: deliveryrepo.SearchDeliveriesPaginationData(data.Pagination),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search deliveries: %w", err)
	}

	return &delivery.SearchDeliveriesResult{
		Items:      res.Items,
		Page:       res.Page,
		Limit:      res.Limit,
		SortBy:     res.SortBy,
		Descending: res.Descending,
		Total:      res.Total,
	}, nil
}

func (s *service) validateEmail(email string) bool {
	email = strings.TrimSpace(email)

	if email == "" {
		return false
	}

	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	return addr.Address == email
}

func (s *service) renderTemplate(
	content string,
	variables map[string]any,
) (string, error) {
	// No variables
	if variables == nil {
		return content, nil
	}

	// Create template
	tmpl, err := template.New("tmpl").Parse(content)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}

	// Render template
	var sb strings.Builder
	if err := tmpl.Execute(&sb, variables); err != nil {
		return "", fmt.Errorf("exec template: %w", err)
	}

	return sb.String(), nil
}
