package run

type Report struct {
	Passed  int            `json:"passed"`
	Failed  int            `json:"failed"`
	Pending int            `json:"pending"`
	Total   int            `json:"total"`
	Results []VectorResult `json:"results"`
}

type VectorResult struct {
	ID      string `json:"id"`
	File    string `json:"file"`
	Outcome string `json:"outcome"`
	Reason  string `json:"reason"`
}
