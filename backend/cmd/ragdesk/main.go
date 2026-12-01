package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// ragdesk is the unified CLI entrypoint. Subcommands currently delegate to the
// existing cmd binaries so behaviour stays identical while the composition root
// migrates into internal/app.
func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub, args := os.Args[1], os.Args[2:]
	var target string
	switch sub {
	case "serve", "api":
		target = "api"
	case "worker":
		target = "ingest-worker"
	case "migrate":
		target = "migrate"
	case "bootstrap":
		target = "bootstrap"
	case "seed":
		target = "seed"
	case "eval":
		target = "eval"
	case "help", "-h", "--help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", sub)
		usage()
		os.Exit(2)
	}

	cmd := exec.Command(lookSibling(target), args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = os.Environ()
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			os.Exit(ee.ExitCode())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func lookSibling(name string) string {
	self, err := os.Executable()
	if err == nil {
		candidate := filepath.Join(filepath.Dir(self), name)
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}
	if path, err := exec.LookPath("ragdesk-" + name); err == nil {
		return path
	}
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	return name
}

func usage() {
	fmt.Fprintf(os.Stderr, `ragdesk — RagDesk operator CLI

Usage:
  ragdesk <command> [args]

Commands:
  serve|api    run the HTTP API
  worker       run the ingest worker
  migrate      apply or revert migrations (args: up|down)
  bootstrap    create the first admin
  seed         load sample documents
  eval         run the offline eval suite
`)
}
