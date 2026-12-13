// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package worker

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery/worker"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery/worker/strategy"
	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/repository"
)

type (
	// ServiceConfig configures the delivery worker.
	ServiceConfig struct {
		Config     *Config
		Logger     *slog.Logger
		Repository repository.Repository
		Strategies map[domain.DeliveryChannel]strategy.Strategy
	}

	service struct {
		config     *Config
		logger     *slog.Logger
		repository repository.Repository
		strategies map[domain.DeliveryChannel]strategy.Strategy
	}

	backoffData struct {
		currentState string
		newState     string
		backoff      time.Duration
		initial      time.Duration
		maximum      time.Duration
		mul          int64
	}
)

const (
	backoffJitter = 0.2

	stateActive = "active"
	stateIdle   = "idle"
	stateError  = "error"
)

// NewService creates a new delivery worker.
func NewService(config *ServiceConfig) worker.Worker {
	return &service{
		config:     config.Config,
		logger:     config.Logger,
		repository: config.Repository,
		strategies: config.Strategies,
	}
}

func (s *service) RunProcessor(
	ctx context.Context,
) {
	// Set initial state
	state := stateActive
	backoff := s.config.Processor.Backoff.Initial

	s.logger.InfoContext(
		ctx,
		"started",
		slog.String("worker", "processor"),
		slog.Int("limit", s.config.Processor.Limit),
		slog.Group(
			"backoff",
			slog.Duration("initial", s.config.Processor.Backoff.Initial),
			slog.Group(
				"error",
				slog.Duration("max", s.config.Processor.Backoff.Error.Max),
				slog.Int64("multiplier", s.config.Processor.Backoff.Error.Multiplier),
			),
			slog.Group(
				"idle",
				slog.Duration("max", s.config.Processor.Backoff.Idle.Max),
				slog.Int64("multiplier", s.config.Processor.Backoff.Idle.Multiplier),
			),
		),
	)

	for {
		// Shutdown handle
		if ctx.Err() != nil {
			s.termLog(ctx, "processor")
			return
		}

		deliveries, err := s.repository.ClaimPendingDeliveries(
			ctx,
			s.config.Processor.Limit,
		)

		switch {
		case err != nil:
			state, backoff = s.incBackoff(
				backoffData{
					currentState: state,
					newState:     stateError,
					backoff:      backoff,
					initial:      s.config.Processor.Backoff.Initial,
					maximum:      s.config.Processor.Backoff.Error.Max,
					mul:          s.config.Processor.Backoff.Error.Multiplier,
				},
			)

			s.logger.ErrorContext(
				ctx,
				"claim pending deliveries",
				slog.String("worker", "processor"),
				slog.Any("error", err),
			)

		case len(deliveries) == 0:
			state, backoff = s.incBackoff(
				backoffData{
					currentState: state,
					newState:     stateIdle,
					backoff:      backoff,
					initial:      s.config.Processor.Backoff.Initial,
					maximum:      s.config.Processor.Backoff.Idle.Max,
					mul:          s.config.Processor.Backoff.Idle.Multiplier,
				},
			)

		default:
			state = stateActive
			backoff = s.config.Processor.Backoff.Initial

			s.logger.DebugContext(
				ctx,
				"claim pending deliveries",
				slog.String("worker", "processor"),
				slog.Int("deliveries", len(deliveries)),
			)

			// proc

			var wg sync.WaitGroup
			wg.Add(len(deliveries))

			sem := make(chan struct{}, s.config.Processor.Concurrency)

			for _, delivery := range deliveries {
				sem <- struct{}{}

				go func() {
					defer func() {
						<-sem
						wg.Done()
					}()

					// Resolve channel strategy
					strategy, ok := s.strategies[delivery.Channel]
					if !ok {
						reason := "resolve channel strategy"

						// Log error
						s.logger.ErrorContext(
							ctx,
							reason,
							slog.String("worker", "processor"),
							slog.Any("channel", delivery.Channel),
							slog.String("delivery", delivery.ID),
						)

						// Set delivery status
						deliveryStatusError := domain.DeliveryStatusError

						if err := s.repository.Transaction(
							ctx,
							func(repo repository.Repository) error {
								// Update delivery
								if err := repo.UpdateDelivery(
									ctx,
									delivery.ID,
									repository.UpdateDeliveryData{
										Status: &deliveryStatusError,
									},
								); err != nil {
									return fmt.Errorf("update delivery: %w", err)
								}

								// Create delivery event
								if _, err := repo.CreateDeliveryEvent(
									ctx,
									repository.CreateDeliveryEventData{
										DeliveryID: delivery.ID,
										Action:     domain.DeliveryActionError,
										Details: map[string]any{
											"reason": reason,
										},
									},
								); err != nil {
									return fmt.Errorf("create delivery event: %w", err)
								}

								return nil
							},
						); err != nil {
							s.logger.ErrorContext(
								ctx,
								"set delivery status",
								slog.Any("status", deliveryStatusError),
								slog.String("worker", "processor"),
								slog.Any("error", err),
								slog.String("delivery", delivery.ID),
							)
						}

						return
					}

					// Send notification
					details, err := strategy.SendNotification(ctx, delivery)
					if err != nil {
						deliveryEventAction := domain.DeliveryActionError

						if delivery.Attempts >= s.config.Processor.Retry.MaxAttempts {
							delivery.Status = domain.DeliveryStatusError
						} else {
							deliveryEventAction = domain.DeliveryActionRetry
							delivery.Status = domain.DeliveryStatusPending

							delay := time.Duration(delivery.Attempts) * s.config.Processor.Retry.TimeoutInitial

							delivery.Scheduled = time.Now().Add(delay)
						}

						// Set delivery status
						if err := s.repository.Transaction(
							ctx,
							func(repo repository.Repository) error {
								// Update delivery
								if err := repo.UpdateDelivery(
									ctx,
									delivery.ID,
									repository.UpdateDeliveryData{
										Status:    &delivery.Status,
										Scheduled: &delivery.Scheduled,
									},
								); err != nil {
									return fmt.Errorf("update delivery: %w", err)
								}

								// Create delivery event
								if _, err := repo.CreateDeliveryEvent(
									ctx,
									repository.CreateDeliveryEventData{
										DeliveryID: delivery.ID,
										Action:     deliveryEventAction,
										Details: map[string]any{
											"reason": err.Error(),
										},
									},
								); err != nil {
									return fmt.Errorf("create delivery event: %w", err)
								}

								return nil
							},
						); err != nil {
							s.logger.ErrorContext(
								ctx,
								"set delivery status",
								slog.Any("status", delivery.Status),
								slog.String("worker", "processor"),
								slog.Any("error", err),
								slog.String("delivery", delivery.ID),
							)
						}

						return
					}

					// Set delivery status
					deliveryStatusSent := domain.DeliveryStatusSent

					if err := s.repository.Transaction(
						ctx,
						func(repo repository.Repository) error {
							// Update delivery
							if err := repo.UpdateDelivery(
								ctx,
								delivery.ID,
								repository.UpdateDeliveryData{
									Status: &deliveryStatusSent,
								},
							); err != nil {
								return fmt.Errorf("update delivery: %w", err)
							}

							// Create delivery event
							if _, err := repo.CreateDeliveryEvent(
								ctx,
								repository.CreateDeliveryEventData{
									DeliveryID: delivery.ID,
									Action:     domain.DeliveryActionSent,
									Details:    details,
								},
							); err != nil {
								return fmt.Errorf("create delivery event: %w", err)
							}

							return nil
						},
					); err != nil {
						s.logger.ErrorContext(
							ctx,
							"set delivery status",
							slog.Any("status", deliveryStatusSent),
							slog.String("worker", "processor"),
							slog.Any("error", err),
							slog.String("delivery", delivery.ID),
						)
					}
				}()
			}

			wg.Wait()
		}

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			s.termLog(ctx, "processor")
			return
		}
	}
}

