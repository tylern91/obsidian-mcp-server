package httptransport

import (
	"os"
	"runtime"
	"testing"
)

// requireOwnerOnly asserts a secret file is mode 0600. Windows reports only
// 0666 or 0444 for Perm(), so the check has no meaning there.
func requireOwnerOnly(t *testing.T, name string, info os.FileInfo) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("%s permissions = %o, want 0600", name, perm)
	}
}
