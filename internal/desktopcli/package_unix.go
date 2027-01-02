//go:build !js

package desktopcli

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"debug/elf"
	"debug/macho"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/23jdd/Linear/internal/desktopgen"
)

// Linux and macOS packages are built on the target OS, not cross-packaged.
func packageUnix(ctx context.Context, root string, c Config, p PackageConfig, debug, noBuild bool) error {
	var cefDir, icon string
	var err error
	if p.Backend == "cef" {
		cefDir, err = validateUnixCEF(root, p.CEFDir, runtime.GOOS, runtime.GOARCH)
		if err != nil {
			return err
		}
	}
	if p.Icon != "" {
		icon, err = packageSourcePath(root, p.Icon)
		if err != nil {
			return err
		}
		if err = regularFile(icon); err != nil {
			return err
		}
		ext := strings.ToLower(filepath.Ext(icon))
		if runtime.GOOS == "darwin" && ext != ".icns" || runtime.GOOS == "linux" && ext != ".png" && ext != ".svg" {
			return errors.New("linear: package icon must be .icns on macOS or .png/.svg on Linux")
		}
	}
	out, err := packageDirectory(root, "dist", "packages")
	if err != nil {
		return err
	}
	if _, err = packageDirectory(root, ".linear"); err != nil {
		return err
	}
	base := fmt.Sprintf("%s-%s-%s-%s-%s", c.Name, p.Version, runtime.GOOS, runtime.GOARCH, p.Backend)
	if debug {
		base += "-debug"
	}
	stage, err := makeStage(root)
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	bundle := filepath.Join(stage, "bundle")
	if err = os.Mkdir(bundle, 0755); err != nil {
		return err
	}
	input := exePath(root, c)
	if !noBuild {
		if err = desktopgen.Generate(root, c.Services, c.Bindings); err != nil {
			return err
		}
		wasmStage := filepath.Join(stage, "wasm")
		if err = os.Mkdir(wasmStage, 0755); err != nil {
			return err
		}
		if err = wasm(ctx, root, c, wasmStage, debug); err != nil {
			return err
		}
		if err = publish(wasmStage, filepath.Join(root, c.Assets)); err != nil {
			return err
		}
		input = filepath.Join(stage, "input")
		if err = native(ctx, root, c, input, debug); err != nil {
			return err
		}
	} else if err = regularFile(input); err != nil {
		return fmt.Errorf("linear: no existing build; run linear build or omit -no-build: %w", err)
	}
	if err = validateUnixBinary(input, runtime.GOOS, runtime.GOARCH); err != nil {
		return err
	}
	appName := filepath.Base(exePath(root, c))
	appDir := bundle
	var macApp string
	if runtime.GOOS == "darwin" {
		macApp = filepath.Join(bundle, c.Name+".app")
		appDir = filepath.Join(macApp, "Contents", "MacOS")
		if err = os.MkdirAll(appDir, 0755); err != nil {
			return err
		}
		resources := filepath.Join(macApp, "Contents", "Resources")
		if err = os.Mkdir(resources, 0755); err != nil {
			return err
		}
		iconName := ""
		if icon != "" {
			iconName = "icon.icns"
			if err = copyPackageFile(ctx, icon, filepath.Join(resources, iconName)); err != nil {
				return err
			}
		}
		if err = os.WriteFile(filepath.Join(macApp, "Contents", "Info.plist"), macInfoPlist(c, p, appName, iconName), 0644); err != nil {
			return err
		}
	} else if icon != "" {
		if err = copyPackageFile(ctx, icon, filepath.Join(appDir, "icon"+strings.ToLower(filepath.Ext(icon)))); err != nil {
			return err
		}
	}
	binary := filepath.Join(appDir, appName)
	if err = copyPackageFile(ctx, input, binary); err != nil {
		return err
	}
	if err = os.Chmod(binary, 0755); err != nil {
		return err
	}
	if cefDir != "" {
		printInfo("Copying CEF runtime...")
		dest := filepath.Join(appDir, "cef")
		if runtime.GOOS == "darwin" {
			if err = os.Mkdir(dest, 0755); err != nil {
				return err
			}
			dest = filepath.Join(dest, "cefclient.app")
		}
		if err = copyUnixTree(ctx, cefDir, dest); err != nil {
			return err
		}
	}
	// The adjacent manifest selects the backend without modifying the binary.
	if err = writePackageManifest(appDir, c, p, appName); err != nil {
		return err
	}
	if p.Format == "app" || p.Format == "portable" {
		source, name := bundle, base+"-portable"
		if p.Format == "app" {
			source, name = macApp, base+".app"
		}
		target := filepath.Join(out, name)
		if _, e := os.Lstat(target); e == nil {
			return fmt.Errorf("linear: package already exists: %s (change the version or move the old package)", target)
		} else if !os.IsNotExist(e) {
			return e
		}
		if err = os.Rename(source, target); err != nil {
			return err
		}
		printSuccess("Packaged: %s", target)
		return nil
	}
	target := filepath.Join(out, base+"."+p.Format)
	temp := filepath.Join(stage, "release."+p.Format)
	if err = archiveUnix(ctx, bundle, temp, p.Format); err != nil {
		return err
	}
	if info, e := os.Lstat(target); e == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("linear: refusing to replace non-regular package %s", target)
	} else if e != nil && !os.IsNotExist(e) {
		return e
	}
	if err = replaceExecutable(temp, target); err != nil {
		return err
	}
	if err = writePackageChecksum(ctx, target); err != nil {
		return err
	}
	printSuccess("Packaged: %s", target)
	return nil
}

