//go:build windows

package desktop

import (
	"unsafe"

	"github.com/23jdd/Linear/internal/desktopmeta"
	"golang.org/x/sys/windows"
)

// PackagedBackend reports the CLI-selected backend embedded in the current
// application executable. An explicitly configured Options.Backend takes precedence.
func PackagedBackend() string {
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	module, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	if module == 0 {
		return ""
	}
	res, _, _ := kernel.NewProc("FindResourceW").Call(module, desktopmeta.BackendResourceID, 10)
	if res == 0 {
		return ""
	}
	size, _, _ := kernel.NewProc("SizeofResource").Call(module, res)
	if size == 0 || size > 16 {
		return ""
	}
	h, _, _ := kernel.NewProc("LoadResource").Call(module, res)
	if h == 0 {
		return ""
	}
	p, _, _ := kernel.NewProc("LockResource").Call(h)
	if p == 0 {
		return ""
	}
	s := string(unsafe.Slice((*byte)(unsafe.Pointer(p)), int(size)))
	switch s {
	case "webview2", "chrome", "cef":
		return s
	}
	return ""
}
