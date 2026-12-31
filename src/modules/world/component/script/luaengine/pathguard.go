package luaengine

import (
	"context"
	"modules/world/component/script/pathguard"
	"os"
	"strings"

	"github.com/herb-go/herbplugin"
	"github.com/herb-go/herbplugin/lua51plugin"
	lua "github.com/yuin/gopher-lua"
)

// ModulePathGuard replaces the dependency's string-prefix-based Lua loaders.
var ModulePathGuard = herbplugin.CreateModule("hellclient.pathguard", func(ctx context.Context, p herbplugin.Plugin, next func(context.Context, herbplugin.Plugin)) {
	plugin := p.(lua51plugin.LuaPluginLoader).LoadLuaPlugin()
	if !p.PluginOptions().MustAuthorizePermission(herbplugin.PermissionDangerousAPI) {
		protectLuaPaths(plugin.LState, p.PluginOptions().GetLocation().Path)
	}
	next(ctx, p)
}, nil, nil)

func protectLuaPaths(L *lua.LState, base string) {
	resolve := func(L *lua.LState, name string) string {
		filename := pathguard.Resolve(base, name)
		if filename == "" {
			L.RaiseError("%s not in script location", name)
		}
		return filename
	}
	L.SetGlobal("dofile", L.NewFunction(func(L *lua.LState) int {
		filename := resolve(L, L.CheckString(1))
		top := L.GetTop()
		if err := L.DoFile(filename); err != nil {
			L.RaiseError("%s", err)
		}
		return L.GetTop() - top
	}))
	L.SetGlobal("loadfile", L.NewFunction(func(L *lua.LState) int {
		filename := resolve(L, L.CheckString(1))
		fn, err := L.LoadFile(filename)
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(fn)
		return 1
	}))
	registry := L.Get(lua.RegistryIndex)
	oldLoaders := L.GetField(registry, "_LOADERS")
	loaders := L.CreateTable(2, 0)
	L.RawSetInt(loaders, 1, L.RawGetInt(oldLoaders.(*lua.LTable), 1))
	L.RawSetInt(loaders, 2, L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		filename := resolve(L, strings.ReplaceAll(name, ".", string(os.PathSeparator))+".lua")
		fn, err := L.LoadFile(filename)
		if err != nil {
			L.RaiseError("%s", err)
		}
		L.Push(fn)
		return 1
	}))
	L.SetField(registry, "_LOADERS", loaders)
}
