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

const format2Selector = "format_2"

func (x *executor) selectCLI(selector string) (string, error) {
	switch selector {
	case "":
		return x.cli, nil
	case format2Selector:
		if x.format2 != nil {
			return x.format2()
		}
		return "", errors.New("format_2 requires a secondary executable")
	default:
		return "", errors.New("invalid secondary executable selector")
	}
}

func probeFormat2(ctx context.Context, cli string) (string, error) {
	if cli == "" {
		return "", errors.New("format_2 requires a secondary executable")
	}
	path, err := filepath.Abs(cli)
	if err != nil {
		return "", errors.New("cannot resolve format_2 executable path")
	}
	observed, err := probeCurrentFormat(ctx, path, os.RemoveAll)
	if err != nil {
		return "", fmt.Errorf("format_2 probe: %w", err)
	}
	if observed != 2 {
		return "", fmt.Errorf("format_2 probe: expected store format 2, observed %d", observed)
	}
	return path, nil
}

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
