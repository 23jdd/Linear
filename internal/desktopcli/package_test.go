//go:build !js

package desktopcli

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageConfig(t *testing.T) {
	cfg := Config{Name: "my-app", Package: &PackageConfig{Format: "portable", Backend: "cef", CEFDir: "cef", Version: "1.2.3", Publisher: "Example", ID: "com.example.app"}}
	got, err := resolveWindowsPackage(cfg, PackageConfig{Format: "zip", Version: "2.0.0"})
	if err != nil || got.Format != "zip" || got.Version != "2.0.0" || got.Backend != "cef" || got.ID != "com.example.app" {
		t.Fatalf("%+v %v", got, err)
	}
	for _, p := range []PackageConfig{
		{Format: "unknown"}, {Backend: "unknown"}, {Backend: "cef"}, {Backend: "cef", Format: "exe", CEFDir: "cef"}, {Version: "../evil"}, {Version: "1.2"}, {Version: "1.2.65536"}, {Version: "256.1.1", Format: "msi"}, {ID: "../evil"},
	} {
		if _, err = resolveWindowsPackage(Config{Name: "app"}, p); err == nil {
			t.Fatalf("accepted %+v", p)
		}
	}
	for _, name := range []string{"CON", "NUL", "foo?bar", "app."} {
		if _, err = resolveWindowsPackage(Config{Name: name}, PackageConfig{}); err == nil {
			t.Fatalf("accepted %s", name)
		}
	}
	if _, err = resolveWindowsPackage(Config{Name: "My App"}, PackageConfig{}); err != nil {
		t.Fatal(err)
	}
}

func TestPackageBundleAndWiX(t *testing.T) {
	root := t.TempDir()
	runtimeDir := filepath.Join(root, "cef-runtime")
	if err := os.MkdirAll(filepath.Join(runtimeDir, "locales"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cefclient.exe", "libcef.dll", "icudtl.dat", "locales/en-US.pak"} {
		if err := os.WriteFile(filepath.Join(runtimeDir, filepath.FromSlash(name)), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	c := Config{Name: "My App"}
	p, err := resolveWindowsPackage(c, PackageConfig{Backend: "cef", CEFDir: runtimeDir, Publisher: "A & B", ID: "com.example.app"})
	if err != nil {
		t.Fatal(err)
	}
	source, err := validateCEF(root, p)
	if err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(root, "bundle")
	if err = os.Mkdir(bundle, 0755); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(bundle, "My App.exe"), []byte("exe"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = copyPackageTree(context.Background(), source, filepath.Join(bundle, "cef")); err != nil {
		t.Fatal(err)
	}
	if err = writePackageManifest(bundle, c, p, "My App.exe"); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "release.zip")
	if err = zipPackage(context.Background(), bundle, archive); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	found := map[string]bool{}
	for _, f := range z.File {
		found[f.Name] = true
		if strings.HasPrefix(f.Name, "/") || strings.Contains(f.Name, "../") || strings.Contains(f.Name, "\\") {
			t.Fatal(f.Name)
		}
	}
	for _, name := range []string{"My App.exe", "cef/cefclient.exe", "cef/libcef.dll", "cef/locales/en-US.pak", "linear-package.json", "README.txt"} {
		if !found[name] {
			t.Fatal("missing ZIP entry", name)
		}
	}
	wxs, err := wixSource(bundle, c, p, "", "My App.exe", "x64")
	if err != nil {
		t.Fatal(err)
	}
	d := xml.NewDecoder(strings.NewReader(wxs))
	for {
		_, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []string{"ProgramFiles6432Folder", "ComponentRef", "AppShortcut", "MajorUpgrade", "A &amp; B"} {
		if !strings.Contains(wxs, s) {
			t.Fatal("missing WiX element", s)
		}
	}
	p.Version = "2.0.0"
	wxs2, err := wixSource(bundle, c, p, "", "My App.exe", "x64")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Replace(wxs2, `Version="2.0.0"`, `Version="0.1.0"`, 1) != wxs {
		t.Fatal("installer identity changed between versions")
	}
}

// A valid 1x1, 32-bit DIB icon, sufficient to verify resource stamping.
func testICO() []byte {
	data := make([]byte, 22+48)
	binary.LittleEndian.PutUint16(data[2:], 1)
	binary.LittleEndian.PutUint16(data[4:], 1)
	data[6] = 1
	data[7] = 1
	binary.LittleEndian.PutUint16(data[10:], 1)
	binary.LittleEndian.PutUint16(data[12:], 32)
	binary.LittleEndian.PutUint32(data[14:], 48)
	binary.LittleEndian.PutUint32(data[18:], 22)
	binary.LittleEndian.PutUint32(data[22:], 40)
	binary.LittleEndian.PutUint32(data[26:], 1)
	binary.LittleEndian.PutUint32(data[30:], 2)
	binary.LittleEndian.PutUint16(data[34:], 1)
	binary.LittleEndian.PutUint16(data[36:], 32)
	binary.LittleEndian.PutUint32(data[42:], 4)
	copy(data[62:], []byte{0xff, 0x33, 0x77, 0xff})
	return data
}

func TestPEVersionAndICO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.ico")
	if err := os.WriteFile(path, testICO(), 0644); err != nil {
		t.Fatal(err)
	}
	group, images, err := readICO(path)
	if err != nil || len(images) != 1 || len(group) != 20 || binary.LittleEndian.Uint16(group[18:]) != 2000 {
		t.Fatalf("%x %v", group, err)
	}
	bad := testICO()
	binary.LittleEndian.PutUint32(bad[18:], 999)
	if err = os.WriteFile(path, bad, 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err = readICO(path); err == nil {
		t.Fatal("accepted invalid ICO")
	}
	resource, err := versionResource("Test App", PackageConfig{Version: "1.2.3", Publisher: "Linear"})
	if err != nil {
		t.Fatal(err)
	}
	if int(binary.LittleEndian.Uint16(resource)) != len(resource) || !bytes.Contains(resource, utf16Bytes("1.2.3.0")) {
		t.Fatal("invalid version resource")
	}
}

func resolveWindowsPackage(c Config, p PackageConfig) (PackageConfig, error) {
	return resolvePackageForOS(c, p, "windows")
}
