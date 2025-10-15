package main

import "runtime/debug"

// version stores the CLI version information.
// It can be set at build time using -ldflags: go build -ldflags "-X main.version=v1.0.0"
// If not set at build time, initVersion() will populate it from build info or set it to "unknown".
var version string

// init initializes the version variable using build info if not set at build time.
//
// Version resolution priority:
//  1. Version set via -ldflags at build time
//  2. Module version from debug.BuildInfo (e.g., when installed via "go install")
//  3. VCS revision hash from build info (e.g., when built from source with VCS info)
//  4. Falls back to "unknown" if none of the above are available
func init() {
	if version != "" {
		return
	}
	version = getVersionFromBuildInfo()
}

// getVersionFromBuildInfo attempts to extract version information from build info.
// Returns "unknown" if no version information is found.
func getVersionFromBuildInfo() string {
	const unknown = "unknown"
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return unknown
	}

	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}

	vcsRevision, isModified := extractVCSInfo(info.Settings)

	if vcsRevision != "" {
		if isModified {
			return vcsRevision + "-modified"
		}
		return vcsRevision
	}

	return unknown
}

// extractVCSInfo extracts version control system information from build settings.
// See https://pkg.go.dev/runtime/debug#BuildSetting for available VCS build settings.
func extractVCSInfo(settings []debug.BuildSetting) (string, bool) {
	var vcsRevision string
	var isModified bool
	for _, setting := range settings {
		if setting.Key == "vcs.revision" {
			vcsRevision = setting.Value
		}
		if setting.Key == "vcs.modified" {
			isModified = setting.Value == "true"
		}
	}
	return vcsRevision, isModified
}
