package engine

import (
	"fmt"
	"io/fs"
	"path"

	lua "github.com/yuin/gopher-lua"
)

func (e *Engine) RunScript(name string) error {
	return e.runScript(name, nil)
}

func (e *Engine) runScript(name string, globals map[string]lua.LValue) error {
	src, err := fs.ReadFile(e.fsys, path.Join("scripts", name))
	if err != nil {
		return err
	}
	L := lua.NewState()
	defer L.Close()
	L.SetContext(e.ctx)
	e.register(L)
	for k, v := range globals {
		L.SetGlobal(k, v)
	}

	if err := L.DoString(string(src)); err != nil {
		if e.ctx.Err() != nil {
			return ErrStopped
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func (e *Engine) register(L *lua.LState) {
	L.SetGlobal("hive_slot", lua.LNumber(e.cfg.HiveSlot))
	L.SetGlobal("move_speed", lua.LNumber(e.cfg.MoveSpeed))
	L.SetGlobal("move_method", lua.LString(e.cfg.MoveMethod))
	L.SetGlobal("hive_bees", lua.LNumber(e.cfg.HiveBees))

	fns := map[string]lua.LGFunction{
		"walk":    wrap(func(L *lua.LState) error { return e.Walk(float64(L.CheckNumber(1)), strArgs(L, 2)...) }),
		"hold":    wrap(func(L *lua.LState) error { return e.Hold(strArgs(L, 1)...) }),
		"release": wrap(func(L *lua.LState) error { return e.Release(strArgs(L, 1)...) }),
		"sleep":   wrap(func(L *lua.LState) error { return e.Sleep(float64(L.CheckNumber(1))) }),
		"move":    wrap(func(L *lua.LState) error { return e.Travel(float64(L.CheckNumber(1))) }),
		"rotate":  wrap(func(L *lua.LState) error { return e.Camera(L.CheckString(1), L.OptInt(2, 1)) }),
		"zoom":    wrap(func(L *lua.LState) error { return e.Camera(L.CheckString(1), L.OptInt(2, 1)) }),
		"home":    wrap(func(L *lua.LState) error { return e.Home() }),
		"jump": wrap(func(L *lua.LState) error {
			if L.GetTop() == 0 {
				return e.Tap("space")
			}
			var steps [][]any
			for i := 1; i <= L.GetTop(); i++ {
				t := L.CheckTable(i)
				step := []any{float64(lua.LVAsNumber(t.RawGetInt(1)))}
				for j := 2; j <= t.Len(); j++ {
					step = append(step, lua.LVAsString(t.RawGetInt(j)))
				}
				steps = append(steps, step)
			}
			return e.JumpWalk(steps)
		}),
		"goto_ramp":    wrap(func(L *lua.LState) error { return e.GotoRamp() }),
		"climb_cannon": wrap(func(L *lua.LState) error { return e.ClimbCannon() }),
		"reset":        wrap(func(L *lua.LState) error { return e.Reset() }),
		"from_slot":    wrap(func(L *lua.LState) error { return e.FromSlot(L.CheckInt(1)) }),
		"to_slot":      wrap(func(L *lua.LState) error { return e.ToSlot(L.CheckInt(1)) }),
		"goto_cannon":  wrap(func(L *lua.LState) error { return e.GotoCannon() }),
		"tap": wrap(func(L *lua.LState) error {
			if n := L.OptInt(2, 1); n > 1 {
				return e.QuickTaps(L.CheckString(1), n)
			}
			return e.Tap(L.CheckString(1))
		}),
		"bag":     func(L *lua.LState) int { L.Push(lua.LNumber(e.Bag())); return 1 },
		"targets": e.luaTargets,
		"log": func(L *lua.LState) int {
			e.Log.Print(L.CheckString(1))
			return 0
		},
		"see": func(L *lua.LState) int {
			ok, err := e.See(L.CheckString(1))
			if err != nil {
				L.RaiseError("%v", err)
			}
			L.Push(lua.LBool(ok))
			return 1
		},
		"wait_for": func(L *lua.LState) int {
			ok, err := e.WaitFor(L.CheckString(1), true, float64(L.OptNumber(2, 5000)))
			if err != nil {
				L.RaiseError("%v", err)
			}
			L.Push(lua.LBool(ok))
			return 1
		},
	}
	for name, fn := range fns {
		L.SetGlobal(name, L.NewFunction(fn))
	}
}

func wrap(f func(L *lua.LState) error) lua.LGFunction {
	return func(L *lua.LState) int {
		if err := f(L); err != nil {
			L.RaiseError("%v", err)
		}
		return 0
	}
}

func strArgs(L *lua.LState, from int) []string {
	var out []string
	for i := from; i <= L.GetTop(); i++ {
		out = append(out, L.CheckString(i))
	}
	return out
}
