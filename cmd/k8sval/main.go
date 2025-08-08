package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"
)

var (
	podsFlag    = flag.String("pods", "", "Use 'info' para listar pods problemáticos")
	nodesFlag   = flag.String("nodes", "", "Use 'info' para listar nodes não prontos")
	hpaFlag     = flag.String("hpa", "", "Use 'info' para listar HPAs com CPU abaixo do limite")
	pdbFlag     = flag.String("pdb", "", "Use 'info' para listar PDBs que não permitem disrupções")
	generalFlag = flag.String("general", "", "Use 'cluster-info' para informações gerais do cluster")

	hpaCPUThreshold = flag.Int("hpa-cpu-threshold", 50, "Limiar de CPU (%) para filtrar HPAs")
	kubeconfigPath  = flag.String("kubeconfig", "", "Caminho para kubeconfig (opcional)")
	timeoutSec      = flag.Int("timeout", 20, "Timeout em segundos para chamadas ao API server")
)

func main() {
	flag.Parse()

	if !oneActionSelected() {
		usage()
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeoutSec)*time.Second)
	defer cancel()

	clientset, err := BuildClientset(*kubeconfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao criar clientset: %v\n", err)
		os.Exit(1)
	}

	var runErr error
	switch {
	case *nodesFlag == "info":
		runErr = CheckNodes(ctx, clientset)
	case *podsFlag == "info":
		runErr = CheckPods(ctx, clientset)
	case *hpaFlag == "info":
		runErr = CheckHPAs(ctx, clientset, *hpaCPUThreshold)
	case *pdbFlag == "info":
		runErr = CheckPDBs(ctx, clientset)
	case *generalFlag == "cluster-info":
		runErr = ClusterInfo(ctx, clientset)
	default:
		usage()
		os.Exit(2)
	}

	if runErr != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", runErr)
		os.Exit(1)
	}
}

func oneActionSelected() bool {
	count := 0
	if *podsFlag != "" {
		count++
	}
	if *nodesFlag != "" {
		count++
	}
	if *hpaFlag != "" {
		count++
	}
	if *pdbFlag != "" {
		count++
	}
	if *generalFlag != "" {
		count++
	}
	return count == 1
}

func usage() {
	fmt.Println(`Uso:
  k8sval --nodes info
  k8sval --pods info
  k8sval --hpa info [--hpa-cpu-threshold 50]
  k8sval --pdb info
  k8sval --general cluster-info

Opções:
  --kubeconfig <path>        Caminho para o kubeconfig (opcional)
  --timeout <segundos>       Timeout para chamadas ao API server (default 20s)
  --hpa-cpu-threshold <int>  Limiar (%) p/ filtrar HPAs por CPU (default 50)
`)
}
