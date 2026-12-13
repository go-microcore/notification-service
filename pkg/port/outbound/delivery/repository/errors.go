// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrDeliveryNotFound is returned when a delivery with the specified ID does not exist.
	ErrDeliveryNotFound = errors.New(
		errors.ErrNotFound,
		"delivery not found",
		"DELIVERY_NOT_FOUND",
	)

	// ErrInvalidTimeout indicates that the provided timeout value is invalid.
	ErrInvalidTimeout = errors.New(
		errors.ErrValidation,
		"invalid timeout",
		"INVALID_TIMEOUT",
	)

	// ErrInvalidLimit indicates that the provided limit value is invalid.
	ErrInvalidLimit = errors.New(
		errors.ErrValidation,
		"invalid limit",
		"INVALID_LIMIT",
	)

	// ErrInvalidMaxAttempts indicates that the provided max-attempts value is invalid.
	ErrInvalidMaxAttempts = errors.New(
		errors.ErrValidation,
		"invalid max attempts",
		"INVALID_MAX_ATTEMPTS",
	)

	// ErrDeliveryAlreadyExists indicates that a delivery with the same ID already exists.
	ErrDeliveryAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"delivery already exists",
		"DELIVERY_ALREADY_EXISTS",
	)
)
