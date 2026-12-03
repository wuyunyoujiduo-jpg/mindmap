//go:build !unix

package atomicfile

import "os"

func flush(f *os.File) error { return f.Sync() }

// syncDir does nothing where a folder cannot be opened to be flushed
// (Windows): its rename is written through by the system.
func syncDir(string) {}
