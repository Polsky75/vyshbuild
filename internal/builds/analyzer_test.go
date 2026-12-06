package builds_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Polsky75/vyshbuild/internal/builds"
	"github.com/Polsky75/vyshbuild/internal/model"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

// stubSource подменяет сервис хранения.
type stubSource struct {
	artifact model.Artifact
	content  []byte
	err      error
}

func (s stubSource) Fetch(ctx context.Context, id string) (model.Artifact, []byte, error) {
	if s.err != nil {
		return model.Artifact{}, nil, s.err
	}
	artifact := s.artifact
	artifact.Size = int64(len(s.content))
	return artifact, s.content, nil
}

func newAnalyzer(source builds.FileSource) *builds.Analyzer {
	return builds.NewAnalyzer(source, builds.NewMemoryReports(), builds.DefaultRules(), 1<<20)
}

func validRequest() model.BuildRequest {
	return model.BuildRequest{
		SubmissionID: "sub-1",
		AssignmentID: "hw-1",
		Student:      "ivanov",
		FileID:       "file-1",
	}
}

func TestAnalyzePassesSourceCode(t *testing.T) {
	analyzer := newAnalyzer(stubSource{
		artifact: model.Artifact{Name: "main.go"},
		content:  []byte("package main\n\nfunc main() {}\n"),
	})

	report, err := analyzer.Analyze(context.Background(), validRequest())
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if report.Status != model.BuildPassed {
		t.Errorf("статус = %q, ожидался passed; проверки: %+v", report.Status, report.Checks)
	}
	if report.Score <= 0 || report.Score > 1 {
		t.Errorf("оценка = %v вне диапазона 0..1", report.Score)
	}
	if report.SubmissionID != "sub-1" || report.AssignmentID != "hw-1" {
		t.Errorf("поля отчёта = %+v", report)
	}

	saved, err := analyzer.Report(report.ID)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if saved.ID != report.ID {
		t.Errorf("сохранённый отчёт = %q, ожидался %q", saved.ID, report.ID)
	}
}

func TestAnalyzeFailsReadmeOnly(t *testing.T) {
	analyzer := newAnalyzer(stubSource{
		artifact: model.Artifact{Name: "README.md"},
		content:  []byte("# Домашняя работа\n"),
	})

	report, err := analyzer.Analyze(context.Background(), validRequest())
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if report.Status != model.BuildFailed {
		t.Errorf("статус = %q, ожидался failed", report.Status)
	}
}

func TestAnalyzeRejectsIncompleteRequest(t *testing.T) {
	analyzer := newAnalyzer(stubSource{})

	request := validRequest()
	request.Student = " "
	if _, err := analyzer.Analyze(context.Background(), request); !errors.Is(err, builds.ErrInvalidRequest) {
		t.Errorf("ошибка = %v, ожидался ErrInvalidRequest", err)
	}
}

func TestAnalyzeReportsMissingFile(t *testing.T) {
	analyzer := newAnalyzer(stubSource{err: upstream.ErrNotFound})

	_, err := analyzer.Analyze(context.Background(), validRequest())
	if !errors.Is(err, upstream.ErrNotFound) {
		t.Errorf("ошибка = %v, ожидался upstream.ErrNotFound", err)
	}
}

func TestReportNotFound(t *testing.T) {
	analyzer := newAnalyzer(stubSource{})

	if _, err := analyzer.Report("нет-такого"); !errors.Is(err, builds.ErrReportNotFound) {
		t.Errorf("ошибка = %v, ожидался ErrReportNotFound", err)
	}
}
