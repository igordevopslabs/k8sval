package main

import (
	"context"
	"fmt"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func CheckPods(ctx context.Context, cs *kubernetes.Clientset) error {
	pods, err := cs.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}

	var bad []v1.Pod
	for _, p := range pods.Items {
		if p.Status.Phase != v1.PodRunning && p.Status.Phase != v1.PodSucceeded {
			bad = append(bad, p)
		}
	}

	if len(bad) == 0 {
		fmt.Println("✅ Pods OK: nenhum pod problemático encontrado.")
		return nil
	}

	fmt.Printf("⚠️  Pods problemáticos: %d\n", len(bad))
	for _, p := range bad {
		reason := p.Status.Reason
		if reason == "" && len(p.Status.ContainerStatuses) > 0 {
			cs := p.Status.ContainerStatuses[0]
			if cs.State.Waiting != nil {
				reason = cs.State.Waiting.Reason
			} else if cs.State.Terminated != nil {
				reason = cs.State.Terminated.Reason
			}
		}
		fmt.Printf("- %s/%s | phase=%s | reason=%s | restarts=%d\n",
			p.Namespace, p.Name, p.Status.Phase, reason, totalRestarts(p))
	}
	return nil
}

func totalRestarts(p v1.Pod) int32 {
	var r int32
	for _, cs := range p.Status.ContainerStatuses {
		r += cs.RestartCount
	}
	return r
}
