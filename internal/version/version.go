// Package version reports the version of the running build, taken from the git
// tag that built it (v1.2.3).
package version

import (
	"runtime/debug"
	"strings"
)

// Version is stamped at build time with
// -ldflags "-X github.com/mohan9182/envelo/internal/version.Version=v1.2.3".
var Version = ""

// String returns the build version. It prefers the ldflags stamp, then Go's
// module build info (so `go install ...@v1.2.3` reports its tag), and falls
// back to "dev" for a plain checkout build. Numeric versions get a leading "v".
func String() string {
	if v := normalise(Version); v != "" {
		return v
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := normalise(info.Main.Version); v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}

func normalise(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || v == "(devel)" {
		return ""
	}
	if v[0] >= '0' && v[0] <= '9' {
		return "v" + v
	}
	return v
}
