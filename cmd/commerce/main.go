//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/wasm"
)

func main() {
	mountFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 2 {
			return js.Undefined()
		}
		return wasm.Mount(args[0], args[1])
	})
	js.Global().Set("__forgeCommerceMount", mountFn)

	if ready := js.Global().Get("__forgeCommerceReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}

	select {}
}
