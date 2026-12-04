package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type providerDouble struct {
	mu   sync.Mutex
	keys map[string]doubleEntry
	seq  int
}

type doubleEntry struct {
	effects   int
	calls     int
	reference string
}

func (d *providerDouble) handover(key string, dedup, failed bool) (answer, reference, receipt string) {
	return d.dispatch(key, dedup, failed, false)
}

func (d *providerDouble) dispatch(key string, dedup, failed, rejected bool) (answer, reference, receipt string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.keys == nil {
		d.keys = make(map[string]doubleEntry)
	}
	entry := d.keys[key]
	entry.calls++
	d.keys[key] = entry
	if rejected {
		d.seq++
		return "rejected", fmt.Sprintf("example-job-%d", d.seq), ""
	}
	if dedup && entry.effects != 0 {
		return "duplicate", entry.reference, ""
	}
	d.seq++
	reference = fmt.Sprintf("example-job-%d", d.seq)
	if entry.effects == 0 {
		entry.reference = reference
	}
	entry.effects++
	d.keys[key] = entry

	if failed {
		d.seq++
		receipt = fmt.Sprintf("example-receipt-%d", d.seq)
	}
	return "accepted", reference, receipt
}

func (d *providerDouble) effects(key string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.keys[key].effects
}

func (d *providerDouble) calls(key string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.keys[key].calls
}

func providerLedger(x *executor) *providerDouble {
	return x.state("provider_double", func() any {
		return &providerDouble{}
	}).(*providerDouble)
}

// Nonzero options are used only by the negative self-tests.
type doubleActions struct {
	globalCounter    bool
	omitReceipt      bool
	acceptDuplicates bool
}

func (a doubleActions) key(effectKey string) string {
	if a.globalCounter {
		return ""
	}
	return effectKey
}

func (a doubleActions) handover(_ context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	var args struct {
		EffectKey string `json:"effect_key"`
		Expect    string
		Note      string
		Dedup     *bool
		Result    string
		Into      string
		Epoch     uint64
	}
	if json.Unmarshal(step.Harness.Args, &args) != nil || args.EffectKey == "" ||
		(args.Expect != "accepted" && args.Expect != "duplicate" && args.Expect != "rejected" && args.Expect != "ambiguous") ||
		(args.Result != "" && args.Result != "applied" && args.Result != "failed" && args.Result != "rejected" && args.Result != "ambiguous") {
		return errors.New("invalid provider_handover arguments")
	}

	dedup := args.Dedup == nil || *args.Dedup
	key := a.key(args.EffectKey)
	answer, reference, receipt := providerLedger(x).dispatch(key, dedup, args.Result == "failed", args.Result == "rejected")
	if answer == "rejected" {
		if args.Epoch == 0 {
			return errors.New("provider rejection requires a handover epoch")
		}
		if err := x.handoverProof(reference, "provider_rejected", key, args.Epoch); err != nil {
			return err
		}
	} else {
		if err := x.handoverProof(reference, "provider_received", key, 0); err != nil {
			return err
		}
		if dedup {
			if err := x.handoverProof(reference, "provider_idempotent", key, 0); err != nil {
				return err
			}
		}
	}
	if args.Result == "ambiguous" {
		answer = "ambiguous"
	}
	if a.acceptDuplicates && answer == "duplicate" {
		answer = "accepted"
	}
	if answer != args.Expect {
		return fmt.Errorf("provider answered %s, expected %s", answer, args.Expect)
	}
	if args.Into == "" {
		return nil
	}
	if err := x.bind(args.Into, reference); err != nil {
		return err
	}
	if receipt != "" && !a.omitReceipt {
		return x.bind(args.Into+".receipt", receipt)
	}
	return nil
}

func (a doubleActions) assert(_ context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	var args struct {
		EffectKey string `json:"effect_key"`
		Effects   *int
		Calls     *int
	}
	if json.Unmarshal(step.Harness.Args, &args) != nil || args.EffectKey == "" || args.Effects == nil {
		return errors.New("invalid provider_assert arguments")
	}
	if got := providerLedger(x).effects(a.key(args.EffectKey)); got != *args.Effects {
		return fmt.Errorf("provider applied %d effects for the key, expected %d", got, *args.Effects)
	}
	if args.Calls != nil {
		if got := providerLedger(x).calls(a.key(args.EffectKey)); got != *args.Calls {
			return fmt.Errorf("provider received %d dispatch calls for the key, expected %d", got, *args.Calls)
		}
	}
	return nil
}

func init() {
	actions := doubleActions{}
	register(registration{name: "provider_handover", handler: actions.handover})
	register(registration{name: "provider_assert", handler: actions.assert})
}
