package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

// legacyKeys are accepted and ignored for backward compatibility.
var legacyKeys = map[string]bool{"enabled_tools": true}

// LoadFile reads and parses a ten config file at path. A missing file
// yields ok=false without error. Unknown keys are an error, so a typo
// can't silently empty the desired state and prune everything.
func LoadFile(path string) (file File, ok bool, err error) {
	if _, statErr := os.Stat(path); statErr != nil {
		return File{}, false, nil
	}
	md, err := toml.DecodeFile(path, &file)
	if err != nil {
		return File{}, false, err
	}
	var unknown []string
	for _, key := range md.Undecoded() {
		if !legacyKeys[key[0]] {
			unknown = append(unknown, key.String())
		}
	}
	if len(unknown) > 0 {
		return File{}, false, fmt.Errorf("%s: unknown keys: %s", path, strings.Join(unknown, ", "))
	}
	return file, true, nil
}
