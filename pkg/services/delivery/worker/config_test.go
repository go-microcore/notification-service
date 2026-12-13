// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package worker_test

import (
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.microcore.dev/notification-service/pkg/services/delivery/worker"
)

func TestNewConfig(t *testing.T) {
	// Processor
	t.Setenv("DELIVERY_PROCESSOR_LIMIT", "50")
	t.Setenv("DELIVERY_PROCESSOR_CONCURRENCY", "5")

	t.Setenv("DELIVERY_PROCESSOR_RETRY_MAX_ATTEMPTS", "3")
	t.Setenv("DELIVERY_PROCESSOR_RETRY_TIMEOUT_INITIAL", "2m")

	t.Setenv("DELIVERY_PROCESSOR_BACKOFF_INITIAL", "2s")

	t.Setenv("DELIVERY_PROCESSOR_BACKOFF_ERROR_MAX", "20s")
	t.Setenv("DELIVERY_PROCESSOR_BACKOFF_ERROR_MULTIPLIER", "3")

	t.Setenv("DELIVERY_PROCESSOR_BACKOFF_IDLE_MAX", "20s")
	t.Setenv("DELIVERY_PROCESSOR_BACKOFF_IDLE_MULTIPLIER", "3")

	// Recovery

	t.Setenv("DELIVERY_RECOVERY_TIMEOUT", "2s")
	t.Setenv("DELIVERY_RECOVERY_LIMIT", "100")

	t.Setenv("DELIVERY_RECOVERY_BACKOFF_INITIAL", "2s")

	t.Setenv("DELIVERY_RECOVERY_BACKOFF_ERROR_MAX", "20s")
	t.Setenv("DELIVERY_RECOVERY_BACKOFF_ERROR_MULTIPLIER", "3")

	t.Setenv("DELIVERY_RECOVERY_BACKOFF_IDLE_MAX", "20s")
	t.Setenv("DELIVERY_RECOVERY_BACKOFF_IDLE_MULTIPLIER", "3")

	// Processor

	processorLimit, err := strconv.Atoi(os.Getenv("DELIVERY_PROCESSOR_LIMIT"))
	require.NoError(t, err)

	processorConcurrency, err := strconv.Atoi(os.Getenv("DELIVERY_PROCESSOR_CONCURRENCY"))
	require.NoError(t, err)

	processorRetryMaxAttempts, err := strconv.Atoi(os.Getenv("DELIVERY_PROCESSOR_RETRY_MAX_ATTEMPTS"))
	require.NoError(t, err)

	processorRetryTimeoutInitial, err := time.ParseDuration(
		os.Getenv("DELIVERY_PROCESSOR_RETRY_TIMEOUT_INITIAL"),
	)
	require.NoError(t, err)

	processorBackoffInitial, err := time.ParseDuration(
		os.Getenv("DELIVERY_PROCESSOR_BACKOFF_INITIAL"),
	)
	require.NoError(t, err)

	processorBackoffErrorMax, err := time.ParseDuration(
		os.Getenv("DELIVERY_PROCESSOR_BACKOFF_ERROR_MAX"),
	)
	require.NoError(t, err)

	processorBackoffErrorMultiplier, err := strconv.ParseInt(
		os.Getenv("DELIVERY_PROCESSOR_BACKOFF_ERROR_MULTIPLIER"),
		10, 64,
	)
	require.NoError(t, err)

	processorBackoffIdleMax, err := time.ParseDuration(
		os.Getenv("DELIVERY_PROCESSOR_BACKOFF_IDLE_MAX"),
	)
	require.NoError(t, err)

	processorBackoffIdleMultiplier, err := strconv.ParseInt(
		os.Getenv("DELIVERY_PROCESSOR_BACKOFF_IDLE_MULTIPLIER"),
		10, 64,
	)
	require.NoError(t, err)

	// Recovery

	recoveryTimeout, err := time.ParseDuration(
		os.Getenv("DELIVERY_RECOVERY_TIMEOUT"),
	)
	require.NoError(t, err)

	recoveryLimit, err := strconv.Atoi(os.Getenv("DELIVERY_RECOVERY_LIMIT"))
	require.NoError(t, err)

	recoveryBackoffInitial, err := time.ParseDuration(
		os.Getenv("DELIVERY_RECOVERY_BACKOFF_INITIAL"),
	)
	require.NoError(t, err)

	recoveryBackoffErrorMax, err := time.ParseDuration(
		os.Getenv("DELIVERY_RECOVERY_BACKOFF_ERROR_MAX"),
	)
	require.NoError(t, err)

	recoveryBackoffErrorMultiplier, err := strconv.ParseInt(
		os.Getenv("DELIVERY_RECOVERY_BACKOFF_ERROR_MULTIPLIER"),
		10, 64,
	)
	require.NoError(t, err)

	recoveryBackoffIdleMax, err := time.ParseDuration(
		os.Getenv("DELIVERY_RECOVERY_BACKOFF_IDLE_MAX"),
	)
	require.NoError(t, err)

	recoveryBackoffIdleMultiplier, err := strconv.ParseInt(
		os.Getenv("DELIVERY_RECOVERY_BACKOFF_IDLE_MULTIPLIER"),
		10, 64,
	)
	require.NoError(t, err)

	cfg := worker.NewConfig()

	// Processor

	require.Equal(
		t,
		processorLimit,
		cfg.Processor.Limit,
	)
	require.Equal(
		t,
		processorConcurrency,
		cfg.Processor.Concurrency,
	)

	require.Equal(
		t,
		processorRetryMaxAttempts,
		cfg.Processor.Retry.MaxAttempts,
	)
	require.Equal(
		t,
		processorRetryTimeoutInitial,
		cfg.Processor.Retry.TimeoutInitial,
	)

	require.Equal(
		t,
		processorBackoffInitial,
		cfg.Processor.Backoff.Initial,
	)

	require.Equal(
		t,
		processorBackoffErrorMax,
		cfg.Processor.Backoff.Error.Max,
	)
	require.Equal(
		t,
		processorBackoffErrorMultiplier,
		cfg.Processor.Backoff.Error.Multiplier,
	)

	require.Equal(
		t,
		processorBackoffIdleMax,
		cfg.Processor.Backoff.Idle.Max,
	)
	require.Equal(
		t,
		processorBackoffIdleMultiplier,
		cfg.Processor.Backoff.Idle.Multiplier,
	)

	// Recovery

	require.Equal(
		t,
		recoveryTimeout,
		cfg.Recovery.Timeout,
	)
	require.Equal(
		t,
		recoveryLimit,
		cfg.Recovery.Limit,
	)

	require.Equal(
		t,
		recoveryBackoffInitial,
		cfg.Recovery.Backoff.Initial,
	)

	require.Equal(
		t,
		recoveryBackoffErrorMax,
		cfg.Recovery.Backoff.Error.Max,
	)
	require.Equal(
		t,
		recoveryBackoffErrorMultiplier,
		cfg.Recovery.Backoff.Error.Multiplier,
	)

	require.Equal(
		t,
		recoveryBackoffIdleMax,
		cfg.Recovery.Backoff.Idle.Max,
	)
	require.Equal(
		t,
		recoveryBackoffIdleMultiplier,
		cfg.Recovery.Backoff.Idle.Multiplier,
	)
}

