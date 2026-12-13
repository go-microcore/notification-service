// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// NotificationInit creates initial tables and indexes.
func NotificationInit() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "notification_init",
		Migrate: func(tx *gorm.DB) error {
			// Create tables
			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS notification_folders (
					id SERIAL PRIMARY KEY,
					parent_id INTEGER,
					name TEXT NOT NULL,
					description TEXT NOT NULL,
					is_system BOOLEAN NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT fk_notification_folders_parent
						FOREIGN KEY (parent_id)
						REFERENCES notification_folders(id)
						ON UPDATE CASCADE
						ON DELETE CASCADE,

					CONSTRAINT uq_notification_folders_parent_name
        				UNIQUE NULLS NOT DISTINCT (parent_id, name)
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS notification_templates (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					folder_id INTEGER,
					description TEXT NOT NULL,
					is_system BOOLEAN NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT fk_notification_templates_folder
						FOREIGN KEY (folder_id)
						REFERENCES notification_folders(id)
						ON UPDATE CASCADE
						ON DELETE CASCADE
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS notification_templates_email (
					template_id TEXT PRIMARY KEY,
					from_email TEXT NOT NULL,
					from_name TEXT NOT NULL,
					subject TEXT NOT NULL,
					html_body TEXT NOT NULL,
					text_body TEXT NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT fk_notification_templates_email_template
						FOREIGN KEY (template_id)
						REFERENCES notification_templates(id)
						ON UPDATE CASCADE
						ON DELETE CASCADE
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS notification_templates_telegram (
					template_id TEXT PRIMARY KEY,
					parse_mode TEXT NOT NULL,
					message_text TEXT NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT fk_notification_templates_telegram_template
						FOREIGN KEY (template_id)
						REFERENCES notification_templates(id)
						ON UPDATE CASCADE
						ON DELETE CASCADE
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS notification_delivery (
					id TEXT PRIMARY KEY,
					template_id TEXT NOT NULL,
					channel TEXT NOT NULL,
					status TEXT NOT NULL,
					recipient JSONB NOT NULL,
					message JSONB NOT NULL,
					variables JSONB NOT NULL,
					metadata JSONB NOT NULL,
					attempts INTEGER NOT NULL DEFAULT 0,
					scheduled TIMESTAMPTZ NOT NULL,
					updated TIMESTAMPTZ NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT chk_notification_delivery_channel
						CHECK (channel IN (
							'DELIVERY_CHANNEL_EMAIL',
							'DELIVERY_CHANNEL_TELEGRAM'
						)),

					CONSTRAINT chk_notification_delivery_status
						CHECK (status IN (
							'DELIVERY_STATUS_PENDING',
							'DELIVERY_STATUS_PROCESSING',
							'DELIVERY_STATUS_SENT',
							'DELIVERY_STATUS_ERROR'
						)),

					CONSTRAINT fk_notification_delivery_template_id
						FOREIGN KEY (template_id)
						REFERENCES notification_templates(id)
						ON UPDATE CASCADE
						ON DELETE CASCADE,

					CONSTRAINT chk_notification_delivery_attempts
						CHECK (attempts >= 0)
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS notification_delivery_events (
					id BIGSERIAL PRIMARY KEY,
					delivery_id TEXT NOT NULL,
					action TEXT NOT NULL,
					details JSONB NOT NULL,
					created TIMESTAMPTZ NOT NULL,

					CONSTRAINT chk_notification_delivery_events_action
						CHECK (action IN (
							'DELIVERY_ACTION_SENT',
							'DELIVERY_ACTION_ERROR',
							'DELIVERY_ACTION_RETRY',
							'DELIVERY_ACTION_RECOVERY',
							'DELIVERY_ACTION_PROCESSING',
							'DELIVERY_ACTION_CREATED'
						)),

					CONSTRAINT fk_notification_delivery_events_delivery_id
						FOREIGN KEY (delivery_id)
						REFERENCES notification_delivery(id)
						ON UPDATE CASCADE
						ON DELETE CASCADE
				);
			`).Error; err != nil {
				return err
			}

			// Create indexes

			// Folders
			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_folders_name
				ON notification_folders(name);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_folders_parent_id
				ON notification_folders(parent_id);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_folders_is_system
				ON notification_folders(is_system);
			`).Error; err != nil {
				return err
			}

			// Templates
			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_templates_folder_id
				ON notification_templates(folder_id);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_templates_is_system
				ON notification_templates(is_system);
			`).Error; err != nil {
				return err
			}

			// Delivery
			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_delivery_template_id
				ON notification_delivery(template_id);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_delivery_channel
				ON notification_delivery(channel);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_delivery_processor
				ON notification_delivery (
					scheduled ASC,
					id ASC
				)
				WHERE status = 'DELIVERY_STATUS_PENDING';
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_delivery_recovery
				ON notification_delivery (
					updated ASC
				)
				WHERE status = 'DELIVERY_STATUS_PROCESSING';
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_delivery_created
				ON notification_delivery(created DESC);
			`).Error; err != nil {
				return err
			}

			// Events
			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_delivery_events_delivery_id_action
				ON notification_delivery_events (
					delivery_id,
					action
				);
			`).Error; err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE INDEX IF NOT EXISTS idx_notification_delivery_events_delivery_id_created
				ON notification_delivery_events (
					delivery_id,
					created DESC
				);
			`).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Drop indexes
			if err := tx.Exec(`
				DROP INDEX IF EXISTS idx_notification_folders_is_system;
				DROP INDEX IF EXISTS idx_notification_folders_parent_id;
				DROP INDEX IF EXISTS idx_notification_templates_folder_id;
				DROP INDEX IF EXISTS idx_notification_templates_is_system;
				DROP INDEX IF EXISTS idx_notification_delivery_template_id;
				DROP INDEX IF EXISTS idx_notification_delivery_channel;
				DROP INDEX IF EXISTS idx_notification_delivery_processor;
				DROP INDEX IF EXISTS idx_notification_delivery_recovery;
				DROP INDEX IF EXISTS idx_notification_delivery_created;
				DROP INDEX IF EXISTS idx_notification_delivery_events_delivery_id_action;
				DROP INDEX IF EXISTS idx_notification_delivery_events_delivery_id_created;
				DROP INDEX IF EXISTS idx_notification_folders_name;
			`).Error; err != nil {
				return err
			}

			// Drop tables
			if err := tx.Exec(`
				DROP TABLE IF EXISTS notification_delivery_events;
				DROP TABLE IF EXISTS notification_delivery;
				DROP TABLE IF EXISTS notification_templates_telegram;
				DROP TABLE IF EXISTS notification_templates_email;
				DROP TABLE IF EXISTS notification_templates;
				DROP TABLE IF EXISTS notification_folders;
			`).Error; err != nil {
				return err
			}

			return nil
		},
	}
}
