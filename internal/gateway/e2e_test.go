package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Polsky75/vyshbuild/internal/builds"
	"github.com/Polsky75/vyshbuild/internal/clients"
	"github.com/Polsky75/vyshbuild/internal/files"
	"github.com/Polsky75/vyshbuild/internal/gateway"
	"github.com/Polsky75/vyshbuild/internal/model"
)

// submitForm собирает multipart-форму сдачи.
func submitForm(t *testing.T, student, assignment, name string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if err := writer.WriteField("student", student); err != nil {
		t.Fatalf("WriteField: %v", err)
	}
	if err := writer.WriteField("assignment_id", assignment); err != nil {
		t.Fatalf("WriteField: %v", err)
	}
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

// testStack собирает три сервиса так же, как docker compose.
type testStack struct {
	gateway *httptest.Server
}

func newStack(t *testing.T, analyzeURL string) *testStack {
	t.Helper()

	repository, err := files.NewLocalRepository(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalRepository: %v", err)
	}
	storeServer := httptest.NewServer(files.NewServer(files.NewService(repository, 1<<20), repository).Handler())
	t.Cleanup(storeServer.Close)

	if analyzeURL == "" {
		analyzer := builds.NewAnalyzer(
			clients.NewStore(storeServer.URL, 2*time.Second),
			builds.NewMemoryReports(),
			builds.DefaultRules(),
			1<<20,
		)
		analyzeServer := httptest.NewServer(builds.NewServer(analyzer).Handler())
		t.Cleanup(analyzeServer.Close)
		analyzeURL = analyzeServer.URL
	}

	service := gateway.NewService(
		clients.NewStore(storeServer.URL, 2*time.Second),
		clients.NewAnalyze(analyzeURL, 2*time.Second),
		gateway.NewMemorySubmissions(),
		1<<20,
	)
	gatewayServer := httptest.NewServer(gateway.NewServer(service).Handler())
	t.Cleanup(gatewayServer.Close)
	return &testStack{gateway: gatewayServer}
}

func TestEndToEndSubmission(t *testing.T) {
	stack := newStack(t, "")
	body, contentType := submitForm(t, "ivanov", "hw-1", "main.go", []byte("package main\n\nfunc main() {}\n"))

	response, err := http.Post(stack.gateway.URL+"/api/submissions", contentType, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		data, _ := io.ReadAll(response.Body)
		t.Fatalf("статус = %d, тело %s", response.StatusCode, data)
	}

	var payload struct {
		Submission model.Submission  `json:"submission"`
		Report     model.BuildReport `json:"report"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("разобрать ответ: %v", err)
	}
	if payload.Report.Status != model.BuildPassed {
		t.Errorf("статус отчёта = %q, проверки: %+v", payload.Report.Status, payload.Report.Checks)
	}
	if len(payload.Report.Checks) != 4 {
		t.Errorf("проверок %d, ожидалось 4", len(payload.Report.Checks))
	}

	submissionResponse, err := http.Get(stack.gateway.URL + "/api/submissions/" + payload.Submission.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer submissionResponse.Body.Close()
	if submissionResponse.StatusCode != http.StatusOK {
		t.Errorf("статус чтения сдачи = %d", submissionResponse.StatusCode)
	}

	fileResponse, err := http.Get(stack.gateway.URL + "/api/files/" + payload.Submission.Artifact.ID)
	if err != nil {
		t.Fatalf("Get file: %v", err)
	}
	defer fileResponse.Body.Close()
	data, _ := io.ReadAll(fileResponse.Body)
	if string(data) != "package main\n\nfunc main() {}\n" {
		t.Errorf("скачанный файл = %q", data)
	}
}

func TestSubmissionWhenAnalysisDown(t *testing.T) {
	analyzeServer := httptest.NewServer(http.NotFoundHandler())
	analyzeURL := analyzeServer.URL
	analyzeServer.Close()

	stack := newStack(t, analyzeURL)
	body, contentType := submitForm(t, "ivanov", "hw-1", "main.go", []byte("package main\n"))

	response, err := http.Post(stack.gateway.URL+"/api/submissions", contentType, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadGateway {
		t.Fatalf("статус = %d, ожидался 502", response.StatusCode)
	}

	var payload struct {
		Error      string           `json:"error"`
		Submission model.Submission `json:"submission"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("разобрать ответ: %v", err)
	}
	if payload.Error == "" {
		t.Error("нет текста ошибки")
	}
	if payload.Submission.ID == "" {
		t.Error("нет номера сохранённой сдачи")
	}
	if payload.Submission.Status != model.SubmissionAnalysisFailed {
		t.Errorf("статус сдачи = %q", payload.Submission.Status)
	}
}

func TestSubmissionWithUnknownReport(t *testing.T) {
	stack := newStack(t, "")

	response, err := http.Get(stack.gateway.URL + "/api/reports/0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("статус = %d, ожидался 404", response.StatusCode)
	}
}

func TestGatewayHealth(t *testing.T) {
	stack := newStack(t, "")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, stack.gateway.URL+"/healthz", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Errorf("статус = %d, ожидался 200", response.StatusCode)
	}
}

// submitStatus отправляет сдачу и возвращает код ответа.
func submitStatus(t *testing.T, stack *testStack, student, assignment, name string, content []byte) int {
	t.Helper()
	body, contentType := submitForm(t, student, assignment, name, content)
	response, err := http.Post(stack.gateway.URL+"/api/submissions", contentType, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()
	return response.StatusCode
}

func TestEndToEndAssignmentReports(t *testing.T) {
	stack := newStack(t, "")

	if status := submitStatus(t, stack, "ivanov", "hw-1", "main.go", []byte("package main\n\nfunc main() {}\n")); status != http.StatusCreated {
		t.Fatalf("первая сдача: статус %d", status)
	}
	if status := submitStatus(t, stack, "petrov", "hw-1", "README.md", []byte("# работа\n")); status != http.StatusCreated {
		t.Fatalf("вторая сдача: статус %d", status)
	}

	response, err := http.Get(stack.gateway.URL + "/api/assignments/hw-1/reports")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200", response.StatusCode)
	}

	var summary struct {
		AssignmentID string              `json:"assignment_id"`
		Total        int                 `json:"total"`
		Passed       int                 `json:"passed"`
		Failed       int                 `json:"failed"`
		Reports      []model.BuildReport `json:"reports"`
	}
	if err := json.NewDecoder(response.Body).Decode(&summary); err != nil {
		t.Fatalf("разобрать сводку: %v", err)
	}
	if summary.AssignmentID != "hw-1" {
		t.Errorf("assignment_id = %q", summary.AssignmentID)
	}
	if summary.Total != 2 || summary.Passed != 1 || summary.Failed != 1 {
		t.Errorf("сводка = %+v, ожидалось total=2 passed=1 failed=1", summary)
	}
	if len(summary.Reports) != 2 {
		t.Errorf("отчётов %d, ожидалось 2", len(summary.Reports))
	}

	empty, err := http.Get(stack.gateway.URL + "/api/assignments/hw-99/reports")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer empty.Body.Close()

	var payload map[string]json.RawMessage
	if err := json.NewDecoder(empty.Body).Decode(&payload); err != nil {
		t.Fatalf("разобрать пустую сводку: %v", err)
	}
	if string(payload["reports"]) != "[]" {
		t.Errorf("reports = %s, ожидался пустой массив", payload["reports"])
	}
	if string(payload["total"]) != "0" {
		t.Errorf("total = %s, ожидался 0", payload["total"])
	}
}
