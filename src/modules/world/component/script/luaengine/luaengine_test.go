package luaengine

import (
	"modules/world/bus"
	"os"
	"path/filepath"
	"testing"

	"github.com/herb-go/herbplugin"
	"github.com/herb-go/herbplugin/lua51plugin"
	lua "github.com/yuin/gopher-lua"
)

func TestCallbackReturnsAndRestoresStack(t *testing.T) {
	e := NewLuaEngine()
	e.Plugin.LState = lua.NewState()
	defer e.Plugin.LState.Close()
	L := e.Plugin.LState
	if err := L.DoString(`function yes() return true end; function no() return false end; function fail() error("failed") end`); err != nil {
		t.Fatal(err)
	}
	var callbackError error
	b := &bus.Bus{HandleScriptError: func(err error) { callbackError = err }}
	L.Push(lua.LString("sentinel"))
	for _, tc := range []struct {
		name string
		want lua.LValue
	}{{"yes", lua.LTrue}, {"no", lua.LFalse}, {"fail", lua.LNil}} {
		if got := e.Call(b, L.GetGlobal(tc.name)); got != tc.want {
			t.Fatalf("%s returned %v, want %v", tc.name, got, tc.want)
		}
		if L.GetTop() != 1 || L.Get(1).String() != "sentinel" {
			t.Fatal("callback changed the caller's Lua stack")
		}
	}
	if callbackError == nil {
		t.Fatal("callback error was not reported")
	}
}

func TestLuaFileLoadersStayWithinScriptDirectory(t *testing.T) {
	parent := t.TempDir()
	base := filepath.Join(parent, "script")
	sibling := filepath.Join(parent, "script-other")
	for _, dir := range []string{base, sibling} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(base, "allowed.lua"), []byte("return 42"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sibling, "secret.lua"), []byte("return 99"), 0644); err != nil {
		t.Fatal(err)
	}
	i := lua51plugin.NewInitializer()
	i.Modules = []*herbplugin.Module{lua51plugin.ModuleOpenlib, ModulePathGuard}
	p := lua51plugin.New()
	i.MustApplyInitializer(p)
	opt := herbplugin.NewOptions()
	opt.Location.Path = base
	herbplugin.Lanuch(p, opt)
	defer p.MustClosePlugin()
	err := p.LState.DoString(`
		assert(dofile('allowed.lua') == 42)
		assert(loadfile('allowed.lua')() == 42)
		assert(require('allowed') == 42)
		package.preload['in_memory'] = function() return 'ok' end
		assert(require('in_memory') == 'ok')
		assert(not pcall(dofile, '../script-other/secret.lua'))
		assert(not pcall(loadfile, '../script-other/secret.lua'))
	`)
	if err != nil {
		t.Fatal(err)
	}
}
