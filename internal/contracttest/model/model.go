// Package model describes the on-disk contract package and validation results.
package model

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type Package struct {
	Root       string
	Catalogue  *Catalogue
	Schemas    map[string]*Schema // By schema ID.
	Fixtures   map[string]*Fixture
	Suites     []*Suite
	Index      map[string][]IndexRow
	Files      []string // Package-relative, slash-separated paths.
	VectorDocs map[string]any
}

type Schema struct {
	ID, File string
	Doc      any
}

type Catalogue struct {
	SchemaVersion int `json:"schema_version"`
	Title         string
	Source        string
	Codes         []CodeEntry
	Warnings      []WarningEntry
	byCode        map[string]int
}

// IndexCodes rebuilds the lookup and returns the codes that appeared more than once.
func (c *Catalogue) IndexCodes() []string {
	c.byCode = make(map[string]int, len(c.Codes))
	var duplicates []string
	for i, entry := range c.Codes {
		if _, exists := c.byCode[entry.Code]; exists {
			duplicates = append(duplicates, entry.Code)
			continue
		}
		c.byCode[entry.Code] = i
	}
	return duplicates
}

func (c *Catalogue) Code(name string) (CodeEntry, bool) {
	if i, ok := c.byCode[name]; ok {
		return c.Codes[i], true
	}
	return CodeEntry{}, false
}

type CodeEntry struct {
	Code, Status string
	Exit         int
	HTTP         []int
	Retry        bool
	Message      string
	NextStep     *string `json:"next_step"`
	Owner        string
}

type WarningEntry struct {
	Code, Message string
}

type Fixture struct {
	File          string `json:"-"`
	SchemaVersion int    `json:"schema_version"`
	Name          string `json:"fixture"`
	Title         string
	Extends       *string
	AdminSettings json.RawMessage `json:"admin_settings"`
	Steps         []Step
}

type Suite struct {
	File                         string `json:"-"`
	SchemaVersion                int    `json:"schema_version"`
	Suite, Title, Surface, Setup string
	Vectors                      []Vector
}

type Vector struct {
	ID, Title string
	Cites     []string
	Setup     *string
	CI        *bool
	Note      string
	// AdminSettings is laid over the fixtures' values and the runner's base.
	AdminSettings json.RawMessage `json:"admin_settings"`
	Steps         []Step
	Pointer       string `json:"-"`
}

type Step struct {
	Kind             string `json:"-"`
	Label            string
	OmitContentType  bool `json:"omit_content_type"`
	HTTP             *HTTPStep
	CLI              *CLIStep
	Harness          *HarnessStep
	Store            *StoreStep
	StoreWrite       *StoreWriteStep `json:"store_write"`
	RequestSchemaSet bool            `json:"-"`
	RequestSchema    string          `json:"request_schema"`
	Subst            map[string]string
	Note             string
	Expect           *Expect
	Raw              json.RawMessage `json:"-"`
	Pointer          string          `json:"-"`
}

func (s *Step) UnmarshalJSON(data []byte) error {
	type wireStep Step
	var decoded wireStep
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil {
		return err
	}
	for _, kind := range []string{"http", "cli", "harness", "store", "store_write"} {
		if _, exists := members[kind]; exists {
			if decoded.Kind != "" {
				return fmt.Errorf("step must have exactly one kind")
			}
			decoded.Kind = kind
		}
	}
	if decoded.Kind == "" {
		return fmt.Errorf("step must have exactly one kind")
	}
	_, decoded.RequestSchemaSet = members["request_schema"]
	decoded.Raw = bytes.Clone(data)
	*s = Step(decoded)
	return nil
}

type HTTPStep struct {
	Actor, Method, Path string
	Auth                json.RawMessage
	IdempotencyKey      *string `json:"idempotency_key"`
	Headers             map[string]string
	Query               map[string]json.RawMessage
	Body                json.RawMessage
	BodyText            *string `json:"body_text"`
	PadToBytes          *int    `json:"pad_to_bytes"`
}

type CLIStep struct {
	Actor        string
	Argv         []string
	StdinText    *string `json:"stdin_text"`
	StdinHold    bool    `json:"stdin_hold"`
	StdoutClosed bool    `json:"stdout_closed"`
	Env          map[string]string
	Signal       json.RawMessage
}

type HarnessStep struct {
	Action string
	Args   json.RawMessage
}

func (h *HarnessStep) DecodeArgs() (map[string]any, error) {
	var args map[string]any
	decoder := json.NewDecoder(bytes.NewReader(h.Args))
	decoder.UseNumber()
	err := decoder.Decode(&args)
	return args, err
}

type Expect struct {
	Status, Exit          *int
	Headers               map[string]string
	Body                  json.RawMessage
	Schema                string
	Bind, Vars, Templates map[string]string
	Differs               map[string]string
	Ignore                []string
	StderrNotContains     []string `json:"stderr_not_contains"`
	ElapsedMinSeconds     *float64 `json:"elapsed_min_seconds"`
	Killed                bool
	StdoutClosed          bool   `json:"stdout_closed"`
	StdoutEmpty           bool   `json:"stdout_empty"`
	StderrCode            string `json:"stderr_code"`
}

type StoreStep struct {
	Bucket, Family string
	Where          map[string]json.RawMessage
	KeyParts       []json.RawMessage `json:"key_parts"`
	Count          int
	Records        []StoreRecord
}

type StoreRecord struct {
	Schema                         string
	Body                           json.RawMessage
	Bind, Vars, Templates, Differs map[string]string
	Ignore                         []string
}

type StoreWriteStep struct {
	Bucket, Family string
	Key            []json.RawMessage
	Record         json.RawMessage
	RawText        *string `json:"raw_text"`
	SchemaValid    *bool   `json:"schema_valid"`
}

type IndexRow struct {
	File              string
	Line              int
	Section, VectorID string
}

type Finding struct {
	File, Pointer, Check, Message string
}

type ValidateReport struct {
	Schemas, Files, Vectors, Steps, Instances int
	Errors                                    []Finding
	Deferred                                  bool
}
