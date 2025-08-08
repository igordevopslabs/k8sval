package main

import (
	"context"
	"fmt"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func CheckNodes(ctx context.Context, cs *kubernetes.Clientset) error {
	list, err := cs.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}

	var notReady []v1.Node
	for _, n := range list.Items {
		if !nodeReady(n) {
			notReady = append(notReady, n)
		}
	}

	if len(notReady) == 0 {
		fmt.Printf("✅ Nodes OK: todos Ready (total: %d)\n", len(list.Items))
		return nil
	}

	fmt.Printf("⚠️  Nodes NÃO prontos (%d de %d):\n", len(notReady), len(list.Items))
	for _, n := range notReady {
		reason, message := nodeReadyReason(n)
		fmt.Printf("- %s | Ready=False | %s: %s\n", n.Name, reason, message)
	}
	return nil
}

func nodeReady(n v1.Node) bool {
	for _, c := range n.Status.Conditions {
		if c.Type == v1.NodeReady {
			return c.Status == v1.ConditionTrue
		}
	}
	return false
}

func nodeReadyReason(n v1.Node) (string, string) {
	for _, c := range n.Status.Conditions {
		if c.Type == v1.NodeReady {
			return string(c.Reason), c.Message
		}
	}
	return "Unknown", "Condição Ready não encontrada"
}
