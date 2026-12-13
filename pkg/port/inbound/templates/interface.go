// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package templates

import (
	"context"

	"go.microcore.dev/notification-service/pkg/domain"
)

type (
	// Templates defines the templates usecase contract.
	Templates interface {
		// Folders

		CreateFolder(
			ctx context.Context,
			data CreateFolderData,
		) (*domain.Folder, error)

		SearchFolders(
			ctx context.Context,
			data SearchFoldersData,
		) (*SearchFoldersResult, error)

		UpdateFolder(
			ctx context.Context,
			id uint32,
			data UpdateFolderData,
		) error

		DeleteFolder(
			ctx context.Context,
			id uint32,
			recursive bool,
		) error

		// Templates

		CreateTemplate(
			ctx context.Context,
			data CreateTemplateData,
		) (*domain.Template, error)

		SearchTemplates(
			ctx context.Context,
			data SearchTemplatesData,
		) (*SearchTemplatesResult, error)

		GetTemplate(
			ctx context.Context,
			id string,
		) (*domain.Template, error)

		UpdateTemplate(
			ctx context.Context,
			id string,
			data UpdateTemplateData,
		) error

		DeleteTemplate(
			ctx context.Context,
			id string,
		) error

		// Email templates

		CreateEmailTemplate(
			ctx context.Context,
			data CreateEmailTemplateData,
		) (*domain.EmailTemplate, error)

		GetEmailTemplate(
			ctx context.Context,
			templateID string,
		) (*domain.EmailTemplate, error)

		UpdateEmailTemplate(
			ctx context.Context,
			templateID string,
			data UpdateEmailTemplateData,
		) error

		DeleteEmailTemplate(
			ctx context.Context,
			templateID string,
		) error

		// Telegram templates

		CreateTelegramTemplate(
			ctx context.Context,
			data CreateTelegramTemplateData,
		) (*domain.TelegramTemplate, error)

		GetTelegramTemplate(
			ctx context.Context,
			templateID string,
		) (*domain.TelegramTemplate, error)

		UpdateTelegramTemplate(
			ctx context.Context,
			templateID string,
			data UpdateTelegramTemplateData,
		) error

		DeleteTelegramTemplate(
			ctx context.Context,
			templateID string,
		) error
	}
)