func macInfoPlist(c Config, p PackageConfig, exe, icon string) []byte {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n<plist version=\"1.0\"><dict>\n")
	for _, pair := range [][2]string{{"CFBundleName", c.Name}, {"CFBundleDisplayName", c.Name}, {"CFBundleIdentifier", p.ID}, {"CFBundleExecutable", exe}, {"CFBundlePackageType", "APPL"}, {"CFBundleShortVersionString", p.Version}, {"CFBundleVersion", p.Version}} {
		fmt.Fprintf(&b, "<key>%s</key><string>", pair[0])
		_ = xml.EscapeText(&b, []byte(pair[1]))
		b.WriteString("</string>\n")
	}
	if icon != "" {
		b.WriteString("<key>CFBundleIconFile</key><string>")
		_ = xml.EscapeText(&b, []byte(icon))
		b.WriteString("</string>\n")
	}
	b.WriteString("<key>NSHighResolutionCapable</key><true/>\n</dict></plist>\n")
	return []byte(b.String())
}

func validateUnixBinary(path, goos, arch string) error {
	if goos == "linux" {
		expected, ok := map[string]elf.Machine{"386": elf.EM_386, "amd64": elf.EM_X86_64, "arm64": elf.EM_AARCH64, "arm": elf.EM_ARM, "riscv64": elf.EM_RISCV, "ppc64le": elf.EM_PPC64, "s390x": elf.EM_S390}[arch]
		if ok {
			if f, err := elf.Open(path); err == nil {
				defer f.Close()
				if f.Machine == expected {
					return nil
				}
			}
		}
	} else if goos == "darwin" {
		expected, ok := map[string]macho.Cpu{"amd64": macho.CpuAmd64, "arm64": macho.CpuArm64}[arch]
		if ok {
			if f, err := macho.Open(path); err == nil {
				defer f.Close()
				if f.Cpu == expected {
					return nil
				}
			}
			if f, err := macho.OpenFat(path); err == nil {
				defer f.Close()
				for _, a := range f.Arches {
					if a.Cpu == expected {
						return nil
					}
				}
			}
		}
	}
	return fmt.Errorf("linear: %s is not a valid %s/%s binary", path, goos, arch)
}

