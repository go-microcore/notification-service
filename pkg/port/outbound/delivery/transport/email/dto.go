// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package email

type (
	// SendEmailData contains the fields required to send an email message.
	SendEmailData struct {
		FromEmail string
		FromName  string
		Subject   string
		ToEmail   string
		HTML      string
		Text      string
	}
)
