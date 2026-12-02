package cluster

import (
	"fmt"

	"k8s.io/client-go/discovery"
	"k8s.io/client-go/rest"
)

func ServerVersion(config *rest.Config) (string, error) {
	client, err := discovery.NewDiscoveryClientForConfig(config)
	if err != nil {
		return "", fmt.Errorf("create discovery client: %w", err)
	}

	serverVersion, err := client.ServerVersion()
	if err != nil {
		return "", fmt.Errorf("get server version: %w", err)
	}

	return serverVersion.GitVersion, nil
}
