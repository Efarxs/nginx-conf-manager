//go:build linux

package nginx

import "os/exec"

type linuxManager struct{}

func (l linuxManager) IsRunning(name string) bool {
	cmd := exec.Command("pgrep", "-x", name)
	return cmd.Run() == nil
}

func (l linuxManager) Stop(name string) {
	exec.Command("pkill", "-x", name).Run()
}

func init() {
	Proc = linuxManager{}
}
