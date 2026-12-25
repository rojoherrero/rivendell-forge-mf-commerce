//go:build js && wasm

package wasm

import (
	"context"
	"strconv"
	"sync/atomic"
	"syscall/js"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/api"
	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/ui"
)

// Mount binds a Go + WebAssembly Commerce instance to container and returns an unmount js.Func.
func Mount(container js.Value, jsBridge js.Value) js.Value {
	ctx, cancel := context.WithCancel(context.Background())
	var alive atomic.Bool
	alive.Store(true)

	bridge := NewBridge(jsBridge)
	client := api.NewClient(bridge)
	state := ui.NewState(bridge.ReadAuth())

	renderFull := func() {
		if !alive.Load() {
			return
		}
		container.Set("innerHTML", ui.RenderApp(state))
	}
	renderGrid := func() {
		if !alive.Load() {
			return
		}
		slot := container.Call("querySelector", `[data-slot="grid"]`)
		if slot.Truthy() {
			slot.Set("innerHTML", ui.RenderGrid(state))
		}
	}

	ctrl := ui.NewController(state, client, bridge, renderFull)

	unsubAuth := bridge.SubscribeAuth(func(snap domain.AuthSnapshot) {
		if alive.Load() {
			ctrl.SetAuth(snap)
		}
	})

	onClick := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !alive.Load() || len(args) == 0 {
			return nil
		}
		actionEl := findActionTarget(args[0].Get("target"), container)
		if !actionEl.Truthy() {
			return nil
		}
		action := getAttr(actionEl, "data-action")
		id := getAttr(actionEl, "data-id")
		index := getIntAttr(actionEl, "data-index", -1)
		go ui.HandleAction(ctx, ctrl, action, id, index)
		return nil
	})

	onInput := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !alive.Load() || len(args) == 0 {
			return nil
		}
		target := args[0].Get("target")
		field := getAttr(target, "data-field")
		if field == "" {
			return nil
		}
		index := getIntAttr(target, "data-index", -1)
		val := target.Get("value").String()
		res := ui.ApplyFieldUpdate(state, field, index, val)
		if res.GridRender {
			renderGrid()
		}
		return nil
	})

	onChange := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !alive.Load() || len(args) == 0 {
			return nil
		}
		target := args[0].Get("target")
		field := getAttr(target, "data-field")
		if field == "" {
			return nil
		}
		index := getIntAttr(target, "data-index", -1)
		val := target.Get("value").String()
		res := ui.ApplyFieldUpdate(state, field, index, val)
		if res.Refresh {
			go ctrl.Refresh(ctx)
		} else if res.FullRender {
			renderFull()
		}
		return nil
	})

	onSubmit := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !alive.Load() || len(args) == 0 {
			return nil
		}
		event := args[0]
		event.Call("preventDefault")
		form := event.Get("target")
		formName := getAttr(form, "data-form")
		if formName != "" {
			go ui.HandleFormSubmit(ctx, ctrl, formName)
		}
		return nil
	})

	onKeyDown := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !alive.Load() || len(args) == 0 {
			return nil
		}
		event := args[0]
		key := event.Get("key").String()
		if key == "Escape" {
			ui.HandleEscape(ctrl)
			return nil
		}
		if key == "Enter" || key == " " {
			target := event.Get("target")
			if getAttr(target, "data-action") == "select-commission" {
				event.Call("preventDefault")
				id := getAttr(target, "data-id")
				go ui.HandleAction(ctx, ctrl, "select-commission", id, -1)
			}
		}
		return nil
	})

	doc := js.Global().Get("document")
	container.Call("addEventListener", "click", onClick)
	container.Call("addEventListener", "input", onInput)
	container.Call("addEventListener", "change", onChange)
	container.Call("addEventListener", "submit", onSubmit)
	doc.Call("addEventListener", "keydown", onKeyDown)

	renderFull()
	go ctrl.LoadInitial(ctx)

	var unmount js.Func
	unmount = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		if !alive.CompareAndSwap(true, false) {
			return nil
		}
		cancel()
		unsubAuth()
		container.Call("removeEventListener", "click", onClick)
		container.Call("removeEventListener", "input", onInput)
		container.Call("removeEventListener", "change", onChange)
		container.Call("removeEventListener", "submit", onSubmit)
		doc.Call("removeEventListener", "keydown", onKeyDown)
		container.Set("innerHTML", "")

		onClick.Release()
		onInput.Release()
		onChange.Release()
		onSubmit.Release()
		onKeyDown.Release()
		unmount.Release()
		return nil
	})
	return unmount.Value
}

func findActionTarget(target, boundary js.Value) js.Value {
	cur := target
	for cur.Truthy() && !cur.Equal(boundary) {
		if getAttr(cur, "data-action") != "" {
			return cur
		}
		if getAttr(cur, "data-stop-propagation") == "true" {
			return js.Null()
		}
		cur = cur.Get("parentElement")
	}
	return js.Null()
}

func getAttr(el js.Value, name string) string {
	if !el.Truthy() || el.Get("getAttribute").Type() != js.TypeFunction {
		return ""
	}
	v := el.Call("getAttribute", name)
	if v.Type() != js.TypeString {
		return ""
	}
	return v.String()
}

func getIntAttr(el js.Value, name string, fallback int) int {
	raw := getAttr(el, name)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}
