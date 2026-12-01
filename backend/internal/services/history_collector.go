package services

import (
	"context"
	"log"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

const defaultHistoryPollInterval = 15 * time.Second

// StartHistoryCollector immediately observes the cluster, then polls every 15 seconds.
// It exits when ctx is cancelled. Errors are logged and the next poll continues.
func StartHistoryCollector(ctx context.Context, client kubernetes.Interface, store RestartHistoryStore, interval time.Duration) {
	if interval <= 0 {
		interval = defaultHistoryPollInterval
	}
	collect := func() {
		if err := collectRestartObservations(ctx, client, store); err != nil && ctx.Err() == nil {
			log.Printf("restart history collection failed: %v", err)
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

func collectRestartObservations(ctx context.Context, client kubernetes.Interface, store RestartHistoryStore) error {
	pods, err := client.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for i := range pods.Items {
		pod := &pods.Items[i]
		if pod.UID == "" {
			continue
		}
		for _, status := range pod.Status.ContainerStatuses {
			if status.RestartCount <= 0 {
				continue
			}
			previous, exists, err := store.LatestRestartCount(ctx, string(pod.UID), status.Name)
			if err != nil {
				log.Printf("restart history lookup failed for %s/%s container %s: %v", pod.Namespace, pod.Name, status.Name, err)
				continue
			}
			delta := int32(0)
			if exists {
				if status.RestartCount <= previous {
					continue
				}
				delta = status.RestartCount - previous
			}
			item := observationFromContainer(pod, status, delta, now)
			if err := store.RecordObservation(ctx, item); err != nil {
				log.Printf("restart history write failed for %s/%s container %s: %v", pod.Namespace, pod.Name, status.Name, err)
			}
		}
	}
	return nil
}
