package cli

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/docs/design/slice-1-contracts"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

const contractDir = "../../docs/design/slice-1-contracts"

func TestShapesDrift(t *testing.T) {
	disk := os.DirFS(contractDir)
	const pattern = "schemas/cli/*.response.schema.json"
	paths, err := fs.Glob(slice1contracts.FS, pattern)
	if err != nil || len(paths) == 0 {
		t.Fatalf("finding CLI schemas: %v, %v", paths, err)
	}
	diskPaths, err := fs.Glob(disk, pattern)
	if err != nil || !slices.Equal(paths, diskPaths) {
		t.Fatalf("CLI schema files differ from the embedded set (%v)", err)
	}
	paths = append(paths, "schemas/common.schema.json", "schemas/events/alert.schema.json",
		"schemas/http/health.live.response.schema.json", "schemas/http/health.ready.response.schema.json",
		"schemas/http/observation.report.response.schema.json")
	for _, path := range paths {
		source, err := fs.ReadFile(disk, path)
		if err != nil {
			t.Fatal(err)
		}
		embedded, err := slice1contracts.FS.ReadFile(path)
		if err != nil || !bytes.Equal(source, embedded) {
			t.Errorf("%s differs from embedded schema (%v)", path, err)
		}
	}
}

func TestShapesVectors(t *testing.T) {
	pkg, findings := load.Load(contractDir)
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	for _, suite := range pkg.Suites {
		if !strings.HasPrefix(suite.File, "vectors/cli") {
			continue
		}
		for _, vector := range suite.Vectors {
			for _, step := range vector.Steps {
				if step.CLI == nil || step.Expect == nil || len(step.Expect.Body) == 0 {
					continue
				}
				var reply decodedReply
				if err := json.Unmarshal(step.Expect.Body, &reply); err != nil {
					t.Fatalf("%s/%s: %v", vector.ID, step.Label, err)
				}
				if reply.Status == "ok" && !validVectorResult(reply, step.CLI.Argv) {
					t.Errorf("%s/%s: invalid %s result", vector.ID, step.Label, reply.Operation)
				}
			}
		}
	}
}

func validVectorResult(reply decodedReply, argv []string) bool {
	cmd, known := commandFor(reply.Operation)
	if !slices.Contains(argv, "--discard") && (!known || cmd.method != "") {
		return validResult(reply.Operation, reply.Data)
	}
	// Local commands and discard results never enter the bus reply decoder.
	for _, shape := range resultDefs.forms(readResultSchema("cli", reply.Operation), true) {
		if _, invalid := contract.Decode(reply.Data, shape); invalid == nil {
			return true
		}
	}
	return false
}
