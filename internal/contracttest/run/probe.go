package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func probeCurrentFormat(ctx context.Context, cli string, removeWorkspace func(string) error) (format int64, err error) {
	tmp, err := makeWorkspace()
	if err != nil {
		return 0, errors.New("cannot create probe workspace")
	}
	defer func() {
		if removeWorkspace(tmp) != nil {
			err = errors.Join(err, errors.New("cannot remove probe workspace"))
		}
	}()
	workspace, err := os.OpenRoot(tmp)
	if err != nil {
		return 0, errors.New("cannot open probe workspace")
	}
	defer workspace.Close()

	root := filepath.Join(tmp, "root")
	x := &executor{tmp: tmp, workspace: workspace, cli: cli}
	x.vars.seed(map[string]match.Value{"root": {V: root}})
	result, err := x.runCLI(ctx, &model.CLIStep{
		Actor: "operator",
		Argv: []string{"agent-bus", "controller", "configure", "--root", root,
			"--hat", "format-probe", "--origin", "https://bus.example.test:8443",
			"--listen", "localhost:1", "--json"},
	}, "")
	if err != nil {
		return 0, err
	}
	if result.Exit != 0 {
		return 0, fmt.Errorf("controller configure exited %d", result.Exit)
	}
	err = x.withStore(ctx, false, func(store storeHandle) error {
		records, err := store.scan("storage", "meta")
		if err != nil {
			return err
		}
		if len(records) != 1 || len(records[0].key) != 1 || records[0].key[0] != "meta" {
			return errors.New("expected one storage/meta record with key meta")
		}
		doc, err := match.Decode(records[0].raw)
		if err != nil {
			return errors.New("invalid storage/meta JSON")
		}
		obj, _ := doc.(map[string]any)
		number, _ := obj["format_version"].(json.Number)
		format, err = number.Int64()
		if err != nil {
			return errors.New("storage/meta requires an integer format_version")
		}
		return nil
	})
	return format, err
}
