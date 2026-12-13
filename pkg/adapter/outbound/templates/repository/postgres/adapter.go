// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.microcore.dev/notification-service/pkg/adapter/outbound/templates/repository/postgres/model"
	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/outbound/templates/repository"
	"go.microcore.dev/runtime/db/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type (
	// AdapterConfig provides templates repository adapter configuration.
	AdapterConfig struct {
		Logger          *slog.Logger
		PostgresManager postgres.Manager
	}

	adapter struct {
		logger          *slog.Logger
		postgresManager postgres.Manager
	}
)

const (
	rootFolderID uint32 = 0
)

// NewAdapter returns a new PostgreSQL templates repository adapter.
func NewAdapter(config *AdapterConfig) repository.Repository {
	return &adapter{
		logger:          config.Logger,
		postgresManager: config.PostgresManager,
	}
}

// CreateTemplate creates a template record and returns it.
func (a *adapter) CreateTemplate(
	ctx context.Context,
	data repository.CreateTemplateData,
) (*domain.Template, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Template{
		ID:          data.ID,
		Name:        data.Name,
		FolderID:    data.FolderID,
		Description: data.Description,
		IsSystem:    data.IsSystem,
		Updated:     now,
		Created:     now,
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
		return nil, repository.ErrTemplateAlreadyExists
	}

	return mapTemplate(&obj), nil
}

// SearchTemplates returns templates that match the given filters.
func (a *adapter) SearchTemplates(
	ctx context.Context,
	data repository.SearchTemplatesData,
) ([]domain.Template, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by id
	if len(data.ID) > 0 {
		query = query.Where("id IN ?", data.ID)
	}

	// Search by name
	if len(data.Name) > 0 {
		query = query.Where("name IN ?", data.Name)
	}

	// Search by folder_id
	if data.FolderID != nil {
		if *data.FolderID == rootFolderID {
			query = query.Where("folder_id IS NULL")
		} else {
			query = query.Where("folder_id = ?", *data.FolderID)
		}
	}

	// Search by is_system
	if data.IsSystem != nil {
		query = query.Where("is_system = ?", *data.IsSystem)
	}

	items := []model.Template{}

	// Get items from database
	if err := query.
		Preload("Email").
		Preload("Telegram").
		Order("id DESC").
		Find(&items).
		Error; err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	// Make res
	res := make([]domain.Template, len(items))
	for i := range items {
		res[i] = *mapTemplate(&items[i])
	}

	return res, nil
}

// GetTemplate returns the template with the given ID.
func (a *adapter) GetTemplate(
	ctx context.Context,
	id string,
) (*domain.Template, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("id = ?", id)

	var item model.Template

	// Get item from database
	if err := query.
		Preload("Email").
		Preload("Telegram").
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrTemplateNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapTemplate(&item), nil
}

// UpdateTemplate updates the template with the given ID.
func (a *adapter) UpdateTemplate(
	ctx context.Context,
	id string,
	data repository.UpdateTemplateData,
) error {
	fields := make(map[string]any)

	// Update field id
	if data.ID != nil {
		fields["id"] = *data.ID
	}

	// Update field name
	if data.Name != nil {
		fields["name"] = *data.Name
	}

	// Update field folder_id
	if data.FolderID != nil {
		if *data.FolderID == rootFolderID {
			fields["folder_id"] = nil
		} else {
			fields["folder_id"] = *data.FolderID
		}
	}

	// Update field description
	if data.Description != nil {
		fields["description"] = *data.Description
	}

	// Update field is_system
	if data.IsSystem != nil {
		fields["is_system"] = *data.IsSystem
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Template{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrTemplateNotFound
	}

	return nil
}

// DeleteTemplate deletes the template with the given ID.
func (a *adapter) DeleteTemplate(
	ctx context.Context,
	id string,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Template{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrTemplateNotFound
	}

	return nil
}

// CreateEmailTemplate creates an email template for the given template ID.
func (a *adapter) CreateEmailTemplate(
	ctx context.Context,
	data repository.CreateEmailTemplateData,
) (*domain.EmailTemplate, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.EmailTemplate{
		TemplateID: data.TemplateID,
		FromEmail:  data.FromEmail,
		FromName:   data.FromName,
		Subject:    data.Subject,
		HTMLBody:   data.HTMLBody,
		TextBody:   data.TextBody,
		Updated:    now,
		Created:    now,
	}

	// Save model to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "template_id"}},
				DoNothing: true,
			},
		).
		Create(&obj)

	if transaction.Error != nil {
		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return nil, repository.ErrEmailTemplateAlreadyExists
	}

	return mapEmailTemplate(&obj), nil
}

