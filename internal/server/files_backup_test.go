package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMkdirChainStaysInsideAndNeverRecreatesRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "users", "a")
	os.MkdirAll(root, 0o755)
	if err := mkdirChain(root, filepath.Join(root, "Phone Backup", "iPhone", "2024", "05")); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(root, "Phone Backup", "iPhone", "2024", "05")); err != nil || !fi.IsDir() {
		t.Fatal("folders not created")
	}
	if err := mkdirChain(root, filepath.Join(root, "Phone Backup")); err != nil { // already there: fine
		t.Fatal(err)
	}
	if mkdirChain(root, filepath.Join(base, "elsewhere")) == nil {
		t.Error("a folder outside the user's root must be refused")
	}
	os.WriteFile(filepath.Join(root, "afile"), []byte("x"), 0o644)
	if mkdirChain(root, filepath.Join(root, "afile", "sub")) == nil {
		t.Error("must not create a folder inside a file")
	}
	// drive "unplugged": the root is gone. It must fail, not re-create users/a on the internal disk.
	gone := filepath.Join(base, "unplugged", "users", "a")
	if mkdirChain(gone, filepath.Join(gone, "Phone Backup")) == nil {
		t.Error("must fail when the user's root does not exist")
	}
	if _, err := os.Stat(filepath.Join(base, "unplugged")); err == nil {
		t.Error("the missing drive's folders were re-created on the internal disk")
	}
}

func TestUniqueNameKeepsBothFiles(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "IMG_0001.JPG")
	os.WriteFile(p, []byte("a"), 0o644)
	if got := uniqueName(p); got != filepath.Join(d, "IMG_0001 (2).JPG") {
		t.Errorf("got %s", got)
	}
	os.WriteFile(filepath.Join(d, "IMG_0001 (2).JPG"), []byte("b"), 0o644)
	if got := uniqueName(p); got != filepath.Join(d, "IMG_0001 (3).JPG") {
		t.Errorf("got %s", got)
	}
}

func TestAlreadyBackedUpNeedsSameSizeAndMtime(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "notes.txt")
	if err := os.WriteFile(p, []byte("balance: 1000 EUR"), 0o644); err != nil {
		t.Fatal(err)
	}
	stored := time.Unix(1700000000, 0)
	if err := os.Chtimes(p, stored, stored); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	if !alreadyBackedUp(fi, fi.Size(), 17, 1700000000) {
		t.Error("same path, size and mtime: already backed up")
	}
	// Edited without changing size ("balance: 9999 EUR" is also 17 bytes):
	// the newer mtime must stop the file being skipped.
	if alreadyBackedUp(fi, fi.Size(), 17, 1700003600) {
		t.Error("same size but newer mtime must be backed up again")
	}
	if alreadyBackedUp(fi, fi.Size(), 18, 1700000000) {
		t.Error("different size must be backed up again")
	}
	// Older clients send no mtime: keep the size-only behaviour for them.
	if !alreadyBackedUp(fi, fi.Size(), 17, 0) {
		t.Error("no mtime sent: fall back to size only")
	}
}