func (s *service) RunRecovery(
	ctx context.Context,
) {
	// Set initial state
	state := stateActive
	backoff := s.config.Recovery.Backoff.Initial

	s.logger.InfoContext(
		ctx,
		"started",
		slog.String("worker", "recovery"),
		slog.Duration("timeout", s.config.Recovery.Timeout),
		slog.Int("limit", s.config.Recovery.Limit),
		slog.Group(
			"backoff",
			slog.Duration("initial", s.config.Recovery.Backoff.Initial),
			slog.Group(
				"error",
				slog.Duration("max", s.config.Recovery.Backoff.Error.Max),
				slog.Int64("multiplier", s.config.Recovery.Backoff.Error.Multiplier),
			),
			slog.Group(
				"idle",
				slog.Duration("max", s.config.Recovery.Backoff.Idle.Max),
				slog.Int64("multiplier", s.config.Recovery.Backoff.Idle.Multiplier),
			),
		),
	)

	for {
		// Shutdown handle
		if ctx.Err() != nil {
			s.termLog(ctx, "recovery")
			return
		}

		num, err := s.repository.RecoverStaleDeliveries(
			ctx,
			s.config.Recovery.Timeout,
			s.config.Recovery.Limit,
			s.config.Processor.Retry.MaxAttempts,
		)

		switch {
		case err != nil:
			state, backoff = s.incBackoff(
				backoffData{
					currentState: state,
					newState:     stateError,
					backoff:      backoff,
					initial:      s.config.Recovery.Backoff.Initial,
					maximum:      s.config.Recovery.Backoff.Error.Max,
					mul:          s.config.Recovery.Backoff.Error.Multiplier,
				},
			)

			s.logger.ErrorContext(
				ctx,
				"recover stale deliveries",
				slog.String("worker", "recovery"),
				slog.Any("error", err),
			)

		case num == 0:
			state, backoff = s.incBackoff(
				backoffData{
					currentState: state,
					newState:     stateIdle,
					backoff:      backoff,
					initial:      s.config.Recovery.Backoff.Initial,
					maximum:      s.config.Recovery.Backoff.Idle.Max,
					mul:          s.config.Recovery.Backoff.Idle.Multiplier,
				},
			)

		default:
			state = stateActive
			backoff = s.config.Recovery.Backoff.Initial

			s.logger.DebugContext(
				ctx,
				"recover stale deliveries",
				slog.String("worker", "recovery"),
				slog.Int64("deliveries", num),
			)
		}

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			s.termLog(ctx, "recovery")
			return
		}
	}
}