func validateUnixCEF(root, dir, goos, arch string) (string, error) {
	path, err := packageSourcePath(root, dir)
	if err != nil {
		return "", err
	}
	if goos == "darwin" && !strings.HasSuffix(filepath.Base(path), ".app") {
		path = filepath.Join(path, "cefclient.app")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("linear: CEF runtime must be a real directory")
	}
	if under(filepath.Join(root, ".linear"), path) || under(filepath.Join(root, "dist", "packages"), path) {
		return "", errors.New("linear: CEF runtime must not contain staging/output directories")
	}
	var binaries, required []string
	if goos == "darwin" {
		binaries = []string{"Contents/MacOS/cefclient", "Contents/Frameworks/Chromium Embedded Framework.framework/Chromium Embedded Framework"}
		required = []string{"Contents/Info.plist"}
	} else {
		binaries = []string{"cefclient", "libcef.so"}
		required = []string{"icudtl.dat"}
		if s, e := os.Stat(filepath.Join(path, "locales")); e != nil || !s.IsDir() {
			return "", errors.New("linear: CEF runtime missing locales directory")
		}
	}
	for _, name := range append(binaries, required...) {
		p := filepath.Join(path, filepath.FromSlash(name))
		resolved, e := filepath.EvalSymlinks(p)
		realRoot, rootErr := filepath.EvalSymlinks(path)
		if e != nil || rootErr != nil || !under(resolved, realRoot) || regularFile(resolved) != nil {
			return "", fmt.Errorf("linear: incomplete or unsafe CEF runtime: %s", name)
		}
	}
	for _, name := range binaries {
		if err = validateUnixBinary(filepath.Join(path, filepath.FromSlash(name)), goos, arch); err != nil {
			return "", err
		}
	}
	return path, nil
}

// CEF frameworks use relative symbolic links. Preserve only links whose final
// resolved target AND lexical target remain inside the original runtime tree.
func safeUnixLink(root, path string) (string, error) {
	link, err := os.Readlink(path)
	if err != nil {
		return "", err
	}
	if filepath.IsAbs(link) || filepath.VolumeName(link) != "" || !under(filepath.Clean(filepath.Join(filepath.Dir(path), link)), root) {
		return "", fmt.Errorf("linear: unsafe package symlink %s", path)
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || !under(resolved, realRoot) {
		return "", fmt.Errorf("linear: dangling or escaping package symlink %s", path)
	}
	return link, nil
}

func copyUnixTree(ctx context.Context, source, dest string) error {
	return filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if !under(target, dest) {
			return errors.New("linear: unsafe package path")
		}
		if d.Type()&os.ModeSymlink != 0 {
			link, e := safeUnixLink(source, path)
			if e != nil {
				return e
			}
			return os.Symlink(link, target)
		}
		if d.IsDir() {
			return os.Mkdir(target, 0755)
		}
		return copyPackageFile(ctx, path, target)
	})
}

// Archive directory entries, executable permissions and relative symlinks.
// ZIP stores symlink targets as entry data; tar uses the standard Linkname.
func archiveUnix(ctx context.Context, source, target, format string) error {
	f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	var zw *zip.Writer
	var tw *tar.Writer
	var gz *gzip.Writer
	if format == "zip" {
		zw = zip.NewWriter(f)
	} else if format == "tar.gz" {
		gz = gzip.NewWriter(f)
		tw = tar.NewWriter(gz)
	} else {
		f.Close()
		return fmt.Errorf("linear: unsupported archive format %s", format)
	}
	err = filepath.WalkDir(source, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if e = ctx.Err(); e != nil {
			return e
		}
		if path == source {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(source, path)
		if e != nil {
			return e
		}
		name := filepath.ToSlash(rel)
		link := ""
		if info.Mode()&os.ModeSymlink != 0 {
			link, e = safeUnixLink(source, path)
			if e != nil {
				return e
			}
		} else if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("linear: unsafe archive entry %s", path)
		}
		var w io.Writer
		if zw != nil {
			h, e := zip.FileInfoHeader(info)
			if e != nil {
				return e
			}
			h.Name = name
			if info.IsDir() {
				h.Name += "/"
			} else if link == "" {
				h.Method = zip.Deflate
			}
			w, e = zw.CreateHeader(h)
			if e != nil {
				return e
			}
			if link != "" {
				_, e = io.WriteString(w, link)
				return e
			}
		} else {
			h, e := tar.FileInfoHeader(info, link)
			if e != nil {
				return e
			}
			h.Name = name
			if info.IsDir() {
				h.Name += "/"
			}
			if e = tw.WriteHeader(h); e != nil {
				return e
			}
			w = tw
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		in, e := os.Open(path)
		if e != nil {
			return e
		}
		defer in.Close()
		_, e = io.Copy(w, contextReader{ctx, in})
		return e
	})
	if zw != nil {
		err = errors.Join(err, zw.Close())
	} else {
		err = errors.Join(err, tw.Close(), gz.Close())
	}
	return errors.Join(err, f.Close())
}
