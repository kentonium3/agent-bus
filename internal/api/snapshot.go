package api

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func snapshotOp(store *storage.Store, root string, service *status.Service, logger *platform.Logger) op.Op {
	dest := filepath.Join(root, "snapshots")
	return op.Op{Name: "controller.snapshot", Method: http.MethodPost, Bearers: op.Operator, OK: http.StatusOK,
		Shape:  &contract.Shape{Kind: contract.ObjectKind, Version: true},
		Policy: unkeyedPolicy,
		Outside: func(*op.Call) (contract.Result, error) {
			manifest, err := migrate.SnapshotStore(store, dest)
			if err != nil {
				if info, statErr := os.Lstat(dest); statErr == nil &&
					(!info.IsDir() || errors.Is(platform.CheckOwnerOnly(dest), os.ErrPermission)) {
					return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"role": "snapshot_directory"})
				}
				return contract.Result{}, contract.Refuse(contract.CodeInternalError)
			}
			service.Count("snapshots.taken", 1)
			logger.Log("info", "api", "snapshot", platform.Fields{Generation: int64(manifest.Generation)})
			name := fmt.Sprintf("store-f%d-g%d-%.12s.db", manifest.FormatVersion, manifest.Generation, manifest.SHA256)
			return contract.Result{Code: contract.CodeOK, Data: map[string]any{"snapshot": name, "manifest": manifest}}, nil
		}}
}
