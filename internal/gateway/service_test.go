package gateway_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Polsky75/vyshbuild/internal/gateway"
	"github.com/Polsky75/vyshbuild/internal/model"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

// fakeStore подменяет сервис хранения.
type fakeStore struct {
	artifact model.Artifact
	err      error
	saved    []byte
}

func (f *fakeStore) Save(ctx context.Context, name string, content []byte) (model.Artifact, error) {
	if f.err != nil {
		return model.Artifact{}, f.err
	}
	f.saved = content
	artifact := f.artifact
	artifact.Name = name
	artifact.Size = int64(len(content))
	return artifact, nil
}

func (f *fakeStore) Open(ctx context.Context, id string) (model.Artifact, io.ReadCloser, error) {
	if f.err != nil {
		return model.Artifact{}, nil, f.err
	}
	return f.artifact, io.NopCloser(strings.NewReader("data")), nil
}

// fakeBuilder подменяет сервис анализа.
type fakeBuilder struct {
	report model.BuildReport
	err    error
}

func (f *fakeBuilder) Build(ctx context.Context, request model.BuildRequest) (model.BuildReport, error) {
	if f.err != nil {
		return model.BuildReport{}, f.err
	}
	report := f.report
	report.SubmissionID = request.SubmissionID
	return report, nil
}

func (f *fakeBuilder) Report(ctx context.Context, id string) (model.BuildReport, error) {
	if f.err != nil {
		return model.BuildReport{}, f.err
	}
	return f.report, nil
}

func newService(store gateway.ArtifactStore, builder gateway.Builder) *gateway.Service {
	return gateway.NewService(store, builder, gateway.NewMemorySubmissions(), 1<<20)
}

func TestSubmitStoresFileAndReport(t *testing.T) {
	store := &fakeStore{artifact: model.Artifact{ID: "file-1"}}
	builder := &fakeBuilder{report: model.BuildReport{ID: "report-1", Status: model.BuildPassed}}
	service := newService(store, builder)

	submission, report, err := service.Submit(
		context.Background(), " ivanov ", "hw-1", "main.go", []byte("package main\n"),
	)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if submission.Status != model.SubmissionAccepted {
		t.Errorf("статус сдачи = %q", submission.Status)
	}
	if submission.ReportID != "report-1" {
		t.Errorf("ReportID = %q", submission.ReportID)
	}
	if report == nil || report.ID != "report-1" {
		t.Errorf("отчёт = %+v", report)
	}
	if string(store.saved) != "package main\n" {
		t.Errorf("сохранено %q", store.saved)
	}

	saved, err := service.Submission(submission.ID)
	if err != nil {
		t.Fatalf("Submission: %v", err)
	}
	if saved.ID != submission.ID {
		t.Errorf("сохранённая сдача = %q", saved.ID)
	}
}

func TestSubmitKeepsSubmissionWhenAnalysisFails(t *testing.T) {
	store := &fakeStore{artifact: model.Artifact{ID: "file-1"}}
	builder := &fakeBuilder{err: upstream.ErrUnavailable}
	service := newService(store, builder)

	submission, report, err := service.Submit(
		context.Background(), "ivanov", "hw-1", "main.go", []byte("package main\n"),
	)
	if !errors.Is(err, gateway.ErrAnalysisFailed) {
		t.Fatalf("ошибка = %v, ожидался ErrAnalysisFailed", err)
	}
	if report != nil {
		t.Error("отчёт не должен быть готов")
	}
	if submission.Status != model.SubmissionAnalysisFailed {
		t.Errorf("статус = %q, ожидался analysis_failed", submission.Status)
	}

	saved, err := service.Submission(submission.ID)
	if err != nil {
		t.Fatalf("Submission: %v", err)
	}
	if saved.Status != model.SubmissionAnalysisFailed {
		t.Errorf("сохранённый статус = %q", saved.Status)
	}
}

func TestSubmitReportsStoreFailure(t *testing.T) {
	store := &fakeStore{err: upstream.ErrUnavailable}
	service := newService(store, &fakeBuilder{})

	_, _, err := service.Submit(
		context.Background(), "ivanov", "hw-1", "main.go", []byte("package main\n"),
	)
	if !errors.Is(err, upstream.ErrUnavailable) {
		t.Errorf("ошибка = %v, ожидался upstream.ErrUnavailable", err)
	}
}

func TestSubmitValidatesInput(t *testing.T) {
	service := newService(&fakeStore{}, &fakeBuilder{})

	cases := []struct {
		name       string
		student    string
		assignment string
		content    []byte
		want       error
	}{
		{"без студента", "", "hw-1", []byte("x"), gateway.ErrInvalidRequest},
		{"без задания", "ivanov", "", []byte("x"), gateway.ErrInvalidRequest},
		{"пустой файл", "ivanov", "hw-1", nil, gateway.ErrEmptyFile},
		{"слишком большой", "ivanov", "hw-1", make([]byte, 1<<20+1), gateway.ErrTooLarge},
	}
	for _, test := range cases {
		_, _, err := service.Submit(
			context.Background(), test.student, test.assignment, "main.go", test.content,
		)
		if !errors.Is(err, test.want) {
			t.Errorf("%s: ошибка = %v, ожидался %v", test.name, err, test.want)
		}
	}
}
