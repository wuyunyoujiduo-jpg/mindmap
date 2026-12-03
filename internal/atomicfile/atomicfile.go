// Package atomicfile writes a file whole or not at all, and on the disk
// before it takes the old one's place: written to a file beside it,
// flushed, then renamed over it, and the folder flushed after.
//
// A rename alone was not enough: after a crash or a power cut the name
// could stand for a file whose data never reached the disk, empty or
// cut short, in place of a map that was whole.
package atomicfile

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// Write puts data at path with perm, whole or not at all.
func Write(path string, data []byte, perm fs.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // nothing once renamed
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := flush(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if runtime.GOOS != "windows" { // there a mode is read-only or not, and a read-only file is not renamed over
		if err := os.Chmod(name, perm); err != nil {
			return err
		}
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	syncDir(dir)
	return nil
}

// Replace puts the file at tmp, written by the caller, in place of path,
// flushed first: for what is written as it is read, as a download.
func Replace(tmp, path string) error {
	f, err := os.OpenFile(tmp, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	err = flush(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	syncDir(filepath.Dir(path))
	return nil
}
