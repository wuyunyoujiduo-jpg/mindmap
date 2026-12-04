package atomicfile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteReplacesWhole(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.json")
	if err := Write(p, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(p, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "two" {
		t.Fatalf("%q %v", b, err)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 && runtime.GOOS != "windows" { // Windows has no such modes
		t.Fatalf("mode %v", fi.Mode())
	}
	left, _ := os.ReadDir(dir)
	if len(left) != 1 {
		t.Fatalf("left beside it: %v", left)
	}
}

func TestWriteToNoFolderLeavesNothing(t *testing.T) {
	if err := Write(filepath.Join(t.TempDir(), "no", "a"), []byte("x"), 0o644); err == nil {
		t.Fatal("wrote into a folder that is not")
	}
}

func TestReplace(t *testing.T) {
	dir := t.TempDir()
	tmp, p := filepath.Join(dir, "t"), filepath.Join(dir, "p")
	os.WriteFile(tmp, []byte("new"), 0o644)
	os.WriteFile(p, []byte("old"), 0o644)
	if err := Replace(tmp, p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "new" {
		t.Fatalf("%q", b)
	}
}
