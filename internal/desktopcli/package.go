//go:build !js

package desktopcli

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/23jdd/Linear/internal/desktopgen"
)

// PackageConfig describes the distributable, independently of development builds.
type PackageConfig struct {
	Format    string `json:"format,omitempty"`
	Backend   string `json:"backend,omitempty"`
	Version   string `json:"version,omitempty"`
	Publisher string `json:"publisher,omitempty"`
	ID        string `json:"id,omitempty"`
	Icon      string `json:"icon,omitempty"`
	CEFDir    string `json:"cefDir,omitempty"`
}

var packageID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func resolvePackage(c Config, override PackageConfig) (PackageConfig, error) {
	return resolvePackageForOS(c, override, runtime.GOOS)
}

func resolvePackageForOS(c Config, override PackageConfig, goos string) (PackageConfig, error) {
	id := "linear." + c.Name
	if !packageID.MatchString(id) || (goos == "darwin" && strings.Contains(id, "_")) {
		id = stableID("linear.app.", c.Name)
	}
	p := PackageConfig{Format: "zip", Backend: "webview2", Version: "0.1.0", Publisher: c.Name, ID: id}
	if goos == "linux" || goos == "darwin" {
		p.Backend = "chrome"
	}
	merge := func(v PackageConfig) {
		if v.Format != "" {
			p.Format = v.Format
		}
		if v.Backend != "" {
			p.Backend = v.Backend
		}
		if v.Version != "" {
			p.Version = v.Version
		}
		if v.Publisher != "" {
			p.Publisher = v.Publisher
		}
		if v.ID != "" {
			p.ID = v.ID
		}
		if v.Icon != "" {
			p.Icon = v.Icon
		}
		if v.CEFDir != "" {
			p.CEFDir = v.CEFDir
		}
	}
	if c.Package != nil {
		merge(*c.Package)
	}
	merge(override)
	p.Format = strings.ToLower(p.Format)
	p.Backend = strings.ToLower(p.Backend)
	formats := map[string]string{"windows": "exe zip portable msi", "linux": "zip tar.gz portable", "darwin": "app zip"}
	if p.Format == "tgz" && goos == "linux" {
		p.Format = "tar.gz"
	}
	if !slices.Contains(strings.Fields(formats[goos]), p.Format) {
		return p, fmt.Errorf("linear: package format %q is not supported on %s (supported: %s)", p.Format, goos, formats[goos])
	}
	switch p.Backend {
	case "webview2", "chrome", "cef":
	default:
		return p, fmt.Errorf("linear: unknown package backend %q", p.Backend)
	}
	if p.Backend == "webview2" && goos != "windows" {
		return p, fmt.Errorf("linear: WebView2 requires Windows; choose -backend chrome or cef on %s", goos)
	}
	if !packageID.MatchString(p.ID) {
		return p, errors.New("linear: package id must contain letters, digits, dots, underscores or hyphens")
	}
	if goos == "darwin" && strings.Contains(p.ID, "_") {
		return p, errors.New("linear: macOS bundle id must not contain underscores")
	}
	if len(p.Publisher) > 512 || strings.IndexFunc(p.Publisher, func(r rune) bool { return r < 32 }) >= 0 {
		return p, errors.New("linear: invalid package publisher")
	}
	if strings.ContainsAny(c.Name, "<>:\"/\\|?*") || strings.TrimSpace(c.Name) != c.Name || strings.HasSuffix(c.Name, ".") {
		return p, errors.New("linear: invalid Windows application name")
	}
	if !validWindowsName(c.Name) {
		return p, errors.New("linear: reserved Windows application name")
	}
	version, err := parsePackageVersion(p.Version)
	if err != nil {
		return p, err
	}
	p.Version = fmt.Sprintf("%d.%d.%d", version[0], version[1], version[2])
	if p.Format == "msi" && (version[0] > 255 || version[1] > 255) {
		return p, errors.New("linear: MSI major and minor versions must be <= 255")
	}
	if p.Backend == "cef" {
		if p.Format == "exe" {
			return p, errors.New("linear: CEF requires runtime files; choose zip, portable or msi")
		}
		if p.CEFDir == "" {
			return p, errors.New("linear: CEF packages require -cef-dir or package.cefDir")
		}
	} else if p.CEFDir != "" {
		if override.CEFDir != "" || override.Backend == "" {
			return p, errors.New("linear: cefDir is only valid for the CEF backend")
		}
		p.CEFDir = ""
	}
	return p, nil
}

