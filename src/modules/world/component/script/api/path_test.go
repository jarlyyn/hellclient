package api

import (
	"modules/world/bus"
	"os"
	"path/filepath"
	"testing"
)

func TestScriptPathsRejectSiblingAndSymlink(t *testing.T) {
	parent := t.TempDir()
	home := filepath.Join(parent, "home")
	mods := filepath.Join(parent, "mods")
	shared := filepath.Join(parent, "shared")
	for _, dir := range []string{home, filepath.Join(mods, "script.mod"), filepath.Join(shared, "script")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	a := &API{Bus: &bus.Bus{
		GetScriptHome: func() string { return home },
		GetModEnabled: func() bool { return true },
		GetScriptID:   func() string { return "script" },
		GetModPath:    func() string { return mods },
		GetSharedPath: func() string { return shared },
	}}
	for _, tc := range []struct {
		name string
		root string
		fn   func(string) string
	}{
		{"home", home, a.MustCleanHomeFileInsidePath},
		{"mod", filepath.Join(mods, "script.mod"), a.MustCleanModFileInsidePath},
		{"shared", filepath.Join(shared, "script"), a.MustCleanSharedFileInsidePath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.fn("file") != filepath.Join(tc.root, "file") {
				t.Fatal("allowed path rejected")
			}
			if tc.fn("../"+filepath.Base(tc.root)+"-other/file") != "" {
				t.Fatal("sibling path allowed")
			}
			if err := os.Symlink(parent, filepath.Join(tc.root, "link")); err != nil {
				t.Skipf("symlink unavailable: %v", err)
			}
			if tc.fn("link/file") != "" {
				t.Fatal("symlink path allowed")
			}
		})
	}
}
