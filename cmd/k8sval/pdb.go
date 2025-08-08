package main

import (
	"context"
	"fmt"

	policyv1 "k8s.io/api/policy/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func CheckPDBs(ctx context.Context, cs *kubernetes.Clientset) error {
	pdbs, err := cs.PolicyV1().PodDisruptionBudgets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}

	var blocked []policyv1.PodDisruptionBudget
	for _, pdb := range pdbs.Items {
		if pdb.Status.DisruptionsAllowed == 0 {
			blocked = append(blocked, pdb)
		}
	}

	if len(blocked) == 0 {
		fmt.Println("✅ PDBs OK: todos permitem disrupções (>= 1).")
		return nil
	}

	fmt.Printf("⚠️  PDBs que NÃO permitem disrupções: %d\n", len(blocked))
	for _, b := range blocked {
		minAvail := "-"
		if b.Spec.MinAvailable != nil {
			minAvail = b.Spec.MinAvailable.String()
		}
		maxUnavail := "-"
		if b.Spec.MaxUnavailable != nil {
			maxUnavail = b.Spec.MaxUnavailable.String()
		}
		fmt.Printf("- %s/%s | disruptionsAllowed=%d | minAvailable=%s | maxUnavailable=%s\n",
			b.Namespace, b.Name, b.Status.DisruptionsAllowed, minAvail, maxUnavail)
	}
	return nil
}
