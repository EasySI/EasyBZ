package ui

import (
	"os"
	"testing"
)

// TestMain points the config package at a throwaway directory so tests that
// exercise recent-workspace bookkeeping never overwrite the developer's real
// configuration file.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "easybz-config-")
	if err != nil {
		panic(err)
	}
	os.Setenv("EASYBZ_CONFIG_DIR", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
