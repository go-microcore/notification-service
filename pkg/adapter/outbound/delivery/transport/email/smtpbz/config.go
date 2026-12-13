// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package smtpbz

import (
	"go.microcore.dev/runtime/config/env"
	"go.microcore.dev/runtime/shutdown"
)

type (
	// Config defines the smtp.bz emails transport repository configuration.
	Config struct {
		APIKey string
	}
)

// NewConfig returns a validated smtp.bz email transport configuration.
func NewConfig() (*Config, error) {
	var err error

	config := &Config{
		APIKey: "",
	}

	if config.APIKey, err = env.Str("DELIVERY_PROVIDER_EMAIL_SMTPBZ_API_KEY"); err != nil {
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
