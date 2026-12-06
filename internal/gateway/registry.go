package gateway

import (
	"sync"

	"github.com/Polsky75/vyshbuild/internal/model"
)

// MemorySubmissions хранит сдачи в памяти процесса.
//
// Интерфейс Registry оставляет место для базы данных: шлюз её не заметит.
type MemorySubmissions struct {
	mu    sync.RWMutex
	byID  map[string]model.Submission
	order []string
}

// NewMemorySubmissions создаёт пустое хранилище сдач.
func NewMemorySubmissions() *MemorySubmissions {
	return &MemorySubmissions{byID: make(map[string]model.Submission)}
}

// Save сохраняет сдачу.
func (m *MemorySubmissions) Save(submission model.Submission) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.byID[submission.ID]; !exists {
		m.order = append(m.order, submission.ID)
	}
	m.byID[submission.ID] = submission
	return nil
}

// Get возвращает сдачу по номеру.
func (m *MemorySubmissions) Get(id string) (model.Submission, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	submission, ok := m.byID[id]
	return submission, ok
}
