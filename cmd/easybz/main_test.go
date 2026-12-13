package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestStampWriter(t *testing.T) {
	var b strings.Builder
	w := stampWriter{w: &b}
	if _, err := w.Write([]byte("easybz: first\nsecond line\n")); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %q", len(lines), b.String())
	}
	stamp := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} `)
	for _, line := range lines {
		if !stamp.MatchString(line) {
			t.Errorf("line missing dashed timestamp: %q", line)
		}
	}
	if !strings.HasSuffix(lines[0], "easybz: first") || !strings.HasSuffix(lines[1], "second line") {
		t.Errorf("message content lost: %q", b.String())
	}
}
