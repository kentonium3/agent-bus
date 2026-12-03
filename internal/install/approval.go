package install

import (
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const operatorApprover = "operator"

type installScope struct {
	Kind    string  `json:"kind"`
	BusRoot *string `json:"bus_root"`
}

type releaseRef struct {
	ReleaseID      string `json:"release_id"`
	ManifestSHA256 string `json:"manifest_sha256"`
}

type planRelease struct {
	ID             string `json:"id"`
	Version        string `json:"version"`
	StoreFormat    int    `json:"store_format"`
	ManifestSHA256 string `json:"manifest_sha256"`
	ArtefactSHA256 string `json:"artefact_sha256"`
	Source         string `json:"source"`
}

type planController struct {
	Unit    string `json:"unit"`
	Manager string `json:"manager"`
}

type approvalPlan struct {
	Operation    string          `json:"operation"`
	InstallRoot  string          `json:"install_root"`
	Scope        installScope    `json:"scope"`
	Store        *storeStamp     `json:"store"`
	Release      planRelease     `json:"release"`
	From         *releaseRef     `json:"from"`
	TargetFormat int             `json:"target_format"`
	Steps        []string        `json:"steps"`
	Controller   *planController `json:"controller,omitempty"`
	Suites       []machineSuite  `json:"suites,omitempty"`
}

type digestedPlan struct {
	approvalPlan
	Digest string `json:"digest"`
}

type planChoice struct {
	Number   int          `json:"number"`
	Release  planRelease  `json:"release"`
	Scope    installScope `json:"scope"`
	Digest   string       `json:"digest"`
	Approver string       `json:"approver"`
	Command  string       `json:"command"`
}

type planData struct {
	Plan    digestedPlan `json:"plan"`
	Choices []planChoice `json:"choices"`
}

func digestPlan(plan approvalPlan) (string, error) {
	raw, err := contract.Canonical(plan)
	if err != nil {
		return "", err
	}
	return releaseDigest(raw), nil
}

// The managed apply command carries the generation needed to reconstruct its
// approved plan if the controller writes before apply starts.
func (p digestedPlan) approvalArg() string {
	if p.Controller != nil {
		return p.Digest + ":" + strconv.FormatUint(p.Store.Generation, 10)
	}
	return p.Digest
}

func checkPlanApproval(data planData, approve string, yes bool) (digestedPlan, error) {
	if approve == "" || !yes {
		return digestedPlan{}, contract.Refuse(contract.CodeApprovalRequired).WithData(data)
	}
	observed := data.Plan
	if approve == observed.Digest {
		return observed, nil
	}
	digest, floor, hasFloor := strings.Cut(approve, ":")
	if hasFloor && observed.Controller != nil {
		generation, err := strconv.ParseUint(floor, 10, 64)
		if err == nil && generation <= observed.Store.Generation {
			stamp := *observed.Store
			stamp.Generation = generation
			plan := observed.approvalPlan
			plan.Store = &stamp
			expected, err := digestPlan(plan)
			if err != nil {
				return digestedPlan{}, err
			}
			if digest == expected {
				return digestedPlan{plan, digest}, nil
			}
		}
	}
	return digestedPlan{}, contract.Refuse(contract.CodeApprovalStale).WithData(data)
}
