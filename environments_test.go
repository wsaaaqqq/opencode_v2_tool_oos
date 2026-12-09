package main

import (
	"errors"
	"os"
	"testing"
)

func TestEnvironmentSwitchUsesSavedNumber(t *testing.T) {
	dir := t.TempDir()
	old := environment{Distro: "Debian", User: "alice"}
	target := environment{Distro: "Ubuntu", User: "bob"}
	list := []detectedEnvironment{{environment: old}, {environment: target}}
	if err := saveEnvironmentFile(dir, activeEnvironmentFile, old); err != nil {
		t.Fatal(err)
	}
	if err := saveEnvironmentFile(dir, detectedListFile, list); err != nil {
		t.Fatal(err)
	}
	// Listing, an invalid number, and a failed probe must not change active.
	for _, n := range []string{"0", "3", "2"} {
		if _, err := selectEnvironment(dir, n, func(got environment) error {
			if got != target {
				t.Fatalf("unexpected probe: %+v", got)
			}
			return errors.New("removed distro")
		}); err == nil {
			t.Fatalf("accepted unavailable option %s", n)
		}
		got, err := readEnvironmentFile[environment](dir, activeEnvironmentFile)
		if err != nil || got != old {
			t.Fatalf("active changed: %+v, %v", got, err)
		}
	}
	got, err := selectEnvironment(dir, "2", func(got environment) error {
		if got != target {
			t.Fatalf("selected wrong distro/user: %+v", got)
		}
		return nil
	})
	if err != nil || got != target {
		t.Fatalf("switch: %+v, %v", got, err)
	}
	got, err = readEnvironmentFile[environment](dir, activeEnvironmentFile)
	if err != nil || got != target {
		t.Fatalf("saved selection: %+v, %v", got, err)
	}
}

func TestDetectListDoesNotInitializeSelection(t *testing.T) {
	dir := t.TempDir()
	if err := saveEnvironmentFile(dir, detectedListFile, []detectedEnvironment{}); err != nil {
		t.Fatal(err)
	}
	if _, err := readEnvironmentFile[environment](dir, activeEnvironmentFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("detection created a selection: %v", err)
	}
}
