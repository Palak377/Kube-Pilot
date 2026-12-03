package services

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

const defaultInfrastructurePollInterval = 15 * time.Second
const apiFailureThreshold = 3

type NodeBootObservation struct {
	ID             uint64    `json:"id"`
	NodeName       string    `json:"node_name"`
	BootID         string    `json:"boot_id"`
	KubeletVersion string    `json:"kubelet_version"`
	ObservedAt     time.Time `json:"observed_at"`
}

type ClusterAvailabilityObservation struct {
	ID                  uint64    `json:"id"`
	Status              string    `json:"status"`
	Details             string    `json:"details,omitempty"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	ObservedAt          time.Time `json:"observed_at"`
}

type InfrastructureHistoryStore interface {
	RecordNodeBoot(context.Context, NodeBootObservation) error
	LatestNodeBootID(context.Context, string) (string, bool, error)
	RecordClusterAvailability(context.Context, ClusterAvailabilityObservation) error
	LatestClusterAvailability(context.Context) (string, bool, error)
	GetNodeBootHistory(context.Context, string, int) ([]NodeBootObservation, error)
	GetClusterAvailabilityHistory(context.Context, int) ([]ClusterAvailabilityObservation, error)
}

type InfrastructureHistory struct{ DB *sql.DB }

func NewInfrastructureHistory(db *sql.DB) *InfrastructureHistory {
	return &InfrastructureHistory{DB: db}
}

func (s *InfrastructureHistory) RecordNodeBoot(ctx context.Context, item NodeBootObservation) error {
	_, err := s.DB.ExecContext(ctx, `INSERT IGNORE INTO node_boot_observations
		(node_name, boot_id, kubelet_version, observed_at) VALUES (?, ?, ?, ?)`,
		item.NodeName, item.BootID, item.KubeletVersion, item.ObservedAt.UTC())
	if err != nil {
		return fmt.Errorf("record node boot: %w", err)
	}
	return nil
}

func (s *InfrastructureHistory) LatestNodeBootID(ctx context.Context, nodeName string) (string, bool, error) {
	var bootID string
	err := s.DB.QueryRowContext(ctx, `SELECT boot_id FROM node_boot_observations WHERE node_name=? ORDER BY observed_at DESC, id DESC LIMIT 1`, nodeName).Scan(&bootID)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return bootID, true, nil
}

func (s *InfrastructureHistory) RecordClusterAvailability(ctx context.Context, item ClusterAvailabilityObservation) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO cluster_availability_observations
		(status, details, consecutive_failures, observed_at) VALUES (?, ?, ?, ?)`,
		item.Status, item.Details, item.ConsecutiveFailures, item.ObservedAt.UTC())
	if err != nil {
		return fmt.Errorf("record cluster availability: %w", err)
	}
	return nil
}

func (s *InfrastructureHistory) LatestClusterAvailability(ctx context.Context) (string, bool, error) {
	var status string
	err := s.DB.QueryRowContext(ctx, `SELECT status FROM cluster_availability_observations ORDER BY observed_at DESC, id DESC LIMIT 1`).Scan(&status)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return status, true, nil
}

func (s *InfrastructureHistory) GetNodeBootHistory(ctx context.Context, nodeName string, limit int) ([]NodeBootObservation, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	query := `SELECT id, node_name, boot_id, kubelet_version, observed_at FROM node_boot_observations`
	args := []any{}
	if nodeName != "" {
		query += ` WHERE node_name=?`
		args = append(args, nodeName)
	}
	query += ` ORDER BY observed_at DESC, id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []NodeBootObservation{}
	for rows.Next() {
		var x NodeBootObservation
		if err := rows.Scan(&x.ID, &x.NodeName, &x.BootID, &x.KubeletVersion, &x.ObservedAt); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}

func (s *InfrastructureHistory) GetClusterAvailabilityHistory(ctx context.Context, limit int) ([]ClusterAvailabilityObservation, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id, status, details, consecutive_failures, observed_at FROM cluster_availability_observations ORDER BY observed_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ClusterAvailabilityObservation{}
	for rows.Next() {
		var x ClusterAvailabilityObservation
		if err := rows.Scan(&x.ID, &x.Status, &x.Details, &x.ConsecutiveFailures, &x.ObservedAt); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}

// StartInfrastructureCollector records only observations made while KubePilot is running.
func StartInfrastructureCollector(ctx context.Context, client kubernetes.Interface, store InfrastructureHistoryStore, interval time.Duration) {
	if interval <= 0 {
		interval = defaultInfrastructurePollInterval
	}
	failures := 0
	lastAvailability := ""
	if status, exists, err := store.LatestClusterAvailability(ctx); err != nil {
		log.Printf("infrastructure history state lookup failed: %v", err)
	} else if exists {
		lastAvailability = status
	}

	collect := func() {
		now := time.Now().UTC()
		nodes, err := client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
		if err != nil {
			failures++
			if failures >= apiFailureThreshold && lastAvailability != "unavailable" {
				item := ClusterAvailabilityObservation{Status: "unavailable", Details: safeAPIError(err), ConsecutiveFailures: failures, ObservedAt: now}
				if writeErr := store.RecordClusterAvailability(ctx, item); writeErr != nil {
					log.Printf("record API unavailable: %v", writeErr)
				} else {
					lastAvailability = "unavailable"
				}
			}
			log.Printf("infrastructure poll failed (%d consecutive): %v", failures, err)
			return
		}

		failures = 0
		if lastAvailability != "available" {
			item := ClusterAvailabilityObservation{Status: "available", Details: "Kubernetes API responded to node-list request", ObservedAt: now}
			if writeErr := store.RecordClusterAvailability(ctx, item); writeErr != nil {
				log.Printf("record API available: %v", writeErr)
			} else {
				lastAvailability = "available"
			}
		}

		for i := range nodes.Items {
			node := &nodes.Items[i]
			bootID := node.Status.NodeInfo.BootID
			if node.Name == "" || bootID == "" {
				continue
			}
			previous, exists, lookupErr := store.LatestNodeBootID(ctx, node.Name)
			if lookupErr != nil {
				log.Printf("node boot history lookup failed for %s: %v", node.Name, lookupErr)
				continue
			}
			if exists && previous == bootID {
				continue
			}
			item := NodeBootObservation{NodeName: node.Name, BootID: bootID, KubeletVersion: node.Status.NodeInfo.KubeletVersion, ObservedAt: now}
			if writeErr := store.RecordNodeBoot(ctx, item); writeErr != nil {
				log.Printf("record node boot for %s: %v", node.Name, writeErr)
			}
		}
	}

	collect()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			collect()
		}
	}
}

func safeAPIError(err error) string {
	if err == nil {
		return ""
	}
	// Keep only a short operational error; never include request headers or credentials.
	message := err.Error()
	if len(message) > 500 {
		message = message[:500]
	}
	return message
}
