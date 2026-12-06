package builds_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
