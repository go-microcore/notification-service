// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package bot

import (
	"go.microcore.dev/runtime/config/env"
	"go.microcore.dev/runtime/shutdown"
)

type (
	// Config defines the telegram transport repository configuration.
	Config struct {
		BotToken string
	}
)

// NewConfig returns a validated Telegram transport configuration.
func NewConfig() (*Config, error) {
	var err error

	config := &Config{
		BotToken: "",
	}

	if config.BotToken, err = env.Str("DELIVERY_PROVIDER_TELEGRAM_BOT_TOKEN"); err != nil {
		return nil, newConfigError(err)
	}

	return config, nil
}

// newConfigError wraps a configuration error as a shutdown exit reason.
func newConfigError(err error) error {
	return shutdown.NewExitReason(
		shutdown.ExitConfigError,
		err,
	)
}
