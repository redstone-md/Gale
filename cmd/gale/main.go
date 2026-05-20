// Command gale is the Gale framework's developer command-line tool.
// It exposes sub-commands for the most common workflows:
//
//	gale dev   - watch the source tree and live-reload the running app
//	gale build - one-shot build of the application binary
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/redstone-md/Gale/pkg/devrunner"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "dev":
		os.Exit(devCmd(os.Args[2:]))
	case "build":
		os.Exit(buildCmd(os.Args[2:]))
	case "help", "-h", "--help":
		usage()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `gale - Gale UI framework command-line

USAGE:
  gale <command> [flags] [package]

COMMANDS:
  dev    Watch source files and rebuild + restart on change
  build  Build the application binary once

Run 'gale <command> -h' for command-specific help.
`)
}

func devCmd(args []string) int {
	fs := flag.NewFlagSet("dev", flag.ExitOnError)
	out := fs.String("o", defaultOutputPath(), "binary output path")
	debounce := fs.Duration("debounce", 250*time.Millisecond, "delay after the last file event before rebuilding")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	pkg := fs.Arg(0)
	if pkg == "" {
		pkg = "."
	}

	runner := devrunner.New(devrunner.Config{
		PackagePath: pkg,
		OutputPath:  *out,
		Debounce:    *debounce,
	})

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	fmt.Fprintf(os.Stderr, "gale dev: watching %s, output %s, debounce %s\n", pkg, *out, *debounce)
	if err := runner.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "gale dev: %v\n", err)
		return 1
	}
	return 0
}

func buildCmd(args []string) int {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	out := fs.String("o", defaultOutputPath(), "binary output path")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	pkg := fs.Arg(0)
	if pkg == "" {
		pkg = "."
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "gale build: %v\n", err)
		return 1
	}
	buildArgs := []string{"build", "-o", *out}
	buildArgs = append(buildArgs, devrunner.BuildArgsForRuntime(nil)...)
	buildArgs = append(buildArgs, pkg)
	cmd := exec.Command("go", buildArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "gale build: %v\n", err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "gale build: %s\n", *out)
	return 0
}

func defaultOutputPath() string {
	out := "app"
	if isWindows() {
		out += ".exe"
	}
	return filepath.Join("bin", out)
}
