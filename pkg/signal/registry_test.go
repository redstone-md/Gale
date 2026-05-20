package signal

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveAndLoadState(t *testing.T) {
	// Clean up registry before testing
	registryMu.Lock()
	registered = make(map[string]RegistrySignal)
	registryMu.Unlock()

	s1 := New(42, WithName[int]("counter"))
	s2 := New("hello", WithName[string]("message"))

	// Create temp file for state
	tmpDir := t.TempDir()
	stateFile := filepath.Join(tmpDir, "state.json")

	err := SaveState(stateFile)
	if err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	// Change signal values
	s1.Set(100)
	s2.Set("world")

	// Load previous state
	err = LoadState(stateFile)
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}

	if s1.Get() != 42 {
		t.Errorf("expected counter to be restored to 42, got %d", s1.Get())
	}
	if s2.Get() != "hello" {
		t.Errorf("expected message to be restored to 'hello', got %q", s2.Get())
	}
}

func TestAutoSave(t *testing.T) {
	// Clean up registry before testing
	registryMu.Lock()
	registered = make(map[string]RegistrySignal)
	registryMu.Unlock()

	// Enable dev mode and state file env vars
	os.Setenv("GALE_DEV", "1")
	defer os.Unsetenv("GALE_DEV")

	tmpDir := t.TempDir()
	stateFile := filepath.Join(tmpDir, "autosave.json")
	os.Setenv("GALE_STATE_FILE", stateFile)
	defer os.Unsetenv("GALE_STATE_FILE")

	s := New(10, WithName[int]("auto_counter"))

	// Trigger auto save via Set
	s.Set(25)

	// Wait for the throttled worker to finish saving (50ms sleep + buffer)
	time.Sleep(150 * time.Millisecond)

	// Check if file was written
	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		t.Fatalf("expected state file to be automatically written, but it doesn't exist")
	}

	// Read state file and verify contents
	// Clean up registry and recreate signal to load
	registryMu.Lock()
	registered = make(map[string]RegistrySignal)
	registryMu.Unlock()

	sNew := New(0, WithName[int]("auto_counter"))
	if err := LoadState(stateFile); err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}

	if sNew.Get() != 25 {
		t.Errorf("expected auto_counter to load 25, got %d", sNew.Get())
	}
}
