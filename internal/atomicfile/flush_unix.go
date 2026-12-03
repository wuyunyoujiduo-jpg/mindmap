//go:build unix

package atomicfile

import (
	"os"
	"syscall"
)

// flush has the file's data on the disk: fsync, not the F_FULLFSYNC that
// os.File.Sync asks of macOS, which waits for the drive's own cache and
// took tens of milliseconds at each save of a map. fsync is what keeps the
// name from standing for data never written, after the system crashed.
func flush(f *os.File) error {
	for {
		err := syscall.Fsync(int(f.Fd()))
		if err != syscall.EINTR {
			return err
		}
	}
}

// syncDir has the folder's entries, the rename, on the disk too.
func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		_ = syscall.Fsync(int(d.Fd()))
		d.Close()
	}
}
