package clockwire

// The runner and a tagged controller share these names and shapes to replay
// the heartbeats of a long clock jump in one request (agent-bus#320).
//
// The names are long so that a search of the program finds only them. A
// release program must contain none of them.
const (
	// CatchUpRoute takes a CatchUpPlan by POST and answers a CatchUpAnswer.
	CatchUpRoute = "/_contract/catch-up"
	// CatchUpHeader carries the content of the token file.
	CatchUpHeader = "X-Agent-Bus-Contract-Catch-Up-Token"
	// CatchUpKeyFile is the file with the token. The runner writes it,
	// owner-only, into the clock directory.
	CatchUpKeyFile = "agent-bus-contract-catchup-token"
	// CatchUpReady is the marker of a controller that takes plans. It is
	// written before the marker Controller. A runner removes both before a start.
	CatchUpReady = "agent-bus-contract-catchup-ready"

	CatchUpTokenSize = 32 // the shortest token, in bytes
	CatchUpMaxBeats  = 20_000
	CatchUpMaxBody   = 8 << 20
)

// CatchUpPlan lists the beats of a jump in the order they are sent.
type CatchUpPlan struct {
	Bearers []string      `json:"bearers"`
	Beats   []CatchUpBeat `json:"beats"`
}

// CatchUpBeat is one heartbeat round: the renewal first, then the read.
type CatchUpBeat struct {
	At      int64  `json:"at"`            // Unix nanoseconds, as in the clock file
	Actor   int    `json:"actor"`         // index into Bearers
	Key     string `json:"key,omitempty"` // retry key, exactly with Refresh
	Refresh bool   `json:"refresh,omitempty"`
	Read    bool   `json:"read,omitempty"`
}

// CatchUpAnswer has one result per request that was made, in order. Only
// status 200 with no error means that the whole plan ran and was flushed.
type CatchUpAnswer struct {
	Results []CatchUpResult `json:"results"`
	Error   string          `json:"error,omitempty"`
}

// CatchUpResult is the outcome of one request. Failure ends the plan.
type CatchUpResult struct {
	Status  int    `json:"status"` // 0 without an answer
	Failure string `json:"failure,omitempty"`
}
