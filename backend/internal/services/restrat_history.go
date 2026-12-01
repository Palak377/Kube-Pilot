package services

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
)

// RestartHistoryStore is the persistence contract used by the collector and diagnosis service.
type RestartHistoryStore interface {
	RecordObservation(context.Context, RestartObservation) error
	GetHistory(context.Context, string, string, string, int) ([]RestartObservation, error)
	LatestRestartCount(context.Context, string, string) (int32, bool, error)
}

type RestartHistory struct{ DB *sql.DB }

type RestartObservation struct {
	Namespace             string     `json:"namespace"`
	PodName               string     `json:"pod_name"`
	PodUID                string     `json:"pod_uid"`
	ContainerName         string     `json:"container_name"`
	RestartCount          int32      `json:"restart_count"`
	NewlyObservedRestarts int32      `json:"newly_observed_restarts"`
	ExitCode              *int32     `json:"exit_code,omitempty"`
	TerminationReason     string     `json:"termination_reason,omitempty"`
	TerminationMessage    string     `json:"termination_message,omitempty"`
	StartedAt             *time.Time `json:"started_at,omitempty"`
	FinishedAt            *time.Time `json:"finished_at,omitempty"`
	NodeName              string     `json:"node_name,omitempty"`
	ObservedAt            time.Time  `json:"observed_at"`
}

func NewRestartHistory(db *sql.DB) *RestartHistory { return &RestartHistory{DB: db} }

func (h *RestartHistory) RecordObservation(ctx context.Context, item RestartObservation) error {
	if h == nil || h.DB == nil {
		return fmt.Errorf("restart history database is not initialized")
	}
	if item.PodUID == "" || item.ContainerName == "" {
		return fmt.Errorf("pod UID and container name are required")
	}
	if item.ObservedAt.IsZero() {
		item.ObservedAt = time.Now().UTC()
	}
	const q = `INSERT INTO pod_restart_observations
(namespace,pod_name,pod_uid,container_name,restart_count,newly_observed_restarts,exit_code,termination_reason,termination_message,started_at,finished_at,node_name,observed_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)
ON DUPLICATE KEY UPDATE observed_at=VALUES(observed_at), newly_observed_restarts=GREATEST(newly_observed_restarts,VALUES(newly_observed_restarts)), exit_code=VALUES(exit_code), termination_reason=VALUES(termination_reason), termination_message=VALUES(termination_message), started_at=VALUES(started_at), finished_at=VALUES(finished_at), node_name=VALUES(node_name)`
	_, err := h.DB.ExecContext(ctx, q, item.Namespace, item.PodName, item.PodUID, item.ContainerName, item.RestartCount, item.NewlyObservedRestarts, item.ExitCode, item.TerminationReason, item.TerminationMessage, item.StartedAt, item.FinishedAt, item.NodeName, item.ObservedAt.UTC())
	if err != nil {
		return fmt.Errorf("record restart observation: %w", err)
	}
	return nil
}

func (h *RestartHistory) LatestRestartCount(ctx context.Context, podUID, container string) (int32, bool, error) {
	var count sql.NullInt64
	err := h.DB.QueryRowContext(ctx, `SELECT MAX(restart_count) FROM pod_restart_observations WHERE pod_uid=? AND container_name=?`, podUID, container).Scan(&count)
	if err != nil {
		return 0, false, fmt.Errorf("read latest restart count: %w", err)
	}
	if !count.Valid {
		return 0, false, nil
	}
	return int32(count.Int64), true, nil
}

func (h *RestartHistory) GetHistory(ctx context.Context, namespace, podName, podUID string, limit int) ([]RestartObservation, error) {
	if h == nil || h.DB == nil {
		return nil, fmt.Errorf("restart history database is not initialized")
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	q := `SELECT namespace,pod_name,pod_uid,container_name,restart_count,newly_observed_restarts,exit_code,termination_reason,termination_message,started_at,finished_at,node_name,observed_at FROM pod_restart_observations WHERE namespace=? AND pod_name=?`
	args := []any{namespace, podName}
	if podUID != "" {
		q += ` AND pod_uid=?`
		args = append(args, podUID)
	}
	q += ` ORDER BY observed_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := h.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query restart history: %w", err)
	}
	defer rows.Close()
	items := make([]RestartObservation, 0)
	for rows.Next() {
		var x RestartObservation
		var exit sql.NullInt64
		var started, finished sql.NullTime
		if err := rows.Scan(&x.Namespace, &x.PodName, &x.PodUID, &x.ContainerName, &x.RestartCount, &x.NewlyObservedRestarts, &exit, &x.TerminationReason, &x.TerminationMessage, &started, &finished, &x.NodeName, &x.ObservedAt); err != nil {
			return nil, err
		}
		if exit.Valid {
			v := int32(exit.Int64)
			x.ExitCode = &v
		}
		if started.Valid {
			v := started.Time
			x.StartedAt = &v
		}
		if finished.Valid {
			v := finished.Time
			x.FinishedAt = &v
		}
		items = append(items, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func observationFromContainer(pod *corev1.Pod, status corev1.ContainerStatus, delta int32, observed time.Time) RestartObservation {
	x := RestartObservation{Namespace: pod.Namespace, PodName: pod.Name, PodUID: string(pod.UID), ContainerName: status.Name, RestartCount: status.RestartCount, NewlyObservedRestarts: delta, NodeName: pod.Spec.NodeName, ObservedAt: observed}
	if term := status.LastTerminationState.Terminated; term != nil {
		v := term.ExitCode
		x.ExitCode = &v
		x.TerminationReason = term.Reason
		x.TerminationMessage = term.Message
		if !term.StartedAt.IsZero() {
			v := term.StartedAt.Time
			x.StartedAt = &v
		}
		if !term.FinishedAt.IsZero() {
			v := term.FinishedAt.Time
			x.FinishedAt = &v
		}
	}
	return x
}
