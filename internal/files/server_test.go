package files_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Polsky75/vyshbuild/internal/files"
)

// uploadForm собирает multipart-форму с файлом.
func uploadForm(t *testing.T, name string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("запись: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	return body, writer.FormDataContentType()
}

func newServer(t *testing.T, limit int64) *httptest.Server {
	return newServerWithTotal(t, limit, 100<<20)
}

func newServerWithTotal(t *testing.T, limit, total int64) *httptest.Server {
	t.Helper()
	repository, err := files.NewLocalRepository(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalRepository: %v", err)
	}
	service := files.NewService(repository, limit, total)
	server := httptest.NewServer(files.NewServer(service).Handler())
	t.Cleanup(server.Close)
	return server
}

func TestUploadAndDownload(t *testing.T) {
	server := newServer(t, 1<<20)
	body, contentType := uploadForm(t, "main.go", []byte("package main\n"))

	response, err := http.Post(server.URL+"/files", contentType, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("статус = %d, ожидался 201", response.StatusCode)
	}

	var artifact struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := decodeJSON(response.Body, &artifact); err != nil {
		t.Fatalf("разобрать ответ: %v", err)
	}

	download, err := http.Get(server.URL + "/files/" + artifact.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer download.Body.Close()
	if download.StatusCode != http.StatusOK {
		t.Fatalf("статус скачивания = %d", download.StatusCode)
	}
	data, _ := io.ReadAll(download.Body)
	if string(data) != "package main\n" {
		t.Errorf("содержимое = %q", data)
	}
}

func TestUploadEmptyFile(t *testing.T) {
	server := newServer(t, 1<<20)
	body, contentType := uploadForm(t, "empty.go", nil)

	response, err := http.Post(server.URL+"/files", contentType, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("статус = %d, ожидался 422", response.StatusCode)
	}
}

func TestDownloadUnknownFile(t *testing.T) {
	server := newServer(t, 1<<20)

	response, err := http.Get(server.URL + "/files/0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("статус = %d, ожидался 404", response.StatusCode)
	}
}

// decodeJSON разбирает JSON из тела ответа.
func decodeJSON(reader io.Reader, value any) error {
	return json.NewDecoder(reader).Decode(value)
}

func TestUploadTooLargeFile(t *testing.T) {
	server := newServer(t, 1<<20)

	body, contentType := uploadForm(t, "big.bin", make([]byte, 3<<20))
	response, err := http.Post(server.URL+"/files", contentType, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("статус = %d, ожидался 413", response.StatusCode)
	}
}

func TestUploadWhenStorageFull(t *testing.T) {
	server := newServerWithTotal(t, 1<<20, 10)

	first, contentType := uploadForm(t, "a.go", []byte("12345"))
	response, err := http.Post(server.URL+"/files", contentType, first)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("первый файл: статус %d", response.StatusCode)
	}

	second, contentType := uploadForm(t, "b.go", []byte("123456"))
	response, err = http.Post(server.URL+"/files", contentType, second)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusInsufficientStorage {
		t.Errorf("статус = %d, ожидался 507", response.StatusCode)
	}
}
