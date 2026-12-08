package gateway_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Polsky75/vyshbuild/internal/gateway"
	"github.com/Polsky75/vyshbuild/internal/model"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

// newGatewayServer поднимает шлюз с фейковым сервисом анализа.
func newGatewayServer(t *testing.T, builder *fakeBuilder) *httptest.Server {
	t.Helper()
	service := newService(&fakeStore{}, builder)
	server := httptest.NewServer(gateway.NewServer(service).Handler())
	t.Cleanup(server.Close)
	return server
}

func TestAssignmentReportsEndpoint(t *testing.T) {
	server := newGatewayServer(t, &fakeBuilder{assignment: []model.BuildReport{
		{ID: "r1", AssignmentID: "hw-1", Student: "ivanov", Status: model.BuildPassed},
		{ID: "r2", AssignmentID: "hw-1", Student: "petrov", Status: model.BuildFailed},
	}})

	response, err := http.Get(server.URL + "/api/assignments/hw-1/reports")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200", response.StatusCode)
	}

	var summary gateway.AssignmentSummary
	if err := json.NewDecoder(response.Body).Decode(&summary); err != nil {
		t.Fatalf("разобрать сводку: %v", err)
	}
	if summary.AssignmentID != "hw-1" {
		t.Errorf("assignment_id = %q", summary.AssignmentID)
	}
	if summary.Total != 2 || summary.Passed != 1 || summary.Failed != 1 {
		t.Errorf("сводка = %+v, ожидалось total=2 passed=1 failed=1", summary)
	}
}

func TestAssignmentReportsEndpointEmptyAssignment(t *testing.T) {
	server := newGatewayServer(t, &fakeBuilder{assignment: []model.BuildReport{}})

	response, err := http.Get(server.URL + "/api/assignments/hw-99/reports")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200", response.StatusCode)
	}

	var payload map[string]json.RawMessage
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("разобрать ответ: %v", err)
	}
	if string(payload["reports"]) != "[]" {
		t.Errorf("reports = %s, ожидался пустой массив", payload["reports"])
	}
}

func TestAssignmentReportsEndpointWhenAnalysisDown(t *testing.T) {
	server := newGatewayServer(t, &fakeBuilder{err: upstream.ErrUnavailable})

	response, err := http.Get(server.URL + "/api/assignments/hw-1/reports")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("статус = %d, ожидался 503", response.StatusCode)
	}

	var payload struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("разобрать ошибку: %v", err)
	}
	if !strings.Contains(payload.Error, "недоступен") {
		t.Errorf("текст ошибки = %q", payload.Error)
	}
}

func TestReportCardEndpoint(t *testing.T) {
	builder := &fakeBuilder{report: model.BuildReport{
		ID:      "r1",
		Student: "Иван Иванов",
		Status:  model.BuildPassed,
		Score:   1,
		Checks: []model.Check{
			{Name: "entry-point", Status: model.CheckPassed, Details: "точка входа в main.go"},
		},
	}}
	server := newGatewayServer(t, builder)

	response, err := http.Get(server.URL + "/api/reports/r1/card")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200", response.StatusCode)
	}
	if contentType := response.Header.Get("Content-Type"); !strings.Contains(contentType, "text/html") {
		t.Errorf("Content-Type = %q, ожидался text/html", contentType)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("прочитать тело: %v", err)
	}
	for _, want := range []string{"Иван Иванов", "Собран", "entry-point"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("на карточке нет %q", want)
		}
	}
}

func TestReportCardWhenAnalysisDown(t *testing.T) {
	server := newGatewayServer(t, &fakeBuilder{err: upstream.ErrUnavailable})

	response, err := http.Get(server.URL + "/api/reports/r1/card")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("статус = %d, ожидался 503", response.StatusCode)
	}
}

func TestSubmitTooLargeFileReturns413(t *testing.T) {
	server := newGatewayServer(t, &fakeBuilder{})

	body, contentType := submitForm(t, "ivanov", "hw-1", "big.bin", make([]byte, 3<<20))
	response, err := http.Post(server.URL+"/api/submissions", contentType, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("статус = %d, ожидался 413", response.StatusCode)
	}
}

func TestSubmitWhenStorageFull(t *testing.T) {
	service := newService(&fakeStore{err: upstream.ErrStorageFull}, &fakeBuilder{})
	server := httptest.NewServer(gateway.NewServer(service).Handler())
	t.Cleanup(server.Close)

	body, contentType := submitForm(t, "ivanov", "hw-1", "main.go", []byte("package main\n"))
	response, err := http.Post(server.URL+"/api/submissions", contentType, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusInsufficientStorage {
		t.Errorf("статус = %d, ожидался 507", response.StatusCode)
	}

	var payload struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("разобрать ответ: %v", err)
	}
	if !strings.Contains(payload.Error, "хранилище") {
		t.Errorf("текст ошибки = %q", payload.Error)
	}
}
