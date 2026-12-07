package gateway_test

import (
	"encoding/json"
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
