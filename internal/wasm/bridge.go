//go:build js && wasm

package wasm

import (
	"context"
	"errors"
	"fmt"
	"syscall/js"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/api"
	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

// Bridge adapts the Host App Shell's ForgeShellBridge JS object to Go ports.
type Bridge struct {
	jsBridge js.Value
}

// NewBridge wraps a ForgeShellBridge js.Value.
func NewBridge(jsBridge js.Value) *Bridge {
	return &Bridge{jsBridge: jsBridge}
}

// Do executes an authenticated HTTP request via bridge.authorizedFetch.
func (b *Bridge) Do(ctx context.Context, req api.Request) (api.Response, error) {
	origin := b.jsBridge.Call("getApiOrigin").String()
	fullURL := origin + req.Path

	initObj := js.Global().Get("Object").New()
	initObj.Set("method", req.Method)
	if len(req.Headers) > 0 {
		hdrs := js.Global().Get("Object").New()
		for k, v := range req.Headers {
			hdrs.Set(k, v)
		}
		initObj.Set("headers", hdrs)
	}
	if len(req.Body) > 0 {
		initObj.Set("body", string(req.Body))
	}

	respVal, err := awaitPromise(ctx, b.jsBridge.Call("authorizedFetch", fullURL, initObj))
	if err != nil {
		return api.Response{}, err
	}

	status := respVal.Get("status").Int()
	textVal, err := awaitPromise(ctx, respVal.Call("text"))
	if err != nil {
		return api.Response{}, err
	}
	return api.Response{
		Status: status,
		Body:   []byte(textVal.String()),
	}, nil
}

// ReadAuth reads the current ForgeAuthSnapshot from bridge.getAuth().
func (b *Bridge) ReadAuth() domain.AuthSnapshot {
	return parseAuthSnapshot(b.jsBridge.Call("getAuth"))
}

// SubscribeAuth registers an auth listener and returns a cleanup callback.
func (b *Bridge) SubscribeAuth(fn func(domain.AuthSnapshot)) func() {
	cb := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 {
			fn(parseAuthSnapshot(args[0]))
		}
		return nil
	})
	unsub := b.jsBridge.Call("subscribeAuth", cb)
	return func() {
		if unsub.Type() == js.TypeFunction {
			unsub.Invoke()
		}
		cb.Release()
	}
}

// PushToast forwards a toast notification to the Host shell.
func (b *Bridge) PushToast(tone, title, description string) {
	b.jsBridge.Call("pushToast", tone, title, description)
}

// InvalidateQueries invalidates shared TanStack Query keys in the Host shell.
func (b *Bridge) InvalidateQueries(queryKey ...string) {
	arr := js.Global().Get("Array").New(len(queryKey))
	for i, k := range queryKey {
		arr.SetIndex(i, k)
	}
	b.jsBridge.Call("invalidateQueries", arr)
}

// Navigate triggers a Host router transition.
func (b *Bridge) Navigate(to string) {
	b.jsBridge.Call("navigate", to)
}

func parseAuthSnapshot(v js.Value) domain.AuthSnapshot {
	if !v.Truthy() {
		return domain.AuthSnapshot{}
	}
	snap := domain.AuthSnapshot{
		IsLoading:         v.Get("isLoading").Bool(),
		IsSteward:         v.Get("isSteward").Bool(),
		IsWorker:          v.Get("isWorker").Bool(),
		CanManageProfiles: v.Get("canManageProfiles").Bool(),
	}
	userVal := v.Get("user")
	if userVal.Truthy() {
		u := &domain.AuthUser{
			ID:          userVal.Get("id").String(),
			Email:       userVal.Get("email").String(),
			DisplayName: userVal.Get("display_name").String(),
			Status:      userVal.Get("status").String(),
		}
		rolesVal := userVal.Get("roles")
		if rolesVal.Truthy() {
			n := rolesVal.Length()
			u.Roles = make([]string, 0, n)
			for i := 0; i < n; i++ {
				u.Roles = append(u.Roles, rolesVal.Index(i).String())
			}
		}
		snap.User = u
	}
	return snap
}

func awaitPromise(ctx context.Context, promise js.Value) (js.Value, error) {
	type result struct {
		val js.Value
		err error
	}
	ch := make(chan result, 1)

	var onFulfilled, onRejected js.Func
	onFulfilled = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer onFulfilled.Release()
		defer onRejected.Release()
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		ch <- result{val: v}
		return nil
	})
	onRejected = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer onFulfilled.Release()
		defer onRejected.Release()
		msg := "request failed"
		if len(args) > 0 && args[0].Truthy() {
			if m := args[0].Get("message"); m.Type() == js.TypeString && m.String() != "" {
				msg = m.String()
			} else {
				msg = fmt.Sprint(args[0])
			}
		}
		ch <- result{err: errors.New(msg)}
		return nil
	})

	promise.Call("then", onFulfilled, onRejected)

	select {
	case res := <-ch:
		return res.val, res.err
	case <-ctx.Done():
		return js.Undefined(), ctx.Err()
	}
}
