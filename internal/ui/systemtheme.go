package ui

// systemPrefersDark reports whether the operating system is currently using a
// dark colour scheme. It is a variable wrapping the per-platform detection so
// tests can substitute a deterministic value.
var systemPrefersDark = detectSystemDark
