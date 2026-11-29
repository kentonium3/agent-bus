package hygiene

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestScanRange(t *testing.T) {
	gitFixture(t)
	address := "10.20." + "30.40"
	token := "ghp_" + strings.Repeat("aZ7", 10)
	privateName := "sample" + "-tailnet"
	const reportedFile = "diff space.txt"
	const allowedFile = "allowed space.txt"
	const quotedFile = "quoted\tfile.txt"
	writeFixture(t, ".hygiene-allow", "allowed?space.txt ipv4\nquoted?file.txt ipv4\nmessage ipv4\n")
	writeFixture(t, "patterns.txt", privateName+"\n")

	base := gitCommit(t, "", "Excluded base "+token+"\n", map[string]string{
		reportedFile: address + "\nunchanged " + token + "\n",
	})
	first := gitCommit(t, base, "Subject\n\n+++ message body "+address+"\n", map[string]string{
		reportedFile: "clean\nunchanged " + token + "\n" + token + "\n",
		allowedFile:  address + "\n",
		quotedFile:   privateName + "\n" + address + "\n",
	})
	head := gitCommit(t, first, "Reference #123\n", map[string]string{
		reportedFile: "clean\nunchanged " + token + "\n",
		allowedFile:  address + "\n",
		quotedFile:   privateName + "\n" + address + "\n",
	})
	writeFixture(t, ".git/refs/heads/main", head+"\n")
	result, err := ScanRange(base+"..HEAD", Options{PatternsFile: "patterns.txt"})
	quotedLabel, _ := redactLabel(quotedFile, nil)
	want := []Hit{
		{Path: "message", Line: 1, Detector: "bare_issue_ref", Commit: head[:7]},
		{Path: "message", Line: 3, Detector: "ipv4", Blocking: true, Commit: first[:7]},
		{Path: reportedFile, Line: 3, Detector: "api_token", Blocking: true, Commit: first[:7]},
		{Path: quotedLabel, Line: 1, Detector: "pattern:1", Blocking: true, Commit: first[:7]},
	}
	if err != nil || !reflect.DeepEqual(result.Hits, want) {
		t.Fatalf("range hits = %+v, error = %v, want %+v", result.Hits, err, want)
	}
	if result, err := ScanRange("HEAD..HEAD", Options{}); err != nil || len(result.Hits) != 0 {
		t.Fatalf("empty range = %+v, error = %v", result, err)
	}
	if _, err := ScanRange("missing..HEAD", Options{}); err == nil {
		t.Fatal("unresolvable range should fail")
	}
}

func TestScanRangeCredentialPathsInGo(t *testing.T) {
	gitFixture(t)
	call := "dec.To" + "ken()"
	const path = "sample.go"
	prefix := "package sample\nfunc scan() {\n    _ = `\n"
	base := gitCommit(t, "", "Base\n", map[string]string{
		path: prefix + "    `\n}\n",
	})
	head := gitCommit(t, base, "Add a raw string line and a call\n", map[string]string{
		path: prefix + "    " + call + "\n    `\n    " + call + "\n}\n",
	})
	writeFixture(t, ".git/refs/heads/main", head+"\n")
	result, err := ScanRange(base+"..HEAD", Options{})
	want := []Hit{{Path: path, Line: 4, Detector: "credential_path", Blocking: true, Commit: head[:7]}}
	if err != nil || !reflect.DeepEqual(result.Hits, want) {
		t.Fatalf("range hits = %+v, error = %v, want %+v", result.Hits, err, want)
	}
}

func TestScanMissingTrackedPaths(t *testing.T) {
	gitFixture(t)
	var index bytes.Buffer
	index.WriteString("DIRC")
	index.Write([]byte{0, 0, 0, 2, 0, 0, 0, 3})
	for _, name := range []string{"missing.png", "missing.txt", "present.txt"} {
		var entry [62]byte
		binary.BigEndian.PutUint32(entry[24:], 0o100644)
		binary.BigEndian.PutUint16(entry[60:], uint16(len(name)))
		start := index.Len()
		index.Write(entry[:])
		index.WriteString(name)
		index.Write(make([]byte, 8-(index.Len()-start)%8))
	}
	digest := sha1.Sum(index.Bytes())
	index.Write(digest[:])
	writeFixture(t, ".git/index", index.String())
	writeFixture(t, "present.txt", "ordinary\n")
	result, err := Scan(nil, Options{})
	if err != nil || result.Files != 1 || result.Missing != 2 || len(result.Hits) != 0 {
		t.Fatalf("tracked scan = %+v, error = %v", result, err)
	}
	if _, err := Scan([]string{"missing.txt"}, Options{}); err == nil {
		t.Fatal("explicit missing input should fail")
	}
}

// Write loose objects directly so the test only needs read-only Git commands.
func gitCommit(t *testing.T, parent, message string, files map[string]string) string {
	t.Helper()
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	var tree bytes.Buffer
	for _, name := range names {
		blob := gitObject(t, "blob", []byte(files[name]))
		fmt.Fprintf(&tree, "100644 %s\x00", name)
		tree.Write(blob[:])
	}
	commit := fmt.Sprintf("tree %x\n", gitObject(t, "tree", tree.Bytes()))
	if parent != "" {
		commit += "parent " + parent + "\n"
	}
	const signature = "Fixture <fixture@example.test> 1760000000 +0000\n"
	commit += "author " + signature + "committer " + signature + "\n" + message
	return fmt.Sprintf("%x", gitObject(t, "commit", []byte(commit)))
}

func gitObject(t *testing.T, kind string, body []byte) [sha1.Size]byte {
	t.Helper()
	object := append(fmt.Appendf(nil, "%s %d\x00", kind, len(body)), body...)
	digest := sha1.Sum(object)
	name := fmt.Sprintf("%x", digest)
	dir := filepath.Join(".git", "objects", name[:2])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var compressed bytes.Buffer
	zipper := zlib.NewWriter(&compressed)
	if _, err := zipper.Write(object); err != nil {
		t.Fatal(err)
	}
	if err := zipper.Close(); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(dir, name[2:]), compressed.String())
	return digest
}
