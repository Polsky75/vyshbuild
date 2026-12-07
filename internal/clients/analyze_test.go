package clients_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Polsky75/vyshbuild/internal/clients"
	"github.com/Polsky75/vyshbuild/internal/model"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

// newAnalyzeClient поднимает фейковый сервис анализа.
func newAnalyzeClient(t *testing.T, handler http.HandlerFunc) *clients.Analyze {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return clients.NewAnalyze(server.URL, 2*time.Second)
}

func TestReportsByAssignmentDecodesList(t *testing.T) {
	var query string
	client := newAnalyzeClient(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.Query().Get("assignment_id")
		if r.Method != http.MethodGet {
			t.Errorf("метод = %s, ожидался GET", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"reports": []model.BuildReport{
				{ID: "r1", AssignmentID: "hw-1", Student: "ivanov", Status: model.BuildPassed},
				{ID: "r2", AssignmentID: "hw-1", Student: "petrov", Status: model.BuildFailed},
			},
		})
	})

	reports, err := client.ReportsByAssignment(context.Background(), "hw-1/2 ")
	if err != nil {
		t.Fatalf("ReportsByAssignment: %v", err)
	}
	if query != "hw-1/2 " {
		t.Errorf("assignment_id = %q, ожидался %q", query, "hw-1/2 ")
	}
	if len(reports) != 2 {
		t.Fatalf("отчётов %d, ожидалось 2", len(reports))
	}
	if reports[1].Status != model.BuildFailed {
		t.Errorf("статус второго отчёта = %q", reports[1].Status)
	}
}

func TestReportsByAssignmentUnavailable(t *testing.T) {
	client := newAnalyzeClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "сервис спит", http.StatusServiceUnavailable)
	})

	_, err := client.ReportsByAssignment(context.Background(), "hw-1")
	if !errors.Is(err, upstream.ErrUnavailable) {
		t.Errorf("ошибка = %v, ожидался upstream.ErrUnavailable", err)
	}
}

func TestReportsByAssignmentNotFound(t *testing.T) {
	client := newAnalyzeClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "нет такого", http.StatusNotFound)
	})

	_, err := client.ReportsByAssignment(context.Background(), "hw-1")
	if !errors.Is(err, upstream.ErrNotFound) {
		t.Errorf("ошибка = %v, ожидался upstream.ErrNotFound", err)
	}
}

func TestReportsByAssignmentRejectsBrokenJSON(t *testing.T) {
	client := newAnalyzeClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("не JSON"))
	})

	_, err := client.ReportsByAssignment(context.Background(), "hw-1")
	if !errors.Is(err, upstream.ErrUnavailable) {
		t.Errorf("ошибка = %v, ожидался upstream.ErrUnavailable", err)
	}
}
