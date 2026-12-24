package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// What kodo keeps between runs.
type config struct {
	APIKey string `json:"api_key"`
}

// configPath is ~/.config/kodo/config on Linux and macOS, where
// XDG_CONFIG_HOME moves it, and %AppData%\kodo\config on Windows.
func configPath() (string, error) {
	if runtime.GOOS == "windows" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "kodo", "config"), nil
	}
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "kodo", "config"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "kodo", "config"), nil
}

// loadKey is KODDRIO_API_KEY when set, then the key kodo login saved, then "".
func loadKey() (string, error) {
	if key := strings.TrimSpace(os.Getenv("KODDRIO_API_KEY")); key != "" {
		return key, nil
	}
	path, err := configPath()
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var saved config
	if err := json.Unmarshal(raw, &saved); err != nil {
		return "", err
	}
	return saved.APIKey, nil
}

func saveKey(key string) (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	raw, err := json.MarshalIndent(config{APIKey: key}, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o600); err != nil {
		return "", err
	}
	// WriteFile keeps the mode of a file that was already there.
	if err := os.Chmod(path, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func removeKey() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
