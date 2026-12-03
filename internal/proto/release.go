package proto

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"

	"github.com/hafio/vpn-mesh-utility/internal/validate"
)

// reBuild is the tail git describe gives a build between releases
// (v1.2.3-4-gabcdef0, -dirty): such a build is no release.
var reBuild = regexp.MustCompile(`-[0-9]+-g[0-9a-f]{4,40}(-dirty)?$|-dirty$`)

// OlderRelease reports whether release v is older than release than: an
// agent's against the control plane's (amendment A61). A version that is no
// release (dev, a commit, a build between releases) is neither older nor
// newer, so a dev build is never told to update.
func OlderRelease(v, than string) bool {
	a, ok := parseRelease(v)
	if !ok {
		return false
	}
	b, ok := parseRelease(than)
	return ok && compareRelease(a, b) < 0
}

// UpdateCommand is the line that brings meshctl on a host to the release
// of the control plane at server (amendment A61): update.ps1 from an
// elevated PowerShell on Windows, else update.sh.
func UpdateCommand(goos, server string) string {
	if goos == "windows" {
		return "irm " + server + PathUpdatePS1 + " | iex"
	}
	return "curl -fsSL " + server + PathUpdate + " | sudo sh"
}

// release is a release version's numbers and pre-release.
type release struct {
	nums [3]int
	pre  string
}

func parseRelease(v string) (release, bool) {
	if _, err := validate.SemVer("version", v); err != nil || reBuild.MatchString(v) {
		return release{}, false
	}
	core, pre, _ := strings.Cut(strings.TrimPrefix(v, "v"), "-")
	r := release{pre: pre}
	for i, s := range strings.Split(core, ".") {
		n, err := strconv.Atoi(s)
		if err != nil {
			return release{}, false // too large for an int
		}
		r.nums[i] = n
	}
	return r, true
}

// compareRelease orders two releases as semver does, except that a run of
// digits in a pre-release counts as a number, so rc9 comes before rc10 as
// rc.9 before rc.10.
func compareRelease(a, b release) int {
	for i := range a.nums {
		if c := cmp.Compare(a.nums[i], b.nums[i]); c != 0 {
			return c
		}
	}
	switch {
	case a.pre == b.pre:
		return 0
	case a.pre == "":
		return 1 // a release comes after its pre-releases
	case b.pre == "":
		return -1
	}
	x, y := a.pre, b.pre
	for x != "" && y != "" {
		var s, t string
		s, x = preToken(x)
		t, y = preToken(y)
		if c := comparePreToken(s, t); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(x), len(y)) // more identifiers come later
}

// preToken splits off s's first run of digits, or of anything else.
func preToken(s string) (string, string) {
	digits := isDigit(s[0])
	i := 1
	for i < len(s) && isDigit(s[i]) == digits {
		i++
	}
	return s[:i], s[i:]
}

// comparePreToken compares two runs of digits as numbers, anything else
// as text.
func comparePreToken(s, t string) int {
	if isDigit(s[0]) && isDigit(t[0]) {
		s, t = strings.TrimLeft(s, "0"), strings.TrimLeft(t, "0")
		if c := cmp.Compare(len(s), len(t)); c != 0 {
			return c
		}
	}
	return strings.Compare(s, t)
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }
