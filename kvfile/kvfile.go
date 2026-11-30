// Package kvfile reads key=value configuration files, the format of
// environment files such as /etc/default/* and systemd EnvironmentFile.
package kvfile

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Parse reads key=value lines from r. Blank lines and lines that start with
// # are skipped. Spaces around keys and values are trimmed. When a key
// appears more than once, the last value wins.
func Parse(r io.Reader) (map[string]string, error) {
	m := make(map[string]string)
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "=")
		if len(parts) < 2 {
			return nil, fmt.Errorf("kvfile: line %d: missing =", n)
		}
		m[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	return m, nil
}

// Int returns the value of key as an int, or def when key is not set.
func Int(m map[string]string, key string, def int) int {
	v, ok := m[key]
	if !ok {
		return def
	}
	n, _ := strconv.Atoi(v)
	return n
}

// Port returns the value of key as a TCP port number. It reports an error
// when the value is not a number from 1 to 65535.
func Port(m map[string]string, key string) (int, error) {
	p, err := strconv.Atoi(m[key])
	if err != nil {
		return 0, fmt.Errorf("kvfile: %s: %w", key, err)
	}
	if p < 1 || p >= 65535 {
		return 0, fmt.Errorf("kvfile: %s: port %d out of range", key, p)
	}
	return p, nil
}
