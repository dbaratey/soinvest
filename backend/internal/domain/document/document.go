package document

import (
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/coinvest"
)

const (
	MaxFileBytes  = 15 << 20
	MaxBatchBytes = 60 << 20
)

type RequiredType struct {
	ID        uuid.UUID
	LotType   coinvest.LotType
	Code      string
	Title     string
	SortOrder int
	Active    bool // true = обязателен при отправке на проверку клубом
	CreatedAt time.Time
	UpdatedAt time.Time
}

type File struct {
	ID                     uuid.UUID
	CoinvestID             uuid.UUID
	RequiredDocumentTypeID *uuid.UUID // nil = произвольный файл
	Description            string
	OriginalFilename       string
	ContentType            string
	SizeBytes              int64
	StorageKey             string
	UploadedBy             *uuid.UUID
	CreatedAt              time.Time
}

func NormalizeCode(code string) (string, error) {
	code = strings.TrimSpace(strings.ToLower(code))
	if code == "" {
		return "", domain.Invalid("Укажите код документа")
	}
	var b strings.Builder
	for _, r := range code {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			return "", domain.Invalid("Код документа: только латиница, цифры, _ и -")
		}
	}
	if b.Len() > 64 {
		return "", domain.Invalid("Код документа слишком длинный")
	}
	return b.String(), nil
}

func NewRequiredType(lotType coinvest.LotType, code, title string, sortOrder int, now time.Time) (*RequiredType, error) {
	if _, err := coinvest.ParseLotType(string(lotType)); err != nil {
		return nil, err
	}
	code, err := NormalizeCode(code)
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, domain.Invalid("Укажите название документа")
	}
	return &RequiredType{
		ID:        uuid.New(),
		LotType:   lotType,
		Code:      code,
		Title:     title,
		SortOrder: sortOrder,
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// ApplyAdminUpdate updates title, sort order and required (active) flag.
func (t *RequiredType) ApplyAdminUpdate(title string, sortOrder int, active bool, now time.Time) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return domain.Invalid("Укажите название документа")
	}
	t.Title = title
	t.SortOrder = sortOrder
	t.Active = active
	t.UpdatedAt = now
	return nil
}

func NewFile(
	coinvestID uuid.UUID,
	typeID *uuid.UUID,
	description, filename, contentType, storageKey string,
	sizeBytes int64,
	uploadedBy uuid.UUID,
	now time.Time,
) (*File, error) {
	filename = strings.TrimSpace(filename)
	if filename == "" {
		return nil, domain.Invalid("Укажите имя файла")
	}
	if storageKey == "" {
		return nil, domain.Invalid("Пустой ключ хранилища")
	}
	if sizeBytes <= 0 {
		return nil, domain.Invalid("Пустой файл")
	}
	description = strings.TrimSpace(description)
	if typeID == nil && description == "" {
		return nil, domain.Invalid("Укажите описание для произвольного файла")
	}
	if len(description) > 500 {
		return nil, domain.Invalid("Описание слишком длинное")
	}
	uid := uploadedBy
	return &File{
		ID:                     uuid.New(),
		CoinvestID:             coinvestID,
		RequiredDocumentTypeID: typeID,
		Description:            description,
		OriginalFilename:       filename,
		ContentType:            strings.TrimSpace(contentType),
		SizeBytes:              sizeBytes,
		StorageKey:             storageKey,
		UploadedBy:             &uid,
		CreatedAt:              now,
	}, nil
}
