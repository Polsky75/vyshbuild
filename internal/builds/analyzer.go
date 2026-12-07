package builds

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Polsky75/vyshbuild/internal/id"
	"github.com/Polsky75/vyshbuild/internal/model"
)

// Ошибки сервиса анализа.
var (
	// ErrInvalidRequest — в запросе не хватает данных.
	ErrInvalidRequest = errors.New("некорректный запрос на анализ")
	// ErrReportNotFound — отчёт не найден.
	ErrReportNotFound = errors.New("отчёт не найден")
)

// FileSource отдаёт файл сдачи по номеру.
//
// Интерфейс объявлен у потребителя: сервис анализа не знает,
// что файл лежит в сервисе хранения.
type FileSource interface {
	Fetch(ctx context.Context, id string) (model.Artifact, []byte, error)
}

// ReportRepository хранит отчёты.
type ReportRepository interface {
	Save(report model.BuildReport) error
	Get(id string) (model.BuildReport, bool)
	ListByAssignment(assignmentID string) []model.BuildReport
}

// Analyzer проверяет сдачу правилами и сохраняет отчёт.
type Analyzer struct {
	source  FileSource
	reports ReportRepository
	rules   []Rule
	limit   int64
	now     func() time.Time
	ids     func() string
}

// NewAnalyzer создаёт анализатор.
//
// limit — максимальный размер файла, который анализатор читает целиком.
func NewAnalyzer(source FileSource, reports ReportRepository, rules []Rule, limit int64) *Analyzer {
	return &Analyzer{
		source:  source,
		reports: reports,
		rules:   rules,
		limit:   limit,
		now:     time.Now,
		ids:     id.New,
	}
}

// Analyze проверяет сдачу и возвращает готовый отчёт.
func (a *Analyzer) Analyze(ctx context.Context, request model.BuildRequest) (model.BuildReport, error) {
	if err := validate(request); err != nil {
		return model.BuildReport{}, err
	}

	artifact, content, err := a.source.Fetch(ctx, request.FileID)
	if err != nil {
		return model.BuildReport{}, fmt.Errorf("получить файл %s: %w", request.FileID, err)
	}
	if a.limit > 0 && int64(len(content)) > a.limit {
		return model.BuildReport{}, fmt.Errorf("файл больше %d байт", a.limit)
	}

	file := File{Name: artifact.Name, Size: int64(len(content)), Content: content}
	checks := make([]model.Check, 0, len(a.rules))
	status := model.BuildPassed
	points := 0.0
	for _, rule := range a.rules {
		check := rule.Check(file)
		checks = append(checks, check)
		switch check.Status {
		case model.CheckPassed:
			points++
		case model.CheckWarning:
			points += 0.5
		case model.CheckFailed:
			status = model.BuildFailed
		}
	}

	score := 0.0
	if len(checks) > 0 {
		score = points / float64(len(checks))
	}

	report := model.BuildReport{
		ID:           a.ids(),
		SubmissionID: request.SubmissionID,
		AssignmentID: request.AssignmentID,
		Student:      request.Student,
		Status:       status,
		Score:        round(score),
		Checks:       checks,
		Artifact:     artifact,
		CreatedAt:    a.now(),
	}
	if err := a.reports.Save(report); err != nil {
		return model.BuildReport{}, fmt.Errorf("сохранить отчёт: %w", err)
	}
	return report, nil
}

// Report возвращает сохранённый отчёт.
func (a *Analyzer) Report(id string) (model.BuildReport, error) {
	report, ok := a.reports.Get(id)
	if !ok {
		return model.BuildReport{}, ErrReportNotFound
	}
	return report, nil
}

// Reports возвращает отчёты по заданию.
func (a *Analyzer) Reports(assignmentID string) []model.BuildReport {
	return a.reports.ListByAssignment(assignmentID)
}

// validate проверяет обязательные поля запроса.
func validate(request model.BuildRequest) error {
	fields := []struct {
		name  string
		value string
	}{
		{"submission_id", request.SubmissionID},
		{"assignment_id", request.AssignmentID},
		{"student", request.Student},
		{"file_id", request.FileID},
	}
	missing := make([]string, 0, len(fields))
	for _, field := range fields {
		if strings.TrimSpace(field.value) == "" {
			missing = append(missing, field.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: нет полей %s", ErrInvalidRequest, strings.Join(missing, ", "))
	}
	return nil
}

// round округляет оценку до двух знаков.
func round(value float64) float64 {
	return float64(int(value*100+0.5)) / 100
}
