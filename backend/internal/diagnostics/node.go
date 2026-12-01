package diagnostics

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// NodeEvent contains a node event and its timestamp.
type NodeEvent struct {
	Type      string `json:"type"`
	Reason    string `json:"reason"`
	Message   string `json:"message"`
	Count     int32  `json:"count"`
	Timestamp string `json:"timestamp"`
}

// NodeDiagnosticReport contains information collected while diagnosing a node.
type NodeDiagnosticReport struct {
	NodeName          string            `json:"node_name"`
	Status            string            `json:"status"`
	KubernetesVersion string            `json:"kubernetes_version"`
	OperatingSystem   string            `json:"operating_system"`
	Architecture      string            `json:"architecture"`
	Conditions        []string          `json:"conditions"`
	Capacity          map[string]string `json:"capacity"`
	Allocatable       map[string]string `json:"allocatable"`
	Taints            []string          `json:"taints"`
	Events            []NodeEvent       `json:"events"`
	Healthy           bool              `json:"healthy"`
	Issues            []string          `json:"issues"`
	Summary           string            `json:"summary"`
}

// getEventTimestamp returns the best available timestamp for a Kubernetes event.
func getEventTimestamp(event corev1.Event) string {
	if !event.EventTime.IsZero() {
		return event.EventTime.Time.Format(time.RFC3339)
	}

	if !event.LastTimestamp.IsZero() {
		return event.LastTimestamp.Time.Format(time.RFC3339)
	}

	if !event.FirstTimestamp.IsZero() {
		return event.FirstTimestamp.Time.Format(time.RFC3339)
	}

	if !event.CreationTimestamp.IsZero() {
		return event.CreationTimestamp.Time.Format(time.RFC3339)
	}

	return "unavailable"
}

// DiagnoseNode collects node health, resource, taint, and event information.
func DiagnoseNode(
	ctx context.Context,
	clientset kubernetes.Interface,
	nodeName string,
) (NodeDiagnosticReport, error) {

	if nodeName == "" {
		return NodeDiagnosticReport{}, fmt.Errorf("node name is required")
	}

	node, err := clientset.CoreV1().Nodes().Get(
		ctx,
		nodeName,
		metav1.GetOptions{},
	)
	if err != nil {
		return NodeDiagnosticReport{}, fmt.Errorf(
			"failed to get node %s: %w",
			nodeName,
			err,
		)
	}

	report := NodeDiagnosticReport{
		NodeName:    node.Name,
		Status:      "Unknown",
		Healthy:     true,
		Conditions:  []string{},
		Capacity:    map[string]string{},
		Allocatable: map[string]string{},
		Taints:      []string{},
		Events:      []NodeEvent{},
		Issues:      []string{},
	}

	// Collect Kubernetes and operating system information.
	report.KubernetesVersion = node.Status.NodeInfo.KubeletVersion
	report.OperatingSystem = node.Status.NodeInfo.OperatingSystem
	report.Architecture = node.Status.NodeInfo.Architecture

	// Collect node conditions.
	for _, condition := range node.Status.Conditions {
		report.Conditions = append(
			report.Conditions,
			fmt.Sprintf(
				"%s: %s - %s",
				condition.Type,
				condition.Status,
				condition.Message,
			),
		)

		switch condition.Type {
		case corev1.NodeReady:
			if condition.Status == corev1.ConditionTrue {
				report.Status = "Ready"
			} else {
				report.Status = "NotReady"
				report.Healthy = false
				report.Issues = append(
					report.Issues,
					"Node is not Ready: "+condition.Message,
				)
			}

		case corev1.NodeMemoryPressure,
			corev1.NodeDiskPressure,
			corev1.NodePIDPressure:

			if condition.Status == corev1.ConditionTrue {
				report.Healthy = false
				report.Issues = append(
					report.Issues,
					fmt.Sprintf(
						"%s is active: %s",
						condition.Type,
						condition.Message,
					),
				)
			}
		}
	}

	// Collect total node capacity.
	for name, quantity := range node.Status.Capacity {
		report.Capacity[string(name)] = quantity.String()
	}

	// Collect resources available for scheduling.
	for name, quantity := range node.Status.Allocatable {
		report.Allocatable[string(name)] = quantity.String()
	}

	// Collect node taints.
	for _, taint := range node.Spec.Taints {
		report.Taints = append(
			report.Taints,
			fmt.Sprintf(
				"%s=%s:%s",
				taint.Key,
				taint.Value,
				taint.Effect,
			),
		)
	}

	// Retrieve cluster-wide events associated with this node.
	events, err := clientset.CoreV1().Events("").List(
		ctx,
		metav1.ListOptions{},
	)
	if err != nil {
		return NodeDiagnosticReport{}, fmt.Errorf(
			"failed to retrieve node events: %w",
			err,
		)
	}

	for _, event := range events.Items {
		if event.InvolvedObject.Kind != "Node" ||
			event.InvolvedObject.Name != node.Name {
			continue
		}

		// Keep historical events for investigation.
		// Warning events do not automatically mean the node is currently unhealthy.
		report.Events = append(
			report.Events,
			NodeEvent{
				Type:      event.Type,
				Reason:    event.Reason,
				Message:   event.Message,
				Count:     event.Count,
				Timestamp: getEventTimestamp(event),
			},
		)
	}

	// Generate a summary based on current node conditions.
	if report.Healthy {
		report.Summary = "Node appears healthy. No active node health problems were detected."
	} else {
		report.Summary = fmt.Sprintf(
			"Node has %d current health issue(s). Review its conditions and resource information.",
			len(report.Issues),
		)
	}

	return report, nil
}
