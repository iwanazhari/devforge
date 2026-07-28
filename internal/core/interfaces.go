package core

import (
	"context"
	"time"
	
	"github.com/devforge/devforge/pkg/models"
)

type Parser interface {
	Parse(ctx context.Context, filePath string) (*IR, error)
}

type IR struct {
	FilePath string
	Content  interface{}
	Metadata map[string]interface{}
}

type Planner interface {
	Plan(ctx context.Context, capability models.CapabilityID, params map[string]interface{}) (*models.TaskGraph, error)
}

type Generator interface {
	Generate(ctx context.Context, taskGraph *models.TaskGraph) (*UnifiedDiff, error)
}

type UnifiedDiff struct {
	Files []FileDiff
}

type FileDiff struct {
	Path    string
	OldPath string
	Content string
	Op      DiffOp
}

type DiffOp int

const (
	DiffOpAdd DiffOp = iota
	DiffOpModify
	DiffOpDelete
)

type Analyzer interface {
	Analyze(ctx context.Context, diff *UnifiedDiff) (*AnalysisResult, error)
}

type AnalysisResult struct {
	Valid   bool
	Errors  []string
	Warnings []string
}

type Applier interface {
	Apply(ctx context.Context, diff *UnifiedDiff, approval *Approval) (*ApplyResult, error)
}

type Approval struct {
	Status  ApprovalStatus
	Message string
}

type ApprovalStatus int

const (
	ApprovalStatusPending ApprovalStatus = iota
	ApprovalStatusApproved
	ApprovalStatusRejected
)

type ApplyResult struct {
	Success   bool
	Snapshot  *Snapshot
	History   *HistoryRecord
	Error     error
}

type Snapshot struct {
	ID        string
	Files     []SnapshotFile
	CreatedAt time.Time
}

type SnapshotFile struct {
	Path     string
	Content  []byte
	Checksum string
}

type HistoryRecord struct {
	ID            string
	ExecutionID   models.ExecutionID
	Capability    models.CapabilityID
	Timestamp     time.Time
	AffectedFiles []string
	Status        models.Status
}
