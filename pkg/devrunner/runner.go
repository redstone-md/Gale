// Package devrunner watches a Gale application source tree, rebuilds
// the binary on change, and respawns the child process. It is the
// engine behind the `gale dev` CLI command and is exported so tests
// and editor integrations can drive it programmatically.
//
// The runner is intentionally state-light: it owns one child process
// at a time and replaces it on each successful rebuild. Application
// state preservation across reloads is the application's
// responsibility; the runner exposes the [Runner.StateFile] path so
// the child can serialise into and out of it on startup and shutdown.
package devrunner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Config carries the parameters of a [Runner].
type Config struct {
	// PackagePath is the import path or filesystem path of the
	// application to build. Defaults to "." (the working directory)
	// when empty.
	PackagePath string

	// OutputPath is where `go build` writes the binary. Defaults to a
	// platform-appropriate path inside ./bin.
	OutputPath string

	// WatchRoots are filesystem paths whose .go files trigger rebuilds.
	// If empty, the runner walks PackagePath and watches every Go
	// directory it finds.
	WatchRoots []string

	// Debounce is how long the runner waits after the last filesystem
	// event before triggering a rebuild. Zero means 250ms.
	Debounce time.Duration

	// BuildArgs are extra arguments passed to `go build`. The standard
	// "-o output package" arguments are prepended automatically.
	BuildArgs []string

	// ChildArgs are arguments passed to the application binary on each
	// launch.
	ChildArgs []string

	// Stdout and Stderr receive the child process's output and the
	// runner's own diagnostics. nil writers send to os.Stdout/os.Stderr.
	Stdout io.Writer
	Stderr io.Writer
}

// Runner orchestrates the watch / rebuild / restart loop.
type Runner struct {
	cfg Config

	mu    sync.Mutex
	child *exec.Cmd
}

// New constructs a Runner from a Config. Defaults are applied for any
// zero-valued field.
func New(cfg Config) *Runner {
	if cfg.PackagePath == "" {
		cfg.PackagePath = "."
	}
	if cfg.OutputPath == "" {
		cfg.OutputPath = defaultOutputPath()
	}
	if cfg.Debounce == 0 {
		cfg.Debounce = 250 * time.Millisecond
	}
	if cfg.Stdout == nil {
		cfg.Stdout = os.Stdout
	}
	if cfg.Stderr == nil {
		cfg.Stderr = os.Stderr
	}
	return &Runner{cfg: cfg}
}

// StateFile returns the path the application should use to persist its
// state across reloads. The runner does not write or read this file
// itself; it merely guarantees a stable location relative to OutputPath.
func (r *Runner) StateFile() string {
	dir := filepath.Dir(r.cfg.OutputPath)
	return filepath.Join(dir, "gale-state.json")
}

