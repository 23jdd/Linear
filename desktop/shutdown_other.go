//go:build !linux && !darwin && !js

package desktop

func watchAppTermination(*App) func() { return func() {} }
