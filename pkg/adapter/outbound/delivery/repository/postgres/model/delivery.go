// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"go.microcore.dev/notification-service/pkg/domain"
	"gorm.io/datatypes"
)

type (
	// Delivery represents a delivery stored in the database.
	Delivery struct {
		ID         string                                       `gorm:"column:id"`
		TemplateID string                                       `gorm:"column:template_id"`
		Channel    domain.DeliveryChannel                       `gorm:"column:channel"`
		Status     domain.DeliveryStatus                        `gorm:"column:status"`
		Recipient  datatypes.JSONType[domain.DeliveryRecipient] `gorm:"column:recipient"`
		Message    datatypes.JSONType[domain.DeliveryMessage]   `gorm:"column:message"`
		Variables  datatypes.JSONType[map[string]any]           `gorm:"column:variables"`
		Metadata   datatypes.JSONType[map[string]any]           `gorm:"column:metadata"`
		Attempts   int                                          `gorm:"column:attempts"`
		Scheduled  time.Time                                    `gorm:"column:scheduled"`
		Updated    time.Time                                    `gorm:"column:updated"`
		Created    time.Time                                    `gorm:"column:created"`
		Events     []DeliveryEvent                              `gorm:"foreignKey:DeliveryID;references:ID"`
	}
)

// TableName returns the database table name for Delivery model.
func (Delivery) TableName() string {
	return "notification_delivery"
}
