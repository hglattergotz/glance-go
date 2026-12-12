// Package version is the build identity printed by `glance version`.
// Release builds override Version and Commit with -ldflags -X.
package version

// Version is the release label. The default is the local-development build.
var Version = "dev"

// Commit is the git SHA baked in with -ldflags -X.
// scripts/deploy-nas sets the full SHA. A local build leaves it empty.
var Commit = ""

// String returns the version, and the commit in parentheses when one was set.
func String() string {
	if Commit == "" {
		return Version
	}
	return Version + " (" + Commit + ")"
}
