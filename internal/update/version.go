// Package update implements GitHub Releases based update checks for Pi Desktop.
package update

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a parsed semantic version.
type Version struct {
	Major int
	Minor int
	Patch int
	Pre   string
}

// ParseVersion accepts versions with an optional v prefix and one to three
// numeric segments. Build metadata is ignored; a hyphen suffix is treated as a
// pre-release tag.
func ParseVersion(raw string) (Version, error) {
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(strings.TrimPrefix(value, "v"), "V")
	if value == "" {
		return Version{}, fmt.Errorf("empty version")
	}
	if index := strings.IndexByte(value, '+'); index >= 0 {
		value = value[:index]
	}
	pre := ""
	if index := strings.IndexByte(value, '-'); index >= 0 {
		pre = value[index+1:]
		value = value[:index]
	}
	parts := strings.Split(value, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return Version{}, fmt.Errorf("invalid version %q", raw)
	}
	numbers := [3]int{0, 0, 0}
	for index, part := range parts {
		if part == "" {
			return Version{}, fmt.Errorf("invalid version %q", raw)
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return Version{}, fmt.Errorf("invalid version %q", raw)
		}
		numbers[index] = number
	}
	return Version{Major: numbers[0], Minor: numbers[1], Patch: numbers[2], Pre: pre}, nil
}

// Compare compares two semantic versions and returns -1, 0 or 1.
func Compare(left, right string) (int, error) {
	a, err := ParseVersion(left)
	if err != nil {
		return 0, err
	}
	b, err := ParseVersion(right)
	if err != nil {
		return 0, err
	}
	if a.Major != b.Major {
		return compareInt(a.Major, b.Major), nil
	}
	if a.Minor != b.Minor {
		return compareInt(a.Minor, b.Minor), nil
	}
	if a.Patch != b.Patch {
		return compareInt(a.Patch, b.Patch), nil
	}
	return comparePrerelease(a.Pre, b.Pre), nil
}

// IsNewer reports whether latest is strictly newer than current. Invalid
// versions compare as not newer so a broken release tag cannot trigger an
// update loop.
func IsNewer(current, latest string) bool {
	comparison, err := Compare(current, latest)
	if err != nil {
		return false
	}
	return comparison < 0
}

func compareInt(left, right int) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}

func comparePrerelease(left, right string) int {
	if left == "" && right == "" {
		return 0
	}
	if left == "" {
		return 1
	}
	if right == "" {
		return -1
	}
	a := strings.Split(left, ".")
	b := strings.Split(right, ".")
	for index := 0; index < len(a) && index < len(b); index++ {
		if a[index] == b[index] {
			continue
		}
		leftNumber, leftErr := strconv.Atoi(a[index])
		rightNumber, rightErr := strconv.Atoi(b[index])
		switch {
		case leftErr == nil && rightErr == nil:
			return compareInt(leftNumber, rightNumber)
		case leftErr == nil:
			return -1
		case rightErr == nil:
			return 1
		default:
			if a[index] < b[index] {
				return -1
			}
			return 1
		}
	}
	return compareInt(len(a), len(b))
}
