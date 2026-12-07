package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Polsky75/vyshbuild/internal/model"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

// Analyze — клиент сервиса анализа.
type Analyze struct {
	baseURL string
	client  *http.Client
}

// NewAnalyze создаёт клиент. baseURL — например http://analyze:8082.
func NewAnalyze(baseURL string, timeout time.Duration) *Analyze {
	return &Analyze{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: timeout},
	}
}

// Build отправляет сдачу на проверку и получает отчёт.
func (a *Analyze) Build(ctx context.Context, request model.BuildRequest) (model.BuildReport, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return model.BuildReport{}, fmt.Errorf("собрать JSON: %w", err)
	}

	httpRequest, err := http.NewRequestWithContext(
		ctx, http.MethodPost, a.baseURL+"/builds", bytes.NewReader(body),
	)
	if err != nil {
		return model.BuildReport{}, fmt.Errorf("создать запрос: %w", err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")

	response, err := a.client.Do(httpRequest)
	if err != nil {
		return model.BuildReport{}, fmt.Errorf("%w: анализ: %v", upstream.ErrUnavailable, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		return model.BuildReport{}, responseError("анализ", response)
	}

	var report model.BuildReport
	if err := json.NewDecoder(response.Body).Decode(&report); err != nil {
		return model.BuildReport{}, fmt.Errorf("%w: анализ вернул не JSON", upstream.ErrUnavailable)
	}
	return report, nil
}

// Report запрашивает сохранённый отчёт.
func (a *Analyze) Report(ctx context.Context, id string) (model.BuildReport, error) {
	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, a.baseURL+"/builds/"+id, nil,
	)
	if err != nil {
		return model.BuildReport{}, fmt.Errorf("создать запрос: %w", err)
	}

	response, err := a.client.Do(request)
	if err != nil {
		return model.BuildReport{}, fmt.Errorf("%w: анализ: %v", upstream.ErrUnavailable, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return model.BuildReport{}, responseError("анализ", response)
	}

	var report model.BuildReport
	if err := json.NewDecoder(response.Body).Decode(&report); err != nil {
		return model.BuildReport{}, fmt.Errorf("%w: анализ вернул не JSON", upstream.ErrUnavailable)
	}
	return report, nil
}

// ReportsByAssignment запрашивает сохранённые отчёты по заданию.
func (a *Analyze) ReportsByAssignment(ctx context.Context, assignmentID string) ([]model.BuildReport, error) {
	query := url.Values{"assignment_id": {assignmentID}}.Encode()
	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, a.baseURL+"/builds?"+query, nil,
	)
	if err != nil {
		return nil, fmt.Errorf("создать запрос: %w", err)
	}

	response, err := a.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: анализ: %v", upstream.ErrUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, responseError("анализ", response)
	}

	var payload struct {
		Reports []model.BuildReport `json:"reports"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("%w: анализ вернул не JSON", upstream.ErrUnavailable)
	}
	return payload.Reports, nil
}
