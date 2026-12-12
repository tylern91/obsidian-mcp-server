//go:build windows

package vault

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTemp(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRenameFile_RetriesWhileTargetIsHeldOpen(t *testing.T) {
	dir := t.TempDir()
	target := writeTemp(t, dir, "note.md", "old")
	src := writeTemp(t, dir, ".note.md.tmp-1", "new")

	// os.Open on Windows does not share delete access, so the rename is refused
	// until the reader closes the file.
	held, err := os.Open(target)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(100 * time.Millisecond)
		_ = held.Close()
	}()

	if err := renameFile(src, target); err != nil {
		t.Fatalf("rename did not succeed once the reader closed the file: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "new" {
		t.Fatalf("target = %q, %v; want %q", got, err, "new")
	}
}

func TestRenameFile_GivesUpWhenTargetStaysOpen(t *testing.T) {
	dir := t.TempDir()
	target := writeTemp(t, dir, "note.md", "old")
	src := writeTemp(t, dir, ".note.md.tmp-1", "new")

	held, err := os.Open(target)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()

	if err := renameFile(src, target); err == nil {
		t.Fatal("expected an error while the target stays open")
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "old" {
		t.Fatalf("target = %q, %v; want the old content left intact", got, err)
	}
}

func TestRenameFile_DoesNotRetryOtherErrors(t *testing.T) {
	dir := t.TempDir()
	start := time.Now()
	err := renameFile(filepath.Join(dir, "missing"), filepath.Join(dir, "dst"))
	if !os.IsNotExist(err) {
		t.Fatalf("err = %v, want not-exist", err)
	}
	if time.Since(start) > 50*time.Millisecond {
		t.Fatal("a missing source was retried")
	}
}
