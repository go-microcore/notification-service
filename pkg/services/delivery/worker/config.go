// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package worker

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// Processor.

	// DefaultProcessorLimit is the default limit for pending deliveries claimed by the processor.
	DefaultProcessorLimit = 100

	// DefaultProcessorConcurrency is the default concurrency for delivery processing.
	DefaultProcessorConcurrency = 10

	// DefaultProcessorRetryMaxAttempts is the maximum number of retry attempts for a delivery.
	DefaultProcessorRetryMaxAttempts = 5

	// DefaultProcessorRetryTimeoutInitial is the initial timeout for delivery retries.
	DefaultProcessorRetryTimeoutInitial = 1 * time.Minute

	// DefaultProcessorBackoffInitial is the initial backoff duration for the processor.
	DefaultProcessorBackoffInitial = 1 * time.Second

	// DefaultProcessorBackoffErrorMax is the maximum backoff duration after processor errors.
	DefaultProcessorBackoffErrorMax = 30 * time.Second

	// DefaultProcessorBackoffErrorMultiplier is the multiplier for processor error backoff.
	DefaultProcessorBackoffErrorMultiplier = int64(2)

	// DefaultProcessorBackoffIdleMax is the maximum backoff duration while the processor is idle.
	DefaultProcessorBackoffIdleMax = 10 * time.Second

	// DefaultProcessorBackoffIdleMultiplier is the multiplier for processor idle backoff.
	DefaultProcessorBackoffIdleMultiplier = int64(2)

	// Recovery.

	// DefaultRecoveryTimeout is the default timeout for recovery processing.
	DefaultRecoveryTimeout = 15 * time.Minute

	// DefaultRecoveryLimit is the default limit for recovery processing.
	DefaultRecoveryLimit = 100

	// DefaultRecoveryBackoffInitial is the initial backoff duration for recovery processing.
	DefaultRecoveryBackoffInitial = 1 * time.Second

	// DefaultRecoveryBackoffErrorMax is the maximum backoff duration after recovery errors.
	DefaultRecoveryBackoffErrorMax = 30 * time.Second

	// DefaultRecoveryBackoffErrorMultiplier is the multiplier for recovery error backoff.
	DefaultRecoveryBackoffErrorMultiplier = int64(2)

	// DefaultRecoveryBackoffIdleMax is the maximum backoff duration while recovery processing is idle.
	DefaultRecoveryBackoffIdleMax = 10 * time.Second

	// DefaultRecoveryBackoffIdleMultiplier is the multiplier for recovery idle backoff.
	DefaultRecoveryBackoffIdleMultiplier = int64(2)
)

type (
	// Config defines the worker configuration.
	Config struct {
		Processor *ConfigProcessor
		Recovery  *ConfigRecovery
	}

	// ConfigProcessor defines processor settings.
	ConfigProcessor struct {
		Limit       int
		Concurrency int
		Retry       *ConfigProcessorRetry
		Backoff     *ConfigBackoff
	}

	// ConfigProcessorRetry defines processor retry settings.
	ConfigProcessorRetry struct {
		MaxAttempts    int
		TimeoutInitial time.Duration
	}

	// ConfigRecovery defines recovery settings.
	ConfigRecovery struct {
		Timeout time.Duration
		Limit   int
		Backoff *ConfigBackoff
	}

	// ConfigBackoff defines backoff settings.
	ConfigBackoff struct {
		Initial time.Duration
		Error   *ConfigBackoffError
		Idle    *ConfigBackoffIdle
	}

	// ConfigBackoffError defines error backoff settings.
	ConfigBackoffError struct {
		Max        time.Duration
		Multiplier int64
	}

	// ConfigBackoffIdle defines idle backoff settings.
	ConfigBackoffIdle struct {
		Max        time.Duration
		Multiplier int64
	}
)

// NewConfig returns the default worker configuration.
func NewConfig() *Config {
	return &Config{
		Processor: &ConfigProcessor{
			Limit: env.IntDefault(
				"DELIVERY_PROCESSOR_LIMIT",
				DefaultProcessorLimit,
			),
			Concurrency: env.IntDefault(
				"DELIVERY_PROCESSOR_CONCURRENCY",
				DefaultProcessorConcurrency,
			),
			Retry: &ConfigProcessorRetry{
				MaxAttempts: env.IntDefault(
					"DELIVERY_PROCESSOR_RETRY_MAX_ATTEMPTS",
					DefaultProcessorRetryMaxAttempts,
				),
				TimeoutInitial: env.DurDefault(
					"DELIVERY_PROCESSOR_RETRY_TIMEOUT_INITIAL",
					DefaultProcessorRetryTimeoutInitial,
				),
			},
			Backoff: &ConfigBackoff{
				Initial: env.DurDefault(
					"DELIVERY_PROCESSOR_BACKOFF_INITIAL",
					DefaultProcessorBackoffInitial,
				),
				Error: &ConfigBackoffError{
					Max: env.DurDefault(
						"DELIVERY_PROCESSOR_BACKOFF_ERROR_MAX",
						DefaultProcessorBackoffErrorMax,
					),
					Multiplier: env.Int64Default(
						"DELIVERY_PROCESSOR_BACKOFF_ERROR_MULTIPLIER",
						DefaultProcessorBackoffErrorMultiplier,
					),
				},
				Idle: &ConfigBackoffIdle{
					Max: env.DurDefault(
						"DELIVERY_PROCESSOR_BACKOFF_IDLE_MAX",
						DefaultProcessorBackoffIdleMax,
					),
					Multiplier: env.Int64Default(
						"DELIVERY_PROCESSOR_BACKOFF_IDLE_MULTIPLIER",
						DefaultProcessorBackoffIdleMultiplier,
					),
				},
			},
		},
		Recovery: &ConfigRecovery{
			Timeout: env.DurDefault(
				"DELIVERY_RECOVERY_TIMEOUT",
				DefaultRecoveryTimeout,
			),
			Limit: env.IntDefault(
				"DELIVERY_RECOVERY_LIMIT",
				DefaultRecoveryLimit,
			),
			Backoff: &ConfigBackoff{
				Initial: env.DurDefault(
					"DELIVERY_RECOVERY_BACKOFF_INITIAL",
					DefaultRecoveryBackoffInitial,
				),
				Error: &ConfigBackoffError{
					Max: env.DurDefault(
						"DELIVERY_RECOVERY_BACKOFF_ERROR_MAX",
						DefaultRecoveryBackoffErrorMax,
					),
					Multiplier: env.Int64Default(
						"DELIVERY_RECOVERY_BACKOFF_ERROR_MULTIPLIER",
						DefaultRecoveryBackoffErrorMultiplier,
					),
				},
				Idle: &ConfigBackoffIdle{
					Max: env.DurDefault(
						"DELIVERY_RECOVERY_BACKOFF_IDLE_MAX",
						DefaultRecoveryBackoffIdleMax,
					),
					Multiplier: env.Int64Default(
						"DELIVERY_RECOVERY_BACKOFF_IDLE_MULTIPLIER",
						DefaultRecoveryBackoffIdleMultiplier,
					),
				},
			},
		},
	}
}
