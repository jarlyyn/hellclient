// Package pathguard validates paths against a script's allowed directory.
package pathguard

import (
	"os"
	"path/filepath"
	"strings"
)

// Resolve returns an absolute path inside base, or an empty string if the
// path escapes base or an existing component below base is a symlink. It does
// not prevent a concurrent filesystem change between this check and use.
func Resolve(base, name string) string {
	if base == "" {
		return ""
	}
	base, err := filepath.Abs(base)
	if err != nil {
		return ""
	}
	if info, err := os.Lstat(base); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return ""
		}
	} else if !os.IsNotExist(err) {
		return ""
	}
	target := name
	if !filepath.IsAbs(target) {
		target = filepath.Join(base, target)
	}
	target = filepath.Clean(target)
	rel, err := filepath.Rel(base, target)
	if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	current := base
	if rel != "." {
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			current = filepath.Join(current, part)
			info, err := os.Lstat(current)
			if os.IsNotExist(err) {
				break
			}
			if err != nil || info.Mode()&os.ModeSymlink != 0 {
				return ""
			}
		}
	}
	return target
}
