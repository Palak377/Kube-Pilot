package diagnostics

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// DiagnosticIssue represents one problem or warning found during diagnosis.
type DiagnosticIssue struct {
	Severity       string `json:"severity"`
	Title          string `json:"title"`
	Evidence       string `json:"evidence"`
	PossibleCause  string `json:"possible_cause"`
	Recommendation string `json:"recommendation"`
}

// DiagnosticReport is the complete result of diagnosing a pod.
type DiagnosticReport struct {
	PodName      string            `json:"pod_name"`
	Namespace    string            `json:"namespace"`
	Phase        string            `json:"phase"`
	Healthy      bool              `json:"healthy"`
	RestartCount int32             `json:"restart_count"`
	Summary      string            `json:"summary"`
	Issues       []DiagnosticIssue `json:"issues"`
}

// DiagnosePod inspects a pod and its Kubernetes events.
func DiagnosePod(
	ctx context.Context,
	clientset kubernetes.Interface,
	namespace string,
	podName string,
) (DiagnosticReport, error) {

	if namespace == "" {
		return DiagnosticReport{}, fmt.Errorf("namespace is required")
	}

	if podName == "" {
		return DiagnosticReport{}, fmt.Errorf("pod name is required")
	}

	pod, err := clientset.CoreV1().Pods(namespace).Get(
		ctx,
		podName,
		metav1.GetOptions{},
	)
	if err != nil {
		return DiagnosticReport{}, fmt.Errorf(
			"failed to get pod %s in namespace %s: %w",
			podName,
			namespace,
			err,
		)
	}

	report := DiagnosticReport{
		PodName:      pod.Name,
		Namespace:    pod.Namespace,
		Phase:        string(pod.Status.Phase),
		Healthy:      true,
		RestartCount: 0,
		Issues:       []DiagnosticIssue{},
	}

	// Check the overall pod phase.
	switch pod.Status.Phase {
	case corev1.PodPending:
		report.Healthy = false
		report.Issues = append(report.Issues, DiagnosticIssue{
			Severity:       "WARNING",
			Title:          "Pod is pending",
			Evidence:       "The pod has not reached the Running phase.",
			PossibleCause:  "The pod may be waiting for scheduling, storage, or resources.",
			Recommendation: "Check pod events and scheduling details to find what is blocking startup.",
		})

	case corev1.PodFailed:
		report.Healthy = false
		report.Issues = append(report.Issues, DiagnosticIssue{
			Severity:       "CRITICAL",
			Title:          "Pod has failed",
			Evidence:       "Kubernetes reports the pod phase as Failed.",
			PossibleCause:  "A container may have exited unsuccessfully or the pod may have encountered another failure.",
			Recommendation: "Inspect container states, logs, and warning events.",
		})

	case corev1.PodUnknown:
		report.Healthy = false
		report.Issues = append(report.Issues, DiagnosticIssue{
			Severity:       "WARNING",
			Title:          "Pod status is unknown",
			Evidence:       "Kubernetes cannot determine the current pod state.",
			PossibleCause:  "The node hosting the pod may be unreachable.",
			Recommendation: "Check the node status and cluster connectivity.",
		})
	}

	// Inspect each container's current state and restart count.
	for _, containerStatus := range pod.Status.ContainerStatuses {
		report.RestartCount += containerStatus.RestartCount

		if !containerStatus.Ready {
			report.Healthy = false
			report.Issues = append(report.Issues, DiagnosticIssue{
				Severity:       "WARNING",
				Title:          "Container is not ready",
				Evidence:       fmt.Sprintf("Container %s is not ready.", containerStatus.Name),
				PossibleCause:  "The container may still be starting or may be failing its readiness check.",
				Recommendation: "Inspect the container state, logs, and readiness probe configuration.",
			})
		}

		if waiting := containerStatus.State.Waiting; waiting != nil {
			report.Healthy = false

			severity := "WARNING"
			if waiting.Reason == "CrashLoopBackOff" ||
				waiting.Reason == "ImagePullBackOff" ||
				waiting.Reason == "ErrImagePull" {
				severity = "CRITICAL"
			}

			report.Issues = append(report.Issues, DiagnosticIssue{
				Severity:       severity,
				Title:          "Container is waiting: " + waiting.Reason,
				Evidence:       fmt.Sprintf("Container %s: %s", containerStatus.Name, waiting.Message),
				PossibleCause:  "The container could not start successfully. The waiting reason provides a clue, but more evidence may be needed.",
				Recommendation: "Check the container image, configuration, events, and logs.",
			})
		}

		if terminated := containerStatus.State.Terminated; terminated != nil {
			if terminated.ExitCode != 0 {
				report.Healthy = false
				report.Issues = append(report.Issues, DiagnosticIssue{
					Severity:       "CRITICAL",
					Title:          "Container exited with an error",
					Evidence:       fmt.Sprintf("Container %s exited with code %d. Reason: %s", containerStatus.Name, terminated.ExitCode, terminated.Reason),
					PossibleCause:  "The application process may have encountered an error.",
					Recommendation: "Inspect the container logs to identify why the process exited.",
				})
			}
		}

		if containerStatus.RestartCount > 0 {
			report.Issues = append(report.Issues, DiagnosticIssue{
				Severity:       "WARNING",
				Title:          "Container has restarted",
				Evidence:       fmt.Sprintf("Container %s has restarted %d time(s).", containerStatus.Name, containerStatus.RestartCount),
				PossibleCause:  "The container may have exited, failed a health check, or been restarted for another reason.",
				Recommendation: "Inspect previous container logs and pod events before concluding the cause.",
			})
		}
	}

	// Inspect pod conditions.
	for _, condition := range pod.Status.Conditions {
		if condition.Status == corev1.ConditionFalse &&
			(condition.Type == corev1.PodReady ||
				condition.Type == corev1.ContainersReady) {

			report.Healthy = false
			report.Issues = append(report.Issues, DiagnosticIssue{
				Severity:       "WARNING",
				Title:          string(condition.Type) + " condition is false",
				Evidence:       fmt.Sprintf("Reason: %s. Message: %s", condition.Reason, condition.Message),
				PossibleCause:  "The pod or one of its containers is not ready to serve requests.",
				Recommendation: "Inspect the affected container and its readiness probe.",
			})
		}
	}

	// Find warning events associated with this pod.
	events, err := clientset.CoreV1().Events(namespace).List(
		ctx,
		metav1.ListOptions{},
	)
	if err != nil {
		return DiagnosticReport{}, fmt.Errorf("failed to list pod events: %w", err)
	}

	for _, event := range events.Items {
		if event.InvolvedObject.Name != pod.Name ||
			event.InvolvedObject.Kind != "Pod" ||
			(event.InvolvedObject.UID != "" && event.InvolvedObject.UID != pod.UID) {
			continue
		}

		if event.Type == corev1.EventTypeWarning {
			report.Healthy = false
			report.Issues = append(report.Issues, DiagnosticIssue{
				Severity:       "WARNING",
				Title:          "Kubernetes warning event: " + event.Reason,
				Evidence:       event.Message,
				PossibleCause:  "Kubernetes reported a warning related to this pod.",
				Recommendation: "Investigate this event and correlate it with the pod's container state and logs.",
			})
		}
	}

	// Generate a summary.
	if report.Healthy && len(report.Issues) == 0 {
		report.Summary = "Pod is healthy. No problems were detected."
	} else if report.Healthy {
		report.Summary = fmt.Sprintf(
			"Pod is currently healthy, but %d warning(s) were detected.",
			len(report.Issues),
		)
	} else {
		report.Summary = fmt.Sprintf(
			"Pod is unhealthy. Detected %d potential issue(s). Review the evidence and recommendations.",
			len(report.Issues),
		)
	}

	return report, nil
}
