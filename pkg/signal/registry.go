package signal

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"
)

// RegistrySignal defines the interface for named signals to be serialized.
type RegistrySignal interface {
	Name() string
	MarshalJSON() ([]byte, error)
	UnmarshalJSON([]byte) error
}

var (
	registryMu sync.Mutex
	registered = make(map[string]RegistrySignal)
)

// Register registers a signal in the global registry.
func Register(s RegistrySignal) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registered[s.Name()] = s
}

// WithName configures the signal with a unique name, registering it for state-preserved hot reload.
func WithName[T any](name string) Option[T] {
	return func(s *Signal[T]) {
		s.name = name
	}
}

// MarshalJSON marshals the signal's value to JSON.
func (s *Signal[T]) MarshalJSON() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return json.Marshal(s.value)
}

// UnmarshalJSON restores the signal's value from JSON.
func (s *Signal[T]) UnmarshalJSON(data []byte) error {
	var val T
	if err := json.Unmarshal(data, &val); err != nil {
		return err
	}
	s.Set(val)
	return nil
}

// Name returns the signal's registered name.
func (s *Signal[T]) Name() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.name
}

// SaveState serializes the values of all named signals to the given file path.
func SaveState(filename string) error {
	registryMu.Lock()
	state := make(map[string]json.RawMessage)
	for name, s := range registered {
		data, err := s.MarshalJSON()
		if err != nil {
			registryMu.Unlock()
			return err
		}
		state[name] = data
	}
	registryMu.Unlock()

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadState restores the values of named signals from the given file path.
func LoadState(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	var state map[string]json.RawMessage
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}

	registryMu.Lock()
	defer registryMu.Unlock()

	for name, raw := range state {
		s, ok := registered[name]
		if ok {
			if err := s.UnmarshalJSON(raw); err != nil {
				return err
			}
		}
	}
	return nil
}

var (
	saveChan chan string
	saveOnce sync.Once
)

func triggerAutoSave(filename string) {
	saveOnce.Do(func() {
		saveChan = make(chan string, 100)
		go autoSaveWorker()
	})
	select {
	case saveChan <- filename:
	default:
		// Queue full, drop this request as another is pending
	}
}

func autoSaveWorker() {
	for filename := range saveChan {
		time.Sleep(50 * time.Millisecond)
	drainLoop:
		for {
			select {
			case f := <-saveChan:
				filename = f
			default:
				break drainLoop
			}
		}
		_ = SaveState(filename)
	}
}
