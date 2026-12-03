package mcp

import (
	"context"
	"fmt"
	"io"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
	"log"
	"time"

	"github.com/Palak377/Kube-Pilot/internal/ai"
	"github.com/Palak377/Kube-Pilot/internal/diagnostics"
	"github.com/Palak377/Kube-Pilot/internal/services"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// Input received from the MCP client.
type ListPodsInput struct {
	Namespace string `json:"namespace" jsonschema_description:"Kubernetes namespace. Leave empty to list pods from all namespaces."`
}

// Input for retrieving pod logs.
type GetPodLogsInput struct {
	PodName   string `json:"pod_name" jsonschema_description:"Name of the Kubernetes pod."`
	Namespace string `json:"namespace" jsonschema_description:"Namespace where the pod exists."`
	Container string `json:"container,omitempty" jsonschema_description:"Optional container name if the pod has multiple containers."`
}

// Information returned about each pod.
type PodInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	Node      string `json:"node"`
	IP        string `json:"ip"`
}

// Output returned by get_pod_logs.
type PodLogsOutput struct {
	PodName   string `json:"pod_name"`
	Namespace string `json:"namespace"`
	Container string `json:"container,omitempty"`
	Logs      string `json:"logs"`
}

// Input for describing a Kubernetes pod.
type DescribePodInput struct {
	PodName   string `json:"pod_name" jsonschema_description:"Name of the Kubernetes pod."`
	Namespace string `json:"namespace" jsonschema_description:"Namespace where the pod exists."`
}

// Details about an individual container.
type ContainerDetail struct {
	Name         string `json:"name"`
	Image        string `json:"image"`
	Ready        bool   `json:"ready"`
	RestartCount int32  `json:"restart_count"`
	State        string `json:"state"`
	Reason       string `json:"reason,omitempty"`
	Message      string `json:"message,omitempty"`
}

// Detailed information about a Kubernetes pod.
type DescribePodOutput struct {
	Name       string            `json:"name"`
	Namespace  string            `json:"namespace"`
	Phase      string            `json:"phase"`
	Node       string            `json:"node"`
	IP         string            `json:"ip"`
	Conditions []string          `json:"conditions"`
	Containers []ContainerDetail `json:"containers"`
}

type GetClusterEventsInput struct {
	Namespace string `json:"namespace,omitempty" jsonschema_description:"Namespace to filter events. Leave empty to retrieve events from all namespaces."`
	PodName   string `json:"pod_name,omitempty" jsonschema_description:"Optional pod name to filter events for a specific pod."`
}

type KubernetesEvent struct {
	Type          string `json:"type"`
	Reason        string `json:"reason"`
	Message       string `json:"message"`
	Namespace     string `json:"namespace"`
	ObjectName    string `json:"object_name"`
	ObjectKind    string `json:"object_kind"`
	Count         int32  `json:"count"`
	LastTimestamp string `json:"last_timestamp,omitempty"`
}

type DiagnosePodInput struct {
	PodName   string `json:"pod_name" jsonschema_description:"Name of the pod to diagnose."`
	Namespace string `json:"namespace" jsonschema_description:"Kubernetes namespace of the pod."`
}

type GetPreviousPodLogsInput struct {
	PodName   string `json:"pod_name" jsonschema_description:"Name of the Kubernetes pod."`
	Namespace string `json:"namespace" jsonschema_description:"Namespace where the pod exists."`
	Container string `json:"container,omitempty" jsonschema_description:"Optional container name."`
}
type DiagnoseDeploymentInput struct {
	DeploymentName string `json:"deployment_name" jsonschema_description:"Name of the Kubernetes deployment."`
	Namespace      string `json:"namespace" jsonschema_description:"Namespace where the deployment exists."`
}
type AnalyzePodInput struct {
	PodName   string `json:"pod_name" jsonschema_description:"Name of the Kubernetes pod to analyze."`
	Namespace string `json:"namespace" jsonschema_description:"Namespace where the pod exists."`
}

