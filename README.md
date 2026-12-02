# kube-platform-operator

A Go project for learning how to build software for Kubernetes platform engineering.
The first milestone is a read-only command that connects to a cluster and prints
its Kubernetes version. The project will grow into an operator that manages
platform components declaratively.

## Requirements

- Go 1.23 or newer
- Access to a Kubernetes cluster
- `kubectl` configured for the cluster, or a kubeconfig file

## Run

Print the project version:

```powershell
go run .\cmd\kube-platform-operator --version
```

Use the current kubeconfig context:

```powershell
go run .\cmd\kube-platform-operator
```

Use a specific kubeconfig:

```powershell
go run .\cmd\kube-platform-operator --kubeconfig C:\path\to\config
```

Run tests:

```powershell
go test ./...
```

The initial command only makes a read-only Kubernetes API request. It does not
create or modify cluster resources.

## Roadmap

1. Verify connectivity to a Kubernetes API.
2. Define a `PlatformComponent` custom resource.
3. Add a controller that reconciles the resource into Kubernetes objects.
4. Add focused tests and validate against a dedicated test cluster.
5. Explore Helm and external infrastructure API integrations.
