package version

// Version is the application version. Override at build time:
//
//	go build -ldflags "-X github.com/EasySI/EasyBZ/internal/version.Version=V1.2.0"
var Version = "V1.2.0"

// ReleaseDate is the public release date shown in the About dialog.
var ReleaseDate = "2026-12-09"
