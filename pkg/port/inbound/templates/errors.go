// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package templates

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidTemplateID indicates that a template ID is invalid.
	ErrInvalidTemplateID = errors.New(
		errors.ErrValidation,
		"invalid template id",
		"INVALID_TEMPLATE_ID",
	)

	// ErrInvalidTemplateName indicates that a template name is invalid.
	ErrInvalidTemplateName = errors.New(
		errors.ErrValidation,
		"invalid template name",
		"INVALID_TEMPLATE_NAME",
	)

	// ErrInvalidTemplateFolderID indicates that a template folder ID is invalid.
	ErrInvalidTemplateFolderID = errors.New(
		errors.ErrValidation,
		"invalid template folder id",
		"INVALID_TEMPLATE_FOLDER_ID",
	)

	// ErrInvalidTemplateDescription indicates that a template description is invalid.
	ErrInvalidTemplateDescription = errors.New(
		errors.ErrValidation,
		"invalid template description",
		"INVALID_TEMPLATE_DESCRIPTION",
	)

	// ErrInvalidTemplateChannels indicates that template channel configuration is invalid.
	ErrInvalidTemplateChannels = errors.New(
		errors.ErrValidation,
		"invalid template channels",
		"INVALID_TEMPLATE_CHANNELS",
	)

	// ErrTemplateNotFound is returned when a template cannot be found.
	ErrTemplateNotFound = errors.New(
		errors.ErrNotFound,
		"template not found",
		"TEMPLATE_NOT_FOUND",
	)

	// ErrInvalidFolderName indicates that a folder name is invalid.
	ErrInvalidFolderName = errors.New(
		errors.ErrValidation,
		"invalid folder name",
		"INVALID_FOLDER_NAME",
	)

	// ErrInvalidFolderDescription indicates that a folder description is invalid.
	ErrInvalidFolderDescription = errors.New(
		errors.ErrValidation,
		"invalid folder description",
		"INVALID_FOLDER_DESCRIPTION",
	)

	// ErrInvalidFolderParent indicates that the specified folder parent is invalid.
	ErrInvalidFolderParent = errors.New(
		errors.ErrValidation,
		"invalid folder parent",
		"INVALID_FOLDER_PARENT",
	)

	// ErrFolderNotEmpty indicates that a folder cannot be removed because it is not empty.
	ErrFolderNotEmpty = errors.New(
		errors.ErrFailedPrecondition,
		"folder not empty",
		"FOLDER_NOT_EMPTY",
	)

	// ErrInvalidEmailTemplateID indicates that an email template ID is invalid.
	ErrInvalidEmailTemplateID = errors.New(
		errors.ErrValidation,
		"invalid email template id",
		"INVALID_EMAIL_TEMPLATE_ID",
	)

	// ErrInvalidEmailTemplateFromEmail indicates that the email sender address is invalid.
	ErrInvalidEmailTemplateFromEmail = errors.New(
		errors.ErrValidation,
		"invalid email template from email",
		"INVALID_EMAIL_TEMPLATE_FROM_EMAIL",
	)

	// ErrInvalidEmailTemplateFromName indicates that the email sender name is invalid.
	ErrInvalidEmailTemplateFromName = errors.New(
		errors.ErrValidation,
		"invalid email template from name",
		"INVALID_EMAIL_TEMPLATE_FROM_NAME",
	)

	// ErrInvalidEmailTemplateSubject indicates that an email template subject is invalid.
	ErrInvalidEmailTemplateSubject = errors.New(
		errors.ErrValidation,
		"invalid email template subject",
		"INVALID_EMAIL_TEMPLATE_SUBJECT",
	)

	// ErrInvalidEmailTemplateHTMLBody indicates that an email template HTML body is invalid.
	ErrInvalidEmailTemplateHTMLBody = errors.New(
		errors.ErrValidation,
		"invalid email template html body",
		"INVALID_EMAIL_TEMPLATE_HTML_BODY",
	)

	// ErrInvalidEmailTemplateTextBody indicates that an email template text body is invalid.
	ErrInvalidEmailTemplateTextBody = errors.New(
		errors.ErrValidation,
		"invalid email template text body",
		"INVALID_EMAIL_TEMPLATE_TEXT_BODY",
	)

	// ErrInvalidTelegramTemplateID indicates that a Telegram template ID is invalid.
	ErrInvalidTelegramTemplateID = errors.New(
		errors.ErrValidation,
		"invalid telegram template id",
		"INVALID_TELEGRAM_TEMPLATE_ID",
	)

	// ErrInvalidTelegramTemplateParseMode indicates that a Telegram parse mode is invalid.
	ErrInvalidTelegramTemplateParseMode = errors.New(
		errors.ErrValidation,
		"invalid telegram template parse mode",
		"INVALID_TELEGRAM_TEMPLATE_PARSE_MODE",
	)

	// ErrInvalidTelegramTemplateMessageText indicates that a Telegram message text is invalid.
	ErrInvalidTelegramTemplateMessageText = errors.New(
		errors.ErrValidation,
		"invalid telegram template message text",
		"INVALID_TELEGRAM_TEMPLATE_MESSAGE_TEXT",
	)
)
