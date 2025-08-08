package main

import (
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

func BuildClientset(kubeconfigPath string) (*kubernetes.Clientset, error) {
	var cfg *rest.Config
	var err error

	if kubeconfigPath != "" {
		cfg, err = clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	} else {
		// Tenta InCluster
		cfg, err = rest.InClusterConfig()
		if err != nil {
			// Fallback para ~/.kube/config
			kubeconfig := filepath.Join(homedir.HomeDir(), ".kube", "config")
			cfg, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		}
	}
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(cfg)
}
