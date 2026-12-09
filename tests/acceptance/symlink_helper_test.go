package acceptance_test

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"testing"
)

// mustSymlink creates a symlink. Only Windows without the symlink privilege
// skips; anywhere else a failure is a broken fixture, and a security test must
// fail rather than skip quietly.
func mustSymlink(t *testing.T, oldname, newname string) {
	t.Helper()
	err := os.Symlink(oldname, newname)
	if err == nil {
		return
	}
	if runtime.GOOS == "windows" && errors.Is(err, fs.ErrPermission) {
		t.Skipf("symlinks need a privilege this runner lacks: %v", err)
	}
	t.Fatalf("symlink %s -> %s: %v", newname, oldname, err)
}
