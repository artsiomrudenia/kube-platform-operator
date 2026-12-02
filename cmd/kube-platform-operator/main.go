package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"k8s.io/client-go/tools/clientcmd"

	"kube-platform-operator/internal/cluster"
)

var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("kube-platform-operator", flag.ContinueOnError)
	flags.SetOutput(stderr)

	kubeconfig := flags.String("kubeconfig", "", "Path to a kubeconfig file; defaults to the current context")
	showVersion := flags.Bool("version", false, "Print the project version")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if *showVersion {
		_, err := fmt.Fprintln(stdout, version)
		return err
	}

	config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		return fmt.Errorf("load Kubernetes configuration: %w", err)
	}

	serverVersion, err := cluster.ServerVersion(config)
	if err != nil {
		return fmt.Errorf("query Kubernetes API: %w", err)
	}

	_, err = fmt.Fprintf(stdout, "Connected to Kubernetes %s\n", serverVersion)
	return err
}
