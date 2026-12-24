package util

import (
	"regexp"
	"strconv"
	"strings"
)

// describe is `git describe --tags --dirty --always` for the commit the installer was built from. The build scripts
// set it with -ldflags "-X frozeniron/util.describe=...". Builds without it fall back to Go's VCS stamp.
var describe string

var (
	semverRe   = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.]+))?$`)
	describeRe = regexp.MustCompile(`^(v\d+\.\d+\.\d+(?:-[0-9A-Za-z.]+)?)(?:-\d+-g[0-9a-f]+)?$`)
)

// versionTag is the version shown to users: the exact tag for a tagged build, the tag plus the commits since it for
// any other build (v0.6.0-13-gbdb8b38), and -dirty when the tree had uncommitted changes.
func versionTag(describe, moduleVersion, commit string, dirty bool) string {
	if describe != "" {
		return describe
	}

	// Go stamps a tagged build with the tag (v0.7.0, v0.7.0+dirty) and anything else with a pseudo-version
	// (v0.6.1-0.20261224040332-693dd6620910) whose version number was never released.
	suffix := ""
	if dirty {
		suffix = "-dirty"
	}
	if v := strings.TrimSuffix(moduleVersion, "+dirty"); semverRe.MatchString(v) {
		return v + suffix
	}
	if len(commit) >= 7 {
		return "dev-" + commit[:7] + suffix
	}

	return "unknown"
}

// ReleaseBase returns the release a version tag builds on: v0.6.0 for v0.6.0, v0.6.0-13-gbdb8b38 and
// v0.6.0-dirty, and "" when the tag names no release.
func ReleaseBase(tag string) string {
	m := describeRe.FindStringSubmatch(strings.TrimSuffix(tag, "-dirty"))
	if m == nil {
		return ""
	}

	return m[1]
}

// CompareSemver compares two vMAJOR.MINOR.PATCH[-PRERELEASE] versions like strings.Compare does. A release sorts
// after its prereleases; prereleases compare as strings. ok is false if either version doesn't parse.
func CompareSemver(a, b string) (result int, ok bool) {
	pa, pb := semverRe.FindStringSubmatch(a), semverRe.FindStringSubmatch(b)
	if pa == nil || pb == nil {
		return 0, false
	}

	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			if x < y {
				return -1, true
			}
			return 1, true
		}
	}

	switch {
	case pa[4] == pb[4]:
		return 0, true
	case pa[4] == "":
		return 1, true
	case pb[4] == "":
		return -1, true
	default:
		return strings.Compare(pa[4], pb[4]), true
	}
}
