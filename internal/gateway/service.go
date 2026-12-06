// Package gateway оркестрирует сценарий сдачи.
package gateway

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Polsky75/vyshbuild/internal/model"
)

// Ошибки сценария сдачи.
var (
	// ErrInvalidRequest — в запросе не хватает данных.
	ErrInvalidRequest = errors.New("некорректный запрос")
	// ErrEmptyFile — файл пустой.
	ErrEmptyFile = errors.New("файл пустой")
	// ErrTooLarge — файл больше разрешённого размера.
	ErrTooLarge = errors.New("файл слишком большой")
	// ErrSubmissionNotFound — сдача не найдена.
	ErrSubmissionNotFound = errors.New("сдача не найдена")
	// ErrAnalysisFailed — файл сохранён, но проверка не выполнена.
	ErrAnalysisFailed = errors.New("проверка не выполнена")
)

// ArtifactStore — сервис хранения файлов.
type ArtifactStore interface {
	Save(ctx context.Context, name string, content []byte) (model.Artifact, error)
	Open(ctx context.Context, id string) (model.Artifact, io.ReadCloser, error)
}

// Builder — сервис анализа.
type Builder interface {
	Build(ctx context.Context, request model.BuildRequest) (model.BuildReport, error)
	Report(ctx context.Context, id string) (model.BuildReport, error)
}

// Registry хранит факты сдачи.
type Registry interface {
	Save(submission model.Submission) error
	Get(id string) (model.Submission, bool)
}

// Service выполняет сценарий «сохранить → проверить → записать».
type Service struct {
	store    ArtifactStore
	builder  Builder
	registry Registry
	limit    int64
	now      func() time.Time
	ids      func() string
}

// NewService собирает сервис шлюза.
func NewService(store ArtifactStore, builder Builder, registry Registry, limit int64) *Service {
	return &Service{
		store:    store,
		builder:  builder,
		registry: registry,
		limit:    limit,
		now:      time.Now,
		ids:      newID,
	}
}

// Limit возвращает максимальный размер файла.
func (s *Service) Limit() int64 {
	return s.limit
}

// Submit сохраняет файл, запускает проверку и записывает сдачу.
//
// Если анализ не удался, сдача всё равно сохраняется со статусом
// analysis_failed: студент видит, что файл принят.
func (s *Service) Submit(
	ctx context.Context,
	student, assignment, fileName string,
	content []byte,
) (model.Submission, *model.BuildReport, error) {
	student = strings.TrimSpace(student)
	assignment = strings.TrimSpace(assignment)
	if student == "" || assignment == "" {
		return model.Submission{}, nil, fmt.Errorf(
			"%w: укажите student и assignment_id", ErrInvalidRequest,
		)
	}
	if len(content) == 0 {
		return model.Submission{}, nil, ErrEmptyFile
	}
	if s.limit > 0 && int64(len(content)) > s.limit {
		return model.Submission{}, nil, ErrTooLarge
	}

	name := strings.TrimSpace(fileName)
	if name == "" {
		name = "submission.bin"
	}

	artifact, err := s.store.Save(ctx, name, content)
	if err != nil {
		return model.Submission{}, nil, fmt.Errorf("сохранить файл: %w", err)
	}

	submission := model.Submission{
		ID:           s.ids(),
		Student:      student,
		AssignmentID: assignment,
		Artifact:     artifact,
		Status:       model.SubmissionAccepted,
		CreatedAt:    s.now(),
	}

	report, err := s.builder.Build(ctx, model.BuildRequest{
		SubmissionID: submission.ID,
		AssignmentID: assignment,
		Student:      student,
		FileID:       artifact.ID,
	})
	if err != nil {
		submission.Status = model.SubmissionAnalysisFailed
		if saveErr := s.registry.Save(submission); saveErr != nil {
			return model.Submission{}, nil, fmt.Errorf("записать сдачу: %w", saveErr)
		}
		return submission, nil, fmt.Errorf("%w: %v", ErrAnalysisFailed, err)
	}

	submission.ReportID = report.ID
	if err := s.registry.Save(submission); err != nil {
		return model.Submission{}, nil, fmt.Errorf("записать сдачу: %w", err)
	}
	return submission, &report, nil
}

// Submission возвращает сдачу по номеру.
func (s *Service) Submission(id string) (model.Submission, error) {
	submission, ok := s.registry.Get(id)
	if !ok {
		return model.Submission{}, ErrSubmissionNotFound
	}
	return submission, nil
}

// Report запрашивает отчёт у сервиса анализа.
func (s *Service) Report(ctx context.Context, id string) (model.BuildReport, error) {
	return s.builder.Report(ctx, id)
}

// OpenFile открывает артефакт в сервисе хранения.
func (s *Service) OpenFile(ctx context.Context, id string) (model.Artifact, io.ReadCloser, error) {
	return s.store.Open(ctx, id)
}
