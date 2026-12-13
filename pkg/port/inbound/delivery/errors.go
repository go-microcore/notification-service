// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package delivery

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidDeliveryID is returned when a delivery ID is invalid.
	ErrInvalidDeliveryID = errors.New(
		errors.ErrValidation,
		"invalid delivery id",
		"INVALID_DELIVERY_ID",
	)

	// ErrInvalidTemplateID is returned when a template ID is invalid.
	ErrInvalidTemplateID = errors.New(
		errors.ErrValidation,
		"invalid template id",
		"INVALID_TEMPLATE_ID",
	)

	// ErrInvalidToEmail is returned when an email address is invalid.
	ErrInvalidToEmail = errors.New(
		errors.ErrValidation,
		"invalid to email",
		"INVALID_TO_EMAIL",
	)

	// ErrInvalidTelegramChatID is returned when a Telegram chat ID is invalid.
	ErrInvalidTelegramChatID = errors.New(
		errors.ErrValidation,
		"invalid telegram chat id",
		"INVALID_TELEGRAM_CHAT_ID",
	)

	// ErrInvalidScheduled is returned when a scheduled time is invalid.
	ErrInvalidScheduled = errors.New(
		errors.ErrValidation,
		"invalid scheduled",
		"INVALID_SCHEDULED",
	)
)
