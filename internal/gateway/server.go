package gateway

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/Polsky75/vyshbuild/internal/card"
	"github.com/Polsky75/vyshbuild/internal/httpx"
	"github.com/Polsky75/vyshbuild/internal/model"
	"github.com/Polsky75/vyshbuild/internal/upstream"
)

// Server — HTTP-шлюз для клиентов.
type Server struct {
	service *Service
}

// NewServer создаёт HTTP-шлюз.
func NewServer(service *Service) *Server {
	return &Server{service: service}
}

// Handler возвращает маршруты шлюза.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/submissions", s.handleSubmit)
	mux.HandleFunc("GET /api/submissions/{id}", s.handleSubmission)
	mux.HandleFunc("GET /api/reports/{id}", s.handleReport)
	mux.HandleFunc("GET /api/reports/{id}/card", s.handleReportCard)
	mux.HandleFunc("GET /api/assignments/{id}/reports", s.handleAssignmentReports)
	mux.HandleFunc("GET /api/files/{id}", s.handleFile)
	mux.HandleFunc("GET /healthz", httpx.Health)
	return mux
}

// handleSubmit принимает сдачу: метаданные и файл.
func (s *Server) handleSubmit(w http.ResponseWriter, r *http.Request) {
	limit := s.service.Limit()
	r.Body = http.MaxBytesReader(w, r.Body, limit+httpx.MultipartOverhead)
	if err := r.ParseMultipartForm(limit + httpx.MultipartOverhead); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.WriteError(w, http.StatusRequestEntityTooLarge, "файл больше разрешённого размера")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, "не удалось разобрать форму: "+err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "поле file обязательно")
		return
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "не удалось прочитать файл")
		return
	}

	submission, report, err := s.service.Submit(
		r.Context(),
		r.FormValue("student"),
		r.FormValue("assignment_id"),
		header.Filename,
		content,
	)
	if err != nil {
		s.writeSubmitError(w, submission, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"submission": submission,
		"report":     report,
	})
}

// writeSubmitError превращает ошибку сценария в понятный ответ.
func (s *Server) writeSubmitError(w http.ResponseWriter, submission model.Submission, err error) {
	switch {
	case errors.Is(err, ErrInvalidRequest):
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrEmptyFile):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "файл пустой")
	case errors.Is(err, ErrTooLarge):
		httpx.WriteError(w, http.StatusRequestEntityTooLarge, "файл больше разрешённого размера")
	case errors.Is(err, upstream.ErrStorageFull):
		httpx.WriteError(w, http.StatusInsufficientStorage, "хранилище заполнено, попробуйте позже")
	case errors.Is(err, upstream.ErrRejected):
		httpx.WriteError(w, http.StatusBadRequest, "сервис хранения отклонил файл: "+err.Error())
	case errors.Is(err, upstream.ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "сервис хранения недоступен, работа не сохранена")
	case errors.Is(err, ErrAnalysisFailed):
		httpx.WriteJSON(w, http.StatusBadGateway, map[string]any{
			"error":      "файл сохранён, но проверка не выполнена",
			"submission": submission,
		})
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "внутренняя ошибка шлюза")
	}
}

// handleSubmission отдаёт сдачу по номеру.
func (s *Server) handleSubmission(w http.ResponseWriter, r *http.Request) {
	submission, err := s.service.Submission(r.PathValue("id"))
	if errors.Is(err, ErrSubmissionNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "сдача не найдена")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось прочитать сдачу")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, submission)
}

// handleReport проксирует запрос отчёта в сервис анализа.
func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	report, err := s.service.Report(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, upstream.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "отчёт не найден")
	case errors.Is(err, upstream.ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "сервис анализа недоступен")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось прочитать отчёт")
	default:
		httpx.WriteJSON(w, http.StatusOK, report)
	}
}

// handleAssignmentReports проксирует запрос отчётов по заданию в сервис анализа.
func (s *Server) handleAssignmentReports(w http.ResponseWriter, r *http.Request) {
	summary, err := s.service.AssignmentReports(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, ErrInvalidRequest):
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, upstream.ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "сервис анализа недоступен")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось собрать сводку")
	default:
		httpx.WriteJSON(w, http.StatusOK, summary)
	}
}

// handleReportCard рисует HTML-карточку отчёта.
func (s *Server) handleReportCard(w http.ResponseWriter, r *http.Request) {
	report, err := s.service.Report(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, upstream.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "отчёт не найден")
		return
	case errors.Is(err, upstream.ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "сервис анализа недоступен")
		return
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось прочитать отчёт")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if err := card.Write(w, report); err != nil {
		return
	}
}

// handleFile проксирует скачивание артефакта.
func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	artifact, content, err := s.service.OpenFile(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, upstream.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "файл не найден")
		return
	case errors.Is(err, upstream.ErrUnavailable):
		httpx.WriteError(w, http.StatusServiceUnavailable, "сервис хранения недоступен")
		return
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось открыть файл")
		return
	}
	defer content.Close()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", artifact.Name))
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, content); err != nil {
		return
	}
}
