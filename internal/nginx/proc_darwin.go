//go:build darwin

package nginx

import "os/exec"

type darwinManager struct{}

func (d darwinManager) IsRunning(name string) bool {
	cmd := exec.Command("pgrep", "-x", name)
	return cmd.Run() == nil
}

func (d darwinManager) Stop(name string) {
	exec.Command("pkill", "-x", name).Run()
}

func init() {
	Proc = darwinManager{}
}