// Run blocks until ctx is cancelled, watching the source tree and
// keeping the child process running. The first build + spawn happens
// before file events are processed so callers see immediate startup.
func (r *Runner) Run(ctx context.Context) error {
	if err := r.build(); err != nil {
		fmt.Fprintf(r.cfg.Stderr, "gale dev: initial build failed: %v\n", err)
	} else if err := r.spawn(); err != nil {
		fmt.Fprintf(r.cfg.Stderr, "gale dev: initial spawn failed: %v\n", err)
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	defer watcher.Close()

	roots, err := r.resolveWatchRoots()
	if err != nil {
		return err
	}
	for _, p := range roots {
		if err := watcher.Add(p); err != nil {
			return fmt.Errorf("watch %s: %w", p, err)
		}
	}

	var debounceTimer *time.Timer
	triggerRebuild := func() {
		if err := r.build(); err != nil {
			fmt.Fprintf(r.cfg.Stderr, "gale dev: build failed: %v\n", err)
			return
		}
		r.kill()
		if err := r.spawn(); err != nil {
			fmt.Fprintf(r.cfg.Stderr, "gale dev: spawn failed: %v\n", err)
		}
	}

	defer r.kill()

	for {
		select {
		case <-ctx.Done():
			if debounceTimer != nil {
				debounceTimer.Stop()
			}
			return nil
		case ev, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if !isGoSource(ev.Name) {
				continue
			}
			if debounceTimer != nil {
				debounceTimer.Stop()
			}
			debounceTimer = time.AfterFunc(r.cfg.Debounce, triggerRebuild)
		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			fmt.Fprintf(r.cfg.Stderr, "gale dev: watcher error: %v\n", err)
		}
	}
}

func (r *Runner) build() error {
	pkg := r.cfg.PackagePath
	dir := ""
	output := r.cfg.OutputPath
	if !filepath.IsAbs(output) {
		abs, err := filepath.Abs(output)
		if err == nil {
			output = abs
		}
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	// If PackagePath looks like a filesystem path, run `go build` from
	// inside that directory and pass "." so Go resolves it against the
	// package's own go.mod rather than the runner's.
	if info, err := os.Stat(pkg); err == nil && info.IsDir() {
		abs, absErr := filepath.Abs(pkg)
		if absErr == nil {
			dir = abs
			pkg = "."
		}
	}
	args := []string{"build", "-o", output}
	args = append(args, BuildArgsForRuntime(r.cfg.BuildArgs)...)
	args = append(args, pkg)
	cmd := exec.Command("go", args...)
	cmd.Stdout = r.cfg.Stdout
	cmd.Stderr = r.cfg.Stderr
	cmd.Env = os.Environ()
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

func (r *Runner) spawn() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cmd := exec.Command(r.cfg.OutputPath, r.cfg.ChildArgs...)
	cmd.Stdout = r.cfg.Stdout
	cmd.Stderr = r.cfg.Stderr
	cmd.Env = append(os.Environ(),
		"GALE_DEV=1",
		"GALE_STATE_FILE="+r.StateFile(),
	)
	if err := cmd.Start(); err != nil {
		return err
	}
	r.child = cmd
	go func(c *exec.Cmd) {
		// Drain the child; we don't surface its exit status to the
		// rebuild loop because a normal exit is indistinguishable from
		// a kill we requested.
		_ = c.Wait()
	}(cmd)
	return nil
}

func (r *Runner) kill() {
	r.mu.Lock()
	child := r.child
	r.child = nil
	r.mu.Unlock()
	if child == nil || child.Process == nil {
		return
	}
	_ = child.Process.Kill()
}

func (r *Runner) resolveWatchRoots() ([]string, error) {
	if len(r.cfg.WatchRoots) > 0 {
		return r.cfg.WatchRoots, nil
	}
	root, err := r.watchRoot()
	if err != nil {
		return nil, err
	}
	var dirs []string
	seen := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() {
			return nil
		}
		name := d.Name()
		// Skip well-known noisy directories.
		if name == ".git" || name == "node_modules" || name == "bin" {
			return filepath.SkipDir
		}
		// Only add directories that actually contain Go files; pruning
		// at this layer keeps the watcher's inotify table small.
		entries, _ := os.ReadDir(path)
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
				if !seen[path] {
					dirs = append(dirs, path)
					seen[path] = true
				}
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(dirs) == 0 {
		return nil, errors.New("devrunner: no Go directories found to watch")
	}
	return dirs, nil
}

func (r *Runner) watchRoot() (string, error) {
	root, err := filepath.Abs(r.cfg.PackagePath)
	if err != nil {
		return "", err
	}
	if info, statErr := os.Stat(root); statErr != nil || !info.IsDir() {
		return root, nil
	}

	for dir := root; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return root, nil
		}
	}
}

func isGoSource(path string) bool {
	if !strings.HasSuffix(path, ".go") {
		return false
	}
	base := filepath.Base(path)
	// Editors leave swap and temp files in the directory; ignore them.
	if strings.HasPrefix(base, ".") || strings.HasSuffix(base, "~") {
		return false
	}
	return true
}

func defaultOutputPath() string {
	bin := "app"
	if isWindows() {
		bin += ".exe"
	}
	return filepath.Join("bin", bin)
}
