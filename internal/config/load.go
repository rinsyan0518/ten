package config

import (
	"fmt"
	"os"
	"path/filepath"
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

// Load reads ten.toml, ten.<profile>.toml and ten.local.toml from root and
// merges them. It errors when root is not a directory or holds neither
// ten.toml nor ten.<profile>.toml: an accidentally empty desired state
// would otherwise prune everything ten manages.
func Load(root, profile string) (Merged, error) {
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return Merged{}, fmt.Errorf("dotfiles_root %s is not an existing directory", root)
	}

	base, repoFound, err := LoadFile(filepath.Join(root, "ten.toml"))
	if err != nil {
		return Merged{}, fmt.Errorf("load config: %w", err)
	}
	var profileFile *File
	if profile != "" {
		f, ok, err := LoadFile(filepath.Join(root, "ten."+profile+".toml"))
		if err != nil {
			return Merged{}, fmt.Errorf("load config: %w", err)
		}
		if ok {
			profileFile, repoFound = &f, true
		}
	}
	local, ok, err := LoadFile(filepath.Join(root, "ten.local.toml"))
	if err != nil {
		return Merged{}, fmt.Errorf("load config: %w", err)
	}
	var localFile *File
	if ok {
		localFile = &local
	}
	if !repoFound {
		return Merged{}, fmt.Errorf("no ten.toml or ten.<profile>.toml found under %s", root)
	}

	merged := Merge(base, profileFile, localFile)
	merged.DotfilesRoot = root
	return merged, nil
}
