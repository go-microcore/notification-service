// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package telegram

type (
	// SendMessageData contains the fields required to send a Telegram message.
	SendMessageData struct {
		ChatID      int64
		ParseMode   string
		MessageText string
	}
)
