package status

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type Snapshot struct {
	Manifest   any
	Name       string // the database basename
	Generation uint64
}

func (s *Service) SnapshotOp() op.Op {
	dest := filepath.Join(s.deps.Root, "snapshots")
	return op.Op{Name: "controller.snapshot", Method: http.MethodPost, Bearers: op.Operator, OK: http.StatusOK,
		Shape: &contract.Shape{Kind: contract.ObjectKind, Version: true},
		Outside: func(*op.Call) (contract.Result, error) {
			snapshot, err := s.deps.Snapshot(dest)
			if err != nil {
				if info, statErr := os.Lstat(dest); statErr == nil &&
					(!info.IsDir() || errors.Is(platform.CheckOwnerOnly(dest), os.ErrPermission)) {
					return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"role": "snapshot_directory"})
				}
				return contract.Result{}, contract.Refuse(contract.CodeInternalError)
			}
			s.Count("snapshots.taken", 1)
			s.deps.Logger.Log("info", "api", "snapshot", platform.Fields{Generation: int64(snapshot.Generation)})
			return contract.Result{Code: contract.CodeOK, Data: map[string]any{"snapshot": snapshot.Name, "manifest": snapshot.Manifest}}, nil
		}}
}
