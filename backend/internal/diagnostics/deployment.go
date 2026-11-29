package diagnostics

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// DeploymentIssue represents a problem detected in a deployment.
type DeploymentIssue struct {
	Severity       string `json:"severity"`
	Title          string `json:"title"`
	Evidence       string `json:"evidence"`
	PossibleCause  string `json:"possible_cause"`
	Recommendation string `json:"recommendation"`
}

// DeploymentPodInfo contains the status of a pod managed by a deployment.
type DeploymentPodInfo struct {
	Name         string `json:"name"`
	Phase        string `json:"phase"`
	Ready        bool   `json:"ready"`
	RestartCount int32  `json:"restart_count"`
}

// DeploymentReport contains the result of deployment diagnosis.
type DeploymentReport struct {
	DeploymentName    string              `json:"deployment_name"`
	Namespace         string              `json:"namespace"`
	DesiredReplicas   int32               `json:"desired_replicas"`
	ReadyReplicas     int32               `json:"ready_replicas"`
	AvailableReplicas int32               `json:"available_replicas"`
	UpdatedReplicas   int32               `json:"updated_replicas"`
	Healthy           bool                `json:"healthy"`
	Summary           string              `json:"summary"`
	Pods              []DeploymentPodInfo `json:"pods"`
	Issues            []DeploymentIssue   `json:"issues"`
}

// DiagnoseDeployment inspects a deployment and its managed pods.
func DiagnoseDeployment(
	ctx context.Context,
	clientset kubernetes.Interface,
	namespace string,
	deploymentName string,
) (DeploymentReport, error) {

	if namespace == "" || deploymentName == "" {
		return DeploymentReport{}, fmt.Errorf(
			"deployment name and namespace are required",
		)
	}

	// Fetch the deployment.
	deployment, err := clientset.AppsV1().
		Deployments(namespace).
		Get(ctx, deploymentName, metav1.GetOptions{})

	if err != nil {
		return DeploymentReport{}, fmt.Errorf(
			"failed to get deployment %s: %w",
			deploymentName,
			err,
		)
	}

	desired := int32(1)
	if deployment.Spec.Replicas != nil {
		desired = *deployment.Spec.Replicas
	}

	report := DeploymentReport{
		DeploymentName:    deployment.Name,
		Namespace:         deployment.Namespace,
		DesiredReplicas:   desired,
		ReadyReplicas:     deployment.Status.ReadyReplicas,
		AvailableReplicas: deployment.Status.AvailableReplicas,
		UpdatedReplicas:   deployment.Status.UpdatedReplicas,
		Healthy:           true,
		Pods:              []DeploymentPodInfo{},
		Issues:            []DeploymentIssue{},
	}

	// Check whether all desired replicas are available.
	if report.AvailableReplicas < desired {
		report.Healthy = false

		report.Issues = append(report.Issues, DeploymentIssue{
			Severity: "WARNING",
			Title:    "Replica shortage",
			Evidence: fmt.Sprintf(
				"Expected %d replicas, but only %d are available.",
				desired,
				report.AvailableReplicas,
			),
			PossibleCause:  "One or more deployment pods may be pending, failing, or not ready.",
			Recommendation: "Inspect the deployment's pods, events, and container logs.",
		})
	}

	// Check whether all desired replicas have been updated.
	if report.UpdatedReplicas < desired {
		report.Healthy = false

		report.Issues = append(report.Issues, DeploymentIssue{
			Severity: "WARNING",
			Title:    "Deployment update incomplete",
			Evidence: fmt.Sprintf(
				"Expected %d updated replicas, but found %d.",
				desired,
				report.UpdatedReplicas,
			),
			PossibleCause:  "The deployment rollout may still be in progress or may be blocked.",
			Recommendation: "Inspect the rollout status and deployment events.",
		})
	}

	// Find ReplicaSets owned by this deployment.
	replicaSets, err := clientset.AppsV1().
		ReplicaSets(namespace).
		List(ctx, metav1.ListOptions{})

	if err != nil {
		return DeploymentReport{}, fmt.Errorf(
			"failed to list ReplicaSets: %w",
			err,
		)
	}

	var deploymentReplicaSets []appsv1.ReplicaSet

	for _, rs := range replicaSets.Items {
		for _, owner := range rs.OwnerReferences {
			if owner.Kind == "Deployment" &&
				owner.UID == deployment.UID {
				deploymentReplicaSets = append(
					deploymentReplicaSets,
					rs,
				)
				break
			}
		}
	}

	// Find pods owned by the deployment's ReplicaSets.
	pods, err := clientset.CoreV1().
		Pods(namespace).
		List(ctx, metav1.ListOptions{})

	if err != nil {
		return DeploymentReport{}, fmt.Errorf(
			"failed to list pods: %w",
			err,
		)
	}

	for _, pod := range pods.Items {
		ownedByDeployment := false

		for _, owner := range pod.OwnerReferences {
			if owner.Kind != "ReplicaSet" {
				continue
			}

			for _, rs := range deploymentReplicaSets {
				if owner.UID == rs.UID {
					ownedByDeployment = true
					break
				}
			}

			if ownedByDeployment {
				break
			}
		}

		if !ownedByDeployment {
			continue
		}

		podInfo := DeploymentPodInfo{
			Name:  pod.Name,
			Phase: string(pod.Status.Phase),
			Ready: true,
		}

		for _, status := range pod.Status.ContainerStatuses {
			podInfo.RestartCount += status.RestartCount

			if !status.Ready {
				podInfo.Ready = false
			}
		}

		if pod.Status.Phase != corev1.PodRunning {
			podInfo.Ready = false
		}

		report.Pods = append(report.Pods, podInfo)

		if !podInfo.Ready {
			report.Healthy = false

			report.Issues = append(report.Issues, DeploymentIssue{
				Severity: "WARNING",
				Title:    "Deployment pod is not ready",
				Evidence: fmt.Sprintf(
					"Pod %s is in phase %s and ready=%t.",
					pod.Name,
					pod.Status.Phase,
					podInfo.Ready,
				),
				PossibleCause:  "The pod may have a scheduling, startup, or container health problem.",
				Recommendation: "Use describe_pod, get_pod_logs, and get_cluster_events to investigate this pod.",
			})
		}

		if podInfo.RestartCount > 0 {
			report.Issues = append(report.Issues, DeploymentIssue{
				Severity: "WARNING",
				Title:    "Deployment pod has container restarts",
				Evidence: fmt.Sprintf(
					"Pod %s has %d total container restart(s).",
					pod.Name,
					podInfo.RestartCount,
				),
				PossibleCause:  "One or more containers in this pod have restarted.",
				Recommendation: "Inspect previous container logs and pod events.",
			})
		}
	}

	// Generate the final summary.
	if report.Healthy && len(report.Issues) == 0 {
		report.Summary = "Deployment is healthy. No problems were detected."
	} else if report.Healthy {
		report.Summary = fmt.Sprintf(
			"Deployment is currently healthy, but %d warning(s) were detected.",
			len(report.Issues),
		)
	} else {
		report.Summary = fmt.Sprintf(
			"Deployment is unhealthy. Detected %d potential issue(s).",
			len(report.Issues),
		)
	}

	return report, nil
}
