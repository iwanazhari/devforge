package apply

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/devforge/devforge/internal/core"
	"github.com/devforge/devforge/pkg/models"
)

type Applier struct {
	snapshotDir string
	historyDir  string
}

func NewApplier(snapshotDir, historyDir string) *Applier {
	return &Applier{
		snapshotDir: snapshotDir,
		historyDir:  historyDir,
	}
}

func (a *Applier) Apply(ctx context.Context, diff *core.UnifiedDiff, approval *core.Approval) (*core.ApplyResult, error) {
	if approval.Status != core.ApprovalStatusApproved {
		return &core.ApplyResult{
			Success: false,
			Error:   fmt.Errorf("approval not granted"),
		}, nil
	}

	snapshot, err := a.createSnapshot(diff)
	if err != nil {
		return &core.ApplyResult{
			Success: false,
			Error:   fmt.Errorf("failed to create snapshot: %w", err),
		}, nil
	}

	if err := a.applyChanges(diff); err != nil {
		if rollbackErr := a.rollback(snapshot); rollbackErr != nil {
			return &core.ApplyResult{
				Success:  false,
				Snapshot: snapshot,
				Error:    fmt.Errorf("apply failed and rollback also failed: %v, %v", err, rollbackErr),
			}, nil
		}

		return &core.ApplyResult{
			Success:  false,
			Snapshot: snapshot,
			Error:    fmt.Errorf("apply failed, rolled back: %w", err),
		}, nil
	}

	history := &core.HistoryRecord{
		ID:            fmt.Sprintf("hist-%d", time.Now().UnixNano()),
		Timestamp:     time.Now(),
		AffectedFiles: a.getAffectedFiles(diff),
		Status:        models.StatusCompleted,
	}

	return &core.ApplyResult{
		Success:  true,
		Snapshot: snapshot,
		History:  history,
	}, nil
}

func (a *Applier) createSnapshot(diff *core.UnifiedDiff) (*core.Snapshot, error) {
	snapshot := &core.Snapshot{
		ID:        fmt.Sprintf("snap-%d", time.Now().UnixNano()),
		Files:     make([]core.SnapshotFile, 0),
		CreatedAt: time.Now(),
	}

	for _, fileDiff := range diff.Files {
		if fileDiff.Op == core.DiffOpAdd {
			continue
		}

		content, err := os.ReadFile(fileDiff.Path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("failed to read file %s: %w", fileDiff.Path, err)
		}

		snapshotFile := core.SnapshotFile{
			Path:    fileDiff.Path,
			Content: content,
		}
		snapshot.Files = append(snapshot.Files, snapshotFile)
	}

	return snapshot, nil
}

func (a *Applier) applyChanges(diff *core.UnifiedDiff) error {
	for _, fileDiff := range diff.Files {
		switch fileDiff.Op {
		case core.DiffOpAdd:
			if err := a.addFile(fileDiff); err != nil {
				return err
			}
		case core.DiffOpModify:
			if err := a.modifyFile(fileDiff); err != nil {
				return err
			}
		case core.DiffOpDelete:
			if err := a.deleteFile(fileDiff); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *Applier) addFile(fileDiff core.FileDiff) error {
	dir := filepath.Dir(fileDiff.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	return os.WriteFile(fileDiff.Path, []byte(fileDiff.Content), 0644)
}

func (a *Applier) modifyFile(fileDiff core.FileDiff) error {
	return os.WriteFile(fileDiff.Path, []byte(fileDiff.Content), 0644)
}

func (a *Applier) deleteFile(fileDiff core.FileDiff) error {
	return os.Remove(fileDiff.Path)
}

func (a *Applier) rollback(snapshot *core.Snapshot) error {
	for _, file := range snapshot.Files {
		if err := os.WriteFile(file.Path, file.Content, 0644); err != nil {
			return fmt.Errorf("failed to restore file %s: %w", file.Path, err)
		}
	}
	return nil
}

func (a *Applier) getAffectedFiles(diff *core.UnifiedDiff) []string {
	files := make([]string, 0)
	for _, fileDiff := range diff.Files {
		files = append(files, fileDiff.Path)
	}
	return files
}
