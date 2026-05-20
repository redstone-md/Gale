package devrunner

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// setupTempModule creates a standalone Go module in a fresh temp dir
// so go-build invocations inside that dir do not consult the outer
// Gale module's go.mod (which lives outside the temp dir tree).
func setupTempModule(t *testing.T, mainContent string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"),
		[]byte("module devrunnertest\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"),
		[]byte(mainContent), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestIsGoSource(t *testing.T) {
	cases := map[string]bool{
		"main.go":       true,
		"sub/x.go":      true,
		"sub/x_test.go": true,
		"sub/.x.go.swp": false,
		"sub/.swap.go":  false,
		"sub/x.go~":     false,
		"sub/x.txt":     false,
		"sub/main":      false,
	}
	for in, want := range cases {
		if got := isGoSource(in); got != want {
			t.Errorf("isGoSource(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestResolveWatchRootsExplicit(t *testing.T) {
	dir := t.TempDir()
	r := New(Config{PackagePath: dir, WatchRoots: []string{dir}})
	got, err := r.resolveWatchRoots()
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(got) != 1 || got[0] != dir {
		t.Errorf("explicit roots passthrough: %v", got)
	}
}

func TestResolveWatchRootsDiscoversGoDirs(t *testing.T) {
	dir := t.TempDir()
	must := func(p string, content string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must(filepath.Join(dir, "main.go"), "package main\nfunc main() {}\n")
	must(filepath.Join(dir, "internal", "lib.go"), "package internal\n")
	must(filepath.Join(dir, "node_modules", "junk.go"), "package junk\n")
	must(filepath.Join(dir, ".git", "ignored.go"), "package ignored\n")
	must(filepath.Join(dir, "static", "style.css"), "body{}\n")

	r := New(Config{PackagePath: dir})
	got, err := r.resolveWatchRoots()
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	want := map[string]bool{
		dir:                            true,
		filepath.Join(dir, "internal"): true,
	}
	if len(got) != len(want) {
		t.Errorf("expected %d watch roots, got %d: %v", len(want), len(got), got)
	}
	for _, p := range got {
		if !want[p] {
			t.Errorf("unexpected watch root: %s", p)
		}
	}
}

func TestResolveWatchRootsUsesModuleRootForSubpackage(t *testing.T) {
	dir := t.TempDir()
	must := func(p string, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must(filepath.Join(dir, "go.mod"), "module devrunnertest\n\ngo 1.26\n")
	must(filepath.Join(dir, "cmd", "demo", "main.go"), "package main\nfunc main() {}\n")
	must(filepath.Join(dir, "pkg", "lib", "lib.go"), "package lib\n")

	r := New(Config{PackagePath: filepath.Join(dir, "cmd", "demo")})
	got, err := r.resolveWatchRoots()
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	want := map[string]bool{
		filepath.Join(dir, "cmd", "demo"): true,
		filepath.Join(dir, "pkg", "lib"):  true,
	}
	for _, p := range got {
		delete(want, p)
	}
	if len(want) > 0 {
		t.Errorf("missing module watch roots: %v from %v", want, got)
	}
}

func TestBuildKeepsRelativeOutputAtCallerWorkingDirectory(t *testing.T) {
	dir := setupTempModule(t, "package main\nfunc main() {}\n")
	sub := filepath.Join(dir, "cmd", "demo")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "main.go"), filepath.Join(sub, "main.go")); err != nil {
		t.Fatal(err)
	}

	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWd) })

	out := filepath.Join("bin", "app")
	if isWindows() {
		out += ".exe"
	}
	r := New(Config{PackagePath: filepath.Join("cmd", "demo"), OutputPath: out})
	if err := r.build(); err != nil {
		t.Fatalf("build: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, out)); err != nil {
		t.Fatalf("expected output at module working dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sub, out)); !os.IsNotExist(err) {
		t.Fatalf("unexpected output inside package dir: %v", err)
	}
}

func TestBuildArgsForRuntimeAddsStaticLinkingOnWindows(t *testing.T) {
	got := BuildArgsForRuntime(nil)
	if isWindows() {
		if len(got) != 1 || got[0] != "-ldflags=-extldflags=-static" {
			t.Fatalf("BuildArgsForRuntime(nil) = %v", got)
		}
		return
	}
	if len(got) != 0 {
		t.Fatalf("BuildArgsForRuntime(nil) = %v, want no-op off Windows", got)
	}
}

func TestBuildArgsForRuntimePreservesCustomLdflags(t *testing.T) {
	extra := []string{"-trimpath", "-ldflags=-s -w"}
	got := BuildArgsForRuntime(extra)
	if strings.Join(got, "|") != strings.Join(extra, "|") {
		t.Fatalf("BuildArgsForRuntime(%v) = %v", extra, got)
	}
}

func TestStateFilePath(t *testing.T) {
	r := New(Config{OutputPath: filepath.Join("custom-bin", "myapp")})
	got := r.StateFile()
	want := filepath.Join("custom-bin", "gale-state.json")
	if got != want {
		t.Errorf("StateFile = %q, want %q", got, want)
	}
}

func TestRunRebuildsOnFileChange(t *testing.T) {
	// End-to-end smoke test: write a trivial program, run the dev
	// runner with a very short debounce, mutate the file, ensure the
	// binary is rebuilt with the new contents.
	dir := setupTempModule(t, "package main\nfunc main() { print(\"v1\\n\") }\n")
	bin := filepath.Join(dir, "out")
	if isWindows() {
		bin += ".exe"
	}

	source := filepath.Join(dir, "main.go")

	var stdout, stderr lockedBuffer
	r := New(Config{
		PackagePath: dir,
		OutputPath:  bin,
		BuildArgs:   []string{"-ldflags=-s"},
		Debounce:    50 * time.Millisecond,
		Stdout:      &stdout,
		Stderr:      &stderr,
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	// Wait for the first build to settle.
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(bin); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := os.Stat(bin); err != nil {
		cancel()
		<-done
		t.Fatalf("initial binary not built: %v\nstderr: %s", err, stderr.String())
	}
	firstStat, _ := os.Stat(bin)

	// Sleep past mtime resolution then rewrite source.
	time.Sleep(1100 * time.Millisecond)
	if err := os.WriteFile(source, []byte("package main\nfunc main() { print(\"v2\\n\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	deadline = time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		st, err := os.Stat(bin)
		if err == nil && st.ModTime().After(firstStat.ModTime()) {
			cancel()
			<-done
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
	cancel()
	<-done
	t.Errorf("binary was not rebuilt after source change\nstderr: %s", stderr.String())
}

func TestRunContextCancellationStops(t *testing.T) {
	dir := setupTempModule(t, "package main\nfunc main(){}\n")

	var stdout, stderr lockedBuffer
	bin := filepath.Join(dir, "out")
	if isWindows() {
		bin += ".exe"
	}
	r := New(Config{
		PackagePath: dir,
		OutputPath:  bin,
		Debounce:    20 * time.Millisecond,
		Stdout:      &stdout,
		Stderr:      &stderr,
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	time.Sleep(500 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("Run did not return after cancel\nstderr: %s", stderr.String())
	}
}

func TestRunBuildFailureDoesNotCrash(t *testing.T) {
	dir := setupTempModule(t, "package main\nfunc main() { invalid go syntax }\n")

	var stdout, stderr lockedBuffer
	bin := filepath.Join(dir, "out")
	r := New(Config{
		PackagePath: dir,
		OutputPath:  bin,
		Debounce:    20 * time.Millisecond,
		Stdout:      &stdout,
		Stderr:      &stderr,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := r.Run(ctx)
	if err != nil {
		t.Errorf("Run returned %v", err)
	}
	if !strings.Contains(stderr.String(), "build failed") {
		t.Errorf("expected build failure diagnostic, stderr was: %s", stderr.String())
	}
}
