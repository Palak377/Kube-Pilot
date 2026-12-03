package services

import (
	"testing"
	"time"

	"github.com/Palak377/Kube-Pilot/internal/diagnostics"
)

func TestCorrelateIncidentFindsNearbyRebootEvent(t *testing.T) {
	restartAt := time.Date(2026, 12, 3, 4, 9, 51, 0, time.UTC)
	finished := restartAt
	restarts := []RestartObservation{{PodName: "demo", ContainerName: "app", RestartCount: 2, NewlyObservedRestarts: 1, FinishedAt: &finished}}
	events := []diagnostics.NodeEvent{{Reason: "Rebooted", Timestamp: restartAt.Add(14 * time.Second).Format(time.RFC3339)}}
	got := CorrelateIncident(restarts, nil, nil, events, 10*time.Minute)
	if len(got) != 1 {
		t.Fatalf("want 1 correlation, got %d", len(got))
	}
	if got[0].Strength != "strong temporal signal" {
		t.Fatalf("unexpected strength: %s", got[0].Strength)
	}
}

func TestCorrelateIncidentIgnoresOutsideWindow(t *testing.T) {
	restartAt := time.Now().UTC()
	finished := restartAt
	restarts := []RestartObservation{{PodName: "demo", ContainerName: "app", RestartCount: 2, NewlyObservedRestarts: 1, FinishedAt: &finished}}
	events := []diagnostics.NodeEvent{{Reason: "Rebooted", Timestamp: restartAt.Add(11 * time.Minute).Format(time.RFC3339)}}
	got := CorrelateIncident(restarts, nil, nil, events, 10*time.Minute)
	if len(got) != 0 {
		t.Fatalf("want no correlations, got %d", len(got))
	}
}
