//go:build windows

package store

// syncDir is a no-op on Windows: directory handles cannot be flushed with
// FlushFileBuffers, and NTFS journals the rename itself.
func syncDir(string) error { return nil }
