package builds_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Polsky75/vyshbuild/internal/builds"
	"github.com/Polsky75/vyshbuild/internal/model"
)

func TestBuildEndpoint(t *testing.T) {
	analyzer := newAnalyzer(stubSource{
		artifact: model.Artifact{Name: "main.go"},
		content:  []byte("package main\n\nfunc main() {}\n"),
	})
	server := httptest.NewServer(builds.NewServer(analyzer).Handler())
	t.Cleanup(server.Close)

	body := `{"submission_id":"sub-1","assignment_id":"hw-1","student":"ivanov","file_id":"file-1"}`
	response, err := http.Post(server.URL+"/builds", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("статус = %d, ожидался 201", response.StatusCode)
	}

	var report model.BuildReport
	if err := json.NewDecoder(response.Body).Decode(&report); err != nil {
		t.Fatalf("разобрать отчёт: %v", err)
	}
	if report.Status != model.BuildPassed {
		t.Errorf("статус отчёта = %q", report.Status)
	}

	saved, err := http.Get(server.URL + "/builds/" + report.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer saved.Body.Close()
	if saved.StatusCode != http.StatusOK {
		t.Errorf("статус чтения отчёта = %d", saved.StatusCode)
	}
}

func TestBuildEndpointRejectsBadRequest(t *testing.T) {
	analyzer := newAnalyzer(stubSource{})
	server := httptest.NewServer(builds.NewServer(analyzer).Handler())
	t.Cleanup(server.Close)

	response, err := http.Post(server.URL+"/builds", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("статус = %d, ожидался 400", response.StatusCode)
	}
}

func TestBuildEndpointReportsUnknownReport(t *testing.T) {
	analyzer := newAnalyzer(stubSource{})
	server := httptest.NewServer(builds.NewServer(analyzer).Handler())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/builds/0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("статус = %d, ожидался 404", response.StatusCode)
	}
}

func TestListEndpointReturnsReports(t *testing.T) {
	analyzer := newAnalyzer(stubSource{
		artifact: model.Artifact{Name: "main.go"},
		content:  []byte("package main\n\nfunc main() {}\n"),
	})
	requests := []model.BuildRequest{
		{SubmissionID: "s1", AssignmentID: "hw-1", Student: "ivanov", FileID: "f1"},
		{SubmissionID: "s2", AssignmentID: "hw-2", Student: "petrov", FileID: "f2"},
		{SubmissionID: "s3", AssignmentID: "hw-1", Student: "sidorov", FileID: "f3"},
	}
	for _, request := range requests {
		if _, err := analyzer.Analyze(context.Background(), request); err != nil {
			t.Fatalf("Analyze: %v", err)
		}
	}

	server := httptest.NewServer(builds.NewServer(analyzer).Handler())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/builds?assignment_id=hw-1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200", response.StatusCode)
	}

	var payload struct {
		Reports []model.BuildReport `json:"reports"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("разобрать ответ: %v", err)
	}
	if len(payload.Reports) != 2 {
		t.Fatalf("отчётов %d, ожидалось 2", len(payload.Reports))
	}
	if payload.Reports[0].Student != "ivanov" || payload.Reports[1].Student != "sidorov" {
		t.Errorf("порядок студентов = %q, %q", payload.Reports[0].Student, payload.Reports[1].Student)
	}
}

func TestListEndpointRequiresAssignment(t *testing.T) {
	analyzer := newAnalyzer(stubSource{})
	server := httptest.NewServer(builds.NewServer(analyzer).Handler())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/builds")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Errorf("статус = %d, ожидался 400", response.StatusCode)
	}
}

func TestListEndpointEmptyAssignment(t *testing.T) {
	analyzer := newAnalyzer(stubSource{})
	server := httptest.NewServer(builds.NewServer(analyzer).Handler())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/builds?assignment_id=hw-99")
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

func TestListEndpointTrimsAssignment(t *testing.T) {
	analyzer := newAnalyzer(stubSource{
		artifact: model.Artifact{Name: "main.go"},
		content:  []byte("package main\n\nfunc main() {}\n"),
	})
	if _, err := analyzer.Analyze(context.Background(), model.BuildRequest{
		SubmissionID: "s1", AssignmentID: "hw-1", Student: "ivanov", FileID: "f1",
	}); err != nil {
		t.Fatalf("Analyze: %v", err)
	}

	server := httptest.NewServer(builds.NewServer(analyzer).Handler())
	t.Cleanup(server.Close)

	query := url.QueryEscape(" hw-1 ")
	response, err := http.Get(server.URL + "/builds?assignment_id=" + query)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	defer response.Body.Close()

	var payload struct {
		Reports []model.BuildReport `json:"reports"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("разобрать ответ: %v", err)
	}
	if len(payload.Reports) != 1 {
		t.Errorf("отчётов %d, ожидался 1", len(payload.Reports))
	}
}
