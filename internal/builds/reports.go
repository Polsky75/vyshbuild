package builds

import (
	"sync"

	"github.com/Polsky75/vyshbuild/internal/model"
)

// MemoryReports хранит отчёты в памяти процесса.
//
// Интерфейс ReportRepository оставляет место для базы данных.
type MemoryReports struct {
	mu    sync.RWMutex
	byID  map[string]model.BuildReport
	order []string
}

// NewMemoryReports создаёт пустое хранилище отчётов.
func NewMemoryReports() *MemoryReports {
	return &MemoryReports{byID: make(map[string]model.BuildReport)}
}

// Save сохраняет отчёт.
func (m *MemoryReports) Save(report model.BuildReport) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.byID[report.ID]; !exists {
		m.order = append(m.order, report.ID)
	}
	m.byID[report.ID] = report
	return nil
}

// Get возвращает отчёт по номеру.
func (m *MemoryReports) Get(id string) (model.BuildReport, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	report, ok := m.byID[id]
	return report, ok
}

// ListByAssignment возвращает отчёты по соответствующему заданию.
func (m *MemoryReports) ListByAssignment(assignmentID string) []model.BuildReport {
	m.mu.RLock()
	defer m.mu.RUnlock()

	reports := make([]model.BuildReport, 0)
	for _, id := range m.order {
		report, ok := m.byID[id]
		if ok && report.AssignmentID == assignmentID {
			reports = append(reports, report)
		}
	}
	return reports
}
