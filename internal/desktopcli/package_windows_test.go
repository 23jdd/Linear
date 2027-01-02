//go:build windows

package desktopcli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/23jdd/Linear/desktop"
	"golang.org/x/sys/windows"
)

func TestPackageMetadataProbe(t *testing.T) {
	if os.Getenv("LINEAR_PACKAGE_TEST_PROBE") != "1" {
		t.Skip("probe runs from a stamped executable")
	}
	if backend := desktop.PackagedBackend(); backend != "chrome" {
		t.Fatalf("packaged backend = %q", backend)
	}
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	module, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	for _, resource := range [][2]uintptr{{1, 16}, {1, 14}, {32512, 14}, {2000, 3}} {
		if h, _, _ := kernel.NewProc("FindResourceW").Call(module, resource[0], resource[1]); h == 0 {
			t.Fatalf("missing PE resource %v", resource)
		}
	}
}

func TestStampExecutableResources(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err = validatePEMachine(exe, runtime.GOARCH); err != nil {
		t.Fatal(err)
	}
	other := "arm64"
	if runtime.GOARCH == "arm64" {
		other = "amd64"
	}
	if err = validatePEMachine(exe, other); err == nil {
		t.Fatal("accepted a mismatched PE architecture")
	}
	root := t.TempDir()
	stamped := filepath.Join(root, "packaged-test.exe")
	if err = copyPackageFile(context.Background(), exe, stamped); err != nil {
		t.Fatal(err)
	}
	icon := filepath.Join(root, "app.ico")
	if err = os.WriteFile(icon, testICO(), 0644); err != nil {
		t.Fatal(err)
	}
	p := PackageConfig{Version: "1.2.3", Backend: "chrome", Publisher: "Linear"}
	if err = stampPackage(stamped, "LinearTest", p, icon); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(stamped, "-test.run=^TestPackageMetadataProbe$")
	cmd.Env = append(os.Environ(), "LINEAR_PACKAGE_TEST_PROBE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