func validWindowsName(name string) bool {
	base := strings.ToUpper(strings.SplitN(name, ".", 2)[0])
	if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" {
		return false
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9' {
		return false
	}
	for _, r := range name {
		if r < 32 {
			return false
		}
	}
	return name != ""
}

func parsePackageVersion(version string) ([3]uint16, error) {
	var result [3]uint16
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return result, errors.New("linear: package version must be major.minor.patch")
	}
	for i, part := range parts {
		if part == "" || strings.IndexFunc(part, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return result, errors.New("linear: invalid package version")
		}
		n, err := strconv.ParseUint(part, 10, 16)
		if err != nil {
			return result, fmt.Errorf("linear: invalid package version: %w", err)
		}
		result[i] = uint16(n)
	}
	return result, nil
}

func packageSourcePath(root, path string) (string, error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	return filepath.Abs(path)
}

// Package staging/output directories must stay under the resolved project root.
// Do not publish through an existing symlink/junction into an unrelated tree.
func packageDirectory(root string, parts ...string) (string, error) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	dir := root
	for _, part := range parts {
		dir = filepath.Join(dir, part)
		info, e := os.Lstat(dir)
		if os.IsNotExist(e) {
			if e = os.Mkdir(dir, 0755); e != nil {
				return "", e
			}
			info, e = os.Lstat(dir)
		}
		if e != nil {
			return "", e
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("linear: unsafe package directory %s", dir)
		}
		resolved, e := filepath.EvalSymlinks(dir)
		if e != nil {
			return "", e
		}
		if !under(resolved, realRoot) {
			return "", fmt.Errorf("linear: package directory escapes project: %s", dir)
		}
	}
	return dir, nil
}

func regularFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("linear: not a regular file: %s", path)
	}
	return nil
}

func validateCEF(root string, p PackageConfig) (string, error) {
	path, err := packageSourcePath(root, p.CEFDir)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("linear: cefDir must be a real directory")
	}
	if under(filepath.Join(root, ".linear"), path) || under(filepath.Join(root, "dist", "packages"), path) {
		return "", errors.New("linear: CEF runtime must not contain the project staging/output directories")
	}
	for _, name := range []string{"cefclient.exe", "libcef.dll", "icudtl.dat"} {
		if err = regularFile(filepath.Join(path, name)); err != nil {
			return "", fmt.Errorf("linear: incomplete CEF runtime (%s): %w", name, err)
		}
	}
	locales, err := os.Lstat(filepath.Join(path, "locales"))
	if err != nil || !locales.IsDir() || locales.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("linear: CEF runtime missing locales directory")
	}
	return path, nil
}

func validatePEMachine(path, arch string) error {
	expected, ok := map[string]uint16{"386": pe.IMAGE_FILE_MACHINE_I386, "amd64": pe.IMAGE_FILE_MACHINE_AMD64, "arm64": pe.IMAGE_FILE_MACHINE_ARM64}[arch]
	if !ok {
		return fmt.Errorf("linear: unsupported Windows architecture %s", arch)
	}
	f, err := pe.Open(path)
	if err != nil {
		return fmt.Errorf("linear: invalid Windows PE %s: %w", path, err)
	}
	defer f.Close()
	if f.OptionalHeader == nil || f.FileHeader.Machine != expected {
		return fmt.Errorf("linear: %s is not a Windows %s executable", path, arch)
	}
	return nil
}

