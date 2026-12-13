// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// Delivery is a notification delivery with its template, recipient, channel,
	// status, payload, and lifecycle metadata.
	Delivery struct {
		ID         string
		TemplateID string
		Channel    DeliveryChannel
		Status     DeliveryStatus
		Recipient  DeliveryRecipient
		Message    DeliveryMessage
		Variables  map[string]any
		Metadata   map[string]any
		Attempts   int
		Scheduled  time.Time
		Updated    time.Time
		Created    time.Time
		Events     []DeliveryEvent
	}

	// DeliveryEvent is an action or state change recorded for a delivery.
	DeliveryEvent struct {
		ID         int64
		DeliveryID string
		Action     DeliveryAction
		Details    map[string]any
		Created    time.Time
	}

	// DeliveryChannel is the transport channel used for a delivery.
	DeliveryChannel string

	// DeliveryStatus is the lifecycle status of a delivery.
	DeliveryStatus string

	// DeliveryAction is an action taken for a delivery.
	DeliveryAction string

	// DeliveryRecipient holds channel-specific recipient details for a delivery.
	DeliveryRecipient struct {
		Email    *DeliveryRecipientEmail
		Telegram *DeliveryRecipientTelegram
	}

	// DeliveryRecipientEmail contains email-specific recipient details.
	DeliveryRecipientEmail struct {
		ToEmail string
	}

	// DeliveryRecipientTelegram contains Telegram-specific recipient details.
	DeliveryRecipientTelegram struct {
		ChatID int64
	}

	// DeliveryMessage holds channel-specific message payloads for a delivery.
	DeliveryMessage struct {
		Email    *DeliveryMessageEmail
		Telegram *DeliveryMessageTelegram
	}

	// DeliveryMessageEmail contains email payload fields for a delivery.
	DeliveryMessageEmail struct {
		FromEmail string
		FromName  string
		Subject   string
		HTMLBody  string
		TextBody  string
	}

	// DeliveryMessageTelegram contains Telegram payload fields for a delivery.
	DeliveryMessageTelegram struct {
		ParseMode   string
		MessageText string
	}
)

const (
	// DeliveryActionCreated marks a delivery action when a delivery is created.
	DeliveryActionCreated DeliveryAction = "DELIVERY_ACTION_CREATED"
	// DeliveryActionError marks a delivery action when an error occurs.
	DeliveryActionError DeliveryAction = "DELIVERY_ACTION_ERROR"
	// DeliveryActionProcessing marks a delivery action when processing starts.
	DeliveryActionProcessing DeliveryAction = "DELIVERY_ACTION_PROCESSING"
	// DeliveryActionRecovery marks a delivery action during recovery processing.
	DeliveryActionRecovery DeliveryAction = "DELIVERY_ACTION_RECOVERY"
	// DeliveryActionRetry marks a delivery action when a retry is scheduled.
	DeliveryActionRetry DeliveryAction = "DELIVERY_ACTION_RETRY"
	// DeliveryActionSent marks a delivery action when the delivery is sent.
	DeliveryActionSent DeliveryAction = "DELIVERY_ACTION_SENT"

	// DeliveryChannelEmail indicates the email delivery channel.
	DeliveryChannelEmail DeliveryChannel = "DELIVERY_CHANNEL_EMAIL"
	// DeliveryChannelTelegram indicates the Telegram delivery channel.
	DeliveryChannelTelegram DeliveryChannel = "DELIVERY_CHANNEL_TELEGRAM"

	// DeliveryStatusError indicates the delivery encountered an error.
	DeliveryStatusError DeliveryStatus = "DELIVERY_STATUS_ERROR"
	// DeliveryStatusPending indicates the delivery is pending processing.
	DeliveryStatusPending DeliveryStatus = "DELIVERY_STATUS_PENDING"
	// DeliveryStatusProcessing indicates the delivery is currently processing.
	DeliveryStatusProcessing DeliveryStatus = "DELIVERY_STATUS_PROCESSING"
	// DeliveryStatusSent indicates the delivery was successfully sent.
	DeliveryStatusSent DeliveryStatus = "DELIVERY_STATUS_SENT"
)
