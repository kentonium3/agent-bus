package install

import "github.com/kentonium3/agent-bus/internal/contract"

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

type approvalPlan struct {
	Operation    string       `json:"operation"`
	InstallRoot  string       `json:"install_root"`
	Scope        installScope `json:"scope"`
	Store        *storeStamp  `json:"store"`
	Release      planRelease  `json:"release"`
	From         *releaseRef  `json:"from"`
	TargetFormat int          `json:"target_format"`
	Steps        []string     `json:"steps"`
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

// checkPlanApproval is shared with apply. Apply builds the plan again under
// the install lock before using the outcome of this check.
func checkPlanApproval(data planData, approve string, yes bool) error {
	switch {
	case approve == "" || !yes:
		return contract.Refuse(contract.CodeApprovalRequired).WithData(data)
	case approve != data.Plan.Digest:
		return contract.Refuse(contract.CodeApprovalStale).WithData(data)
	default:
		return nil
	}
}
