package contract

import (
	"encoding/json"
	"net/http"
	"unicode/utf8"
)

type nextStep struct {
	Text    string  `json:"text"`
	Command *string `json:"command"`
}
type warning struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Command string `json:"command,omitempty"`
}
type envelope struct {
	SchemaVersion int       `json:"schema_version"`
	Operation     string    `json:"operation"`
	Status        string    `json:"status"`
	Code          Code      `json:"code"`
	Message       string    `json:"message"`
	Data          any       `json:"data"`
	NextStep      *nextStep `json:"next_step"`
	Warnings      []warning `json:"warnings"`
	Exclusions    []any     `json:"exclusions"`
	Scope         *Scope    `json:"scope,omitempty"`
	Replayed      bool      `json:"replayed,omitempty"`
	RetryAfter    *int      `json:"retry_after_seconds,omitempty"`
	Attempt       any       `json:"attempt,omitempty"`
}

func Envelope(operation string, r Result, attempt ...any) []byte {
	return encodeEnvelope(operation, r, "", 0, attempt)
}
func RefusalEnvelope(operation string, r *Refusal, attempt ...any) []byte {
	return encodeEnvelope(operation, Result{Code: r.Code, Data: r.Data, Scope: r.Scope}, r.Command, r.RetryAfter, attempt)
}
func encodeEnvelope(operation string, r Result, command string, retryAfter int, attempt []any) []byte {
	warnings := make([]warning, 0, len(r.Warnings))
	for _, w := range r.Warnings {
		message := w.Message
		if message == "" {
			message = Message(w.Code)
		}
		warnings = append(warnings, warning{Code: w.Code, Message: message, Command: w.Command})
	}
	e := envelope{SchemaVersion: 1, Operation: operation, Status: Status(r.Code), Code: r.Code, Message: Message(r.Code),
		Data: r.Data, Warnings: warnings, Exclusions: []any{}, Scope: r.Scope, Replayed: r.Replayed}
	if r.Code != CodeOK && r.Code != CodeUnchanged {
		e.NextStep = &nextStep{Text: NextStepText(r.Code)}
		if command != "" {
			e.NextStep.Command = &command
		} else if r.Code == CodeRestartRequired {
			e.NextStep.Text = "Run the restart command in data.restart.command."
			if operation == "install.apply" {
				data, _ := r.Data.(map[string]any)
				restart, _ := data["restart"].(map[string]any)
				if units, _ := restart["units"].([]map[string]string); len(units) > 1 {
					e.NextStep.Text = "Run the restart commands in data.restart.units."
				}
			}
		} else if r.Code == CodeServiceUnverified && (operation == "install.apply" || operation == "install.rollback") {
			data, _ := r.Data.(map[string]any)
			if recovery, _ := data["command"].(string); utf8.RuneCountInString(recovery) > 300 {
				e.NextStep.Text = "Read data.observed and the log in data.log, then run the recovery command in data.command."
			}
		}
	}
	if r.Code == CodeBusy {
		e.RetryAfter = &retryAfter
	}
	if len(attempt) > 0 {
		e.Attempt = attempt[0]
	}
	data, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}
	return data
}
func HTTPStatus(c Code, okStatus int) int {
	if c == CodeOK {
		return okStatus
	}
	if statuses := lookup(c).HTTP; len(statuses) > 0 {
		return statuses[0]
	}
	return http.StatusInternalServerError
}
