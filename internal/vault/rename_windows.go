//go:build windows

package vault

import (
	"errors"
	"os"
	"syscall"
	"time"
)

const (
	renameAttempts     = 8
	renameInitialDelay = 5 * time.Millisecond

	errorAccessDenied     = syscall.Errno(5)
	errorSharingViolation = syscall.Errno(32)
	errorLockViolation    = syscall.Errno(33)
)

// renameFile replaces newpath with oldpath. Windows refuses to rename over a
// file another process holds open without delete sharing (a sync client, an
// antivirus scan, an indexer), so a transient refusal is retried with doubling
// delays, about 0.6s in total, before the error is returned.
func renameFile(oldpath, newpath string) error {
	delay := renameInitialDelay
	var err error
	for attempt := 0; attempt < renameAttempts; attempt++ {
		err = os.Rename(oldpath, newpath)
		if err == nil || !isTransientRenameError(err) {
			return err
		}
		if attempt < renameAttempts-1 {
			time.Sleep(delay)
			delay *= 2
		}
	}
	return err
}

func isTransientRenameError(err error) bool {
	return errors.Is(err, errorAccessDenied) ||
		errors.Is(err, errorSharingViolation) ||
		errors.Is(err, errorLockViolation)
}
