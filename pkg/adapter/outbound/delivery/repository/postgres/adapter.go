// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.microcore.dev/notification-service/pkg/adapter/outbound/delivery/repository/postgres/model"
	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/repository"
	"go.microcore.dev/runtime/db/postgres"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type (
	// AdapterConfig provides delivery repository adapter configuration.
	AdapterConfig struct {
		Logger          *slog.Logger
		PostgresManager postgres.Manager
	}

	adapter struct {
		logger          *slog.Logger
		postgresManager postgres.Manager
	}
)

// NewAdapter returns a new PostgreSQL delivery repository adapter.
func NewAdapter(config *AdapterConfig) repository.Repository {
	return &adapter{
		logger:          config.Logger,
		postgresManager: config.PostgresManager,
	}
}

// Transaction runs callback code in a database transaction.
func (a *adapter) Transaction(
	ctx context.Context,
	transaction func(repository.Repository) error,
) error {
	if err := a.postgresManager.Transaction(
		ctx,
		func(m postgres.Manager) error {
			return transaction(
				NewAdapter(
					&AdapterConfig{
						Logger:          a.logger,
						PostgresManager: m,
					},
				),
			)
		},
	); err != nil {
		return fmt.Errorf("transaction: %w", err)
	}

	return nil
}

// CreateDelivery creates a delivery record and returns it.
func (a *adapter) CreateDelivery(
	ctx context.Context,
	data repository.CreateDeliveryData,
) (*domain.Delivery, error) {
	now := time.Now().UTC()

	// Normalize nil maps to `{}` to avoid NULL JSON values.
	if data.Variables == nil {
		data.Variables = map[string]any{}
	}

	if data.Metadata == nil {
		data.Metadata = map[string]any{}
	}

	// Create model
	obj := model.Delivery{
		ID:         data.ID,
		TemplateID: data.TemplateID,
		Channel:    data.Channel,
		Status:     data.Status,
		Recipient:  datatypes.NewJSONType(data.Recipient),
		Message:    datatypes.NewJSONType(data.Message),
		Variables:  datatypes.NewJSONType(data.Variables),
		Metadata:   datatypes.NewJSONType(data.Metadata),
		Attempts:   data.Attempts,
		Scheduled:  data.Scheduled.UTC(),
		Updated:    now,
		Created:    now,
	}

	// Save model to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "id"}},
				DoNothing: true,
			},
		).
		Create(&obj)

	if transaction.Error != nil {
		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return nil, repository.ErrDeliveryAlreadyExists
	}

	return mapDelivery(obj), nil
}

// GetDelivery returns the delivery with the given ID.
func (a *adapter) GetDelivery(
	ctx context.Context,
	id string,
) (*domain.Delivery, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("id = ?", id)

	var item model.Delivery

	// Get item from database
	if err := query.
		Preload("Events", func(db *gorm.DB) *gorm.DB {
			return db.Order("created DESC")
		}).
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrDeliveryNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapDelivery(item), nil
}

// SearchDeliveries returns deliveries that match the given filters.
func (a *adapter) SearchDeliveries(
	ctx context.Context,
	data repository.SearchDeliveriesData,
) (*repository.SearchDeliveriesResult, error) {
	// Normalize pagination
	data.Pagination.Normalize()

	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Delivery{})

	// Search by id
	if len(data.Filter.ID) > 0 {
		query = query.Where("id IN ?", data.Filter.ID)
	}

	// Search by template_id
	if len(data.Filter.TemplateID) > 0 {
		query = query.Where("template_id IN ?", data.Filter.TemplateID)
	}

	// Search by channel
	if len(data.Filter.Channel) > 0 {
		query = query.Where("channel IN ?", data.Filter.Channel)
	}

	// Search by status
	if len(data.Filter.Status) > 0 {
		query = query.Where("status IN ?", data.Filter.Status)
	}

	// Count matching records
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count: %w", err)
	}

	// Define allowed sorting fields
	sortFields := map[string]string{
		"template_id": "template_id",
		"channel":     "channel",
		"status":      "status",
		"attempts":    "attempts",
		"scheduled":   "scheduled",
		"created":     "created",
	}

	sortBy, ok := sortFields[data.Pagination.SortBy]
	if !ok {
		sortBy = "created"
	}

	// Determine sorting direction
	direction := "ASC"
	if data.Pagination.Descending {
		direction = "DESC"
	}

	// Calculate offset.
	offset := (data.Pagination.Page - 1) * data.Pagination.Limit

	items := []model.Delivery{}

	// Get items from database
	if err := query.
		Preload("Events", func(db *gorm.DB) *gorm.DB {
			return db.Order("created DESC")
		}).
		Order(sortBy + " " + direction).
		Order("id ASC").
		Offset(int(offset)).
		Limit(int(data.Pagination.Limit)).
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	// Make res
	res := make([]domain.Delivery, len(items))
	for i := range items {
		res[i] = *mapDelivery(items[i])
	}

	return &repository.SearchDeliveriesResult{
		Items:      res,
		Page:       data.Pagination.Page,
		Limit:      data.Pagination.Limit,
		SortBy:     sortBy,
		Descending: data.Pagination.Descending,
		Total:      uint64(total),
	}, nil
}

