package nginx

import (
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// Log represents a single log entry
type Log struct {
	Time    time.Time `json:"time"`
	Message string    `json:"message"`
	Level   string    `json:"level"` // info / error
}

// OpLog is a thread-safe ring buffer for operation logs
type OpLog struct {
	mu   sync.Mutex
	logs []Log
	max  int
}

var LogBuffer = &OpLog{max: 100}

func (o *OpLog) Add(level, msg string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.logs = append(o.logs, Log{Time: time.Now(), Message: msg, Level: level})
	if len(o.logs) > o.max {
		o.logs = o.logs[len(o.logs)-o.max:]
	}
}

func (o *OpLog) GetAll() []Log {
	o.mu.Lock()
	defer o.mu.Unlock()
	result := make([]Log, len(o.logs))
	copy(result, o.logs)
	return result
}

func info(msg string) {
	log.Println("[nginx] " + msg)
	LogBuffer.Add("info", msg)
}

func errLog(msg string) {
	log.Println("[nginx] " + msg)
	LogBuffer.Add("error", msg)
}

func TestConfig(nginxBin string) (string, error) {
	cmd := exec.Command(nginxBin, "-t")
	cmd.Dir = filepath.Dir(nginxBin)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func IsRunning() bool {
	return Proc.IsRunning("nginx")
}

func Status() string {
	if IsRunning() {
		return "running"
	}
	return "stopped"
}

func stop() {
	if !IsRunning() {
		info("no running process found, skip stop")
		return
	}
	info("stopping existing processes...")
	Proc.Stop("nginx")
	info("stopped")
}

func Start(nginxBin string) (string, error) {
	if IsRunning() {
		return "nginx is already running", nil
	}

	info("starting...")
	cmd := exec.Command(nginxBin)
	cmd.Dir = filepath.Dir(nginxBin)
	output, err := cmd.CombinedOutput()
	if err != nil {
		errLog(fmt.Sprintf("start failed: %s", string(output)))
		return string(output), fmt.Errorf("nginx start failed: %s: %w", string(output), err)
	}
	info("started successfully")
	return "nginx started successfully", nil
}

func Stop() (string, error) {
	if !IsRunning() {
		return "nginx is not running", nil
	}
	info("stopping...")
	Proc.Stop("nginx")
	info("stopped")
	return "nginx stopped successfully", nil
}

func Reload(nginxBin string) (string, error) {
	info("testing config...")
	testOut, err := TestConfig(nginxBin)
	if err != nil {
		errLog(fmt.Sprintf("config test failed: %s", testOut))
		return testOut, fmt.Errorf("nginx config test failed: %s: %w", testOut, err)
	}
	info("config test passed")

	stop()

	info("starting...")
	cmd := exec.Command(nginxBin)
	cmd.Dir = filepath.Dir(nginxBin)
	output, err := cmd.CombinedOutput()
	if err != nil {
		errLog(fmt.Sprintf("start failed: %s", string(output)))
		return string(output), fmt.Errorf("nginx start failed: %s: %w", string(output), err)
	}
	info("reloaded successfully")
	return "nginx reloaded successfully", nil
}

func ReloadAsync(nginxBin string) {
	go Reload(nginxBin)
}
