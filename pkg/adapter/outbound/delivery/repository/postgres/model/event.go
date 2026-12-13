// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"go.microcore.dev/notification-service/pkg/domain"
	"gorm.io/datatypes"
)

type (
	// DeliveryEvent represents a delivery event stored in the database.
	DeliveryEvent struct {
		ID         int64                              `gorm:"column:id"`
		DeliveryID string                             `gorm:"column:delivery_id"`
		Action     domain.DeliveryAction              `gorm:"column:action"`
		Details    datatypes.JSONType[map[string]any] `gorm:"column:details"`
		Created    time.Time                          `gorm:"column:created"`
	}
)

// TableName returns the database table name for DeliveryEvent model.
func (DeliveryEvent) TableName() string {
	return "notification_delivery_events"
}
