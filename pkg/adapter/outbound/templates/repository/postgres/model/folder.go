// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"
)

type (
	// Folder represents a notification template folder.
	Folder struct {
		ID          uint32    `gorm:"column:id"`
		ParentID    *uint32   `gorm:"column:parent_id"`
		Name        string    `gorm:"column:name"`
		Description string    `gorm:"column:description"`
		IsSystem    bool      `gorm:"column:is_system"`
		Updated     time.Time `gorm:"column:updated"`
		Created     time.Time `gorm:"column:created"`
	}
)

// TableName returns the database table name for Folder model.
func (Folder) TableName() string {
	return "notification_folders"
}
