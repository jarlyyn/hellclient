package script

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/herb-go/herbplugin"
)

func TestScriptOptionsAuthorizeDirectoryBoundaries(t *testing.T) {
	parent := t.TempDir()
	home := filepath.Join(parent, "home")
	mods := filepath.Join(parent, "mods")
	trusted := filepath.Join(parent, "trusted")
	for _, dir := range []string{home, mods, trusted} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	plain := herbplugin.NewOptions()
	plain.Trusted.Paths = []string{trusted}
	opt := &ScriptOptions{Home: home, ModPath: mods, PlainOptions: plain}
	for _, dir := range []string{home, mods, trusted} {
		if !opt.MustAuthorizePath(filepath.Join(dir, "file")) {
			t.Fatalf("allowed path in %s was rejected", dir)
		}
		if opt.MustAuthorizePath(dir + "-other/file") {
			t.Fatalf("sibling of %s was allowed", dir)
		}
	}
	if opt.MustAuthorizePath("") {
		t.Fatal("empty path was allowed")
	}
	if err := os.Symlink(parent, filepath.Join(home, "link")); err == nil {
		if opt.MustAuthorizePath(filepath.Join(home, "link", "file")) {
			t.Fatal("symlink path was allowed")
		}
	}
}