// GetEmailTemplate returns the email template with the given template ID.
func (a *adapter) GetEmailTemplate(
	ctx context.Context,
	templateID string,
) (*domain.EmailTemplate, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("template_id = ?", templateID)

	var item model.EmailTemplate

	// Get item from database
	if err := query.First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrTemplateNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapEmailTemplate(&item), nil
}

// UpdateEmailTemplate updates the email template with the given template ID.
func (a *adapter) UpdateEmailTemplate(
	ctx context.Context,
	templateID string,
	data repository.UpdateEmailTemplateData,
) error {
	fields := make(map[string]any)

	// Update field from_email
	if data.FromEmail != nil {
		fields["from_email"] = *data.FromEmail
	}

	// Update field from_name
	if data.FromName != nil {
		fields["from_name"] = *data.FromName
	}

	// Update field subject
	if data.Subject != nil {
		fields["subject"] = *data.Subject
	}

	// Update field html_body
	if data.HTMLBody != nil {
		fields["html_body"] = *data.HTMLBody
	}

	// Update field text_body
	if data.TextBody != nil {
		fields["text_body"] = *data.TextBody
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.EmailTemplate{}).
		Where("template_id = ?", templateID).
		Updates(fields)

	if transaction.Error != nil {
		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrTemplateNotFound
	}

	return nil
}

// DeleteEmailTemplate deletes the email template with the given template ID.
func (a *adapter) DeleteEmailTemplate(
	ctx context.Context,
	templateID string,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.EmailTemplate{}, "template_id = ?", templateID)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrTemplateNotFound
	}

	return nil
}

// CreateTelegramTemplate creates a Telegram template for the given template ID.
func (a *adapter) CreateTelegramTemplate(
	ctx context.Context,
	data repository.CreateTelegramTemplateData,
) (*domain.TelegramTemplate, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.TelegramTemplate{
		TemplateID:  data.TemplateID,
		ParseMode:   data.ParseMode,
		MessageText: data.MessageText,
		Updated:     now,
		Created:     now,
	}

	// Save model to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "template_id"}},
				DoNothing: true,
			},
		).
		Create(&obj)

	if transaction.Error != nil {
		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return nil, repository.ErrTelegramTemplateAlreadyExists
	}

	return mapTelegramTemplate(&obj), nil
}

// GetTelegramTemplate returns the Telegram template with the given template ID.
func (a *adapter) GetTelegramTemplate(
	ctx context.Context,
	templateID string,
) (*domain.TelegramTemplate, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("template_id = ?", templateID)

	var item model.TelegramTemplate

	// Get item from database
	if err := query.First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrTemplateNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapTelegramTemplate(&item), nil
}

// UpdateTelegramTemplate updates the Telegram template with the given template ID.
func (a *adapter) UpdateTelegramTemplate(
	ctx context.Context,
	templateID string,
	data repository.UpdateTelegramTemplateData,
) error {
	fields := make(map[string]any)

	// Update field parse_mode
	if data.ParseMode != nil {
		fields["parse_mode"] = *data.ParseMode
	}

	// Update field message_text
	if data.MessageText != nil {
		fields["message_text"] = *data.MessageText
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.TelegramTemplate{}).
		Where("template_id = ?", templateID).
		Updates(fields)

	if transaction.Error != nil {
		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrTemplateNotFound
	}

	return nil
}

// DeleteTelegramTemplate deletes the Telegram template with the given template ID.
func (a *adapter) DeleteTelegramTemplate(
	ctx context.Context,
	templateID string,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.TelegramTemplate{}, "template_id = ?", templateID)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrTemplateNotFound
	}

	return nil
}

// CreateFolder creates a template folder and returns it.
func (a *adapter) CreateFolder(
	ctx context.Context,
	data repository.CreateFolderData,
) (*domain.Folder, error) {
	now := time.Now().UTC()

	// Create model
	obj := model.Folder{
		ParentID:    data.ParentID,
		Name:        data.Name,
		Description: data.Description,
		IsSystem:    data.IsSystem,
		Updated:     now,
		Created:     now,
	}

	// Save model to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Clauses(
			clause.OnConflict{
				OnConstraint: "uq_notification_folders_parent_name",
				DoNothing:    true,
			},
		).
		Create(&obj)

	if transaction.Error != nil {
		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return nil, repository.ErrFolderAlreadyExists
	}

	return mapFolder(&obj), nil
}

