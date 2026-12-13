// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

type (
	// CreateFolderData contains the fields required to create a folder in the repository.
	CreateFolderData struct {
		ParentID    *uint32
		Name        string
		Description string
		IsSystem    bool
	}

	// CreateTemplateData contains the fields required to create a template in the repository.
	CreateTemplateData struct {
		ID          string
		Name        string
		FolderID    *uint32
		Description string
		IsSystem    bool
	}

	// CreateEmailTemplateData contains the fields required to create an email template.
	CreateEmailTemplateData struct {
		TemplateID string
		FromEmail  string
		FromName   string
		Subject    string
		HTMLBody   string
		TextBody   string
	}

	// CreateTelegramTemplateData contains the fields required to create a Telegram template.
	CreateTelegramTemplateData struct {
		TemplateID  string
		ParseMode   string
		MessageText string
	}

	// SearchFoldersData defines the filters used to search for folders.
	SearchFoldersData struct {
		ID   []uint32
		Name []string

		// nil -> no filter
		// 0 -> root folder (NULL)
		// >0 -> specific folder
		ParentID *uint32

		IsSystem *bool
	}

	// SearchTemplatesData defines the filters used to search for templates.
	SearchTemplatesData struct {
		ID   []string
		Name []string

		// nil -> no filter
		// 0 -> root folder (NULL)
		// >0 -> specific folder
		FolderID *uint32

		IsSystem *bool
	}

	// UpdateFolderData contains the fields that may be updated on a folder.
	UpdateFolderData struct {
		Name *string

		// nil -> no update
		// 0 -> root folder (NULL)
		// >0 -> set parent
		ParentID *uint32

		Description *string
		IsSystem    *bool
	}

	// UpdateTemplateData contains the fields that may be updated on a template.
	UpdateTemplateData struct {
		ID   *string
		Name *string

		// nil -> no update
		// 0 -> root folder (NULL)
		// >0 -> set folder
		FolderID *uint32

		Description *string
		IsSystem    *bool
	}

	// UpdateEmailTemplateData contains the fields that may be updated on an email template.
	UpdateEmailTemplateData struct {
		FromEmail *string
		FromName  *string
		Subject   *string
		HTMLBody  *string
		TextBody  *string
	}

	// UpdateTelegramTemplateData contains the fields that may be updated on a Telegram template.
	UpdateTelegramTemplateData struct {
		ParseMode   *string
		MessageText *string
	}
)
