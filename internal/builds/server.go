package builds

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Polsky75/vyshbuild/internal/httpx"
	"github.com/Polsky75/vyshbuild/internal/model"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

// Server — HTTP-интерфейс сервиса анализа.
type Server struct {
	analyzer *Analyzer
}

// NewServer создаёт HTTP-сервер анализа.
func NewServer(analyzer *Analyzer) *Server {
	return &Server{analyzer: analyzer}
}

// Handler возвращает маршруты сервиса.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /builds", s.handleBuild)
	mux.HandleFunc("GET /builds", s.handleList)
	mux.HandleFunc("GET /builds/{id}", s.handleReport)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	return mux
}

// handleBuild принимает задание на проверку и возвращает отчёт.
func (s *Server) handleBuild(w http.ResponseWriter, r *http.Request) {
	var request model.BuildRequest
	if err := httpx.ReadJSON(r, &request, 1<<20); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	report, err := s.analyzer.Analyze(r.Context(), request)
	switch {
	case errors.Is(err, ErrInvalidRequest):
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, upstream.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "файл сдачи не найден в сервисе хранения")
		return
	case errors.Is(err, upstream.ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "сервис хранения недоступен")
		return
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось выполнить проверку")
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, report)
}

// handleList отдаёт сохранённые отчёты по задаче.
func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	assignmentID := strings.TrimSpace(r.URL.Query().Get("assignment_id"))
	if assignmentID == "" {
		httpx.WriteError(w, http.StatusBadRequest, "укажите assignment_id")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"reports": s.analyzer.Reports(assignmentID),
	})
}

// handleReport отдаёт сохранённый отчёт.
func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	report, err := s.analyzer.Report(r.PathValue("id"))
	if errors.Is(err, ErrReportNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "отчёт не найден")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось прочитать отчёт")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, report)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
