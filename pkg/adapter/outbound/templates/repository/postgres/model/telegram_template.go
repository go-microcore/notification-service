// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// TelegramTemplate represents an telegram channel template
	// configuration stored in the database.
	TelegramTemplate struct {
		TemplateID  string    `gorm:"column:template_id"`
		ParseMode   string    `gorm:"column:parse_mode"`
		MessageText string    `gorm:"column:message_text"`
		Updated     time.Time `gorm:"column:updated"`
		Created     time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for TelegramTemplate model.
func (TelegramTemplate) TableName() string {
	return "notification_templates_telegram"
}
