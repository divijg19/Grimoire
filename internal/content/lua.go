package content

import (
	"context"
	"fmt"
	"strings"
	"time"

	lua "github.com/yuin/gopher-lua"
)

const luaTimeout = 5 * time.Second

func newSandbox() (*lua.LState, context.CancelFunc) {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	lua.OpenBase(L)
	lua.OpenTable(L)
	lua.OpenString(L)
	lua.OpenMath(L)

	for _, name := range []string{
		"dofile", "loadfile", "load", "loadstring", "require", "collectgarbage", "print",
	} {
		L.SetGlobal(name, lua.LNil)
	}
	if math := L.GetGlobal("math"); math.Type() == lua.LTTable {
		mt := math.(*lua.LTable)
		mt.RawSetString("random", lua.LNil)
		mt.RawSetString("randomseed", lua.LNil)
	}

	ctx, cancel := context.WithTimeout(context.Background(), luaTimeout)
	L.SetContext(ctx)
	return L, cancel
}

// withLua runs a Lua chunk in the sandbox and hands its returned table to fn
// while the state is still alive.
func withLua(src, name string, fn func(root *lua.LTable) error) error {
	L, cancel := newSandbox()
	defer cancel()
	defer L.Close()

	chunk, err := L.Load(strings.NewReader(src), name)
	if err != nil {
		return err
	}
	L.Push(chunk)
	if err := L.PCall(0, 1, nil); err != nil {
		return err
	}

	ret := L.Get(-1)
	root, ok := ret.(*lua.LTable)
	if !ok {
		return fmt.Errorf("%s must return a table", name)
	}
	return fn(root)
}

func luaField(t *lua.LTable, name string) lua.LValue {
	if t == nil {
		return lua.LNil
	}
	return t.RawGetString(name)
}

func luaString(t *lua.LTable, name string) string {
	if v, ok := luaField(t, name).(lua.LString); ok {
		return string(v)
	}
	return ""
}

func luaInt(t *lua.LTable, name string) int {
	if v, ok := luaField(t, name).(lua.LNumber); ok {
		return int(v)
	}
	return 0
}

func luaFloat(t *lua.LTable, name string) float64 {
	if v, ok := luaField(t, name).(lua.LNumber); ok {
		return float64(v)
	}
	return 0
}

func luaBool(t *lua.LTable, name string) bool {
	if v, ok := luaField(t, name).(lua.LBool); ok {
		return bool(v)
	}
	return false
}

func luaTable(t *lua.LTable, name string) *lua.LTable {
	if v, ok := luaField(t, name).(*lua.LTable); ok {
		return v
	}
	return nil
}

func luaStringList(t *lua.LTable, name string) []string {
	tbl := luaTable(t, name)
	if tbl == nil {
		return nil
	}
	out := make([]string, 0, tbl.Len())
	for i := 1; i <= tbl.Len(); i++ {
		if v, ok := tbl.RawGetInt(i).(lua.LString); ok {
			out = append(out, string(v))
		}
	}
	return out
}
