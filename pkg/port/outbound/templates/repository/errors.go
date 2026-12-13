// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrFolderAlreadyExists indicates that a folder with the given name already exists.
	ErrFolderAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"folder already exist",
		"FOLDER_ALREADY_EXIST",
	)

	// ErrTemplateAlreadyExists indicates that a template with the given ID already exists.
	ErrTemplateAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"template already exist",
		"TEMPLATE_ALREADY_EXIST",
	)

	// ErrEmailTemplateAlreadyExists indicates that an email template with the given ID already exists.
	ErrEmailTemplateAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"email template already exist",
		"EMAIL_TEMPLATE_ALREADY_EXIST",
	)

	// ErrTelegramTemplateAlreadyExists indicates that a Telegram template already exists.
	ErrTelegramTemplateAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"telegram template already exist",
		"TELEGRAM_TEMPLATE_ALREADY_EXIST",
	)

	// ErrTemplateNotFound is returned when a template with the specified ID does not exist.
	ErrTemplateNotFound = errors.New(
		errors.ErrNotFound,
		"template not found",
		"TEMPLATE_NOT_FOUND",
	)

	// ErrFolderNotFound is returned when a folder with the specified ID does not exist.
	ErrFolderNotFound = errors.New(
		errors.ErrNotFound,
		"folder not found",
		"FOLDER_NOT_FOUND",
	)
)
