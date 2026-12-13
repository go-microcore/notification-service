// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// EmailTemplate represents an email channel template
	// configuration stored in the database.
	EmailTemplate struct {
		TemplateID string    `gorm:"column:template_id"`
		FromEmail  string    `gorm:"column:from_email"`
		FromName   string    `gorm:"column:from_name"`
		Subject    string    `gorm:"column:subject"`
		HTMLBody   string    `gorm:"column:html_body"`
		TextBody   string    `gorm:"column:text_body"`
		Updated    time.Time `gorm:"column:updated"`
		Created    time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for EmailTemplate model.
func (EmailTemplate) TableName() string {
	return "notification_templates_email"
}
