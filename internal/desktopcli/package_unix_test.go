//go:build !js

package desktopcli

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPlatformPackageConfig(t *testing.T) {
	for osName, formats := range map[string][]string{"windows": {"exe", "zip", "portable", "msi"}, "linux": {"zip", "tar.gz", "portable"}, "darwin": {"app", "zip"}} {
		for _, format := range formats {
			p, err := resolvePackageForOS(Config{Name: "demo"}, PackageConfig{Format: format}, osName)
			if err != nil {
				t.Fatal(osName, format, err)
			}
			want := "chrome"
			if osName == "windows" {
				want = "webview2"
			}
			if p.Backend != want {
				t.Fatalf("%s: backend %s, want %s", osName, p.Backend, want)
			}
		}
	}
	for _, test := range []struct{ os, format, backend string }{{"linux", "msi", "chrome"}, {"darwin", "portable", "chrome"}, {"windows", "app", "chrome"}, {"linux", "zip", "webview2"}, {"darwin", "zip", "webview2"}} {
		if _, err := resolvePackageForOS(Config{Name: "demo"}, PackageConfig{Format: test.format, Backend: test.backend}, test.os); err == nil {
			t.Fatalf("accepted %+v", test)
		}
	}
}

func TestMacInfoPlist(t *testing.T) {
	data := macInfoPlist(Config{Name: "A & B"}, PackageConfig{ID: "com.example.app", Version: "1.2.3"}, "A & B", "icon.icns")
	d := xml.NewDecoder(strings.NewReader(string(data)))
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
	}
	for _, part := range []string{"A &amp; B", "CFBundleExecutable", "com.example.app", "CFBundleIconFile", "icon.icns", "1.2.3", "APPL"} {
		if !strings.Contains(string(data), part) {
			t.Fatal(part)
		}
	}
}

func TestUnixArchives(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.MkdirAll(filepath.Join(source, "Demo.app", "Contents", "MacOS"), 0755); err != nil {
		t.Fatal(err)
	}
	entry := "Demo.app/Contents/MacOS/demo"
	if err := os.WriteFile(filepath.Join(source, filepath.FromSlash(entry)), []byte("native"), 0755); err != nil {
		t.Fatal(err)
	}
	linkName := "Demo.app/Contents/MacOS/current"
	hasLinks := os.Symlink("demo", filepath.Join(source, filepath.FromSlash(linkName))) == nil
	for _, format := range []string{"zip", "tar.gz"} {
		path := filepath.Join(root, "release."+format)
		if err := archiveUnix(ctx, source, path, format); err != nil {
			t.Fatal(err)
		}
		found, foundLink := false, false
		if format == "zip" {
			z, err := zip.OpenReader(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range z.File {
				if f.Name == entry {
					found = true
					if runtime.GOOS != "windows" && f.Mode().Perm()&0111 == 0 {
						t.Fatal("executable mode lost")
					}
				}
				if f.Name == linkName {
					foundLink = true
					if f.Mode()&os.ModeSymlink == 0 {
						t.Fatal("ZIP link mode lost")
					}
					r, e := f.Open()
					if e != nil {
						t.Fatal(e)
					}
					data, e := io.ReadAll(r)
					r.Close()
					if e != nil || string(data) != "demo" {
						t.Fatalf("bad ZIP link %q %v", data, e)
					}
				}
			}
			z.Close()
		} else {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			gz, err := gzip.NewReader(f)
			if err != nil {
				f.Close()
				t.Fatal(err)
			}
			r := tar.NewReader(gz)
			for {
				h, e := r.Next()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				if h.Name == entry {
					found = true
					if runtime.GOOS != "windows" && h.Mode&0111 == 0 {
						t.Fatal("executable mode lost")
					}
				}
				if h.Name == linkName {
					foundLink = true
					if h.Typeflag != tar.TypeSymlink || h.Linkname != "demo" {
						t.Fatal(h)
					}
				}
			}
			gz.Close()
			f.Close()
		}
		if !found || hasLinks != foundLink {
			t.Fatalf("%s: binary=%v link=%v", format, found, foundLink)
		}
	}
	if hasLinks {
		if err := copyUnixTree(ctx, source, filepath.Join(root, "copy")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("../outside", filepath.Join(source, "escape")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "outside"), []byte("private"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := copyUnixTree(ctx, source, filepath.Join(root, "unsafe")); err == nil {
			t.Fatal("accepted escaping link")
		}
		if err := archiveUnix(ctx, source, filepath.Join(root, "unsafe.zip"), "zip"); err == nil {
			t.Fatal("archived escaping link")
		}
	}
}

func TestUnixPackageNoBuild(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("requires native ELF or Mach-O")
	}
	root := t.TempDir()
	c := Config{Name: "Demo"}
	if err := os.Mkdir(filepath.Join(root, "dist"), 0755); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err = copyPackageFile(context.Background(), exe, exePath(root, c)); err != nil {
		t.Fatal(err)
	}
	formats := []string{"zip", "tar.gz", "portable"}
	if runtime.GOOS == "darwin" {
		formats = []string{"zip", "app"}
	}
	for _, format := range formats {
		p, err := resolvePackage(c, PackageConfig{Format: format})
		if err != nil {
			t.Fatal(err)
		}
		if err = packageApp(context.Background(), root, c, p, false, true); err != nil {
			t.Fatal(err)
		}
		base := "Demo-0.1.0-" + runtime.GOOS + "-" + runtime.GOARCH + "-chrome"
		suffix := "." + format
		if format == "portable" {
			suffix = "-portable"
		}
		path := filepath.Join(root, "dist", "packages", base+suffix)
		if _, err = os.Stat(path); err != nil {
			t.Fatal(err)
		}
		if format == "zip" || format == "tar.gz" {
			if _, err = os.Stat(path + ".sha256"); err != nil {
				t.Fatal(err)
			}
		}
		if format == "app" {
			if _, err = os.Stat(filepath.Join(path, "Contents", "Info.plist")); err != nil {
				t.Fatal(err)
			}
		}
	}
}
