//go:build windows

package ui

import "golang.org/x/sys/windows/registry"

// detectSystemDark reads the personalised "AppsUseLightTheme" flag. A value of
// 0 means the user has chosen the dark app mode.
func detectSystemDark() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AppsUseLightTheme")
	if err != nil {
		return false
	}
	return v == 0
}
