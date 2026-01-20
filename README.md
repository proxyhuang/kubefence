# KubeFence - Kubernetes API Attack Surface Reduction

## Overview

KubeFence is a Kubernetes operator that reduces the attack surface by implementing fine-grained API filtering. It analyzes RBAC rules and automatically generates minimal-privilege API filters to enforce the principle of least privilege.

## Problem Statement

Kubernetes API is too broad, and RBAC lacks granularity. This leads to:
- Over-privileged service accounts and users
- Increased attack surface
- Difficulty implementing true least-privilege access

## Solution

KubeFence provides:
- **Automatic RBAC Analysis**: Analyzes existing RBAC configurations
- **Fine-Grained API Filtering**: Generates minimal-privilege API filters
- **Dynamic Policy Enforcement**: Enforces policies via admission controllers
- **Management Interface**: Web UI for monitoring and configuration

## Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   React UI      │    │   Go Operator    │    │  Kubernetes     │
│   (Frontend)    │◄──►│   (Backend)      │◄──►│  API Server     │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌──────────────────┐
                       │   PostgreSQL     │
                       │   (Policy Store) │
                       └──────────────────┘
```

## Features

- [x] RBAC rule analysis
- [x] API filter generation
- [x] Admission webhook integration
- [x] Web-based management interface
- [x] Policy audit and reporting
- [x] Multi-cluster support

## Quick Start

### Prerequisites

- Kubernetes 1.25+
- PostgreSQL 13+
- Go 1.21+
- Node.js 18+
- Docker

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/kubefence.git
cd kubefence

# Install the operator
kubectl apply -f deploy/operator.yaml

# Install the frontend
helm install kubefence-frontend deploy/charts/frontend
```

### Development Setup

```bash
# Clone and setup
git clone https://github.com/yourusername/kubefence.git
cd kubefence

# Backend development
cd backend
make dev-setup    # Install dev tools
make tidy        # Install dependencies
make dev          # Build and run locally

# Frontend development
cd frontend
npm install
npm start

# Full stack with Docker Compose
docker-compose up -d
```

### Usage

```bash
# Create a KubeFence policy
kubectl apply -f - <<EOF
apiVersion: kubefence.io/v1alpha1
kind: APIFilter
metadata:
  name: minimal-pod-access
spec:
  subject:
    kind: ServiceAccount
    name: pod-reader
    namespace: default
  rules:
  - apiGroups: [""]
    resources: ["pods"]
    verbs: ["get", "list"]
EOF
```

## Development

### Backend (Go)

```bash
cd backend
go mod tidy
go run cmd/main.go
```

### Frontend (React)

```bash
cd frontend
npm install
npm start
```

### Testing

```bash
# Run backend tests
cd backend && go test ./...

# Run frontend tests
cd frontend && npm test

# Run integration tests
cd tests && ./run-integration-tests.sh
```

## Configuration

See [Configuration Guide](docs/configuration.md) for detailed configuration options.

## Security

KubeFence is designed with security in mind:
- Minimal privileges by default
- Secure communication (TLS)
- Audit logging
- Policy validation

## Contributing

We welcome contributions! Please see [Contributing Guide](CONTRIBUTING.md) for details.

## License

Apache License 2.0 - see [LICENSE](LICENSE) for details.

## Acknowledgments

Based on research from [KubeFence: Attack Surface Reduction via Fine-Grained API Filtering](https://arxiv.org/abs/2504.11126)

## Support

- 📖 [Documentation](docs/)
- 🐛 [Issue Tracker](https://github.com/yourusername/kubefence/issues)
- 💬 [Discussions](https://github.com/yourusername/kubefence/discussions)