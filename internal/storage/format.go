package storage

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const CurrentFormat = 3

var openRecordShape = &contract.Shape{Kind: contract.ObjectKind, Open: true}

// FormatError identifies an on-disk format that this operation cannot open.
type FormatError struct{ Version any }

func (e *FormatError) Error() string { return e.Unwrap().Error() }

func (e *FormatError) Unwrap() error {
	return contract.Refuse(contract.CodeMigrationRequired).WithData(map[string]any{"from_version": e.Version})
}

func FormatRequired(version any) *FormatError { return &FormatError{Version: version} }

func readFormat(tx EngineTx) (int, error) {
	raw, err := tx.Get("storage", "meta", []byte("meta"))
	if err != nil {
		return 0, corrupt("storage", "meta")
	}
	decoded, refusal := contract.Decode(raw, openRecordShape)
	if refusal != nil {
		return 0, corrupt("storage", "meta")
	}
	value, _ := decoded.(*contract.Object).Get("format_version")
	version, integer := value.(json.Number)
	if !integer || strings.ContainsAny(string(version), "-.eE") {
		return 0, corrupt("storage", "meta")
	}
	number, err := strconv.Atoi(string(version))
	if err != nil {
		return 0, FormatRequired(version)
	}
	return number, nil
}
