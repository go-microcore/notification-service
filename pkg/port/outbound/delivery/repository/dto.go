// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"time"

	"go.microcore.dev/notification-service/pkg/domain"
)

type (
	// Data

	// CreateDeliveryData contains the fields required to create a delivery record.
	CreateDeliveryData struct {
		ID         string
		TemplateID string
		Channel    domain.DeliveryChannel
		Status     domain.DeliveryStatus
		Recipient  domain.DeliveryRecipient
		Message    domain.DeliveryMessage
		Variables  map[string]any
		Metadata   map[string]any
		Attempts   int
		Scheduled  time.Time
	}

	// CreateDeliveryEventData contains the fields required to create a delivery event.
	CreateDeliveryEventData struct {
		DeliveryID string
		Action     domain.DeliveryAction
		Details    map[string]any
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

	// UpdateDeliveryData contains the fields that may be updated. Nil values mean
	// the corresponding field should not be changed.
	UpdateDeliveryData struct {
		ID         *string
		TemplateID *string
		Channel    *domain.DeliveryChannel
		Status     *domain.DeliveryStatus
		Recipient  *domain.DeliveryRecipient
		Message    *domain.DeliveryMessage
		Variables  map[string]any
		Metadata   map[string]any
		Attempts   *int
		Scheduled  *time.Time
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
	paginationPage   = 1
	paginationLimit  = 20
	paginationSortBy = 100
)

// Normalize applies default values and enforces pagination limits.
func (p *SearchDeliveriesPaginationData) Normalize() {
	if p.Page < paginationPage {
		p.Page = paginationPage
	}

	if p.Limit < paginationLimit {
		p.Limit = paginationLimit
	}

	if p.Limit > paginationSortBy {
		p.Limit = paginationSortBy
	}

	if p.SortBy == "" {
		p.SortBy = "created"
	}
}