//nolint:paralleltest // uses environment variables
func TestNewConfig_Default(t *testing.T) {
	cfg := worker.NewConfig()

	// Processor

	require.Equal(t,
		worker.DefaultProcessorLimit,
		cfg.Processor.Limit,
	)
	require.Equal(t,
		worker.DefaultProcessorConcurrency,
		cfg.Processor.Concurrency,
	)

	require.Equal(t,
		worker.DefaultProcessorRetryMaxAttempts,
		cfg.Processor.Retry.MaxAttempts,
	)
	require.Equal(t,
		worker.DefaultProcessorRetryTimeoutInitial,
		cfg.Processor.Retry.TimeoutInitial,
	)

	require.Equal(t,
		worker.DefaultProcessorBackoffInitial,
		cfg.Processor.Backoff.Initial,
	)

	require.Equal(t,
		worker.DefaultProcessorBackoffErrorMax,
		cfg.Processor.Backoff.Error.Max,
	)
	require.Equal(t,
		worker.DefaultProcessorBackoffErrorMultiplier,
		cfg.Processor.Backoff.Error.Multiplier,
	)

	require.Equal(t,
		worker.DefaultProcessorBackoffIdleMax,
		cfg.Processor.Backoff.Idle.Max,
	)
	require.Equal(t,
		worker.DefaultProcessorBackoffIdleMultiplier,
		cfg.Processor.Backoff.Idle.Multiplier,
	)

	// Recovery

	require.Equal(t,
		worker.DefaultRecoveryTimeout,
		cfg.Recovery.Timeout,
	)
	require.Equal(t,
		worker.DefaultRecoveryLimit,
		cfg.Recovery.Limit,
	)

	require.Equal(t,
		worker.DefaultRecoveryBackoffInitial,
		cfg.Recovery.Backoff.Initial,
	)

	require.Equal(t,
		worker.DefaultRecoveryBackoffErrorMax,
		cfg.Recovery.Backoff.Error.Max,
	)
	require.Equal(t,
		worker.DefaultRecoveryBackoffErrorMultiplier,
		cfg.Recovery.Backoff.Error.Multiplier,
	)

	require.Equal(t,
		worker.DefaultRecoveryBackoffIdleMax,
		cfg.Recovery.Backoff.Idle.Max,
	)
	require.Equal(t,
		worker.DefaultRecoveryBackoffIdleMultiplier,
		cfg.Recovery.Backoff.Idle.Multiplier,
	)
}