// incBackoff calculates the next polling backoff duration for the worker.
//
// The backoff strategy is state-aware:
//
//   - If the worker transitions into a new state (for example,
//     ACTIVE → IDLE or ERROR → IDLE), the backoff is reset to
//     the configured initial value.
//
//   - If the worker remains in the same state, the backoff grows
//     exponentially using the provided multiplier and is capped
//     by maxBackoff.
//
//   - The resulting value is clamped to at least the configured
//     initial backoff to prevent zero or invalid durations.
//
//   - A bounded random jitter is applied to the final duration
//     to avoid synchronized polling bursts across multiple worker
//     instances (thundering herd problem).
//
// Returns the updated worker state and the next backoff duration.
func (s *service) incBackoff(
	data backoffData,
) (string, time.Duration) {
	if data.currentState != data.newState {
		data.backoff = data.initial
	}

	next := time.Duration(
		max(
			int64(data.initial),
			min(
				int64(data.backoff)*data.mul,
				int64(data.maximum),
			),
		),
	)

	delta := int64(float64(next) * backoffJitter)

	if delta <= 0 {
		return data.newState, next
	}

	// Random value in [-delta, +delta]
	offset := rand.Int64N(delta*2+1) - delta //nolint:gosec // jitter does not require cryptographic randomness

	return data.newState, next + time.Duration(offset)
}

func (s *service) termLog(
	ctx context.Context,
	name string,
) {
	s.logger.InfoContext(
		ctx,
		"terminated",
		slog.String("worker", name),
	)
}
