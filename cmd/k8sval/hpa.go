package main

import (
	"context"
	"fmt"

	autoscalingv2 "k8s.io/api/autoscaling/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func CheckHPAs(ctx context.Context, cs *kubernetes.Clientset, cpuThreshold int) error {
	hpas, err := cs.AutoscalingV2().HorizontalPodAutoscalers("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}

	type row struct {
		ns, name string
		target   int32
		min, max *int32
	}
	var out []row

	for _, h := range hpas.Items {
		for _, m := range h.Spec.Metrics {
			// Procuramos o tipo Recurso CPU com alvo em Utilization
			if m.Type == autoscalingv2.ResourceMetricSourceType &&
				m.Resource != nil &&
				m.Resource.Name == "cpu" &&
				m.Resource.Target.Type == autoscalingv2.UtilizationMetricType &&
				m.Resource.Target.AverageUtilization != nil {

				target := *m.Resource.Target.AverageUtilization
				if int(target) < cpuThreshold {
					out = append(out, row{
						ns:    h.Namespace,
						name:  h.Name,
						target: target,
						min:   h.Spec.MinReplicas,
						max:   &h.Spec.MaxReplicas,
					})
				}
			}
		}
	}

	if len(out) == 0 {
		fmt.Printf("✅ HPAs OK: nenhum HPA com CPU alvo abaixo de %d%%.\n", cpuThreshold)
		return nil
	}

	fmt.Printf("⚠️  HPAs com CPU alvo < %d%%: %d\n", cpuThreshold, len(out))
	for _, r := range out {
		min := "-"
		if r.min != nil {
			min = fmt.Sprintf("%d", *r.min)
		}
		fmt.Printf("- %s/%s | cpuTarget=%d%% | min=%s | max=%d\n",
			r.ns, r.name, r.target, min, *r.max)
	}
	return nil
}
