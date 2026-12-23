package httpapi

import (
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
	"github.com/soinvest/soinvest/backend/internal/platform/actorctx"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
)

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

type recordingUploader struct{ sizes []int64 }

func (u *recordingUploader) Execute(_ context.Context, input in.UploadCoinvestDocumentInput) (*document.File, error) {
	n, err := io.Copy(io.Discard, input.Reader)
	if err != nil {
		return nil, err
	}
	u.sizes = append(u.sizes, n)
	return &document.File{ID: uuid.New(), CoinvestID: input.CoinvestID, OriginalFilename: input.Filename, ContentType: input.ContentType, Description: input.Description, SizeBytes: n, CreatedAt: time.Now()}, nil
}

// Stream the request so tests exercise the reader limit as well as file spooling.
func multipartRequest(t *testing.T, sizes []int64) *http.Request {
	t.Helper()
	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer writer.Close()
		if err := form.WriteField("description", "Тестовый документ"); err != nil {
			writer.CloseWithError(err)
			return
		}
		for _, size := range sizes {
			part, err := form.CreateFormFile("file", "document.pdf")
			if err != nil {
				writer.CloseWithError(err)
				return
			}
			if _, err := io.CopyN(part, zeros{}, size); err != nil {
				writer.CloseWithError(err)
				return
			}
		}
		if err := form.Close(); err != nil {
			writer.CloseWithError(err)
		}
	}()
	req := httptest.NewRequest(http.MethodPost, "/coinvests/"+uuid.NewString()+"/documents", reader)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req = req.WithContext(actorctx.With(req.Context(), uuid.New(), user.RoleOrganizer))
	t.Cleanup(func() { req.Body.Close(); <-done })
	return req
}

func TestDocumentUploadLimitsAndTemporaryFileCleanup(t *testing.T) {
	for _, tc := range []struct {
		name          string
		sizes         []int64
		status, calls int
	}{
		{"above-old-proxy-limit", []int64{5 << 20}, http.StatusCreated, 1},
		{"exact-file-limit", []int64{document.MaxFileBytes}, http.StatusCreated, 1},
		{"exact-batch-limit", []int64{document.MaxFileBytes, document.MaxFileBytes, document.MaxFileBytes, document.MaxFileBytes}, http.StatusCreated, 4},
		{"oversized-second-file-saves-nothing", []int64{100, document.MaxFileBytes + 1}, http.StatusBadRequest, 0},
		{"oversized-batch", []int64{document.MaxFileBytes, document.MaxFileBytes, document.MaxFileBytes, document.MaxFileBytes, 1}, http.StatusRequestEntityTooLarge, 0},
		{"oversized-streaming-request", []int64{maxDocumentUploadRequestBytes + 1}, http.StatusRequestEntityTooLarge, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			temp := t.TempDir()
			t.Setenv("TMPDIR", temp)
			uploader := &recordingUploader{}
			h := &Handlers{UploadCoinvestDocument: uploader}
			router := chi.NewRouter()
			router.Post("/coinvests/{id}/documents", h.UploadCoinvestDocumentHandler)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, multipartRequest(t, tc.sizes))
			if w.Code != tc.status {
				t.Fatalf("status=%d, want=%d: %s", w.Code, tc.status, w.Body.String())
			}
			if len(uploader.sizes) != tc.calls {
				t.Fatalf("saved %d files, want %d", len(uploader.sizes), tc.calls)
			}
			for i, size := range uploader.sizes {
				if size != tc.sizes[i] {
					t.Errorf("file %d truncated to %d bytes", i, size)
				}
			}
			entries, err := os.ReadDir(temp)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 {
				t.Fatalf("multipart temporary files leaked: %v", entries)
			}
		})
	}
}

func TestDocumentUploadRejectsOversizedContentLength(t *testing.T) {
	uploader := &recordingUploader{}
	h := &Handlers{UploadCoinvestDocument: uploader}
	router := chi.NewRouter()
	router.Post("/coinvests/{id}/documents", h.UploadCoinvestDocumentHandler)
	req := httptest.NewRequest(http.MethodPost, "/coinvests/"+uuid.NewString()+"/documents", strings.NewReader(""))
	req.ContentLength = maxDocumentUploadRequestBytes + 1
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge || len(uploader.sizes) != 0 {
		t.Fatalf("oversized request accepted: %d %s", w.Code, w.Body.String())
	}
}

func TestProxyAndAPIUploadLimitsAgree(t *testing.T) {
	config, err := os.ReadFile("../../../../deploy/nginx.soinvest.conf")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`(?m)^\s*client_max_body_size\s+(\d+)m;`).FindSubmatch(config)
	if len(match) != 2 {
		t.Fatal("nginx upload limit is missing")
	}
	mb, err := strconv.ParseInt(string(match[1]), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if mb<<20 != maxDocumentUploadRequestBytes {
		t.Fatalf("nginx allows %d MiB, API allows %d bytes", mb, maxDocumentUploadRequestBytes)
	}
	if document.MaxBatchBytes >= maxDocumentUploadRequestBytes {
		t.Fatal("no room for multipart overhead")
	}
}