// packageApp builds into a private staging directory and never modifies an
// existing dist executable, even when adding PE resources to a --no-build copy.
func packageApp(ctx context.Context, root string, c Config, p PackageConfig, debug, noBuild bool) error {
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		return packageUnix(ctx, root, c, p, debug, noBuild)
	}
	if runtime.GOOS != "windows" {
		return fmt.Errorf("linear: desktop packaging is unsupported on %s", runtime.GOOS)
	}
	var cefDir, icon, wix string
	var err error
	if p.Backend == "cef" {
		cefDir, err = validateCEF(root, p)
		if err != nil {
			return err
		}
		for _, name := range []string{"cefclient.exe", "libcef.dll"} {
			if err = validatePEMachine(filepath.Join(cefDir, name), runtime.GOARCH); err != nil {
				return err
			}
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
		if !strings.EqualFold(filepath.Ext(icon), ".ico") {
			return errors.New("linear: Windows package icon must be an .ico file")
		}
		if _, _, err = readICO(icon); err != nil {
			return err
		}
	}
	if p.Format == "msi" {
		wix, err = exec.LookPath("wix")
		if err != nil {
			return errors.New("linear: MSI packaging requires WiX Toolset v4 or newer (wix.exe on PATH)")
		}
	}
	out, err := packageDirectory(root, "dist", "packages")
	if err != nil {
		return err
	}
	base := fmt.Sprintf("%s-%s-%s-%s-%s", c.Name, p.Version, runtime.GOOS, runtime.GOARCH, p.Backend)
	if debug {
		base += "-debug"
	}
	if p.Format == "portable" {
		target := filepath.Join(out, base+"-portable")
		if _, e := os.Lstat(target); e == nil {
			return fmt.Errorf("linear: portable package already exists: %s (change the version or move the old package)", target)
		} else if !os.IsNotExist(e) {
			return e
		}
	}
	if _, err = packageDirectory(root, ".linear"); err != nil {
		return err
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
	appName := filepath.Base(exePath(root, c))
	binary := filepath.Join(bundle, appName)
	input := exePath(root, c)
	if noBuild {
		if err = regularFile(input); err != nil {
			return fmt.Errorf("linear: no existing build; run linear build or omit -no-build: %w", err)
		}
		if err = validatePEMachine(input, runtime.GOARCH); err != nil {
			return err
		}
	} else {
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
		input = filepath.Join(stage, "input.exe")
		if err = native(ctx, root, c, input, debug); err != nil {
			return err
		}
	}
	printInfo("Adding Windows package resources...")
	if err = stampReleaseCopy(ctx, input, binary, stage, c.Name, p, icon); err != nil {
		return err
	}
	if cefDir != "" {
		printInfo("Copying CEF runtime...")
		if err = copyPackageTree(ctx, cefDir, filepath.Join(bundle, "cef")); err != nil {
			return err
		}
	}
	if p.Format != "exe" {
		if err = writePackageManifest(bundle, c, p, appName); err != nil {
			return err
		}
	}
	var target, temp string
	switch p.Format {
	case "exe":
		target = filepath.Join(out, base+".exe")
		temp = binary
	case "zip":
		target = filepath.Join(out, base+".zip")
		temp = filepath.Join(stage, "release.zip")
		if err = zipPackage(ctx, bundle, temp); err != nil {
			return err
		}
	case "msi":
		target = filepath.Join(out, base+".msi")
		temp = filepath.Join(stage, "release.msi")
		if err = buildMSI(ctx, wix, bundle, stage, temp, c, p, icon, appName); err != nil {
			return err
		}
	case "portable":
		target = filepath.Join(out, base+"-portable")
		if _, e := os.Lstat(target); e == nil {
			return fmt.Errorf("linear: portable package already exists: %s (change the version or move the old package)", target)
		} else if !os.IsNotExist(e) {
			return e
		}
		if err = os.Rename(bundle, target); err != nil {
			return err
		}
	}
	if temp != "" {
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
	}
	printSuccess("Packaged: %s", target)
	return nil
}

// Windows and antivirus scanners occasionally hold newly linked executables.
// Always retry resource writes on a fresh copy so a failed resource commit
// cannot damage either the input binary or a previously published release.
func stampReleaseCopy(ctx context.Context, input, target, stage, name string, p PackageConfig, icon string) error {
	var last error
	for attempt := 0; attempt < 5; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		candidate := filepath.Join(stage, fmt.Sprintf("stamp-%d.exe", attempt))
		if err := copyPackageFile(ctx, input, candidate); err != nil {
			last = err
		} else if err := stampPackage(candidate, name, p, icon); err != nil {
			last = err
		} else if err := replaceExecutable(candidate, target); err != nil {
			last = err
		} else {
			return nil
		}
		if attempt < 4 {
			timer := time.NewTimer(time.Duration(attempt+1) * 250 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return fmt.Errorf("linear: cannot prepare package executable: %w", last)
}

func copyPackageFile(ctx context.Context, source, dest string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := regularFile(source); err != nil {
		return err
	}
	info, err := os.Stat(source)
	if err != nil {
		return err
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(out, contextReader{ctx, in})
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func copyPackageTree(ctx context.Context, source, dest string) error {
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
			return fmt.Errorf("linear: symlinks are not allowed in CEF runtime: %s", path)
		}
		if d.IsDir() {
			return os.Mkdir(target, 0755)
		}
		return copyPackageFile(ctx, path, target)
	})
}

func zipPackage(ctx context.Context, source, target string) error {
	file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	writer := zip.NewWriter(file)
	err = filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if path == source {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("linear: unsafe bundle entry %s", path)
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		h, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		h.Name = filepath.ToSlash(rel)
		if info.IsDir() {
			h.Name += "/"
			_, err = writer.CreateHeader(h)
			return err
		}
		h.Method = zip.Deflate
		out, err := writer.CreateHeader(h)
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(out, contextReader{ctx, in})
		return err
	})
	closeZip, closeFile := writer.Close(), file.Close()
	if err != nil {
		return err
	}
	if closeZip != nil {
		return closeZip
	}
	return closeFile
}

func writePackageManifest(bundle string, c Config, p PackageConfig, exe string) error {
	data, err := json.MarshalIndent(struct {
		Name       string `json:"name"`
		Version    string `json:"version"`
		ID         string `json:"id"`
		Publisher  string `json:"publisher"`
		Backend    string `json:"backend"`
		OS         string `json:"os"`
		Arch       string `json:"arch"`
		Executable string `json:"executable"`
	}{c.Name, p.Version, p.ID, p.Publisher, p.Backend, runtime.GOOS, runtime.GOARCH, exe}, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(bundle, "linear-package.json"), append(data, '\n'), 0644); err != nil {
		return err
	}
	requirement := map[string]string{"webview2": "Requires the Microsoft WebView2 Runtime installed on Windows.", "chrome": "Requires Google Chrome/Chromium installed, or LINEAR_CHROME_EXECUTABLE pointing to a compatible browser.", "cef": "CEF runtime files are included under cef/. Keep that directory beside the application executable."}[p.Backend]
	return os.WriteFile(filepath.Join(bundle, "README.txt"), []byte(fmt.Sprintf("%s %s\nPublisher: %s\nRun %s\n%s\n", c.Name, p.Version, p.Publisher, exe, requirement)), 0644)
}

func writePackageChecksum(ctx context.Context, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, contextReader{ctx, f}); err != nil {
		return err
	}
	line := hex.EncodeToString(h.Sum(nil)) + "  " + filepath.Base(path) + "\n"
	target := path + ".sha256"
	if info, e := os.Lstat(target); e == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("linear: refusing to replace non-regular checksum %s", target)
	} else if e != nil && !os.IsNotExist(e) {
		return e
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".checksum-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.WriteString(line)
	closeErr := temp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return replaceExecutable(temp.Name(), target)
}