// RegisterTools registers Kubernetes tools with the MCP server.
func RegisterTools(
	server *sdk.Server,
	clientset *kubernetes.Clientset,
	gemini *ai.GeminiClient,
	history services.RestartHistoryStore,
	infrastructureHistory services.InfrastructureHistoryStore,
) {

	// TOOL 1: LIST PODS
	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "list_pods",
			Description: "List Kubernetes pods. Optionally filter by namespace.",
		},
		func(ctx context.Context, req *sdk.CallToolRequest, input ListPodsInput) (*sdk.CallToolResult, []PodInfo, error) {

			log.Printf("MCP list_pods called. Namespace: %q", input.Namespace)

			pods, err := clientset.CoreV1().Pods(input.Namespace).List(
				ctx,
				metav1.ListOptions{},
			)

			if err != nil {
				log.Printf("Kubernetes API error: %v", err)
				return nil, nil, err
			}

			log.Printf("Kubernetes returned %d pods", len(pods.Items))

			result := make([]PodInfo, 0, len(pods.Items))

			for _, pod := range pods.Items {
				log.Printf("Found pod: %s/%s", pod.Namespace, pod.Name)

				result = append(result, PodInfo{
					Name:      pod.Name,
					Namespace: pod.Namespace,
					Status:    string(pod.Status.Phase),
					Node:      pod.Spec.NodeName,
					IP:        pod.Status.PodIP,
				})
			}

			return nil, result, nil
		},
	)

	// TOOL 2: GET POD LOGS
	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "get_pod_logs",
			Description: "Retrieve logs from a Kubernetes pod container for troubleshooting.",
		},
		func(ctx context.Context, req *sdk.CallToolRequest, input GetPodLogsInput) (*sdk.CallToolResult, PodLogsOutput, error) {

			log.Printf(
				"MCP get_pod_logs called. Pod: %s, Namespace: %s",
				input.PodName,
				input.Namespace,
			)

			if input.PodName == "" || input.Namespace == "" {
				return nil, PodLogsOutput{},
					fmt.Errorf("pod_name and namespace are required")
			}

			// Check that the pod exists.
			_, err := clientset.CoreV1().Pods(input.Namespace).Get(
				ctx,
				input.PodName,
				metav1.GetOptions{},
			)

			if err != nil {
				log.Printf("Failed to find pod: %v", err)
				return nil, PodLogsOutput{}, err
			}

			// Prepare the log request.
			logOptions := &corev1.PodLogOptions{
				Container: input.Container,
				TailLines: ptr.To[int64](100),
			}

			// Retrieve the pod logs.
			logRequest := clientset.CoreV1().
				Pods(input.Namespace).
				GetLogs(input.PodName, logOptions)

			stream, err := logRequest.Stream(ctx)
			if err != nil {
				log.Printf("Failed to retrieve logs: %v", err)
				return nil, PodLogsOutput{}, err
			}
			defer stream.Close()

			logBytes, err := io.ReadAll(io.LimitReader(stream, 1<<20))
			if err != nil {
				return nil, PodLogsOutput{}, err
			}

			logs := services.SanitizeLogs(string(logBytes))

			log.Printf("Successfully retrieved logs for pod %s", input.PodName)

			return nil, PodLogsOutput{
				PodName:   input.PodName,
				Namespace: input.Namespace,
				Container: input.Container,
				Logs:      logs,
			}, nil
		},
	)

	// TOOL 3: DESCRIBE POD
	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "describe_pod",
			Description: "Get detailed Kubernetes pod information including conditions, container states, restart counts, and failure reasons.",
		},
		func(ctx context.Context, req *sdk.CallToolRequest, input DescribePodInput) (*sdk.CallToolResult, DescribePodOutput, error) {

			log.Printf(
				"MCP describe_pod called. Pod: %s, Namespace: %s",
				input.PodName,
				input.Namespace,
			)

			if input.PodName == "" || input.Namespace == "" {
				return nil, DescribePodOutput{},
					fmt.Errorf("pod_name and namespace are required")
			}

			// Retrieve the pod from Kubernetes.
			pod, err := clientset.CoreV1().Pods(input.Namespace).Get(
				ctx,
				input.PodName,
				metav1.GetOptions{},
			)

			if err != nil {
				log.Printf("Failed to describe pod: %v", err)
				return nil, DescribePodOutput{}, err
			}

			// Collect pod conditions.
			conditions := make([]string, 0, len(pod.Status.Conditions))

			for _, condition := range pod.Status.Conditions {
				conditions = append(
					conditions,
					fmt.Sprintf("%s: %s - %s",
						condition.Type,
						condition.Status,
						condition.Message,
					),
				)
			}

			// Collect container details.
			containers := make([]ContainerDetail, 0, len(pod.Spec.Containers))

			for _, container := range pod.Spec.Containers {

				detail := ContainerDetail{
					Name:  container.Name,
					Image: container.Image,
				}

				// Find the runtime status for this container.
				for _, status := range pod.Status.ContainerStatuses {

					if status.Name != container.Name {
						continue
					}

					detail.Ready = status.Ready
					detail.RestartCount = status.RestartCount

					switch {
					case status.State.Waiting != nil:
						detail.State = "Waiting"
						detail.Reason = status.State.Waiting.Reason
						detail.Message = status.State.Waiting.Message

					case status.State.Running != nil:
						detail.State = "Running"

					case status.State.Terminated != nil:
						detail.State = "Terminated"
						detail.Reason = status.State.Terminated.Reason
						detail.Message = status.State.Terminated.Message

					default:
						detail.State = "Unknown"
					}

					break
				}

				containers = append(containers, detail)
			}

			// Prepare the final output.
			result := DescribePodOutput{
				Name:       pod.Name,
				Namespace:  pod.Namespace,
				Phase:      string(pod.Status.Phase),
				Node:       pod.Spec.NodeName,
				IP:         pod.Status.PodIP,
				Conditions: conditions,
				Containers: containers,
			}

			log.Printf("Successfully described pod: %s", pod.Name)

			return nil, result, nil
		},
	)

	// TOOL 4: GET CLUSTER EVENTS
	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "get_cluster_events",
			Description: "Retrieve Kubernetes events from a namespace or the entire cluster. Optionally filter by pod name.",
		},
		func(ctx context.Context, req *sdk.CallToolRequest, input GetClusterEventsInput) (*sdk.CallToolResult, []KubernetesEvent, error) {

			log.Printf(
				"MCP get_cluster_events called. Namespace: %q, Pod: %q",
				input.Namespace,
				input.PodName,
			)

			// Retrieve events from the requested namespace.
			events, err := clientset.CoreV1().Events(input.Namespace).List(
				ctx,
				metav1.ListOptions{},
			)

			if err != nil {
				log.Printf("Failed to retrieve events: %v", err)
				return nil, nil, err
			}

			result := make([]KubernetesEvent, 0, len(events.Items))

			for _, event := range events.Items {

				// Filter by pod name if provided.
				if input.PodName != "" &&
					(event.InvolvedObject.Kind != "Pod" ||
						event.InvolvedObject.Name != input.PodName) {
					continue
				}

				result = append(result, KubernetesEvent{
					Type:          event.Type,
					Reason:        event.Reason,
					Message:       event.Message,
					Namespace:     event.Namespace,
					ObjectName:    event.InvolvedObject.Name,
					ObjectKind:    event.InvolvedObject.Kind,
					Count:         event.Count,
					LastTimestamp: event.LastTimestamp.Format(time.RFC3339),
				})
			}

			log.Printf("Retrieved %d Kubernetes events", len(result))

			return nil, result, nil
		},
	)

	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "diagnose_pod",
			Description: "Diagnose a Kubernetes pod by checking its phase, container states, restart counts, conditions, and warning events.",
		},
		func(
			ctx context.Context,
			req *sdk.CallToolRequest,
			input DiagnosePodInput,
		) (*sdk.CallToolResult, diagnostics.DiagnosticReport, error) {

			report, err := diagnostics.DiagnosePod(
				ctx,
				clientset,
				input.Namespace,
				input.PodName,
			)

			if err != nil {
				return nil, diagnostics.DiagnosticReport{}, err
			}

			return nil, report, nil
		},
	)
	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "get_previous_pod_logs",
			Description: "Retrieve logs from the previous terminated instance of a Kubernetes container. Useful for investigating container crashes and restarts.",
		},
		func(
			ctx context.Context,
			req *sdk.CallToolRequest,
			input GetPreviousPodLogsInput,
		) (*sdk.CallToolResult, PodLogsOutput, error) {

			if input.PodName == "" || input.Namespace == "" {
				return nil, PodLogsOutput{},
					fmt.Errorf("pod_name and namespace are required")
			}

			if input.Container == "" {
				return nil, PodLogsOutput{},
					fmt.Errorf("container name is required")
			}

			pod, err := clientset.CoreV1().Pods(input.Namespace).Get(ctx, input.PodName, metav1.GetOptions{})
			if err != nil {
				return nil, PodLogsOutput{}, fmt.Errorf("failed to get pod: %w", err)
			}
			containerFound := false
			for _, container := range pod.Spec.Containers {
				if container.Name == input.Container {
					containerFound = true
					break
				}
			}
			if !containerFound {
				return nil, PodLogsOutput{}, fmt.Errorf("container %q was not found in pod %q", input.Container, input.PodName)
			}

			logOptions := &corev1.PodLogOptions{
				Container: input.Container,
				Previous:  true,
				TailLines: ptr.To[int64](100),
			}

			stream, err := clientset.CoreV1().
				Pods(input.Namespace).
				GetLogs(input.PodName, logOptions).
				Stream(ctx)

			if err != nil {
				return nil, PodLogsOutput{}, fmt.Errorf(
					"failed to retrieve previous container logs: %w", err,
				)
			}
			defer stream.Close()

			logBytes, err := io.ReadAll(io.LimitReader(stream, 1<<20))
			if err != nil {
				return nil, PodLogsOutput{}, err
			}

			return nil, PodLogsOutput{
				PodName:   input.PodName,
				Namespace: input.Namespace,
				Container: input.Container,
				Logs:      services.SanitizeLogs(string(logBytes)),
			}, nil
		},
	)
	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "diagnose_deployment",
			Description: "Diagnose a Kubernetes deployment by checking replica availability, rollout status, managed pods, readiness, and container restarts.",
		},
		func(
			ctx context.Context,
			req *sdk.CallToolRequest,
			input DiagnoseDeploymentInput,
		) (*sdk.CallToolResult, diagnostics.DeploymentReport, error) {

			report, err := diagnostics.DiagnoseDeployment(
				ctx,
				clientset,
				input.Namespace,
				input.DeploymentName,
			)

			if err != nil {
				return nil, diagnostics.DeploymentReport{}, err
			}

			return nil, report, nil
		},
	)

	// TOOL 8: AI-POWERED POD ANALYSIS
	sdk.AddTool(
		server,
		&sdk.Tool{
			Name:        "analyze_pod",
			Description: "Analyze a Kubernetes pod using diagnostic information, current and previous container logs, Kubernetes events, and Gemini AI. Returns possible root causes and troubleshooting recommendations.",
		},
		func(
			ctx context.Context,
			req *sdk.CallToolRequest,
			input AnalyzePodInput,
		) (*sdk.CallToolResult, string, error) {

			if input.PodName == "" || input.Namespace == "" {
				return nil, "", fmt.Errorf(
					"pod_name and namespace are required",
				)
			}

			if gemini == nil {
				return nil, "", fmt.Errorf(
					"Gemini AI client is not initialized",
				)
			}

			log.Printf(
				"MCP analyze_pod called. Pod: %s, Namespace: %s",
				input.PodName,
				input.Namespace,
			)

			result, err := services.AnalyzePod(
				ctx,
				clientset,
				gemini,
				input.Namespace,
				input.PodName,
				history,
				infrastructureHistory,
			)

			if err != nil {
				return nil, "", err
			}

			return nil, result, nil
		},
	)

	// TOOL 10: GET PERSISTED RESTART HISTORY
	type GetRestartHistoryInput struct {
		PodName   string `json:"pod_name" jsonschema_description:"Kubernetes pod name."`
		Namespace string `json:"namespace" jsonschema_description:"Kubernetes namespace."`
		Limit     int    `json:"limit,omitempty" jsonschema_description:"Maximum number of observations (1-500; defaults to 100)."`
	}
	sdk.AddTool(server, &sdk.Tool{
		Name:        "get_restart_history",
		Description: "Retrieve restart observations persisted by KubePilot in MySQL. History starts when the collector begins observing the cluster and may contain gaps between polls.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, input GetRestartHistoryInput) (*sdk.CallToolResult, []services.RestartObservation, error) {
		if input.PodName == "" || input.Namespace == "" {
			return nil, nil, fmt.Errorf("pod_name and namespace are required")
		}
		if history == nil {
			return nil, nil, fmt.Errorf("restart history storage is not configured")
		}
		items, err := history.GetHistory(ctx, input.Namespace, input.PodName, "", input.Limit)
		if err != nil {
			return nil, nil, err
		}
		return nil, items, nil
	})

	// TOOL 11: GET INFRASTRUCTURE HISTORY
	type GetInfrastructureHistoryInput struct {
		NodeName string `json:"node_name,omitempty" jsonschema_description:"Optional Kubernetes node name filter for boot history."`
		Limit    int    `json:"limit,omitempty" jsonschema_description:"Maximum number of records per history type (1-500; defaults to 100)."`
	}
	sdk.AddTool(server, &sdk.Tool{
		Name:        "get_infrastructure_history",
		Description: "Retrieve KubePilot-observed node boot ID changes and Kubernetes API availability transitions from MySQL. Times represent detection times, not guaranteed actual boot or outage start times.",
	}, func(ctx context.Context, req *sdk.CallToolRequest, input GetInfrastructureHistoryInput) (*sdk.CallToolResult, map[string]any, error) {
		if infrastructureHistory == nil {
			return nil, nil, fmt.Errorf("infrastructure history storage is not configured")
		}
		boots, err := infrastructureHistory.GetNodeBootHistory(ctx, input.NodeName, input.Limit)
		if err != nil {
			return nil, nil, err
		}
		availability, err := infrastructureHistory.GetClusterAvailabilityHistory(ctx, input.Limit)
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"node_boot_history": boots, "cluster_availability_history": availability}, nil
	})

}