// SearchFolders returns folders that match the given filters.
func (a *adapter) SearchFolders(
	ctx context.Context,
	data repository.SearchFoldersData,
) ([]domain.Folder, error) {
	// Create query with context
	query := a.postgresManager.Client().WithContext(ctx)

	// Search by id
	if len(data.ID) > 0 {
		query = query.Where("id IN ?", data.ID)
	}

	// Search by parent_id
	if data.ParentID != nil {
		if *data.ParentID == rootFolderID {
			query = query.Where("parent_id IS NULL")
		} else {
			query = query.Where("parent_id = ?", *data.ParentID)
		}
	}

	// Search by name
	if len(data.Name) > 0 {
		query = query.Where("name IN ?", data.Name)
	}

	// Search by is_system
	if data.IsSystem != nil {
		query = query.Where("is_system = ?", *data.IsSystem)
	}

	items := []model.Folder{}

	// Get items from database
	if err := query.Order("id DESC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	// Make res
	res := make([]domain.Folder, len(items))
	for i := range items {
		res[i] = *mapFolder(&items[i])
	}

	return res, nil
}

// UpdateFolder updates the folder with the given ID.
func (a *adapter) UpdateFolder(
	ctx context.Context,
	id uint32,
	data repository.UpdateFolderData,
) error {
	fields := make(map[string]any)

	// Update field parent_id
	if data.ParentID != nil {
		if *data.ParentID == rootFolderID {
			fields["parent_id"] = nil
		} else {
			fields["parent_id"] = *data.ParentID
		}
	}

	// Update field name
	if data.Name != nil {
		fields["name"] = *data.Name
	}

	// Update field description
	if data.Description != nil {
		fields["description"] = *data.Description
	}

	// Update field is_system
	if data.IsSystem != nil {
		fields["is_system"] = *data.IsSystem
	}

	if len(fields) == 0 {
		return nil
	}

	// Set updated field
	fields["updated"] = time.Now().UTC()

	// Update item in database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Folder{}).
		Where("id = ?", id).
		Updates(fields)

	if transaction.Error != nil {
		return fmt.Errorf("update: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrFolderNotFound
	}

	return nil
}

// DeleteFolder deletes the folder with the given ID.
func (a *adapter) DeleteFolder(
	ctx context.Context,
	id uint32,
) error {
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Delete(&model.Folder{}, "id = ?", id)

	if transaction.Error != nil {
		return fmt.Errorf("delete: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return repository.ErrFolderNotFound
	}

	return nil
}

// Helpers

func mapTemplate(mod *model.Template) *domain.Template {
	if mod == nil {
		return nil
	}

	return &domain.Template{
		ID:          mod.ID,
		Name:        mod.Name,
		FolderID:    mod.FolderID,
		Description: mod.Description,
		IsSystem:    mod.IsSystem,
		Channels: domain.TemplateChannels{
			Email:    mapEmailTemplate(mod.Email),
			Telegram: mapTelegramTemplate(mod.Telegram),
		},
		Updated: mod.Updated,
		Created: mod.Created,
	}
}

func mapEmailTemplate(mod *model.EmailTemplate) *domain.EmailTemplate {
	if mod == nil {
		return nil
	}

	return &domain.EmailTemplate{
		TemplateID: mod.TemplateID,
		FromEmail:  mod.FromEmail,
		FromName:   mod.FromName,
		Subject:    mod.Subject,
		HTMLBody:   mod.HTMLBody,
		TextBody:   mod.TextBody,
		Updated:    mod.Updated,
		Created:    mod.Created,
	}
}

func mapTelegramTemplate(mod *model.TelegramTemplate) *domain.TelegramTemplate {
	if mod == nil {
		return nil
	}

	return &domain.TelegramTemplate{
		TemplateID:  mod.TemplateID,
		ParseMode:   mod.ParseMode,
		MessageText: mod.MessageText,
		Updated:     mod.Updated,
		Created:     mod.Created,
	}
}

func mapFolder(mod *model.Folder) *domain.Folder {
	if mod == nil {
		return nil
	}

	return &domain.Folder{
		ID:          mod.ID,
		ParentID:    mod.ParentID,
		Name:        mod.Name,
		Description: mod.Description,
		IsSystem:    mod.IsSystem,
		Updated:     mod.Updated,
		Created:     mod.Created,
	}
}
