// Package model содержит общие структуры сервисов ВышBuild.
package model

import "time"

// Статусы проверки одного правила.
const (
	CheckPassed  = "passed"
	CheckFailed  = "failed"
	CheckWarning = "warning"
)

// Статусы итогового отчёта.
const (
	BuildPassed = "passed"
	BuildFailed = "failed"
)

// Статусы сдачи.
const (
	SubmissionAccepted       = "accepted"
	SubmissionAnalysisFailed = "analysis_failed"
)

// Artifact — сохранённый файл сдачи.
type Artifact struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Size        int64     `json:"size"`
	SHA256      string    `json:"sha256"`
	ContentType string    `json:"content_type,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// Check — результат одного правила проверки.
type Check struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Details string `json:"details"`
}

// BuildReport — результат проверки сдачи на собираемость.
type BuildReport struct {
	ID           string    `json:"id"`
	SubmissionID string    `json:"submission_id"`
	AssignmentID string    `json:"assignment_id"`
	Student      string    `json:"student"`
	Status       string    `json:"status"`
	Score        float64   `json:"score"`
	Checks       []Check   `json:"checks"`
	Artifact     Artifact  `json:"artifact"`
	CreatedAt    time.Time `json:"created_at"`
}

// Submission — факт сдачи работы.
type Submission struct {
	ID           string    `json:"id"`
	Student      string    `json:"student"`
	AssignmentID string    `json:"assignment_id"`
	Artifact     Artifact  `json:"artifact"`
	ReportID     string    `json:"report_id,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// BuildRequest — задание на проверку для сервиса анализа.
type BuildRequest struct {
	SubmissionID string `json:"submission_id"`
	AssignmentID string `json:"assignment_id"`
	Student      string `json:"student"`
	FileID       string `json:"file_id"`
}
