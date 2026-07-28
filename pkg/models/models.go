package models

import "time"

type ExecutionID string

type CapabilityID string

type PluginID string

type TaskID string

type Status int

const (
	StatusPending Status = iota
	StatusRunning
	StatusCompleted
	StatusFailed
	StatusRolledBack
)

func (s Status) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusRunning:
		return "running"
	case StatusCompleted:
		return "completed"
	case StatusFailed:
		return "failed"
	case StatusRolledBack:
		return "rolled_back"
	default:
		return "unknown"
	}
}

type Execution struct {
	ID           ExecutionID
	Capability   CapabilityID
	Status       Status
	StartTime    time.Time
	EndTime      time.Time
	AffectedFiles []string
	Error        error
}

type Task struct {
	ID          TaskID
	Capability  CapabilityID
	Status      Status
	Dependencies []TaskID
}

type TaskGraph struct {
	Tasks []Task
}
