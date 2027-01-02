//go:build !linux && !darwin && !js

package desktopcli

import "os/exec"

func configureChildShutdown(*exec.Cmd) {}

func stopChild(p *child) {
	_ = p.cmd.Process.Kill()
	<-p.done
}
