package main

import (
	"io"
	"log"
	"os"
	"time"

	"github.com/EasySI/EasyBZ/internal/app"
)

// stampWriter prefixes each log line with a timestamp in "2006-01-02 15:04:05"
// form. The standard log flags only offer the slash-separated date layout, so
// the stamp is prepended here instead.
type stampWriter struct{ w io.Writer }

func (s stampWriter) Write(p []byte) (int, error) {
	ts := []byte(time.Now().Format("2006-01-02 15:04:05 "))
	start := 0
	for i, b := range p {
		if b != '\n' {
			continue
		}
		if _, err := s.w.Write(append(ts, p[start:i+1]...)); err != nil {
			return start, err
		}
		start = i + 1
	}
	if start < len(p) {
		if _, err := s.w.Write(append(ts, p[start:]...)); err != nil {
			return start, err
		}
	}
	return len(p), nil
}

func setupLog() {
	log.SetFlags(0) // timestamps are added by stampWriter
	log.SetOutput(stampWriter{w: os.Stderr})
}

func main() {
	setupLog()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
