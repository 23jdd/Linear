//go:build !windows && !js

package desktopcli

import "errors"

func stampPackage(path, name string, p PackageConfig, icon string) error {
	return errors.New("linear: PE resource packaging requires Windows")
}
