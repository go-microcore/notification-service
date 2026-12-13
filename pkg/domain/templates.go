// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// Folder is a template folder that groups templates hierarchically.
	Folder struct {
		ID          uint32
		Name        string
		ParentID    *uint32
		Description string
		IsSystem    bool
		Updated     time.Time
		Created     time.Time
	}

	// Template is a reusable message template with channel-specific settings.
	Template struct {
		ID          string
		Name        string
		FolderID    *uint32
		Description string
		IsSystem    bool
		Channels    TemplateChannels
		Updated     time.Time
		Created     time.Time
	}

	// TemplateChannels stores template payloads for each delivery channel.
	TemplateChannels struct {
		Email    *EmailTemplate
		Telegram *TelegramTemplate
	}

	// EmailTemplate contains email-specific template fields.
	EmailTemplate struct {
		TemplateID string
		FromEmail  string
		FromName   string
		Subject    string
		HTMLBody   string
		TextBody   string
		Updated    time.Time
		Created    time.Time
	}

	// TelegramTemplate contains Telegram-specific template fields.
	TelegramTemplate struct {
		TemplateID  string
		ParseMode   string
		MessageText string
		Updated     time.Time
		Created     time.Time
	}
)
