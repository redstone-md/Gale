package theme

import (
	"testing"
)

func TestThemeReactive(t *testing.T) {
	Current.Set(Dark)
	if Current.Get().Background != Dark.Background {
		t.Errorf("expected background %v, got %v", Dark.Background, Current.Get().Background)
	}

	var triggered bool
	unsub := Current.Subscribe(func() {
		triggered = true
	})
	defer unsub()

	Current.Set(Light)
	if !triggered {
		t.Error("expected subscriber to be triggered on theme change")
	}
	if Current.Get().Background != Light.Background {
		t.Errorf("expected background %v, got %v", Light.Background, Current.Get().Background)
	}
}
