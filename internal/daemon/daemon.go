package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	pidFileName = "verve.pid"
	logFileName = "verve.log"
)

// Start launches verve as a background daemon. It re-executes the binary at
// execPath with the given args, detached from the controlling terminal. The PID
// is written to dir/verve.pid and stdout/stderr are redirected to dir/verve.log.
func Start(execPath string, args []string, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	running, pid, err := Status(dir)
	if err != nil {
		return err
	}
	if running {
		return fmt.Errorf("verve is already running (pid %d)", pid)
	}

	logPath := filepath.Join(dir, logFileName)
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer logFile.Close()

	cmd := exec.Command(execPath, args[1:]...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Stdin = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start daemon: %w", err)
	}

	pid = cmd.Process.Pid

	if err := writePID(dir, pid); err != nil {
		return fmt.Errorf("write pid file: %w", err)
	}

	// Detach — don't wait for the child.
	_ = cmd.Process.Release()

	fmt.Printf("verve started (pid %d)\n", pid)
	fmt.Printf("logs: %s\n", logPath)
	return nil
}

// Stop sends SIGTERM to the running daemon and waits for it to exit.
func Stop(dir string) error {
	pid, err := readPID(dir)
	if err != nil {
		return err
	}
	if pid == 0 {
		return fmt.Errorf("verve is not running")
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("find process: %w", err)
	}

	if err := proc.Signal(syscall.SIGTERM); err != nil {
		// Process doesn't exist — clean up stale PID file.
		_ = removePID(dir)
		return fmt.Errorf("verve is not running (removed stale pid file)")
	}

	// Wait for the process to exit (up to 10 seconds).
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if !isRunning(pid) {
			_ = removePID(dir)
			fmt.Printf("verve stopped (pid %d)\n", pid)
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}

	_ = removePID(dir)
	fmt.Printf("verve stopped (pid %d) — process may still be shutting down\n", pid)
	return nil
}

// Status checks whether the daemon is running.
func Status(dir string) (running bool, pid int, err error) {
	pid, err = readPID(dir)
	if err != nil {
		return false, 0, err
	}
	if pid == 0 {
		return false, 0, nil
	}

	if isRunning(pid) {
		return true, pid, nil
	}

	// Stale PID file — clean up.
	_ = removePID(dir)
	return false, 0, nil
}

// LogPath returns the path to the daemon log file.
func LogPath(dir string) string {
	return filepath.Join(dir, logFileName)
}

func readPID(dir string) (int, error) {
	data, err := os.ReadFile(filepath.Join(dir, pidFileName))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("read pid file: %w", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("parse pid file: %w", err)
	}
	return pid, nil
}

func writePID(dir string, pid int) error {
	return os.WriteFile(filepath.Join(dir, pidFileName), []byte(strconv.Itoa(pid)), 0o644)
}

func removePID(dir string) error {
	return os.Remove(filepath.Join(dir, pidFileName))
}

func isRunning(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}
