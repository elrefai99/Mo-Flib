// Package rules decides which applications are grouped automatically.
package rules

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
)

type Rules struct {
	// Auto lists executables whose windows are grouped together.
	Auto []string `json:"auto"`
}

// Load reads path. A missing file gives the defaults.
func Load(path string) (Rules, error) {
	r := Rules{Auto: []string{"Code.exe", "WindowsTerminal.exe", "explorer.exe"}}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	return r, json.Unmarshal(b, &r)
}

// Key returns the group key for exe, or false if it is not auto-grouped.
func (r Rules) Key(exe string) (string, bool) {
	ok := slices.ContainsFunc(r.Auto, func(a string) bool { return strings.EqualFold(a, exe) })
	return strings.ToLower(exe), ok
}
