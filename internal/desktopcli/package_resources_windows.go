//go:build windows

package desktopcli

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/23jdd/Linear/internal/desktopmeta"
	"golang.org/x/sys/windows"
)

var (
	resourceLoader      = windows.NewLazySystemDLL("kernel32.dll")
	beginUpdateResource = resourceLoader.NewProc("BeginUpdateResourceW")
	updateResource      = resourceLoader.NewProc("UpdateResourceW")
	endUpdateResource   = resourceLoader.NewProc("EndUpdateResourceW")
)

// stampPackage modifies only the staged executable, not the original build.
// It preserves any resources emitted by the Go linker.
func stampPackage(path, name string, p PackageConfig, icon string) error {
	version, err := versionResource(name, p)
	if err != nil {
		return err
	}
	filename, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	h, _, callErr := beginUpdateResource.Call(uintptr(unsafe.Pointer(filename)), 0)
	if h == 0 {
		return fmt.Errorf("linear: begin PE resource update: %w", callErr)
	}
	committed := false
	defer func() {
		if !committed {
			_, _, _ = endUpdateResource.Call(h, 1)
		}
	}()
	put := func(typ, id uintptr, data []byte) error {
		r, _, e := updateResource.Call(h, typ, id, 0x0409, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
		runtime.KeepAlive(data)
		if r == 0 {
			return fmt.Errorf("linear: PE resource %d/%d: %w", typ, id, e)
		}
		return nil
	}
	if err = put(16, 1, version); err != nil {
		return err
	} // RT_VERSION
	if err = put(10, desktopmeta.BackendResourceID, []byte(p.Backend)); err != nil {
		return err
	} // RT_RCDATA
	if icon != "" {
		group, images, err := readICO(icon)
		if err != nil {
			return err
		}
		for i, data := range images {
			if err = put(3, uintptr(2000+i), data); err != nil {
				return err
			}
		}
		for _, id := range []uintptr{1, 32512} {
			if err = put(14, id, group); err != nil {
				return err
			}
		}
	}
	r, _, callErr := endUpdateResource.Call(h, 0)
	committed = true // the handle has been closed even on commit failure
	if r == 0 {
		return fmt.Errorf("linear: commit PE resources: %w", callErr)
	}
	return nil
}
