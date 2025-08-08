package main

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func ClusterInfo(ctx context.Context, cs *kubernetes.Clientset) error {
	nodes, err := cs.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	namespaces, err := cs.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	pods, err := cs.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}

	fmt.Println("📊 Cluster Info")
	fmt.Printf("- Nodes: %d\n", len(nodes.Items))
	fmt.Printf("- Namespaces: %d\n", len(namespaces.Items))
	fmt.Printf("- Pods (total): %d\n", len(pods.Items))
	return nil
}
