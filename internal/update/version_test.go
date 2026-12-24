package update

import "testing"

func TestCompareAndIsNewer(t *testing.T) {
	cases := []struct {
		current string
		latest  string
		want    int
		newer   bool
	}{
		{"0.1.0", "0.1.1", -1, true},
		{"v1.2.3", "1.2.3", 0, false},
		{"1.2.3", "v1.3.0", -1, true},
		{"2.0.0", "1.9.9", 1, false},
		{"1.0.0-beta.2", "1.0.0", -1, true},
		{"1.0.0", "1.0.0-beta.2", 1, false},
		{"1.0.0-beta.2", "1.0.0-beta.10", -1, true},
		{"0.1", "0.1.0", 0, false},
	}
	for _, testCase := range cases {
		got, err := Compare(testCase.current, testCase.latest)
		if err != nil {
			t.Fatalf("Compare(%q, %q) error: %v", testCase.current, testCase.latest, err)
		}
		if got != testCase.want {
			t.Fatalf("Compare(%q, %q)=%d, want %d", testCase.current, testCase.latest, got, testCase.want)
		}
		if newer := IsNewer(testCase.current, testCase.latest); newer != testCase.newer {
			t.Fatalf("IsNewer(%q, %q)=%v, want %v", testCase.current, testCase.latest, newer, testCase.newer)
		}
	}
	if IsNewer("broken", "1.0.0") {
		t.Fatal("invalid current version must not report an update")
	}
}

func TestParseVersionRejectsInvalid(t *testing.T) {
	for _, value := range []string{"", "v", "1.2.3.4", "1..2", "x.y.z"} {
		if _, err := ParseVersion(value); err == nil {
			t.Fatalf("ParseVersion(%q) unexpectedly succeeded", value)
		}
	}
}
