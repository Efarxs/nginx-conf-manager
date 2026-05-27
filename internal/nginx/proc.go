package nginx

type ProcessManager interface {
	IsRunning(name string) bool
	Stop(name string)
}

var Proc ProcessManager
