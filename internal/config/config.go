package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/EasySI/EasyBZ/internal/store"
)

// Config holds user-level preferences shared across projects.
type Config struct {
	Theme           string   `json:"theme"`
	Language        string   `json:"language"`
	AutoSaveSeconds int      `json:"autoSaveSeconds"`
	ThumbnailSize   int      `json:"thumbnailSize"`
	RecentProjects  []string `json:"recentProjects"`
}

func Default() Config {
	return Config{
		Theme:           "system",
		Language:        "zh-CN",
		AutoSaveSeconds: 5,
		ThumbnailSize:   160,
		RecentProjects:  []string{},
	}
}

// Dir returns the per-user configuration directory for EasyBZ.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "easybz"), nil
}

func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func Load() (Config, error) {
	p, err := Path()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, err
	}

	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Save(cfg Config) error {
	p, err := Path()
	if err != nil {
		return err
	}
	return store.WriteJSONAtomic(p, cfg)
}
