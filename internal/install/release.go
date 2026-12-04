package install

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	releaseManifestName = "release.json"
	maxManifestSize     = 64 << 10
	maxArtefactSize     = 256 << 20
)

type releaseManifest struct {
	SchemaVersion int               `json:"schema_version"`
	Version       string            `json:"version"`
	StoreFormat   int               `json:"store_format"`
	Commit        string            `json:"commit,omitempty"`
	Artefacts     []releaseArtefact `json:"artefacts"`
}

type releaseArtefact struct {
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type trustedRelease struct {
	Manifest       releaseManifest
	ManifestSHA256 string
	Artefact       releaseArtefact
	raw            []byte
	source         releaseSource
}

func (r trustedRelease) ID() string { return releaseID(r.Manifest.Version, r.ManifestSHA256) }

func releaseID(version, manifestSHA256 string) string { return version + "-" + manifestSHA256[:12] }

var (
	releaseVersionShape  = contract.PatternedString(`^[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}(-[0-9A-Za-z.]{1,32})?$`)
	releaseFileShape     = contract.PatternedString(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	releaseDigestShape   = contract.PatternedString(`^[0-9a-f]{64}$`)
	releaseDeviceName    = regexp.MustCompile(`(?i)^(CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(\.|$)`)
	releaseManifestShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		contract.RequiredMember("version", releaseVersionShape),
		contract.RequiredMember("store_format", &contract.Shape{Kind: contract.Integer, Min: 1, HasMin: true}),
		{Name: "commit", Shape: contract.PatternedString(`^[0-9a-f]{40}$`)},
		contract.RequiredMember("artefacts", &contract.Shape{
			Kind: contract.Array, MinLen: 1, MaxLen: 6, HasMinLen: true, HasMaxLen: true,
			Items: &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
				contract.RequiredMember("os", &contract.Shape{Kind: contract.String, Enum: []string{"linux", "darwin", "windows"}}),
				contract.RequiredMember("arch", &contract.Shape{Kind: contract.String, Enum: []string{"amd64", "arm64"}}),
				contract.RequiredMember("file", releaseFileShape),
				contract.RequiredMember("sha256", releaseDigestShape),
				contract.RequiredMember("size", &contract.Shape{Kind: contract.Integer, Min: 1, Max: maxArtefactSize, HasMin: true, HasMax: true}),
			}},
		}),
	}}
)

func validReleaseVersion(version string) bool {
	return releaseVersionShape.Pattern.MatchString(version) && !strings.HasSuffix(version, ".")
}

func validReleaseFile(name string) bool {
	return releaseFileShape.Pattern.MatchString(name) && !strings.HasSuffix(name, ".") && !releaseDeviceName.MatchString(name)
}

func releaseDigest(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }

func decodeReleaseManifest(raw []byte) (releaseManifest, error) {
	var manifest releaseManifest
	invalid := contract.Refuse(contract.CodeReleaseInvalid)
	if _, refusal := contract.DecodeWithReport(raw, releaseManifestShape, func(*contract.Refusal) *contract.Refusal { return invalid }); refusal != nil {
		return manifest, refusal
	}
	if err := json.Unmarshal(raw, &manifest); err != nil || !validReleaseVersion(manifest.Version) {
		return manifest, invalid
	}
	seen := make(map[string]bool)
	for _, artefact := range manifest.Artefacts {
		platform := artefact.OS + "/" + artefact.Arch
		if seen[platform] || !validReleaseFile(artefact.File) {
			return manifest, invalid
		}
		seen[platform] = true
	}
	return manifest, nil
}

func (m releaseManifest) artefactFor(goos, arch string) (releaseArtefact, error) {
	supported := make([]string, 0, len(m.Artefacts))
	for _, artefact := range m.Artefacts {
		if artefact.OS == goos && artefact.Arch == arch {
			return artefact, nil
		}
		supported = append(supported, artefact.OS+"/"+artefact.Arch)
	}
	slices.Sort(supported)
	return releaseArtefact{}, contract.Refuse(contract.CodeUnsupported).WithData(map[string][]string{"supported": supported})
}

// compareReleaseVersions compares two validated release versions.
func compareReleaseVersions(a, b string) int {
	aCore, aPre, _ := strings.Cut(a, "-")
	bCore, bPre, _ := strings.Cut(b, "-")
	aParts, bParts := strings.Split(aCore, "."), strings.Split(bCore, ".")
	for i, aPart := range aParts {
		an, _ := strconv.Atoi(aPart)
		bn, _ := strconv.Atoi(bParts[i])
		if order := cmp.Compare(an, bn); order != 0 {
			return order
		}
	}
	switch {
	case aPre == bPre:
		return 0
	case aPre == "":
		return 1
	case bPre == "":
		return -1
	default:
		return strings.Compare(aPre, bPre)
	}
}
