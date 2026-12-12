//go:build !windows

package vault

import "os"

// renameFile replaces newpath with oldpath. POSIX rename succeeds while another
// process holds either file open, so no retry is needed.
func renameFile(oldpath, newpath string) error {
	return os.Rename(oldpath, newpath)
}
