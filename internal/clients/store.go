// Package clients содержит HTTP-клиенты к сервисам ВышBuild.
package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/Polsky75/vyshbuild/internal/model"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

// Store — клиент сервиса хранения.
type Store struct {
	baseURL string
	client  *http.Client
}

// NewStore создаёт клиент. baseURL — например http://store:8081.
func NewStore(baseURL string, timeout time.Duration) *Store {
	return &Store{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: timeout},
	}
}

// Save отправляет файл и возвращает метаданные артефакта.
func (s *Store) Save(ctx context.Context, name string, content []byte) (model.Artifact, error) {
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		return model.Artifact{}, fmt.Errorf("собрать форму: %w", err)
	}
	if _, err := part.Write(content); err != nil {
		return model.Artifact{}, fmt.Errorf("записать файл в форму: %w", err)
	}
	if err := form.Close(); err != nil {
		return model.Artifact{}, fmt.Errorf("закрыть форму: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/files", body)
	if err != nil {
		return model.Artifact{}, fmt.Errorf("создать запрос: %w", err)
	}
	request.Header.Set("Content-Type", form.FormDataContentType())

	response, err := s.client.Do(request)
	if err != nil {
		return model.Artifact{}, fmt.Errorf("%w: хранение: %v", upstream.ErrUnavailable, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		return model.Artifact{}, responseError("хранение", response)
	}

	var artifact model.Artifact
	if err := json.NewDecoder(response.Body).Decode(&artifact); err != nil {
		return model.Artifact{}, fmt.Errorf("%w: хранение вернуло не JSON", upstream.ErrUnavailable)
	}
	return artifact, nil
}

// Fetch получает метаданные и содержимое файла.
func (s *Store) Fetch(ctx context.Context, id string) (model.Artifact, []byte, error) {
	artifact, err := s.meta(ctx, id)
	if err != nil {
		return model.Artifact{}, nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/files/"+id, nil)
	if err != nil {
		return model.Artifact{}, nil, fmt.Errorf("создать запрос: %w", err)
	}
	response, err := s.client.Do(request)
	if err != nil {
		return model.Artifact{}, nil, fmt.Errorf("%w: хранение: %v", upstream.ErrUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return model.Artifact{}, nil, responseError("хранение", response)
	}

	content, err := io.ReadAll(response.Body)
	if err != nil {
		return model.Artifact{}, nil, fmt.Errorf("%w: хранение: %v", upstream.ErrUnavailable, err)
	}
	return artifact, content, nil
}

// Open открывает файл для проксирования клиенту.
func (s *Store) Open(ctx context.Context, id string) (model.Artifact, io.ReadCloser, error) {
	artifact, err := s.meta(ctx, id)
	if err != nil {
		return model.Artifact{}, nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/files/"+id, nil)
	if err != nil {
		return model.Artifact{}, nil, fmt.Errorf("создать запрос: %w", err)
	}
	response, err := s.client.Do(request)
	if err != nil {
		return model.Artifact{}, nil, fmt.Errorf("%w: хранение: %v", upstream.ErrUnavailable, err)
	}
	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		return model.Artifact{}, nil, responseError("хранение", response)
	}
	return artifact, response.Body, nil
}

// meta получает метаданные артефакта.
func (s *Store) meta(ctx context.Context, id string) (model.Artifact, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/files/"+id+"/meta", nil)
	if err != nil {
		return model.Artifact{}, fmt.Errorf("создать запрос: %w", err)
	}
	response, err := s.client.Do(request)
	if err != nil {
		return model.Artifact{}, fmt.Errorf("%w: хранение: %v", upstream.ErrUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return model.Artifact{}, responseError("хранение", response)
	}

	var artifact model.Artifact
	if err := json.NewDecoder(response.Body).Decode(&artifact); err != nil {
		return model.Artifact{}, fmt.Errorf("%w: хранение вернуло не JSON", upstream.ErrUnavailable)
	}
	return artifact, nil
}

// responseError превращает ответ сервиса в ошибку с понятным текстом.
func responseError(service string, response *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))

	var payload struct {
		Error string `json:"error"`
	}
	message := strings.TrimSpace(string(body))
	if json.Unmarshal(body, &payload) == nil && payload.Error != "" {
		message = payload.Error
	}
	if message == "" {
		message = response.Status
	}

	switch {
	case response.StatusCode == http.StatusNotFound:
		return fmt.Errorf("%w: %s: %s", upstream.ErrNotFound, service, message)
	case response.StatusCode >= 400 && response.StatusCode < 500:
		return fmt.Errorf("%w: %s: %s", upstream.ErrRejected, service, message)
	default:
		return fmt.Errorf("%w: %s: %s", upstream.ErrUnavailable, service, message)
	}
}
