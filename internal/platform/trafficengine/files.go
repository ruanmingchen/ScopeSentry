package trafficengine

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	ErrUnsafeFileName   = errors.New("unsafe traffic upload file name")
	ErrPathOutsideRoot  = errors.New("traffic file path escapes the controlled root")
	ErrFileTooLarge     = errors.New("traffic upload exceeds the size limit")
	ErrNotRegularFile   = errors.New("traffic file target is not a regular file")
	ErrInvalidFileLimit = errors.New("traffic upload size limit must be positive")
)

var safeUploadName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,254}$`)

type StoredFile struct {
	RelativePath string `json:"relativePath"`
	SHA256       string `json:"sha256"`
	Size         int64  `json:"size"`
}

type FileStore struct {
	root string
}

func NewFileStore(root string) (*FileStore, error) {
	if strings.TrimSpace(root) == "" {
		return nil, ErrPathOutsideRoot
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve traffic file root: %w", err)
	}
	if err := os.MkdirAll(absolute, 0o700); err != nil {
		return nil, fmt.Errorf("create traffic file root: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, fmt.Errorf("resolve traffic file root symlinks: %w", err)
	}
	return &FileStore{root: filepath.Clean(resolved)}, nil
}

func (store *FileStore) Root() string {
	if store == nil {
		return ""
	}
	return store.root
}

func (store *FileStore) StoreUpload(reader io.Reader, originalName string, maxBytes int64) (StoredFile, error) {
	if store == nil || store.root == "" {
		return StoredFile{}, ErrPathOutsideRoot
	}
	if maxBytes <= 0 {
		return StoredFile{}, ErrInvalidFileLimit
	}
	if !validOriginalName(originalName) {
		return StoredFile{}, ErrUnsafeFileName
	}

	temporary, err := os.CreateTemp(store.root, ".upload-*")
	if err != nil {
		return StoredFile{}, fmt.Errorf("create traffic upload temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	committed := false
	defer func() {
		_ = temporary.Close()
		if !committed {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		return StoredFile{}, fmt.Errorf("secure traffic upload temporary file: %w", err)
	}

	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(temporary, hash), io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return StoredFile{}, fmt.Errorf("store traffic upload: %w", err)
	}
	if written > maxBytes {
		return StoredFile{}, ErrFileTooLarge
	}
	if err := temporary.Sync(); err != nil {
		return StoredFile{}, fmt.Errorf("sync traffic upload: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return StoredFile{}, fmt.Errorf("close traffic upload: %w", err)
	}

	randomPrefix, err := randomFilePrefix()
	if err != nil {
		return StoredFile{}, fmt.Errorf("generate traffic upload path: %w", err)
	}
	relativePath := randomPrefix + "-" + originalName
	finalPath := filepath.Join(store.root, relativePath)
	if err := os.Rename(temporaryPath, finalPath); err != nil {
		return StoredFile{}, fmt.Errorf("commit traffic upload: %w", err)
	}
	committed = true
	return StoredFile{
		RelativePath: filepath.ToSlash(relativePath),
		SHA256:       hex.EncodeToString(hash.Sum(nil)),
		Size:         written,
	}, nil
}

func (store *FileStore) DeleteFile(relativePath string) error {
	target, err := store.resolveRegularFile(relativePath)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil {
		return fmt.Errorf("delete traffic file: %w", err)
	}
	return nil
}

func (store *FileStore) resolveRegularFile(relativePath string) (string, error) {
	if store == nil || store.root == "" || strings.TrimSpace(relativePath) == "" {
		return "", ErrPathOutsideRoot
	}
	nativePath := filepath.FromSlash(relativePath)
	if filepath.IsAbs(nativePath) || filepath.VolumeName(nativePath) != "" {
		return "", ErrPathOutsideRoot
	}
	clean := filepath.Clean(nativePath)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", ErrPathOutsideRoot
	}
	target := filepath.Join(store.root, clean)
	parentPath := filepath.Dir(target)
	if clean == "." {
		parentPath = store.root
	}
	parent, err := filepath.EvalSymlinks(parentPath)
	if err != nil {
		return "", fmt.Errorf("resolve traffic file parent: %w", err)
	}
	if !withinRoot(store.root, parent) {
		return "", ErrPathOutsideRoot
	}
	info, err := os.Lstat(target)
	if err != nil {
		return "", fmt.Errorf("inspect traffic file: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", ErrPathOutsideRoot
	}
	if !info.Mode().IsRegular() {
		return "", ErrNotRegularFile
	}
	return target, nil
}

func validOriginalName(name string) bool {
	if name == "" || name == "." || name == ".." || filepath.IsAbs(name) || filepath.VolumeName(name) != "" {
		return false
	}
	if filepath.Base(name) != name || strings.ContainsAny(name, `/\`) {
		return false
	}
	return safeUploadName.MatchString(name)
}

func randomFilePrefix() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}

func withinRoot(root, candidate string) bool {
	relative, err := filepath.Rel(root, candidate)
	if err != nil {
		return false
	}
	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))
}
