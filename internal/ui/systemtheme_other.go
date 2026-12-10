//go:build !windows && !darwin && !linux

package ui

// detectSystemDark has no platform integration here and defaults to light.
func detectSystemDark() bool { return false }
