package task

import (
	"time"

	"github.com/kironono/ccpilot/internal/claude"
	"github.com/kironono/ccpilot/internal/github"
)

type Status int

const (
	Pending    Status = iota
	Preparing
	Running
	Committing
	CreatingPR
	Completed
	Failed
	Skipped // PR作成済みのためスキップ
)

func (s Status) String() string {
	switch s {
	case Pending:
		return "Pending"
	case Preparing:
		return "Preparing"
	case Running:
		return "Running"
	case Committing:
		return "Committing"
	case CreatingPR:
		return "CreatingPR"
	case Completed:
		return "Completed"
	case Failed:
		return "Failed"
	case Skipped:
		return "Skipped"
	default:
		return "Unknown"
	}
}

func (s Status) Short() string {
	switch s {
	case Pending:
		return "P"
	case Preparing:
		return "C"
	case Running:
		return "R"
	case Committing:
		return "M"
	case CreatingPR:
		return "PR"
	case Completed:
		return "OK"
	case Failed:
		return "!"
	case Skipped:
		return "S"
	default:
		return "?"
	}
}

type Task struct {
	Issue       github.Issue
	Status      Status
	Branch      string
	WorkDir     string
	Log         []claude.LogLine
	Error       error
	PRURL       string
	StartedAt   time.Time
	CompletedAt time.Time
}

func NewTask(issue github.Issue) *Task {
	return &Task{
		Issue:  issue,
		Status: Pending,
	}
}
