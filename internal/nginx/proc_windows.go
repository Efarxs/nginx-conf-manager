//go:build windows

package nginx

import (
	"os/exec"
	"strings"
)

type windowsManager struct{}

func (w windowsManager) IsRunning(name string) bool {
	cmd := exec.Command("tasklist", "/FI", "IMAGENAME eq "+name+".exe")
	output, _ := cmd.CombinedOutput()
	return strings.Contains(string(output), name+".exe")
}

func (w windowsManager) Stop(name string) {
	exec.Command("taskkill", "/F", "/IM", name+".exe").Run()
}

func init() {
	Proc = windowsManager{}
}
