package trafficengine

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileStoreRejectsPathTraversalNames(t *testing.T) {
	store := newTestFileStore(t)
	for _, name := range []string{"../rules.tar", `..\rules.tar`, "/tmp/rules.tar", `C:\temp\rules.tar`, ".", ""} {
		_, err := store.StoreUpload(strings.NewReader("rules"), name, 1024)
		if !errors.Is(err, ErrUnsafeFileName) {
			t.Fatalf("StoreUpload(%q) error = %v, want ErrUnsafeFileName", name, err)
		}
	}
}

func TestFileStoreRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.rules")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "escape")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	store, err := NewFileStore(root)
	if err != nil {
		t.Fatal(err)
	}

	err = store.DeleteFile(filepath.Join("escape", "secret.rules"))
	if !errors.Is(err, ErrPathOutsideRoot) {
		t.Fatalf("DeleteFile error = %v, want ErrPathOutsideRoot", err)
	}
	if _, err := os.Stat(secret); err != nil {
		t.Fatalf("outside file changed: %v", err)
	}
}

func TestFileStoreRejectsOversizeBeforeReadingRemainder(t *testing.T) {
	store := newTestFileStore(t)
	reader := &countingReader{reader: strings.NewReader(strings.Repeat("x", 4096))}

	_, err := store.StoreUpload(reader, "large.rules", 100)
	if !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("StoreUpload error = %v, want ErrFileTooLarge", err)
	}
	if reader.read > 101 {
		t.Fatalf("read %d bytes, want at most max+1", reader.read)
	}
	assertNoUploadTemps(t, store.Root())
}

func TestFileStoreReturnsSHA256SizeAndControlledPath(t *testing.T) {
	store := newTestFileStore(t)
	stored, err := store.StoreUpload(strings.NewReader("hello"), "rules.tar", 1024)
	if err != nil {
		t.Fatal(err)
	}
	if stored.SHA256 != "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" || stored.Size != 5 {
		t.Fatalf("stored = %#v", stored)
	}
	if filepath.IsAbs(stored.RelativePath) || strings.Contains(stored.RelativePath, "..") {
		t.Fatalf("unsafe relative path: %q", stored.RelativePath)
	}
	data, err := os.ReadFile(filepath.Join(store.Root(), stored.RelativePath))
	if err != nil || !bytes.Equal(data, []byte("hello")) {
		t.Fatalf("stored data = %q, err = %v", data, err)
	}
}

func TestFileStoreSameOriginalNameDoesNotOverwrite(t *testing.T) {
	store := newTestFileStore(t)
	first, err := store.StoreUpload(strings.NewReader("first"), "rules.tar", 1024)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.StoreUpload(strings.NewReader("second"), "rules.tar", 1024)
	if err != nil {
		t.Fatal(err)
	}
	if first.RelativePath == second.RelativePath {
		t.Fatalf("same path reused: %q", first.RelativePath)
	}
	firstData, _ := os.ReadFile(filepath.Join(store.Root(), first.RelativePath))
	secondData, _ := os.ReadFile(filepath.Join(store.Root(), second.RelativePath))
	if string(firstData) != "first" || string(secondData) != "second" {
		t.Fatalf("first=%q second=%q", firstData, secondData)
	}
}

func TestFileStoreDeletesOneExplicitFileOnly(t *testing.T) {
	store := newTestFileStore(t)
	first, _ := store.StoreUpload(strings.NewReader("first"), "first.rules", 1024)
	second, _ := store.StoreUpload(strings.NewReader("second"), "second.rules", 1024)

	if err := store.DeleteFile(first.RelativePath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(store.Root(), first.RelativePath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("first file still exists: %v", err)
	}
	if _, err := os.Stat(filepath.Join(store.Root(), second.RelativePath)); err != nil {
		t.Fatalf("second file was removed: %v", err)
	}
	if err := store.DeleteFile("."); !errors.Is(err, ErrNotRegularFile) {
		t.Fatalf("directory deletion error = %v, want ErrNotRegularFile", err)
	}
}

func TestFileStoreCleansTemporaryFileAfterReaderFailure(t *testing.T) {
	store := newTestFileStore(t)
	_, err := store.StoreUpload(&errorReader{}, "rules.tar", 1024)
	if err == nil {
		t.Fatal("StoreUpload returned nil error")
	}
	assertNoUploadTemps(t, store.Root())
}

func newTestFileStore(t *testing.T) *FileStore {
	t.Helper()
	store, err := NewFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func assertNoUploadTemps(t *testing.T, root string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".upload-") {
			t.Fatalf("temporary upload remains: %s", entry.Name())
		}
	}
}

type countingReader struct {
	reader io.Reader
	read   int
}

func (reader *countingReader) Read(buffer []byte) (int, error) {
	n, err := reader.reader.Read(buffer)
	reader.read += n
	return n, err
}

type errorReader struct{}

func (*errorReader) Read([]byte) (int, error) {
	return 0, errors.New("reader failed")
}
