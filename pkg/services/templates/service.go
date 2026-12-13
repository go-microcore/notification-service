// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package templates

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/inbound/templates"
	"go.microcore.dev/notification-service/pkg/port/outbound/templates/repository"
)

type (
	// ServiceConfig configures the templates service.
	ServiceConfig struct {
		Logger     *slog.Logger
		Repository repository.Repository
	}

	service struct {
		logger     *slog.Logger
		repository repository.Repository
	}
)

// NewService creates a new templates service.
func NewService(config *ServiceConfig) templates.Templates {
	return &service{
		logger:     config.Logger,
		repository: config.Repository,
	}
}

// Folders

func (s *service) CreateFolder(
	ctx context.Context,
	data templates.CreateFolderData,
) (*domain.Folder, error) {
	// Validation
	if strings.TrimSpace(data.Name) == "" {
		return nil, templates.ErrInvalidFolderName
	}

	if data.ParentID != nil {
		items, err := s.repository.SearchFolders(
			ctx,
			repository.SearchFoldersData{
				ID: []uint32{*data.ParentID},
			},
		)
		if err != nil {
			return nil, fmt.Errorf("search folders: %w", err)
		}

		if len(items) == 0 {
			return nil, templates.ErrInvalidFolderParent
		}
	}

	if strings.TrimSpace(data.Description) == "" {
		return nil, templates.ErrInvalidFolderDescription
	}

	// Create folder in repository
	folder, err := s.repository.CreateFolder(
		ctx,
		repository.CreateFolderData{
			Name:        data.Name,
			ParentID:    data.ParentID,
			Description: data.Description,
			IsSystem:    data.IsSystem,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create folder: %w", err)
	}

	return folder, nil
}

func (s *service) SearchFolders(
	ctx context.Context,
	data templates.SearchFoldersData,
) (*templates.SearchFoldersResult, error) {
	// Search folders in repository
	items, err := s.repository.SearchFolders(
		ctx,
		repository.SearchFoldersData(data),
	)
	if err != nil {
		return nil, fmt.Errorf("search folders: %w", err)
	}

	return &templates.SearchFoldersResult{
		Folders: items,
	}, nil
}

func (s *service) UpdateFolder(
	ctx context.Context,
	id uint32,
	data templates.UpdateFolderData,
) error {
	// Validate
	if data.Name != nil && strings.TrimSpace(*data.Name) == "" {
		return templates.ErrInvalidFolderName
	}

	if data.ParentID != nil {
		if *data.ParentID == id {
			return templates.ErrInvalidFolderParent
		}

		items, err := s.repository.SearchFolders(
			ctx,
			repository.SearchFoldersData{
				ID: []uint32{*data.ParentID},
			},
		)
		if err != nil {
			return fmt.Errorf("search folders: %w", err)
		}

		if len(items) == 0 {
			return templates.ErrInvalidFolderParent
		}
	}

	if data.Description != nil && strings.TrimSpace(*data.Description) == "" {
		return templates.ErrInvalidFolderDescription
	}

	// Update folder
	err := s.repository.UpdateFolder(
		ctx,
		id,
		repository.UpdateFolderData(data),
	)
	if err != nil {
		return fmt.Errorf("update folder: %w", err)
	}

	return nil
}

func (s *service) DeleteFolder(
	ctx context.Context,
	id uint32,
	recursive bool,
) error {
	// Non-recursive deletion
	if !recursive {
		// Search folders
		folders, err := s.repository.SearchFolders(
			ctx,
			repository.SearchFoldersData{
				ParentID: &id,
			},
		)
		if err != nil {
			return fmt.Errorf("search folders: %w", err)
		}

		if len(folders) > 0 {
			return templates.ErrFolderNotEmpty
		}

		// Search lemplates
		tpls, err := s.repository.SearchTemplates(
			ctx,
			repository.SearchTemplatesData{
				FolderID: &id,
			},
		)
		if err != nil {
			return fmt.Errorf("search templates: %w", err)
		}

		if len(tpls) > 0 {
			return templates.ErrFolderNotEmpty
		}
	}

	// Delete folder
	if err := s.repository.DeleteFolder(ctx, id); err != nil {
		return fmt.Errorf("delete folder: %w", err)
	}

	return nil
}

// Templates

func (s *service) CreateTemplate(
	ctx context.Context,
	data templates.CreateTemplateData,
) (*domain.Template, error) {
	// Validation
	if strings.TrimSpace(data.ID) == "" {
		return nil, templates.ErrInvalidTemplateID
	}

	if strings.TrimSpace(data.Name) == "" {
		return nil, templates.ErrInvalidTemplateName
	}

	if data.FolderID != nil {
		items, err := s.repository.SearchFolders(
			ctx,
			repository.SearchFoldersData{
				ID: []uint32{*data.FolderID},
			},
		)
		if err != nil {
			return nil, fmt.Errorf("search folders: %w", err)
		}

		if len(items) == 0 {
			return nil, templates.ErrInvalidTemplateFolderID
		}
	}

	if strings.TrimSpace(data.Description) == "" {
		return nil, templates.ErrInvalidTemplateDescription
	}

	// Create template
	item, err := s.repository.CreateTemplate(
		ctx,
		repository.CreateTemplateData{
			ID:          data.ID,
			Name:        data.Name,
			FolderID:    data.FolderID,
			Description: data.Description,
			IsSystem:    data.IsSystem,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create template: %w", err)
	}

	return item, nil
}

func (s *service) SearchTemplates(
	ctx context.Context,
	data templates.SearchTemplatesData,
) (*templates.SearchTemplatesResult, error) {
	// Search templates
	items, err := s.repository.SearchTemplates(
		ctx,
		repository.SearchTemplatesData(data),
	)
	if err != nil {
		return nil, fmt.Errorf("search templates: %w", err)
	}

	// Make result
	res := &templates.SearchTemplatesResult{
		Templates: items,
	}

	return res, nil
}

func (s *service) GetTemplate(
	ctx context.Context,
	id string,
) (*domain.Template, error) {
	// Get template
	item, err := s.repository.GetTemplate(
		ctx,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("get template: %w", err)
	}

	return item, nil
}

func (s *service) UpdateTemplate(
	ctx context.Context,
	id string,
	data templates.UpdateTemplateData,
) error {
	// Validation
	if data.ID != nil && strings.TrimSpace(*data.ID) == "" {
		return templates.ErrInvalidTemplateID
	}

	if data.Name != nil && strings.TrimSpace(*data.Name) == "" {
		return templates.ErrInvalidTemplateName
	}

	if data.FolderID != nil {
		items, err := s.repository.SearchFolders(
			ctx,
			repository.SearchFoldersData{
				ID: []uint32{*data.FolderID},
			},
		)
		if err != nil {
			return fmt.Errorf("search folders: %w", err)
		}

		if len(items) == 0 {
			return templates.ErrInvalidTemplateFolderID
		}
	}

	if data.Description != nil && strings.TrimSpace(*data.Description) == "" {
		return templates.ErrInvalidTemplateDescription
	}

	// Update base template
	if err := s.repository.UpdateTemplate(
		ctx,
		id,
		repository.UpdateTemplateData{
			ID:          data.ID,
			Name:        data.Name,
			FolderID:    data.FolderID,
			Description: data.Description,
			IsSystem:    data.IsSystem,
		},
	); err != nil {
		return fmt.Errorf("update template: %w", err)
	}

	return nil
}

func (s *service) DeleteTemplate(
	ctx context.Context,
	id string,
) error {
	// Delete template
	if err := s.repository.DeleteTemplate(
		ctx,
		id,
	); err != nil {
		return fmt.Errorf("delete template: %w", err)
	}

	return nil
}

// Email templates

func (s *service) CreateEmailTemplate(
	ctx context.Context,
	data templates.CreateEmailTemplateData,
) (*domain.EmailTemplate, error) {
	// Validation
	if strings.TrimSpace(data.TemplateID) == "" {
		return nil, templates.ErrInvalidEmailTemplateID
	}

	if strings.TrimSpace(data.FromEmail) == "" {
		return nil, templates.ErrInvalidEmailTemplateFromEmail
	}

	if strings.TrimSpace(data.FromName) == "" {
		return nil, templates.ErrInvalidEmailTemplateFromName
	}

	if strings.TrimSpace(data.Subject) == "" {
		return nil, templates.ErrInvalidEmailTemplateSubject
	}

	if strings.TrimSpace(data.HTMLBody) == "" {
		return nil, templates.ErrInvalidEmailTemplateHTMLBody
	}

	if strings.TrimSpace(data.TextBody) == "" {
		return nil, templates.ErrInvalidEmailTemplateTextBody
	}

	// Get template
	if _, err := s.repository.GetTemplate(
		ctx,
		data.TemplateID,
	); err != nil {
		return nil, fmt.Errorf("get template: %w", err)
	}

	// Create email template
	item, err := s.repository.CreateEmailTemplate(
		ctx,
		repository.CreateEmailTemplateData{
			TemplateID: data.TemplateID,
			FromEmail:  data.FromEmail,
			FromName:   data.FromName,
			Subject:    data.Subject,
			HTMLBody:   data.HTMLBody,
			TextBody:   data.TextBody,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create email template: %w", err)
	}

	return item, nil
}

func (s *service) GetEmailTemplate(
	ctx context.Context,
	templateID string,
) (*domain.EmailTemplate, error) {
	// Get email template
	item, err := s.repository.GetEmailTemplate(
		ctx,
		templateID,
	)
	if err != nil {
		return nil, fmt.Errorf("get email template: %w", err)
	}

	return item, nil
}

func (s *service) UpdateEmailTemplate(
	ctx context.Context,
	templateID string,
	data templates.UpdateEmailTemplateData,
) error {
	// Validation
	if data.FromEmail != nil && strings.TrimSpace(*data.FromEmail) == "" {
		return templates.ErrInvalidEmailTemplateFromEmail
	}

	if data.FromName != nil && strings.TrimSpace(*data.FromName) == "" {
		return templates.ErrInvalidEmailTemplateFromName
	}

	if data.Subject != nil && strings.TrimSpace(*data.Subject) == "" {
		return templates.ErrInvalidEmailTemplateSubject
	}

	if data.HTMLBody != nil && strings.TrimSpace(*data.HTMLBody) == "" {
		return templates.ErrInvalidEmailTemplateHTMLBody
	}

	if data.TextBody != nil && strings.TrimSpace(*data.TextBody) == "" {
		return templates.ErrInvalidEmailTemplateTextBody
	}

	// Update email template
	if err := s.repository.UpdateEmailTemplate(
		ctx,
		templateID,
		repository.UpdateEmailTemplateData{
			FromEmail: data.FromEmail,
			FromName:  data.FromName,
			Subject:   data.Subject,
			HTMLBody:  data.HTMLBody,
			TextBody:  data.TextBody,
		},
	); err != nil {
		return fmt.Errorf("update email template: %w", err)
	}

	return nil
}

func (s *service) DeleteEmailTemplate(
	ctx context.Context,
	templateID string,
) error {
	// Delete email template
	if err := s.repository.DeleteEmailTemplate(
		ctx,
		templateID,
	); err != nil {
		return fmt.Errorf("delete email template: %w", err)
	}

	return nil
}

// Telegram templates

func (s *service) CreateTelegramTemplate(
	ctx context.Context,
	data templates.CreateTelegramTemplateData,
) (*domain.TelegramTemplate, error) {
	// Validation
	if strings.TrimSpace(data.TemplateID) == "" {
		return nil, templates.ErrInvalidTelegramTemplateID
	}

	if strings.TrimSpace(data.ParseMode) == "" {
		return nil, templates.ErrInvalidTelegramTemplateParseMode
	}

	if strings.TrimSpace(data.MessageText) == "" {
		return nil, templates.ErrInvalidTelegramTemplateMessageText
	}

	// Get template
	if _, err := s.repository.GetTemplate(
		ctx,
		data.TemplateID,
	); err != nil {
		return nil, fmt.Errorf("get template: %w", err)
	}

	// Create telegram template
	item, err := s.repository.CreateTelegramTemplate(
		ctx,
		repository.CreateTelegramTemplateData{
			TemplateID:  data.TemplateID,
			ParseMode:   data.ParseMode,
			MessageText: data.MessageText,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create telegram template: %w", err)
	}

	return item, nil
}

func (s *service) GetTelegramTemplate(
	ctx context.Context,
	templateID string,
) (*domain.TelegramTemplate, error) {
	// Get telegram template
	item, err := s.repository.GetTelegramTemplate(
		ctx,
		templateID,
	)
	if err != nil {
		return nil, fmt.Errorf("get telegram template: %w", err)
	}

	return item, nil
}

func (s *service) UpdateTelegramTemplate(
	ctx context.Context,
	templateID string,
	data templates.UpdateTelegramTemplateData,
) error {
	// Validation
	if data.ParseMode != nil && strings.TrimSpace(*data.ParseMode) == "" {
		return templates.ErrInvalidTelegramTemplateParseMode
	}

	if data.MessageText != nil && strings.TrimSpace(*data.MessageText) == "" {
		return templates.ErrInvalidTelegramTemplateMessageText
	}

	// Update telegram template
	if err := s.repository.UpdateTelegramTemplate(
		ctx,
		templateID,
		repository.UpdateTelegramTemplateData{
			ParseMode:   data.ParseMode,
			MessageText: data.MessageText,
		},
	); err != nil {
		return fmt.Errorf("update telegram template: %w", err)
	}

	return nil
}

func (s *service) DeleteTelegramTemplate(
	ctx context.Context,
	templateID string,
) error {
	// Delete telegram template
	if err := s.repository.DeleteTelegramTemplate(
		ctx,
		templateID,
	); err != nil {
		return fmt.Errorf("delete telegram template: %w", err)
	}

	return nil
}
