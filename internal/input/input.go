package input

import (
	"os"
	"strings"
)

// Read returns the contents of the file at path with a single
// trailing newline trimmed.
func Read(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\n"), nil
}

// Lines returns the non-empty content of path split into lines.
func Lines(path string) ([]string, error) {
	data, err := Read(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(data, "\n"), nil
}
