package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// An empty distribution denotes native Windows. Pin the WSL user as well as
// the distro, so changing WSL defaults cannot redirect session actions.
type environment struct {
	Distro string `json:"distro,omitempty"`
	User   string `json:"user,omitempty"`
	Binary string `json:"binary,omitempty"`
}

func (e environment) label() string {
	if e.Distro == "" {
		return "Windows"
	}
	return fmt.Sprintf("WSL / %s (%s)", e.Distro, e.User)
}

type detectedEnvironment struct {
	environment
	Version string `json:"version"`
}

func readEnvironmentFile[T any](dir, name string) (T, error) {
	var value T
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return value, err
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return value, fmt.Errorf("read %s: %w", name, err)
	}
	return value, nil
}

func saveEnvironmentFile(dir, name string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".oos-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(append(raw, '\n'))
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, name))
}

const (
	activeEnvironmentFile = "environment.json"
	detectedListFile      = "detected.json"
)

func selectEnvironment(dir, number string, validate func(environment) error) (environment, error) {
	n, err := strconv.Atoi(number)
	if err != nil || n < 1 {
		return environment{}, fmt.Errorf("usage: oos -d [number]")
	}
	list, err := readEnvironmentFile[[]detectedEnvironment](dir, detectedListFile)
	if err != nil || n > len(list) {
		return environment{}, fmt.Errorf("no such entry in the last detection; run oos -d")
	}
	selected := list[n-1].environment
	if err := validate(selected); err != nil {
		return environment{}, fmt.Errorf("%s is no longer available: %w; run oos -d", selected.label(), err)
	}
	return selected, saveEnvironmentFile(dir, activeEnvironmentFile, selected)
}
