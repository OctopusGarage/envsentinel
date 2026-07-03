package model

import "time"

type Status string

const (
	StatusOK      Status = "ok"
	StatusNotice  Status = "notice"
	StatusWarning Status = "warning"
	StatusHigh    Status = "high"
)

type CheckResult struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Status         Status   `json:"status"`
	Summary        string   `json:"summary"`
	Evidence       []string `json:"evidence,omitempty"`
	Recommendation string   `json:"recommendation,omitempty"`
	DurationMS     int64    `json:"duration_ms,omitempty"`
}

type Overall struct {
	Status  Status `json:"status"`
	Score   int    `json:"score"`
	Summary string `json:"summary"`
}

type Report struct {
	Version     string        `json:"version"`
	GeneratedAt time.Time     `json:"generated_at"`
	DurationMS  int64         `json:"duration_ms,omitempty"`
	Overall     Overall       `json:"overall"`
	Checks      []CheckResult `json:"checks"`
}

type CommandRunner func(name string, args ...string) (string, error)

type FileReader func(path string) ([]byte, error)
