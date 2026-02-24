package version

import (
	"fmt"
	"runtime"
	"strings"
)

// Version information populated at build time.
var (
	Version        = "dev"     // Git tag (e.g., "v1.2.3")
	GitBranch      = "unknown" // Git branch (e.g., "main")
	GitCommitShort = "none"    // Git short commit SHA (e.g., "04f60ac")
	GitCommitFull  = "none"    // Git full commit SHA (e.g., "04f60ac5ac3224a140480fa2f55baa3672ed759b")
	Date           = "unknown" // Git commit date (e.g., "2026-01-06T13:14:46-05:00")
	OS             = "unknown" // Operating system (e.g., "linux")
	Arch           = "unknown" // CPU architecture (e.g., "amd64")
	GoVersion      = runtime.Version()
)

// String returns a formatted multi-line string that displays the build metadata.
func String() string {
	const format = "%-16s : %s\n"

	var b strings.Builder
	fmt.Fprintf(&b, format, "Version", Version)
	fmt.Fprintf(&b, format, "Branch", GitBranch)
	fmt.Fprintf(&b, format, "Short Commit", GitCommitShort)
	fmt.Fprintf(&b, format, "Full Commit", GitCommitFull)
	fmt.Fprintf(&b, format, "Date", Date)
	fmt.Fprintf(&b, format, "Build OS", OS)
	fmt.Fprintf(&b, format, "Build Arch", Arch)
	fmt.Fprintf(&b, format, "Go Version", GoVersion)

	return b.String()
}

// Info returns the build metadata as a map.
func Info() map[string]string {
	return map[string]string{
		"Version":        Version,
		"GitBranch":      GitBranch,
		"GitCommitShort": GitCommitShort,
		"GitCommitFull":  GitCommitFull,
		"Date":           Date,
		"OS":             OS,
		"Arch":           Arch,
		"GoVersion":      GoVersion,
	}
}
