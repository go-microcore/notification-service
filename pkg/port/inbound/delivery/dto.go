// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package delivery

import (
	"time"

	"go.microcore.dev/notification-service/pkg/domain"
)

type (
	// SendSource identifies the source of a delivery request.
	// It distinguishes between gRPC-initiated and messaging-initiated sends.
	SendSource string

	// Data

	// SendEmailData contains the data required to send an email notification.
	SendEmailData struct {
		ID         string
		TemplateID string
		ToEmail    string
		Variables  map[string]any
		Metadata   map[string]any
		Scheduled  time.Time
		Source     SendSource
	}

	// SendTelegramData contains the data required to send a Telegram notification.
	SendTelegramData struct {
		ID         string
		TemplateID string
		ChatID     int64
		Variables  map[string]any
		Metadata   map[string]any
		Scheduled  time.Time
		Source     SendSource
	}

	// SearchDeliveriesData defines the filters and pagination options used to search for deliveries.
	SearchDeliveriesData struct {
		Filter     SearchDeliveriesFilterData
		Pagination SearchDeliveriesPaginationData
	}

	// SearchDeliveriesFilterData defines the filters used to narrow down deliveries search results.
	SearchDeliveriesFilterData struct {
		ID         []string
		TemplateID []string
		Channel    []domain.DeliveryChannel
		Status     []domain.DeliveryStatus
	}

	// SearchDeliveriesPaginationData defines the pagination and sorting options for deliveries search results.
	SearchDeliveriesPaginationData struct {
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
	}

	// Results

	// SearchDeliveriesResult contains the deliveries returned by a search.
	SearchDeliveriesResult struct {
		Items      []domain.Delivery
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
		Total      uint64
	}
)

const (
	// SendSourceGRPC indicates that the delivery request originated from gRPC.
	SendSourceGRPC SendSource = "grpc"
	// SendSourceMessaging indicates that the delivery request originated from messaging.
	SendSourceMessaging SendSource = "messaging"
)
