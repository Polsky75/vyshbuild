package files

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/Polsky75/vyshbuild/internal/httpx"
	"github.com/Polsky75/vyshbuild/internal/model"
)

// Server — HTTP-интерфейс сервиса хранения.
type Server struct {
	service *Service
}

// NewServer создаёт HTTP-сервер хранения.
func NewServer(service *Service) *Server {
	return &Server{service: service}
}

// Handler возвращает маршруты сервиса.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /files", s.handleUpload)
	mux.HandleFunc("GET /files/{id}", s.handleDownload)
	mux.HandleFunc("GET /files/{id}/meta", s.handleMeta)
	mux.HandleFunc("GET /healthz", httpx.Health)
	return mux
}

// handleUpload принимает файл в поле file и сохраняет его.
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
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

	artifact, err := s.service.Save(
		r.Context(),
		header.Filename,
		file,
		header.Header.Get("Content-Type"),
	)
	switch {
	case errors.Is(err, ErrTooLarge):
		httpx.WriteError(w, http.StatusRequestEntityTooLarge, "файл больше разрешённого размера")
		return
	case errors.Is(err, ErrEmptyFile):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "файл пустой")
		return
	case errors.Is(err, ErrStorageFull):
		httpx.WriteError(w, http.StatusInsufficientStorage, "хранилище заполнено")
		return
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось сохранить файл")
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, artifact)
}

// handleDownload отдаёт содержимое артефакта.
func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	artifact, content, ok := s.open(w, r)
	if !ok {
		return
	}
	defer content.Close()

	if artifact.ContentType != "" {
		w.Header().Set("Content-Type", artifact.ContentType)
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", artifact.Name))
	w.Header().Set("X-Artifact-ID", artifact.ID)
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, content); err != nil {
		return
	}
}

// handleMeta отдаёт метаданные артефакта.
func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	artifact, content, ok := s.open(w, r)
	if !ok {
		return
	}
	content.Close()

	httpx.WriteJSON(w, http.StatusOK, artifact)
}

// open находит артефакт и пишет ошибку, если его нет.
func (s *Server) open(w http.ResponseWriter, r *http.Request) (model.Artifact, io.ReadCloser, bool) {
	artifact, content, err := s.service.Open(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "артефакт не найден")
	case err != nil:
		httpx.WriteError(w, http.StatusInternalServerError, "не удалось открыть артефакт")
	default:
		return artifact, content, true
	}
	return model.Artifact{}, nil, false
}
