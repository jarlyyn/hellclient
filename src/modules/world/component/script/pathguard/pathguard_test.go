package pathguard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveConfinesPaths(t *testing.T) {
	parent := t.TempDir()
	base := filepath.Join(parent, "home")
	if err := os.Mkdir(base, 0755); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(base, "nested", "file")
	for _, name := range []string{"nested/file", inside} {
		if got := Resolve(base, name); got != inside {
			t.Fatalf("Resolve(%q) = %q, want %q", name, got, inside)
		}
	}
	for _, name := range []string{"../home-other/file", filepath.Join(parent, "home-other", "file"), "../outside"} {
		if got := Resolve(base, name); got != "" {
			t.Fatalf("Resolve(%q) allowed %q", name, got)
		}
	}
	if Resolve("", "file") != "" {
		t.Fatal("empty base allowed a path")
	}
}

func TestResolveRejectsSymlinks(t *testing.T) {
	parent := t.TempDir()
	base := filepath.Join(parent, "home")
	if err := os.Mkdir(base, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(parent, filepath.Join(base, "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if got := Resolve(base, "link/file"); got != "" {
		t.Fatalf("allowed symlink path %q", got)
	}
	if got := Resolve(filepath.Join(base, "link"), "file"); got != "" {
		t.Fatalf("allowed symlink base %q", got)
	}
}
