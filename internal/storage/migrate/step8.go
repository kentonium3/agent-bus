package migrate

import (
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The signals format (D128). Its number is in three places: this file's name,
// the registration below and storage.CurrentFormat. signalsSource names the
// format before it.
func init() {
	if err := Register(Step{From: 7, To: 8, Name: "format-8", Apply: applySignalsFormat}); err != nil {
		panic(err)
	}
}

var (
	signalsSource = format7
	// The format admits the producer credential and the external_signal alert,
	// and adds the signal record. The record's family is additive: a store holds
	// it from the first signal on.
	signalsFormat = widen(signalsSource, signalsChanges(signalsSource), signalsFamily())
)

// applySignalsFormat rewrites no row: every row of the format before is a row
// of this one. Credentials and messages keep their bytes under a wider shape,
// so they are checked against the source format here. Otherwise a producer
// credential or a signal alert already in the store would pass, and the
// rollback snapshot would hold a row the older reader refuses.
func applySignalsFormat(tx *storage.Tx) error {
	changes := signalsChanges(signalsSource)
	if err := tx.ValidateMigrationSource(slices.DeleteFunc(slices.Clone(signalsSource), func(family storage.Family) bool {
		return changes[family.Name] == nil
	})); err != nil {
		return err
	}
	// Only a final step is validated by migrate; the names format follows this one.
	return tx.ValidateMigrationTarget(signalsFormat)
}

// signalsChanges derives the two widened shapes from the format before.
func signalsChanges(source []storage.Family) map[string]*contract.Shape {
	credentials, messages := familyShape(source, "identity/credentials"), familyShape(source, "messaging/messages")
	signal := object(req("type", enum("power")), req("level", enum("notice", "urgent", "clear", "unknown")), req("raised_at", timestamp),
		opt("deadline", timestamp), opt("expires_at", timestamp), opt("acknowledge_by", timestamp))
	// common.schema.json alert_signal: a deadline at urgent only, an expiry at
	// notice and urgent only, and a lead step at urgent only.
	signal.Check = func(o *contract.Object) *contract.Refusal {
		level, _ := o.Get("level")
		urgent, timed := level == "urgent", level == "urgent" || level == "notice"
		if o.Has("deadline") != urgent || o.Has("expires_at") != timed || o.Has("acknowledge_by") && !urgent {
			return invalid
		}
		return nil
	}
	earlier := memberShape(messages, "alert")
	event := change(earlier, req("rule", enum(append(slices.Clone(memberShape(earlier, "rule").Enum), "external_signal")...)), opt("signal", signal))
	// The external_signal branch of events/alert.schema.json: signal with a null
	// request and no other subject or detail. No other rule carries signal.
	event.Check = func(o *contract.Object) *contract.Refusal {
		if rule, _ := o.Get("rule"); rule != "external_signal" {
			if o.Has("signal") {
				return invalid
			}
			return earlier.Check(o)
		}
		request, _ := o.Get("request")
		for _, other := range []string{"delivery", "commitment", "project", "owner_unreachable", "recipient_role", "command", "cause", "session", "away"} {
			if o.Has(other) {
				return invalid
			}
		}
		if !o.Has("signal") || request != nil {
			return invalid
		}
		return nil
	}
	return map[string]*contract.Shape{
		"identity/credentials": change(credentials, req("kind", enum("base", "session", "operator", "producer"))),
		"messaging/messages":   change(messages, req("alert", event)),
	}
}

// signalsFamily freezes manager/signals, keyed by the signal type.
func signalsFamily() storage.Family {
	told := object(req("session", session), req("delivery", delivery))
	kind := enum("power")
	return storage.Family{Name: "manager/signals", Kind: storage.Record, Additive: true, Shape: storage.RecordShape(kind,
		req("type", kind), req("episode", positive), req("level", enum("notice", "urgent", "clear", "unknown")),
		req("reported", enum("notice", "urgent", "clear")), req("observed_at", timestamp), req("raised_at", timestamp),
		req("deadline", nullable(timestamp)), req("sent_deadline", nullable(timestamp)), req("short_warning", boolean),
		req("expires_at", nullable(timestamp)),
		req("settling", nullable(object(req("level", enum("notice", "clear")), req("due_at", timestamp)))),
		req("projects", array(object(req("project", slug), req("stage", enum("waiting_lead", "lead_told", "lead_directing", "seats_told")),
			req("lead_step_ends", nullable(timestamp)), req("lead", nullable(told)), req("told", array(told))))))}
}
