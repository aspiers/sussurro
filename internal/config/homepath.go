package config

import (
	"os"
	"path/filepath"
	"strings"
)

// Model paths may be written relative to the home directory ("~/..."), so one
// config file can be shared between machines whose home directories differ,
// such as /home/you on Linux and /Users/you on macOS. Neither viper nor the
// operating system expands "~", so it is resolved here.

// ExpandHome replaces a leading "~" or "~/" in p with the user's home
// directory. Other paths, including "~user" forms, are returned unchanged, as
// is p when the home directory cannot be determined.
func ExpandHome(p string) string {
	rest, ok := homeRelative(p)
	if !ok {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, rest)
}

// IsHomeRelative reports whether p is written relative to the home directory.
func IsHomeRelative(p string) bool {
	_, ok := homeRelative(p)
	return ok
}

// homeRelative returns the part of p after "~/" and whether p has that form.
// A backslash separator is accepted only where it is the path separator,
// because on Unix it is an ordinary file name character.
func homeRelative(p string) (string, bool) {
	if p == "~" {
		return "", true
	}
	if strings.HasPrefix(p, "~/") || (filepath.Separator == '\\' && strings.HasPrefix(p, `~\`)) {
		return p[2:], true
	}
	return "", false
}

// ContractHome is the inverse of ExpandHome: it rewrites an absolute path
// inside the home directory as "~/...", with forward slashes so the result
// reads the same on every platform. Paths outside the home directory are
// returned unchanged.
func ContractHome(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(p) {
		return p
	}
	rel, err := filepath.Rel(home, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return p
	}
	if rel == "." {
		return "~"
	}
	return "~/" + filepath.ToSlash(rel)
}

// expandModelPaths resolves home-relative model paths in place.
func (m *ModelsConfig) expandModelPaths() {
	m.ASR.Path = ExpandHome(m.ASR.Path)
	m.ASR.VADPath = ExpandHome(m.ASR.VADPath)
	m.LLM.Path = ExpandHome(m.LLM.Path)
}
