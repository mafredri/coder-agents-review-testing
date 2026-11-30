package kvfile

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	in := "# comment\nHOST = example.com\n\nPORT=8080\n"
	m, err := Parse(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m["HOST"] != "example.com" || m["PORT"] != "8080" || len(m) != 2 {
		t.Fatalf("Parse = %v", m)
	}
}

func TestParseMissingEquals(t *testing.T) {
	if _, err := Parse(strings.NewReader("HOST\n")); err == nil {
		t.Fatal("Parse accepted a line without =")
	}
}

func TestParseLastWins(t *testing.T) {
	m, err := Parse(strings.NewReader("A=1\nA=2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if m["A"] != "2" {
		t.Fatalf("A = %q, want 2", m["A"])
	}
}

func TestParseValueWithEquals(t *testing.T) {
	m, err := Parse(strings.NewReader("URL=http://x/?a=b&c=d\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := m["URL"], "http://x/?a=b&c=d"; got != want {
		t.Fatalf("URL = %q, want %q", got, want)
	}
}

func TestInt(t *testing.T) {
	m := map[string]string{"N": "42"}
	if got := Int(m, "N", 7); got != 42 {
		t.Fatalf("Int(N) = %d, want 42", got)
	}
	if got := Int(m, "MISSING", 7); got != 7 {
		t.Fatalf("Int(MISSING) = %d, want 7", got)
	}
}

func TestPort(t *testing.T) {
	m := map[string]string{"P": "8080", "BAD": "0"}
	if p, err := Port(m, "P"); err != nil || p != 8080 {
		t.Fatalf("Port(P) = %d, %v", p, err)
	}
	if _, err := Port(m, "BAD"); err == nil {
		t.Fatal("Port accepted 0")
	}
}
