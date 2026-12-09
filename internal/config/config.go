package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/EasySI/EasyBZ/internal/store"
)

// Config holds user-level preferences shared across projects.
type Config struct {
	Theme           string   `json:"theme"`
	Language        string   `json:"language"`
	AutoSaveSeconds int      `json:"autoSaveSeconds"`
	ThumbnailSize   int      `json:"thumbnailSize"`
	RecentProjects  []string `json:"recentProjects"`
	VideoInterval   int      `json:"videoInterval"`
	VideoFormat     string   `json:"videoFormat"`
}

func Default() Config {
	return Config{
		Theme:           "system",
		Language:        "zh-CN",
		AutoSaveSeconds: 5,
		ThumbnailSize:   160,
		RecentProjects:  []string{},
		VideoInterval:   5,
		VideoFormat:     "png",
	}
}

// Dir returns the per-user configuration directory for EasyBZ. EASYBZ_CONFIG_DIR
// overrides it, which keeps tests from touching the real user configuration.
func Dir() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("EASYBZ_CONFIG_DIR")); dir != "" {
		return dir, nil
	}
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
