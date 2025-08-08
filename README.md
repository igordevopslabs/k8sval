# k8sval - Kubernetes Validator

[![Go Version](https://img.shields.io/badge/Go-1.24+-blue.svg)](https://golang.org/dl/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**k8sval** é uma ferramenta de linha de comando em Go para validar e verificar o estado de recursos em clusters Kubernetes. A ferramenta permite inspecionar pods problemáticos, nodes não prontos, HPAs com configurações inadequadas, PDBs bloqueantes e obter informações gerais do cluster.

## 🚀 Funcionalidades

- **Verificação de Pods**: Lista pods que não estão em estado `Running` ou `Succeeded`
- **Verificação de Nodes**: Identifica nodes que não estão `Ready`
- **Análise de HPAs**: Detecta HPAs com target de CPU abaixo do limiar configurado
- **Verificação de PDBs**: Lista PodDisruptionBudgets que não permitem disrupções
- **Informações do Cluster**: Mostra estatísticas gerais (nodes, namespaces, pods)

## 📋 Pré-requisitos

- Go 1.22 ou superior
- Acesso a um cluster Kubernetes
- `kubectl` configurado (opcional, mas recomendado)

## 🔧 Instalação

### Método 1: Compilar e Instalar Localmente

```bash
# 1. Clone o repositório
git clone https://github.com/igordevopslabs/k8sval.git
cd k8sval

# 2. Compile o binário
go build -o k8sval ./cmd/k8sval

# 3. Torne o binário executável
chmod +x k8sval

# 4. Mova para /usr/local/bin para uso global
sudo mv k8sval /usr/local/bin/

# 5. Verifique a instalação
k8sval --help
```

### Método 2: Instalação Direta via Go Install

```bash
# Instalar diretamente do repositório
go install github.com/igordevopslabs/k8sval/cmd/k8sval@latest

# O binário será instalado em $GOPATH/bin ou $HOME/go/bin
# Certifique-se de que este diretório está no seu PATH
```

### Método 3: Build com Target Específico

```bash
# Para compilar para diferentes arquiteturas
GOOS=linux GOARCH=amd64 go build -o k8sval-linux-amd64 ./cmd/k8sval
GOOS=darwin GOARCH=amd64 go build -o k8sval-darwin-amd64 ./cmd/k8sval
GOOS=windows GOARCH=amd64 go build -o k8sval-windows-amd64.exe ./cmd/k8sval
```

## 🔐 Autenticação

O k8sval suporta três métodos de autenticação com o cluster Kubernetes:

### 1. **Kubeconfig Explícito** (Recomendado para desenvolvimento)

```bash
# Especificar um arquivo kubeconfig customizado
k8sval --kubeconfig /path/to/your/kubeconfig --pods info
```

### 2. **Kubeconfig Padrão** (Método mais comum)

Se você não especificar `--kubeconfig`, a ferramenta tentará usar o arquivo padrão:

```bash
# Localização padrão: ~/.kube/config
k8sval --pods info
```

**Como configurar o kubeconfig padrão:**

```bash
# Usando kubectl para configurar o contexto
kubectl config set-cluster meu-cluster --server=https://k8s-api.example.com
kubectl config set-credentials meu-usuario --token=your-token
kubectl config set-context meu-contexto --cluster=meu-cluster --user=meu-usuario
kubectl config use-context meu-contexto

# Ou copiar um kubeconfig existente
cp /path/to/cluster-config ~/.kube/config
```

## 📖 Uso

### Comandos Básicos

```bash
# Verificar pods problemáticos
k8sval --pods info

# Verificar nodes não prontos
k8sval --nodes info

# Verificar HPAs com CPU target baixo (padrão: <50%)
k8sval --hpa info

# Verificar HPAs com threshold customizado
k8sval --hpa info --hpa-cpu-threshold 70

# Verificar PDBs que bloqueiam disrupções
k8sval --pdb info

# Obter informações gerais do cluster
k8sval --general cluster-info
```

### Opções Globais

```bash
--kubeconfig <path>        # Caminho para kubeconfig customizado
--timeout <segundos>       # Timeout para API calls (padrão: 20s)
--hpa-cpu-threshold <int>  # Threshold de CPU para HPAs (padrão: 50%)
```

### Exemplos de Saída

#### Pods Problemáticos
```
⚠️  Pods problemáticos: 2
- kube-system/coredns-558bd4d5db-abc123 | phase=Pending | reason=ImagePullBackOff | restarts=3
- default/nginx-deployment-xyz789 | phase=CrashLoopBackOff | reason=Error | restarts=15
```

#### Nodes Não Prontos
```
⚠️  Nodes NÃO prontos (1 de 3):
- worker-node-2 | Ready=False | KubeletNotReady: kubelet stopped posting node status
```

#### HPAs com CPU Baixo
```
⚠️  HPAs com CPU alvo < 50%: 1
- default/web-hpa | cpuTarget=30% | min=2 | max=10
```

## 🛠️ Desenvolvimento

### Estrutura do Projeto

```
k8sval/
├── cmd/k8sval/           # Código principal da aplicação
│   ├── main.go          # Entry point e CLI
│   ├── client.go        # Configuração do cliente K8s
│   ├── pods.go          # Validação de pods
│   ├── nodes.go         # Validação de nodes
│   ├── hpa.go           # Validação de HPAs
│   ├── pdb.go           # Validação de PDBs
│   └── general.go       # Informações gerais
├── go.mod               # Dependências Go
├── go.sum               # Checksums das dependências
└── README.md            # Este arquivo
```

### Executar em Modo de Desenvolvimento

```bash
# Executar sem compilar
go run ./cmd/k8sval --pods info

# Executar testes (quando houver)
go test ./...

# Verificar dependências
go mod tidy
```

### Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-funcionalidade`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova funcionalidade'`)
4. Push para a branch (`git push origin feature/nova-funcionalidade`)
5. Abra um Pull Request

## 🐛 Troubleshooting

### Erro de Conexão
```
erro ao criar clientset: unable to load in-cluster configuration
```
**Solução**: Verifique se o kubeconfig está configurado corretamente ou se você está executando dentro de um cluster.

### Erro de Permissão
```
erro: pods is forbidden: User "system:anonymous" cannot list resource "pods"
```
**Solução**: Verifique se o usuário tem as permissões RBAC necessárias (veja seção de Permissões).

### Timeout
```
erro: context deadline exceeded
```
**Solução**: Aumente o timeout com `--timeout 60` ou verifique a conectividade com o cluster.

## 📄 Licença

Este projeto está licenciado sob a Licença MIT - veja o arquivo [LICENSE](LICENSE) para detalhes.

## 🤝 Suporte

- **Issues**: [GitHub Issues](https://github.com/igordevopslabs/k8sval/issues)
- **Discussões**: [GitHub Discussions](https://github.com/igordevopslabs/k8sval/discussions)

## 🏷️ Versões

Veja [Releases](https://github.com/igordevopslabs/k8sval/releases) para histórico de versões e changelogs.