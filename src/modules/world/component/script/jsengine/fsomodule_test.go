package jsengine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dop251/goja"
	"github.com/herb-go/herbplugin"
)

func TestTextFileModesAndBufferedReads(t *testing.T) {
	dir := t.TempDir()
	r := goja.New()
	plugin := herbplugin.New()
	options := herbplugin.NewOptions()
	options.Location.Path = dir
	plugin.SetPluginOptions(options)
	fso := NewFileSystemObject()
	fso.plugin = plugin
	defer fso.closeAll()
	obj := r.NewObject()
	fso.ConvertTo(obj)
	if err := r.Set("fso", obj); err != nil {
		t.Fatal(err)
	}
	program := `
		var file = fso.CreateTextFile('test.txt');
		file.WriteLine('first'); file.WriteLine('second'); file.Close();
		file = fso.OpenTextFile('test.txt', 8);
		file.WriteLine('third'); file.Close();
		file = fso.OpenTextFile('test.txt', 1);
		var first = file.ReadLine(); var start = file.Read(3); var rest = file.ReadAll(); file.Close();
		[first, start, rest].join('|');`
	got, err := r.RunString(program)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != "first|sec|ond\nthird\n" {
		t.Fatalf("unexpected stream result %q", got.String())
	}
	if got, err := os.ReadFile(filepath.Join(dir, "test.txt")); err != nil || string(got) != "first\nsecond\nthird\n" {
		t.Fatalf("unexpected file contents %q, %v", got, err)
	}
	assertRejected := func(program string) {
		t.Helper()
		rejected := false
		func() {
			defer func() {
				if recover() != nil {
					rejected = true
				}
			}()
			_, err := r.RunString(program)
			rejected = err != nil
		}()
		if !rejected {
			t.Fatalf("expected rejection: %s", program)
		}
	}
	assertRejected(`fso.CreateTextFile('test.txt', false)`)
	assertRejected(`fso.CreateTextFile('../` + filepath.Base(dir) + `-other/file')`)
}
