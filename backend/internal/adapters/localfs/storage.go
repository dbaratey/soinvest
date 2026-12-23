package localfs

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type Storage struct {
	root string
}

func New(root string) (*Storage, error) {
	if root == "" {
		root = filepath.Join("data", "uploads")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("upload dir: %w", err)
	}
	return &Storage{root: root}, nil
}

func (s *Storage) Save(coinvestID, docTypeID uuid.UUID, filename string, r io.Reader) (storageKey string, size int64, err error) {
	ext := filepath.Ext(filename)
	key := filepath.ToSlash(filepath.Join(coinvestID.String(), docTypeID.String(), uuid.New().String()+ext))
	full := filepath.Join(s.root, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", 0, err
	}
	f, err := os.Create(full)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	n, err := io.Copy(f, r)
	if err != nil {
		_ = os.Remove(full)
		return "", 0, err
	}
	return key, n, nil
}

func (s *Storage) Open(storageKey string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(s.root, filepath.FromSlash(storageKey)))
}

func (s *Storage) Delete(storageKey string) error {
	if storageKey == "" {
		return nil
	}
	err := os.Remove(filepath.Join(s.root, filepath.FromSlash(storageKey)))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
