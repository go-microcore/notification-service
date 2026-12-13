// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package telegram

import (
	"context"
)

type (
	// Telegram defines the telegram transport contract.
	Telegram interface {
		SendMessage(
			ctx context.Context,
			data SendMessageData,
		) (map[string]any, error)
	}
)
