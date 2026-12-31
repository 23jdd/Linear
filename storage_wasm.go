//go:build js && wasm

package ui

import (
	"fmt"
	"sort"
	"syscall/js"
)

// LocalStorage stores strings persistently for the current browser origin.
// It is synchronous and may be unavailable in restricted browser contexts.
var LocalStorage LocalStorageStore

// LocalStorageStore is the origin-scoped, synchronous string store.
type LocalStorageStore struct{}

func storageOperation(fn func(js.Value) js.Value) (js.Value, error) {
	// Reflect.get is invoked through Value.Call so exceptions from the browser's
	// localStorage getter (for example SecurityError) become Go js.Error values.
	storage, err := jsOperation(func() js.Value {
		return js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
	})
	if err != nil {
		return js.Undefined(), err
	}
	if storage.IsUndefined() || storage.IsNull() {
		return js.Undefined(), fmt.Errorf("local storage is not available")
	}
	return jsOperation(func() js.Value { return fn(storage) })
}

// Set stores a key/value pair. It returns an error if access is blocked or
// the browser's storage quota is exceeded.
func (LocalStorageStore) Set(key, value string) error {
	_, err := storageOperation(func(storage js.Value) js.Value { return storage.Call("setItem", key, value) })
	return err
}

// Get returns the stored value and true even if the value is an empty string.
// Missing keys and unavailable storage return ("", false).
func (LocalStorageStore) Get(key string) (string, bool) {
	value, err := storageOperation(func(storage js.Value) js.Value { return storage.Call("getItem", key) })
	if err != nil || value.IsNull() || value.IsUndefined() {
		return "", false
	}
	return value.String(), true
}

// Remove deletes a key from this origin's local storage.
func (LocalStorageStore) Remove(key string) error {
	_, err := storageOperation(func(storage js.Value) js.Value { return storage.Call("removeItem", key) })
	return err
}

// Clear deletes every local storage key for this origin, not only Linear keys.
func (LocalStorageStore) Clear() error {
	_, err := storageOperation(func(storage js.Value) js.Value { return storage.Call("clear") })
	return err
}

// Keys returns a sorted snapshot of the keys, or nil if storage is unavailable.
func (LocalStorageStore) Keys() []string {
	var keys []string
	_, err := storageOperation(func(storage js.Value) js.Value {
		length := storage.Get("length").Int()
		keys = make([]string, 0, length)
		for i := 0; i < length; i++ {
			key := storage.Call("key", i)
			if key.Type() == js.TypeString {
				keys = append(keys, key.String())
			}
		}
		return js.Undefined()
	})
	if err != nil {
		return nil
	}
	sort.Strings(keys)
	return keys
}
