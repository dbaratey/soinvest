package upload_coinvest_document

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/adapters/localfs"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type lotRepo struct {
	out.CoinvestRepository
	lot *coinvest.CoinvestResale
}

func (r lotRepo) FindByID(context.Context, uuid.UUID) (*coinvest.CoinvestResale, error) {
	return r.lot, nil
}

type docRepo struct {
	out.DocumentRepository
	files []*document.File
	err   error
}

func (r *docRepo) Create(_ context.Context, f *document.File) error {
	if r.err != nil {
		return r.err
	}
	r.files = append(r.files, f)
	return nil
}

type testClock struct{}

func (testClock) Now() time.Time { return time.Now() }

type zeros struct{}

func (zeros) Read(b []byte) (int, error) { clear(b); return len(b), nil }

func TestStoredDocumentSizeLimitsAndCleanup(t *testing.T) {
	for _, tc := range []struct {
		name         string
		size, hint   int64
		storeFailure bool
		want         error
	}{
		{"above-old-proxy-limit", 5 << 20, 5 << 20, false, nil},
		{"exact-limit", document.MaxFileBytes, document.MaxFileBytes, false, nil},
		{"oversized-hint", document.MaxFileBytes + 1, document.MaxFileBytes + 1, false, domain.ErrInvalidInput},
		{"oversized-stream-without-hint", document.MaxFileBytes + 1, 0, false, domain.ErrInvalidInput},
		{"empty", 0, 0, false, domain.ErrInvalidInput},
		{"metadata-failure", 100, 100, true, errMetadata},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			storage, err := localfs.New(root)
			if err != nil {
				t.Fatal(err)
			}
			owner := uuid.New()
			lot := &coinvest.CoinvestResale{ID: uuid.New(), OrganizerID: owner, Status: coinvest.StatusObjectFound}
			docs := &docRepo{}
			if tc.storeFailure {
				docs.err = errMetadata
			}
			uc := New(lotRepo{lot: lot}, nil, docs, storage, testClock{})
			file, err := uc.Execute(context.Background(), in.UploadCoinvestDocumentInput{CoinvestID: lot.ID, OrganizerID: owner, Description: "Тест", Filename: "document.pdf", ContentType: "application/pdf", Reader: io.LimitReader(zeros{}, tc.size), SizeHint: tc.hint})
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil {
				if len(docs.files) != 1 || file.SizeBytes != tc.size {
					t.Fatal("stored size or metadata is incorrect")
				}
				r, err := storage.Open(file.StorageKey)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				n, err := io.Copy(io.Discard, r)
				if err != nil || n != tc.size {
					t.Fatalf("file truncated: %d, %v", n, err)
				}
			} else {
				if len(docs.files) != 0 {
					t.Fatal("invalid document metadata was persisted")
				}
				err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
					if err == nil && !d.IsDir() {
						t.Errorf("orphaned upload: %s", path)
					}
					return err
				})
				if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

var errMetadata = errors.New("metadata persistence failed")
