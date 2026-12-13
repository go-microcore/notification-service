// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package worker

import (
	"context"
)

type (
	// Worker defines the delivery worker contract.
	Worker interface {
		RunProcessor(
			ctx context.Context,
		)

		RunRecovery(
			ctx context.Context,
		)
	}
)