// UpdateDelivery updates the delivery with the given ID.
func (a *adapter) UpdateDelivery(
	ctx context.Context,
	id string,
	data repository.UpdateDeliveryData,
) error {
	fields := make(map[string]any)

	// Update field id
	if data.ID != nil {
		fields["id"] = *data.ID
	}

	// Update field template_key
	if data.TemplateID != nil {
		fields["template_id"] = *data.TemplateID
	}

	// Update field channel
	if data.Channel != nil {
		fields["channel"] = *data.Channel
	}

	// Update field status
	if data.Status != nil {
		fields["status"] = *data.Status
	}

	// Update field recipient
	if data.Recipient != nil {
		fields["recipient"] = datatypes.NewJSONType(*data.Recipient)
	}

	// Update field message
	if data.Message != nil {
		fields["message"] = datatypes.NewJSONType(*data.Message)
	}

	// Update field variables
	if data.Variables != nil {
		fields["variables"] = datatypes.NewJSONType(data.Variables)
	}

	// Update field metadata
	if data.Metadata != nil {
		fields["metadata"] = datatypes.NewJSONType(data.Metadata)
	}

	// Update field attempts
	if data.Attempts != nil {
		fields["attempts"] = *data.Attempts
	}

	// Update field scheduled
	if data.Scheduled != nil {
		fields["scheduled"] = *data.Scheduled
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Delivery{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrDeliveryNotFound
	}

	return nil
}

// DeleteDelivery deletes the delivery with the given ID.
func (a *adapter) DeleteDelivery(
	ctx context.Context,
	id string,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Delivery{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrDeliveryNotFound
	}

	return nil
}

// ClaimPendingDeliveries marks pending deliveries as processing and returns them.
func (a *adapter) ClaimPendingDeliveries(
	ctx context.Context,
	limit int,
) ([]domain.Delivery, error) {
	// Validate limit
	if limit <= 0 {
		return nil, repository.ErrInvalidLimit
	}

	var items []model.Delivery

	// Prepare query
	query := `
		WITH claimed AS (
			SELECT id
			FROM notification_delivery
			WHERE 
				status = @pending_status AND 
				scheduled <= NOW()
			ORDER BY scheduled ASC, id ASC
			FOR UPDATE SKIP LOCKED
			LIMIT @limit
		),
		updated AS (
			UPDATE notification_delivery nd
			SET
				status = @processing_status,
				attempts = attempts + 1,
				updated = NOW()
			FROM claimed
			WHERE nd.id = claimed.id
			RETURNING nd.*
		),
		events AS (
			INSERT INTO notification_delivery_events (
				delivery_id,
				action,
				details,
				created
			)
			SELECT
				id,
				@processing_action,
				jsonb_build_object(
					'attempt', attempts
				),
				NOW()
			FROM updated
		)
		SELECT * FROM updated;
	`

	// Exec query
	if err := a.postgresManager.Client().
		WithContext(ctx).
		Raw(
			query,
			sql.Named("pending_status", domain.DeliveryStatusPending),
			sql.Named("processing_status", domain.DeliveryStatusProcessing),
			sql.Named("processing_action", domain.DeliveryActionProcessing),
			sql.Named("limit", limit),
		).
		Scan(&items).
		Error; err != nil {
		return nil, fmt.Errorf("exec: %w", err)
	}

	// Make res
	res := make([]domain.Delivery, len(items))
	for i := range items {
		res[i] = *mapDelivery(items[i])
	}

	return res, nil
}

// RecoverStaleDeliveries resets stale processing deliveries to pending or error state.
func (a *adapter) RecoverStaleDeliveries(
	ctx context.Context,
	timeout time.Duration,
	limit int,
	maxAttempts int,
) (int64, error) {
	// Validate timeout
	if timeout <= 0 {
		return 0, repository.ErrInvalidTimeout
	}

	// Validate limit
	if limit <= 0 {
		return 0, repository.ErrInvalidLimit
	}

	// Validate max attempts
	if maxAttempts <= 0 {
		return 0, repository.ErrInvalidMaxAttempts
	}

	query := `
		WITH stale AS (
			SELECT id
			FROM notification_delivery
			WHERE
				status = @processing_status
				AND updated < NOW() - make_interval(secs => @timeout_seconds)
			ORDER BY updated ASC
			FOR UPDATE SKIP LOCKED
			LIMIT @limit
		),
		updated AS (
			UPDATE notification_delivery nd
			SET
				status = CASE
					WHEN nd.attempts >= @max_attempts
						THEN @error_status
					ELSE @pending_status
				END,
				updated = NOW()
			FROM stale
			WHERE
				nd.id = stale.id
				AND nd.status = @processing_status
			RETURNING
				nd.id,
				nd.attempts
		)
		INSERT INTO notification_delivery_events (
			delivery_id,
			action,
			details,
			created
		)
		SELECT
			id,
			@recovery_action,
			jsonb_build_object(
				'timeout', make_interval(secs => @timeout_seconds)::text
			),
			NOW()
		FROM updated;
	`

	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Exec(
			query,
			sql.Named("processing_status", domain.DeliveryStatusProcessing),
			sql.Named("pending_status", domain.DeliveryStatusPending),
			sql.Named("error_status", domain.DeliveryStatusError),
			sql.Named("recovery_action", domain.DeliveryActionRecovery),
			sql.Named("max_attempts", maxAttempts),
			sql.Named("timeout_seconds", timeout.Seconds()),
			sql.Named("limit", limit),
		)

	if transaction.Error != nil {
		return 0, fmt.Errorf("exec: %w", transaction.Error)
	}

	return transaction.RowsAffected, nil
}

// CreateDeliveryEvent creates a delivery event record and returns it.
func (a *adapter) CreateDeliveryEvent(
	ctx context.Context,
	data repository.CreateDeliveryEventData,
) (*domain.DeliveryEvent, error) {
	// Normalize nil maps to `{}` to avoid NULL JSON values.
	if data.Details == nil {
		data.Details = map[string]any{}
	}

	// Create model
	obj := model.DeliveryEvent{
		DeliveryID: data.DeliveryID,
		Action:     data.Action,
		Details:    datatypes.NewJSONType(data.Details),
		Created:    time.Now().UTC(),
	}

	// Save model to database
	if err := a.postgresManager.Client().
		WithContext(ctx).
		Create(&obj).
		Error; err != nil {
		return nil, fmt.Errorf("create: %w", err)
	}

	return mapDeliveryEvent(obj), nil
}

// Helpers

func mapDelivery(mod model.Delivery) *domain.Delivery {
	events := make([]domain.DeliveryEvent, len(mod.Events))
	for i := range mod.Events {
		events[i] = *mapDeliveryEvent(mod.Events[i])
	}

	return &domain.Delivery{
		ID:         mod.ID,
		TemplateID: mod.TemplateID,
		Channel:    mod.Channel,
		Status:     mod.Status,
		Recipient:  mod.Recipient.Data(),
		Message:    mod.Message.Data(),
		Variables:  mod.Variables.Data(),
		Metadata:   mod.Metadata.Data(),
		Attempts:   mod.Attempts,
		Scheduled:  mod.Scheduled,
		Updated:    mod.Updated,
		Created:    mod.Created,
		Events:     events,
	}
}

func mapDeliveryEvent(m model.DeliveryEvent) *domain.DeliveryEvent {
	return &domain.DeliveryEvent{
		ID:         m.ID,
		DeliveryID: m.DeliveryID,
		Action:     m.Action,
		Details:    m.Details.Data(),
		Created:    m.Created,
	}
}
