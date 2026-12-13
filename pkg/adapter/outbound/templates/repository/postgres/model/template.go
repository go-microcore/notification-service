// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// Template represents a notification template stored in the database.
	Template struct {
		ID          string            `gorm:"column:id"`
		Name        string            `gorm:"column:name"`
		FolderID    *uint32           `gorm:"column:folder_id"`
		Description string            `gorm:"column:description"`
		IsSystem    bool              `gorm:"column:is_system"`
		Updated     time.Time         `gorm:"column:updated"`
		Created     time.Time         `gorm:"column:created"`
		Email       *EmailTemplate    `gorm:"foreignKey:TemplateID;references:ID"`
		Telegram    *TelegramTemplate `gorm:"foreignKey:TemplateID;references:ID"`
	}
)

// TableName returns the database table name for Template model.
func (Template) TableName() string {
	return "notification_templates"
}
