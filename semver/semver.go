// Package semver parses and orders semantic versions as defined by
// https://semver.org/spec/v2.0.0.html.
package semver

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Version is a parsed semantic version.
type Version struct {
	Major, Minor, Patch int
	// Pre holds the dot-separated pre-release identifiers, if any.
	Pre []string
	// Build is the build metadata after "+", if any. It does not affect
	// precedence.
	Build string
}

// Parse parses s, with an optional leading "v", as a semantic version.
func Parse(in string) (Version, error) {
	s := strings.TrimPrefix(in, "v")
	core, rest, hasPre := strings.Cut(s, "-")
	pre, build, _ := strings.Cut(rest, "+")

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("semver: %q: want MAJOR.MINOR.PATCH", in)
	}
	var nums [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return Version{}, fmt.Errorf("semver: %q: %w", in, err)
		}
		nums[i] = n
	}

	v := Version{Major: nums[0], Minor: nums[1], Patch: nums[2], Build: build}
	if hasPre {
		v.Pre = strings.Split(pre, ".")
	}
	return v, nil
}

// String formats v in its canonical form, without a leading "v".
func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if len(v.Pre) > 0 {
		s += "-" + strings.Join(v.Pre, ".")
	}
	if v.Build != "" {
		s += "+" + v.Build
	}
	return s
}

// Compare returns -1, 0 or +1 when a has lower, equal or higher precedence
// than b.
func Compare(a, b Version) int {
	if c := cmp.Compare(a.Major, b.Major); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Minor, b.Minor); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Patch, b.Patch); c != 0 {
		return c
	}
	return comparePre(a.Pre, b.Pre)
}

func comparePre(a, b []string) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if c := strings.Compare(a[i], b[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}

// NextMajor returns the next major release after v.
func (v Version) NextMajor() Version {
	return Version{Major: v.Major + 1}
}

// NextMinor returns the next minor release after v.
func (v Version) NextMinor() Version {
	return Version{Major: v.Major, Minor: v.Minor + 1}
}

// Latest returns the version with the highest precedence in list. It
// returns an error if list is empty or holds a string that is not a
// version.
func Latest(list []string) (Version, error) {
	if len(list) == 0 {
		return Version{}, errors.New("semver: empty list")
	}
	best, err := Parse(list[0])
	if err != nil {
		return Version{}, err
	}
	for _, s := range list[1:] {
		v, err := Parse(s)
		if err != nil {
			return Version{}, err
		}
		if Compare(v, best) > 0 {
			best = v
		}
	}
	return best, nil
}
