package services

import (
	"fmt"
	"sort"
	"time"

	"github.com/Palak377/Kube-Pilot/internal/diagnostics"
)

// IncidentCorrelation describes temporal relationships, not proven causation.
type IncidentCorrelation struct {
	PodName       string        `json:"pod_name"`
	ContainerName string        `json:"container_name"`
	RestartCount  int32         `json:"restart_count"`
	RestartAt     time.Time     `json:"restart_at"`
	Signal        string        `json:"signal"`
	SignalAt      time.Time     `json:"signal_at"`
	Difference    time.Duration `json:"difference"`
	Strength      string        `json:"strength"`
	Explanation   string        `json:"explanation"`
}

// CorrelateIncident matches a container's latest termination to node reboot
// events, persisted boot-ID detections, and API availability transitions.
// Event timestamps are preferred; boot-ID observations are detection times only.
func CorrelateIncident(
	restarts []RestartObservation,
	boots []NodeBootObservation,
	availability []ClusterAvailabilityObservation,
	nodeEvents []diagnostics.NodeEvent,
	window time.Duration,
) []IncidentCorrelation {
	if window <= 0 {
		window = 10 * time.Minute
	}
	var results []IncidentCorrelation

	for _, restart := range restarts {
		restartAt := restart.ObservedAt
		if restart.FinishedAt != nil && !restart.FinishedAt.IsZero() {
			restartAt = *restart.FinishedAt
		}
		if restartAt.IsZero() || restart.NewlyObservedRestarts == 0 {
			continue
		}

		add := func(signal string, at time.Time, strength, explanation string) {
			if at.IsZero() {
				return
			}
			diff := at.Sub(restartAt)
			if diff < 0 {
				diff = -diff
			}
			if diff > window {
				return
			}
			results = append(results, IncidentCorrelation{
				PodName: restart.PodName, ContainerName: restart.ContainerName,
				RestartCount: restart.RestartCount, RestartAt: restartAt,
				Signal: signal, SignalAt: at, Difference: diff,
				Strength: strength, Explanation: explanation,
			})
		}

		for _, event := range nodeEvents {
			if event.Reason != "Rebooted" && event.Reason != "Starting" && event.Reason != "RegisteredNode" {
				continue
			}
			at, err := time.Parse(time.RFC3339Nano, event.Timestamp)
			if err != nil {
				continue
			}
			strength := "supporting"
			if event.Reason == "Rebooted" {
				strength = "strong temporal signal"
			}
			add("node_event:"+event.Reason, at, strength, "Kubernetes node event occurred near the container termination; timing alone does not prove causation.")
		}
		for _, boot := range boots {
			if restart.NodeName != "" && boot.NodeName != restart.NodeName {
				continue
			}
			add("node_boot_id_detected", boot.ObservedAt, "weak temporal signal", "KubePilot detected a node boot ID at this time; this is not the actual boot timestamp.")
		}
		for _, item := range availability {
			add("cluster_api_"+item.Status, item.ObservedAt, "supporting", "KubePilot observed a Kubernetes API availability transition near the container termination.")
		}
	}

	sort.Slice(results, func(i, j int) bool { return results[i].Difference < results[j].Difference })
	return results
}

func FormatIncidentCorrelations(items []IncidentCorrelation) string {
	if len(items) == 0 {
		return "No persisted restart observation was temporally correlated with infrastructure signals inside the configured window. This does not rule out a relationship; observation gaps and detection-time limitations apply."
	}
	out := "TEMPORAL INCIDENT CORRELATIONS (not proof of causation):\n"
	for _, item := range items {
		out += fmt.Sprintf("Pod=%s Container=%s RestartCount=%d RestartAt=%s Signal=%s SignalAt=%s Difference=%s Strength=%s. %s\n",
			item.PodName, item.ContainerName, item.RestartCount,
			item.RestartAt.Format(time.RFC3339), item.Signal,
			item.SignalAt.Format(time.RFC3339), item.Difference.Round(time.Second),
			item.Strength, item.Explanation)
	}
	return out
}
