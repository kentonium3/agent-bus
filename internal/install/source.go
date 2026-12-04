package install

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type releaseSource interface {
	open(context.Context, string) (io.ReadCloser, error)
}

func loadRelease(ctx context.Context, source, pin string, client *http.Client) (trustedRelease, error) {
	var release trustedRelease
	switch {
	case pin == "":
		return release, contract.Refuse(contract.CodeApprovalRequired)
	case !releaseDigestShape.Pattern.MatchString(pin):
		return release, contract.Refuse(contract.CodeUsageInvalid)
	}
	from, err := newReleaseSource(source, client)
	if err != nil {
		return release, err
	}
	body, err := from.open(ctx, releaseManifestName)
	if err != nil {
		return release, err
	}
	defer body.Close()
	raw, overflow, err := readBoundedManifest(body)
	if err != nil {
		return release, sourceUnreachable(err)
	}
	if overflow {
		return release, contract.Refuse(contract.CodeReleaseInvalid)
	}
	if releaseDigest(raw) != pin {
		return release, contract.Refuse(contract.CodeReleaseUntrusted)
	}
	release, err = decodeHostRelease(raw)
	if err != nil {
		return release, err
	}
	release.ManifestSHA256, release.source = pin, from
	return release, nil
}

func readBoundedManifest(body io.Reader) ([]byte, bool, error) {
	raw, err := io.ReadAll(io.LimitReader(body, maxManifestSize+1))
	return raw, len(raw) > maxManifestSize, err
}

func decodeHostRelease(raw []byte) (trustedRelease, error) {
	manifest, err := decodeReleaseManifest(raw)
	if err != nil {
		return trustedRelease{}, err
	}
	artefact, err := manifest.artefactFor(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return trustedRelease{}, err
	}
	return trustedRelease{Manifest: manifest, Artefact: artefact, raw: raw}, nil
}

func newReleaseSource(source string, client *http.Client) (releaseSource, error) {
	if tag, ok := strings.CutPrefix(source, "github:"); ok {
		if validReleaseVersion(strings.TrimPrefix(tag, "v")) {
			return newGitHubReleaseSource(tag, client), nil
		}
	} else {
		if runtime.GOOS == "windows" && strings.HasPrefix(source, "/") {
			source, _ = platform.FromContractPath(source)
		}
		if filepath.IsAbs(source) && localVolume(source) && !strings.ContainsRune(source, 0) {
			return directoryReleaseSource(source), nil
		}
	}
	return nil, contract.Refuse(contract.CodeUsageInvalid)
}

func localVolume(path string) bool {
	return runtime.GOOS != "windows" || len(filepath.VolumeName(path)) == 2
}

type directoryReleaseSource string

func (dir directoryReleaseSource) open(_ context.Context, name string) (io.ReadCloser, error) {
	root, err := os.OpenRoot(string(dir))
	if err != nil {
		return nil, sourceUnreachable(err)
	}
	defer root.Close()
	file, err := openReleaseFile(root, name)
	if err != nil {
		return nil, sourceUnreachable(err)
	}
	return file, nil
}

// Nonblocking open lets us inspect a FIFO without waiting for a writer.
// os.Root.OpenFile takes native OS flags. Only Linux and Darwin need this flag.
func releaseReadFlags() int {
	switch runtime.GOOS {
	case "linux":
		return 0x800 // O_NONBLOCK on amd64 and arm64
	case "darwin":
		return 0x4 // O_NONBLOCK
	default:
		return os.O_RDONLY
	}
}

func openReleaseFile(root *os.Root, name string) (*os.File, error) {
	if !validReleaseFile(name) {
		return nil, os.ErrInvalid
	}
	file, err := root.OpenFile(name, releaseReadFlags(), 0)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err == nil && regularReleaseFile(info) {
		// Root keeps resolution confined, but can follow an in-root link.
		// Check the entry after opening and verify it names this handle.
		entry, err := root.Lstat(name)
		if err == nil && regularReleaseFile(entry) && os.SameFile(info, entry) {
			return file, nil
		}
	}
	file.Close()
	return nil, os.ErrInvalid
}

func regularReleaseFile(info os.FileInfo) bool {
	if !info.Mode().IsRegular() {
		return false
	}
	if runtime.GOOS == "windows" {
		// FileInfo.Sys returns *syscall.Win32FileAttributeData on Windows.
		// The attribute also catches reparse points Go presents as regular files.
		attrs := reflect.Indirect(reflect.ValueOf(info.Sys())).FieldByName("FileAttributes")
		return attrs.IsValid() && attrs.Uint()&0x400 == 0 // FILE_ATTRIBUTE_REPARSE_POINT
	}
	return true
}

func sourceUnreachable(err error) error {
	refusal := contract.Refuse(contract.CodeSourceUnreachable)
	if errors.Is(err, errInsecureReleaseRedirect) {
		refusal.WithData(map[string]string{"reason": "insecure_redirect"})
	}
	return refusal
}
