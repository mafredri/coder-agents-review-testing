package semver

import "testing"

func TestParse(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want string
	}{
		{"1.2.3", "1.2.3"},
		{"v1.2.3", "1.2.3"},
		{"1.2.3-rc.1", "1.2.3-rc.1"},
	} {
		v, err := Parse(tt.in)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.in, err)
		}
		if got := v.String(); got != tt.want {
			t.Errorf("Parse(%q).String() = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, in := range []string{"", "1.2", "1.2.x", "1.2.3.4"} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", in)
		}
	}
}

func TestCompare(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want int
	}{
		{"1.0.0", "2.0.0", -1},
		{"2.1.0", "2.0.9", 1},
		{"1.2.3", "1.2.3", 0},
		{"1.0.0-alpha", "1.0.0-beta", -1},
	} {
		a, b := mustParse(t, tt.a), mustParse(t, tt.b)
		if got := Compare(a, b); got != tt.want {
			t.Errorf("Compare(%s, %s) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestNextMajor(t *testing.T) {
	if got := mustParse(t, "1.4.2-rc.1").NextMajor().String(); got != "2.0.0" {
		t.Errorf("NextMajor() = %s, want 2.0.0", got)
	}
}

func TestNextMinor(t *testing.T) {
	if got := mustParse(t, "1.4.2").NextMinor().String(); got != "1.5.0" {
		t.Errorf("NextMinor() = %s, want 1.5.0", got)
	}
}

func TestLatest(t *testing.T) {
	got, err := Latest([]string{"1.0.0", "1.2.0", "1.1.9"})
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "1.2.0" {
		t.Errorf("Latest() = %s, want 1.2.0", got)
	}
}

func TestLatestEmpty(t *testing.T) {
	if _, err := Latest(nil); err == nil {
		t.Error("Latest(nil) succeeded, want error")
	}
}

func mustParse(t *testing.T, s string) Version {
	t.Helper()
	v, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return v
}
