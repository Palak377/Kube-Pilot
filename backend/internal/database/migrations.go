package database

import (
	"context"
	"database/sql"
	"fmt"
)

// RunMigrations creates the restart observation table if it does not exist.
func RunMigrations(ctx context.Context, db *sql.DB) error {
	const query = `
CREATE TABLE IF NOT EXISTS pod_restart_observations (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    namespace VARCHAR(253) NOT NULL,
    pod_name VARCHAR(253) NOT NULL,
    pod_uid VARCHAR(80) NOT NULL,
    container_name VARCHAR(253) NOT NULL,
    restart_count INT UNSIGNED NOT NULL,
    newly_observed_restarts INT UNSIGNED NOT NULL DEFAULT 1,
    exit_code INT NULL,
    termination_reason VARCHAR(255) NULL,
    termination_message TEXT NULL,
    started_at DATETIME(3) NULL,
    finished_at DATETIME(3) NULL,
    node_name VARCHAR(253) NULL,
    observed_at DATETIME(3) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_pod_container_restart (pod_uid, container_name, restart_count),
    KEY idx_pod_history (namespace, pod_name, observed_at),
    KEY idx_pod_uid (pod_uid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("create pod_restart_observations table: %w", err)
	}

	const nodeBootQuery = `
CREATE TABLE IF NOT EXISTS node_boot_observations (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    node_name VARCHAR(253) NOT NULL,
    boot_id VARCHAR(255) NOT NULL,
    kubelet_version VARCHAR(100) NULL,
    observed_at DATETIME(3) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_node_boot (node_name, boot_id),
    KEY idx_node_boot_history (node_name, observed_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`
	if _, err := db.ExecContext(ctx, nodeBootQuery); err != nil {
		return fmt.Errorf("create node_boot_observations table: %w", err)
	}

	const availabilityQuery = `
CREATE TABLE IF NOT EXISTS cluster_availability_observations (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    status VARCHAR(32) NOT NULL,
    details VARCHAR(500) NULL,
    consecutive_failures INT NOT NULL DEFAULT 0,
    observed_at DATETIME(3) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_cluster_availability_history (observed_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`
	if _, err := db.ExecContext(ctx, availabilityQuery); err != nil {
		return fmt.Errorf("create cluster_availability_observations table: %w", err)
	}
	return nil
}
