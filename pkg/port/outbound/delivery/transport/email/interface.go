// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package email

import (
	"context"
)

type (
	// Email defines the email transport contract.
	Email interface {
		SendEmail(
			ctx context.Context,
			data SendEmailData,
		) (map[string]any, error)
	}
)
