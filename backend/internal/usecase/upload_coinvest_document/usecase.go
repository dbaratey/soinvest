package upload_coinvest_document

import (
	"context"
	"io"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
	"github.com/soinvest/soinvest/backend/internal/domain/document"
	"github.com/soinvest/soinvest/backend/internal/ports/in"
	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

var allowedExt = map[string]string{
	".pdf":  "application/pdf",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
}

type UseCase struct {
	coinvests out.CoinvestRepository
	types     out.RequiredDocumentTypeRepository
	docs      out.DocumentRepository
	storage   out.FileStorage
	clock     out.Clock
}

func New(
	coinvests out.CoinvestRepository,
	types out.RequiredDocumentTypeRepository,
	docs out.DocumentRepository,
	storage out.FileStorage,
	clock out.Clock,
) *UseCase {
	return &UseCase{coinvests: coinvests, types: types, docs: docs, storage: storage, clock: clock}
}

func (uc *UseCase) Execute(ctx context.Context, input in.UploadCoinvestDocumentInput) (*document.File, error) {
	c, err := uc.coinvests.FindByID(ctx, input.CoinvestID)
	if err != nil {
		return nil, err
	}
	if c.OrganizerID != input.OrganizerID {
		return nil, domain.ErrForbidden
	}
	if c.Status != coinvest.StatusObjectFound && c.Status != coinvest.StatusRejected {
		return nil, domain.ErrInvalidTransition
	}

	var typeID *uuid.UUID
	folderID := uuid.Nil
	if input.RequiredDocumentTypeID != nil {
		reqType, err := uc.types.FindByID(ctx, *input.RequiredDocumentTypeID)
		if err != nil {
			return nil, err
		}
		if reqType.LotType != c.LotType {
			return nil, domain.Invalid("Тип документа не относится к типу этого лота")
		}
		id := reqType.ID
		typeID = &id
		folderID = id
	} else if strings.TrimSpace(input.Description) == "" {
		return nil, domain.Invalid("Укажите описание для произвольного файла")
	}

	filename := strings.TrimSpace(input.Filename)
	ext := strings.ToLower(filepath.Ext(filename))
	expectedCT, ok := allowedExt[ext]
	if !ok {
		return nil, domain.Invalid("Допустимы файлы: PDF, JPG, JPEG, PNG, WEBP")
	}
	contentType := strings.TrimSpace(input.ContentType)
	if contentType == "" {
		contentType = expectedCT
	} else if !allowedContentType(contentType, expectedCT) {
		return nil, domain.Invalid("Недопустимый тип файла")
	}
	if input.SizeHint > document.MaxFileBytes {
		return nil, domain.Invalid("Размер файла не должен превышать 15 МБ")
	}

	limited := io.LimitReader(input.Reader, document.MaxFileBytes+1)
	key, size, err := uc.storage.Save(input.CoinvestID, folderID, filename, limited)
	if err != nil {
		return nil, err
	}
	if size > document.MaxFileBytes {
		_ = uc.storage.Delete(key)
		return nil, domain.Invalid("Размер файла не должен превышать 15 МБ")
	}

	f, err := document.NewFile(
		input.CoinvestID, typeID, input.Description,
		filename, contentType, key, size, input.OrganizerID, uc.clock.Now().UTC(),
	)
	if err != nil {
		_ = uc.storage.Delete(key)
		return nil, err
	}
	if err := uc.docs.Create(ctx, f); err != nil {
		_ = uc.storage.Delete(key)
		return nil, err
	}
	return f, nil
}

func allowedContentType(got, expected string) bool {
	got = strings.ToLower(got)
	switch got {
	case expected, "application/octet-stream":
		return true
	case "image/jpg":
		return expected == "image/jpeg"
	default:
		return false
	}
}
