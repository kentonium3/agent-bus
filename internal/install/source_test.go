package install

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func writeReleaseFixtureFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func directoryReleaseFixture(t *testing.T, binary []byte) (dir string, raw []byte) {
	t.Helper()
	manifest := releaseFixtureManifest(binary)
	dir = t.TempDir()
	raw = marshalReleaseFixture(t, manifest)
	writeReleaseFixtureFile(t, filepath.Join(dir, releaseManifestName), raw)
	writeReleaseFixtureFile(t, filepath.Join(dir, manifest.Artefacts[0].File), binary)
	return dir, raw
}

func TestSourcePinBeforeFetch(t *testing.T) {
	client := &http.Client{Transport: releaseRoundTripper(func(*http.Request) (*http.Response, error) {
		t.Fatal("source accessed before pin was validated")
		return nil, nil
	})}
	for _, tc := range []struct {
		pin  string
		code contract.Code
	}{
		{"", contract.CodeApprovalRequired},
		{strings.Repeat("A", 64), contract.CodeUsageInvalid},
		{strings.Repeat("a", 63), contract.CodeUsageInvalid},
	} {
		_, err := loadRelease(t.Context(), "github:v1.2.3", tc.pin, client)
		assertReleaseRefusal(t, err, tc.code)
	}
}

func TestSourceDisallowed(t *testing.T) {
	sources := []string{"", ".", "relative/directory", "https://example.test/release", "github:other/repo", "github:vv1.2.3", "github:v1.2.3-rc.", "github:1.2.3%2f"}
	if runtime.GOOS == "windows" {
		sources = append(sources, `\\server.example.test\share\release`, `C:release`)
	}
	for _, source := range sources {
		_, err := loadRelease(t.Context(), source, strings.Repeat("0", 64), nil)
		assertReleaseRefusal(t, err, contract.CodeUsageInvalid)
	}
}

func TestSourceDirectoryAndManifestCap(t *testing.T) {
	binary := []byte("release bytes")
	dir, raw := directoryReleaseFixture(t, binary)
	path := filepath.Join(dir, releaseManifestName)
	raw = append(raw, bytes.Repeat([]byte(" "), maxManifestSize-len(raw))...)
	writeReleaseFixtureFile(t, path, raw)
	loaded, err := loadRelease(t.Context(), dir, releaseDigest(raw), nil)
	if err != nil || !bytes.Equal(loaded.raw, raw) {
		t.Fatalf("load valid exact-limit manifest: %v", err)
	}
	if runtime.GOOS == "windows" {
		contractPath := "/" + filepath.ToSlash(dir)
		if _, err := loadRelease(t.Context(), contractPath, releaseDigest(raw), nil); err != nil {
			t.Fatal(err)
		}
	}
	body, err := loaded.source.open(t.Context(), loaded.Artefact.File)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if got, err := io.ReadAll(body); err != nil || !bytes.Equal(got, binary) {
		t.Fatalf("read binary = %q, %v", got, err)
	}
	_, err = loadRelease(t.Context(), dir, strings.Repeat("0", 64), nil)
	assertReleaseRefusal(t, err, contract.CodeReleaseUntrusted)

	raw = append(raw, ' ')
	writeReleaseFixtureFile(t, path, raw)
	_, err = loadRelease(t.Context(), dir, releaseDigest(raw), nil)
	assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)

	raw = []byte("invalid JSON")
	writeReleaseFixtureFile(t, path, raw)
	_, err = loadRelease(t.Context(), dir, strings.Repeat("0", 64), nil)
	assertReleaseRefusal(t, err, contract.CodeReleaseUntrusted)
	_, err = loadRelease(t.Context(), dir, releaseDigest(raw), nil)
	assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
}

type manifestOverflowReader struct {
	io.ReadCloser
	t         *testing.T
	remaining int
}

func (r *manifestOverflowReader) Read(p []byte) (int, error) {
	r.t.Helper()
	if len(p) > r.remaining {
		r.t.Fatalf("manifest read requested %d bytes with only %d before the overflow boundary", len(p), r.remaining)
	}
	n, err := r.ReadCloser.Read(p)
	r.remaining -= n
	return n, err
}

func TestManifestReadStopsAtOverflow(t *testing.T) {
	t.Run("remote source", func(t *testing.T) {
		reader := &manifestOverflowReader{
			ReadCloser: io.NopCloser(strings.NewReader(strings.Repeat(" ", maxManifestSize+2))),
			t:          t,
			remaining:  maxManifestSize + 1,
		}
		client := &http.Client{Transport: releaseRoundTripper(func(req *http.Request) (*http.Response, error) {
			if filepath.Base(req.URL.Path) != releaseManifestName {
				t.Fatalf("unexpected request path %q", req.URL.Path)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: reader, ContentLength: -1}, nil
		})}
		_, err := loadRelease(t.Context(), "github:v1.2.3", strings.Repeat("0", 64), client)
		assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
		if reader.remaining != 0 {
			t.Fatalf("remote manifest read stopped %d bytes before the overflow boundary", reader.remaining)
		}
	})
	t.Run("local repair", func(t *testing.T) {
		root := repairRoot(t)
		_, _, release, _ := stageTestRelease(t)
		release.raw = append(release.raw, bytes.Repeat([]byte(" "), maxManifestSize+1-len(release.raw))...)
		release.ManifestSHA256 = releaseDigest(release.raw)
		_, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
		maintenanceOK(t, err)
		id := release.ID()
		maintenanceOK(t, platform.SwapPointer(root, currentPointer, filepath.Join("releases", id)))

		reader := &manifestOverflowReader{t: t, remaining: maxManifestSize + 1}
		open := func(dir directoryReleaseSource, ctx context.Context, name string) (io.ReadCloser, error) {
			file, err := dir.open(ctx, name)
			maintenanceOK(t, err)
			reader.ReadCloser = file
			return reader, nil
		}
		if hasCurrentReleaseEvidence(root, id, open) {
			t.Fatal("repair accepted an oversized manifest")
		}
		if reader.remaining != 0 {
			t.Fatalf("repair manifest read stopped %d bytes before the overflow boundary", reader.remaining)
		}
	})
}

func TestSourceRejectsNonRegularEntries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, releaseManifestName)
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	_, err := loadRelease(t.Context(), dir, strings.Repeat("0", 64), nil)
	assertReleaseRefusal(t, err, contract.CodeSourceUnreachable)
	for _, inside := range []bool{true, false} {
		name := "out-of-root"
		if inside {
			name = "in-root"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			targetDir := dir
			if !inside {
				targetDir = t.TempDir()
			}
			raw := marshalReleaseFixture(t, releaseFixtureManifest([]byte("release bytes")))
			target := filepath.Join(targetDir, "target.json")
			writeReleaseFixtureFile(t, target, raw)
			if err := os.Symlink(target, filepath.Join(dir, releaseManifestName)); err != nil {
				if runtime.GOOS == "windows" {
					t.Skipf("creating a symlink requires Windows privileges: %v", err)
				}
				t.Fatal(err)
			}
			_, err := loadRelease(t.Context(), dir, releaseDigest(raw), nil)
			assertReleaseRefusal(t, err, contract.CodeSourceUnreachable)
		})
	}
}
