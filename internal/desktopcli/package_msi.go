//go:build !js

package desktopcli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func xmlAttr(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return `"` + b.String() + `"`
}

func stableID(prefix, key string) string {
	sum := sha256.Sum256([]byte(key))
	return prefix + hex.EncodeToString(sum[:12])
}

// Deterministically derive a UUID from a stable package/component identity.
// Keep the package ID unchanged between versions to enable MSI upgrades.
func stableGUID(key string) string {
	hash := sha256.Sum256([]byte(key))
	hash[6] = (hash[6] & 0x0f) | 0x50
	hash[8] = (hash[8] & 0x3f) | 0x80
	h := strings.ToUpper(hex.EncodeToString(hash[:16]))
	return "{" + h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:] + "}"
}

type installerDir struct {
	name, rel string
	dirs      []*installerDir
	files     []string
}

func installerTree(root string) (*installerDir, error) {
	base := &installerDir{}
	dirs := map[string]*installerDir{".": base}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		parent := dirs[filepath.Dir(rel)]
		if parent == nil {
			return fmt.Errorf("linear: missing installer parent for %s", path)
		}
		if d.IsDir() {
			child := &installerDir{name: d.Name(), rel: filepath.ToSlash(rel)}
			dirs[rel] = child
			parent.dirs = append(parent.dirs, child)
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("linear: non-regular installer file %s", path)
		}
		parent.files = append(parent.files, filepath.ToSlash(rel))
		return nil
	})
	return base, err
}

// wixSource builds a self-contained, per-machine WiX v4+ MSI definition from
// the exact bundle tree. Each file has a stable component identity.
func wixSource(bundle string, c Config, p PackageConfig, icon, exe, arch string) (string, error) {
	tree, err := installerTree(bundle)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	var components []string
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="utf-8"?>
<Wix xmlns="http://wixtoolset.org/schemas/v4/wxs">
<Package Name=%s Manufacturer=%s Version=%s UpgradeCode=%s Scope="perMachine" Compressed="yes" InstallerVersion="500">
<MajorUpgrade DowngradeErrorMessage="A newer version is already installed." />
<MediaTemplate EmbedCab="yes" />
<StandardDirectory Id="ProgramMenuFolder" />
<StandardDirectory Id="ProgramFiles6432Folder">
<Directory Id="INSTALLFOLDER" Name=%s>
`, xmlAttr(c.Name), xmlAttr(p.Publisher), xmlAttr(p.Version), xmlAttr(stableGUID("linear.upgrade."+p.ID)), xmlAttr(c.Name))
	var emit func(*installerDir)
	emit = func(dir *installerDir) {
		for _, rel := range dir.files {
			key := p.ID + "/" + arch + "/" + c.Name + "/" + rel
			component := stableID("C_", key)
			fileID := stableID("F_", key)
			components = append(components, component)
			fmt.Fprintf(&b, "<Component Id=%s Guid=%s><File Id=%s Source=%s KeyPath=\"yes\"", xmlAttr(component), xmlAttr(stableGUID("linear.component."+key)), xmlAttr(fileID), xmlAttr(filepath.Join(bundle, filepath.FromSlash(rel))))
			if rel == exe {
				fmt.Fprintf(&b, "><Shortcut Id=\"AppShortcut\" Directory=\"ProgramMenuFolder\" Name=%s WorkingDirectory=\"INSTALLFOLDER\" Advertise=\"yes\" /></File>", xmlAttr(c.Name))
			} else {
				b.WriteString(" />")
			}
			b.WriteString("</Component>\n")
		}
		for _, child := range dir.dirs {
			fmt.Fprintf(&b, "<Directory Id=%s Name=%s>\n", xmlAttr(stableID("D_", p.ID+"/"+child.rel)), xmlAttr(child.name))
			emit(child)
			b.WriteString("</Directory>\n")
		}
	}
	emit(tree)
	b.WriteString("</Directory>\n</StandardDirectory>\n")
	if icon != "" {
		fmt.Fprintf(&b, "<Icon Id=\"AppIcon\" SourceFile=%s />\n<Property Id=\"ARPPRODUCTICON\" Value=\"AppIcon\" />\n", xmlAttr(icon))
	}
	fmt.Fprintf(&b, "<Feature Id=\"Main\" Title=%s Level=\"1\">\n", xmlAttr(c.Name))
	for _, id := range components {
		fmt.Fprintf(&b, "<ComponentRef Id=%s />\n", xmlAttr(id))
	}
	b.WriteString("</Feature>\n</Package>\n</Wix>\n")
	return b.String(), nil
}

func buildMSI(ctx context.Context, wix, bundle, stage, target string, c Config, p PackageConfig, icon, exe string) error {
	arch := map[string]string{"386": "x86", "amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	if arch == "" {
		return fmt.Errorf("linear: unsupported MSI architecture %s", runtime.GOARCH)
	}
	source, err := wixSource(bundle, c, p, icon, exe, arch)
	if err != nil {
		return err
	}
	path := filepath.Join(stage, "installer.wxs")
	if err = os.WriteFile(path, []byte(source), 0644); err != nil {
		return err
	}
	fmt.Println("Building MSI with WiX...")
	cmd := exec.CommandContext(ctx, wix, "build", "-arch", arch, "-o", target, path)
	cmd.Dir = stage
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("linear: WiX MSI build failed: %w", err)
	}
	return regularFile(target)
}
