// Package files хранит артефакты сдач на диске.
package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Polsky75/vyshbuild/internal/id"
	"github.com/Polsky75/vyshbuild/internal/model"
)

// Ошибки сервиса хранения.
var (
	// ErrNotFound — артефакт не найден.
	ErrNotFound = errors.New("артефакт не найден")
	// ErrEmptyFile — загруженный файл пуст.
	ErrEmptyFile = errors.New("файл пустой")
	// ErrTooLarge — файл больше разрешённого размера.
	ErrTooLarge = errors.New("файл слишком большой")
	// ErrStorageFull — общий размер хранилища достиг предела.
	ErrStorageFull = errors.New("хранилище заполнено")
)

// Repository хранит артефакты.
//
// Интерфейс объявлен у потребителя: локальный диск сегодня, S3 завтра.
type Repository interface {
	Save(ctx context.Context, artifact model.Artifact, content io.Reader) error
	Open(ctx context.Context, id string) (model.Artifact, io.ReadCloser, error)
	TotalSize(ctx context.Context) (int64, error)
}

// LocalRepository хранит файлы в каталоге: <id>.bin и <id>.json.
type LocalRepository struct {
	dir string
}

// NewLocalRepository создаёт каталог хранения, если его нет.
func NewLocalRepository(dir string) (*LocalRepository, error) {
	if dir == "" {
		return nil, errors.New("каталог хранения не задан")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("создать каталог %s: %w", dir, err)
	}
	return &LocalRepository{dir: dir}, nil
}

// Save записывает содержимое и метаданные артефакта.
func (r *LocalRepository) Save(ctx context.Context, artifact model.Artifact, content io.Reader) error {
	temp, err := os.CreateTemp(r.dir, artifact.ID+".*.tmp")
	if err != nil {
		return fmt.Errorf("создать временный файл: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)

	if _, err := io.Copy(temp, content); err != nil {
		temp.Close()
		return fmt.Errorf("записать файл: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("закрыть файл: %w", err)
	}

	meta, err := json.Marshal(artifact)
	if err != nil {
		return fmt.Errorf("сериализовать метаданные: %w", err)
	}
	if err := os.WriteFile(r.metaPath(artifact.ID), meta, 0o644); err != nil {
		return fmt.Errorf("записать метаданные: %w", err)
	}
	if err := os.Rename(tempName, r.binPath(artifact.ID)); err != nil {
		return fmt.Errorf("сохранить файл: %w", err)
	}
	return nil
}

// Open возвращает метаданные и содержимое артефакта.
func (r *LocalRepository) Open(ctx context.Context, id string) (model.Artifact, io.ReadCloser, error) {
	if !validID(id) {
		return model.Artifact{}, nil, ErrNotFound
	}

	raw, err := os.ReadFile(r.metaPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return model.Artifact{}, nil, ErrNotFound
	}
	if err != nil {
		return model.Artifact{}, nil, fmt.Errorf("прочитать метаданные: %w", err)
	}

	var artifact model.Artifact
	if err := json.Unmarshal(raw, &artifact); err != nil {
		return model.Artifact{}, nil, fmt.Errorf("разобрать метаданные: %w", err)
	}

	file, err := os.Open(r.binPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return model.Artifact{}, nil, ErrNotFound
	}
	if err != nil {
		return model.Artifact{}, nil, fmt.Errorf("открыть файл: %w", err)
	}
	return artifact, file, nil
}

// TotalSize возвращает суммарный размер сохранённых файлов.
func (r *LocalRepository) TotalSize(ctx context.Context) (int64, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return 0, fmt.Errorf("прочитать каталог: %w", err)
	}

	var total int64
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".bin") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return 0, fmt.Errorf("размер файла %s: %w", entry.Name(), err)
		}
		total += info.Size()
	}
	return total, nil
}

func (r *LocalRepository) binPath(id string) string {
	return filepath.Join(r.dir, id+".bin")
}

func (r *LocalRepository) metaPath(id string) string {
	return filepath.Join(r.dir, id+".json")
}

// validID пропускает только шестнадцатеричные номера: защита от выхода из каталога.
var idPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

func validID(id string) bool {
	return idPattern.MatchString(id)
}

// Service принимает файлы и готовит артефакты.
type Service struct {
	repo       Repository
	limit      int64
	totalLimit int64
	now        func() time.Time
	ids        func() string

	mu sync.Mutex
}

// NewService создаёт сервис с ограничением размера файла и хранилища.
func NewService(repo Repository, limit, totalLimit int64) *Service {
	return &Service{
		repo:       repo,
		limit:      limit,
		totalLimit: totalLimit,
		now:        time.Now,
		ids:        id.New,
	}
}

// Limit возвращает максимальный размер файла.
func (s *Service) Limit() int64 {
	return s.limit
}

// Save читает файл, считает размер и хеш, затем сохраняет артефакт.
func (s *Service) Save(ctx context.Context, name string, content io.Reader, contentType string) (model.Artifact, error) {
	data, err := io.ReadAll(io.LimitReader(content, s.limit+1))
	if err != nil {
		return model.Artifact{}, fmt.Errorf("прочитать файл: %w", err)
	}
	if int64(len(data)) > s.limit {
		return model.Artifact{}, ErrTooLarge
	}
	if len(data) == 0 {
		return model.Artifact{}, ErrEmptyFile
	}

	if s.totalLimit > 0 {
		s.mu.Lock()
		defer s.mu.Unlock()

		total, err := s.repo.TotalSize(ctx)
		if err != nil {
			return model.Artifact{}, err
		}
		if total+int64(len(data)) > s.totalLimit {
			return model.Artifact{}, ErrStorageFull
		}
	}

	artifact := model.Artifact{
		ID:          s.ids(),
		Name:        name,
		Size:        int64(len(data)),
		SHA256:      sum(data),
		ContentType: contentType,
		CreatedAt:   s.now(),
	}
	if err := s.repo.Save(ctx, artifact, bytes.NewReader(data)); err != nil {
		return model.Artifact{}, err
	}
	return artifact, nil
}

// Open возвращает метаданные и содержимое артефакта.
func (s *Service) Open(ctx context.Context, id string) (model.Artifact, io.ReadCloser, error) {
	return s.repo.Open(ctx, id)
}

// sum возвращает SHA-256 в шестнадцатеричном виде.
func sum(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}
