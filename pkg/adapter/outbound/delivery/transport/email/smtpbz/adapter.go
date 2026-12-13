// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package smtpbz

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"mime/multipart"

	"go.microcore.dev/notification-service/pkg/port/outbound/delivery/transport/email"
	"go.microcore.dev/runtime/transport/http"
	"go.microcore.dev/runtime/transport/http/client"
)

type (
	// AdapterConfig provides delivery repository adapter configuration.
	AdapterConfig struct {
		Config            *Config
		Logger            *slog.Logger
		HTTPClientManager client.Manager
	}

	adapter struct {
		config            *Config
		logger            *slog.Logger
		httpClientManager client.Manager
	}
)

// NewAdapter returns a new smtp.bz email transport adapter.
func NewAdapter(config *AdapterConfig) email.Email {
	return &adapter{
		config:            config.Config,
		logger:            config.Logger,
		httpClientManager: config.HTTPClientManager,
	}
}

func (a *adapter) SendEmail(
	ctx context.Context,
	data email.SendEmailData,
) (map[string]any, error) {
	// Create buffer and multipart writer
	var body bytes.Buffer

	writer := multipart.NewWriter(&body)

	// Set fields
	if err := writer.WriteField("from", data.FromEmail); err != nil {
		return nil, fmt.Errorf("write field from: %w", err)
	}

	if err := writer.WriteField("name", data.FromName); err != nil {
		return nil, fmt.Errorf("write field name: %w", err)
	}

	if err := writer.WriteField("subject", data.Subject); err != nil {
		return nil, fmt.Errorf("write field subject: %w", err)
	}

	if err := writer.WriteField("to", data.ToEmail); err != nil {
		return nil, fmt.Errorf("write field to: %w", err)
	}

	if err := writer.WriteField("html", data.HTML); err != nil {
		return nil, fmt.Errorf("write field html: %w", err)
	}

	if err := writer.WriteField("text", data.Text); err != nil {
		return nil, fmt.Errorf("write field text: %w", err)
	}

	// Close writer
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close writer: %w", err)
	}

	// Send HTTP request
	res, err := a.httpClientManager.Request(
		"https://api.smtp.bz/v1/smtp/send",
		client.WithRequestMethod(http.MethodPost),
		client.WithRequestBody(body.Bytes()),
		client.WithRequestContext(ctx),
		client.WithRequestHeaders(
			client.NewRequestHeader("Authorization", a.config.APIKey),
			client.NewRequestHeader("Content-Type", writer.FormDataContentType()),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("service smtp.bz unavailable: %w", err)
	}

	// Success response
	if res.StatusCode() == int(http.StatusOK) {
		response, err := client.ParseJSONResponse[map[string]any](res)
		if err != nil {
			return nil, fmt.Errorf("parse success response: %w", err)
		}

		return response, nil
	}

	return nil, fmt.Errorf("service smtp.bz error: %s", res.Body())
}
