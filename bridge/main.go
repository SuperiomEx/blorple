package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func detectRuntimeBackend() string {
	if os.Getenv("TERMUX_VERSION") != "" || strings.Contains(os.Getenv("PREFIX"), "com.termux") {
		return "termux"
	}
	if _, err := os.Stat("/etc/debian_version"); err == nil {
		if _, vmErr := os.Stat("/dev/virtio-ports"); vmErr == nil {
			return "avf_linux"
		}
		if strings.Contains(strings.ToLower(os.Getenv("USER")), "droid") {
			return "avf_linux"
		}
		return "linux"
	}
	return "custom"
}

// findExecutableOnPath resolves an executable without os/exec.LookPath.
// Go's Linux build may use faccessat2 while resolving PATH entries. Android's
// seccomp policy can reject that syscall (SIGSYS) in Termux. Stat plus an
// execute-bit check is sufficient here; returning a path containing a slash
// also makes exec.Command skip its own LookPath call.
func findExecutableOnPath(name, pathEnv string) (string, bool) {
	if name == "" {
		return "", false
	}
	if strings.ContainsRune(name, os.PathSeparator) {
		info, err := os.Stat(name)
		if err != nil || info.IsDir() || info.Mode().Perm()&0o111 == 0 {
			return "", false
		}
		return name, true
	}
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir == "" {
			continue
		}
		candidate := strings.TrimRight(dir, string(os.PathSeparator)) + string(os.PathSeparator) + name
		info, err := os.Stat(candidate)
		if err != nil || info.IsDir() || info.Mode().Perm()&0o111 == 0 {
			continue
		}
		return candidate, true
	}
	return "", false
}

func tryAcquireWakeLock(backend string) bool {
	if backend != "termux" {
		return false
	}
	if path, ok := findExecutableOnPath("termux-wake-lock", os.Getenv("PATH")); ok {
		if err := exec.Command(path).Run(); err == nil {
			return true
		}
	}
	return false
}

func main() {
	os.Exit(newDefaultCLIApp().Run(os.Args[1:]))
}
