package files_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Polsky75/vyshbuild/internal/files"
)

func newService(t *testing.T, limit int64) (*files.Service, *files.LocalRepository) {
	t.Helper()
	repository, err := files.NewLocalRepository(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalRepository: %v", err)
	}
	return files.NewService(repository, limit), repository
}

func TestSaveAndOpen(t *testing.T) {
	service, repository := newService(t, 1<<20)
	content := []byte("package main\n\nfunc main() {}\n")

	artifact, err := service.Save(
		context.Background(), "main.go", bytes.NewReader(content), "text/plain",
	)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if artifact.Name != "main.go" {
		t.Errorf("Name = %q", artifact.Name)
	}
	if artifact.Size != int64(len(content)) {
		t.Errorf("Size = %d, ожидалось %d", artifact.Size, len(content))
	}
	if artifact.SHA256 == "" {
		t.Error("SHA256 пустой")
	}

	meta, reader, err := repository.Open(context.Background(), artifact.ID)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !bytes.Equal(data, content) {
		t.Errorf("содержимое не совпало: %q", data)
	}
	if meta.ID != artifact.ID {
		t.Errorf("ID = %q, ожидался %q", meta.ID, artifact.ID)
	}
}

func TestSaveRejectsEmptyFile(t *testing.T) {
	service, _ := newService(t, 1<<20)

	if _, err := service.Save(context.Background(), "empty.go", strings.NewReader(""), ""); !errors.Is(err, files.ErrEmptyFile) {
		t.Errorf("ошибка = %v, ожидался ErrEmptyFile", err)
	}
}

func TestSaveRejectsTooLargeFile(t *testing.T) {
	service, _ := newService(t, 4)

	if _, err := service.Save(context.Background(), "big.go", strings.NewReader("12345"), ""); !errors.Is(err, files.ErrTooLarge) {
		t.Errorf("ошибка = %v, ожидался ErrTooLarge", err)
	}
}

func TestOpenUnknownArtifact(t *testing.T) {
	_, repository := newService(t, 1<<20)

	_, _, err := repository.Open(context.Background(), "0123456789abcdef0123456789abcdef")
	if !errors.Is(err, files.ErrNotFound) {
		t.Errorf("ошибка = %v, ожидался ErrNotFound", err)
	}
}

func TestOpenRejectsUnsafeID(t *testing.T) {
	_, repository := newService(t, 1<<20)

	_, _, err := repository.Open(context.Background(), "../../etc/passwd")
	if !errors.Is(err, files.ErrNotFound) {
		t.Errorf("ошибка = %v, ожидался ErrNotFound", err)
	}
}
