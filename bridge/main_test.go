package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindExecutableOnPath(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "termux-wake-lock")
	if err := os.WriteFile(bin, []byte("#!/system/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	got, ok := findExecutableOnPath("termux-wake-lock", dir)
	if !ok {
		t.Fatal("expected executable to be found")
	}
	if got != bin {
		t.Fatalf("got %q, want %q", got, bin)
	}
}

func TestFindExecutableOnPathRejectsNonExecutable(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "not-executable")
	if err := os.WriteFile(bin, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, ok := findExecutableOnPath("not-executable", dir); ok {
		t.Fatalf("unexpected executable %q", got)
	}
}

func TestFindExecutableOnPathMissing(t *testing.T) {
	if got, ok := findExecutableOnPath("does-not-exist", t.TempDir()); ok {
		t.Fatalf("unexpected executable %q", got)
	}
}

func TestTryAcquireWakeLockIgnoresOtherBackends(t *testing.T) {
	if tryAcquireWakeLock("linux") {
		t.Fatal("wake lock must not be acquired for non-Termux backends")
	}
}
