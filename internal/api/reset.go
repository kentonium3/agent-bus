package api

import (
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type ResetInput = struct {
	Origin, Hat string
	Clock       platform.Clock
	Previous    *storage.Store
	LiveEpoch   uint64
}
type ResetResult = struct {
	Credentials, RegistrationKeys, Sessions, StalledWork, Alerts int
	OperatorID, OperatorSecret                                   string
}

// Reset removes authority and stalls open work on the offline restore candidate.
func Reset(store *storage.Store, in ResetInput) (ResetResult, error) {
	app := wire(store, store.Owner("membership"), in.Clock, in.Origin, in.Hat, nil, "", Config{})
	var committed ResetResult
	err := store.Update(func(tx *storage.Tx) error {
		if err := app.Status.FlushCounters(tx); err != nil {
			return err
		}
		var out ResetResult
		tx.OnCommitted(func() { committed = out })
		now := in.Clock.Now()
		tx.SetNow(now)
		tx.Change(storage.Change{By: "rule", Name: "restore"})
		epoch, err := tx.IdentityEpoch()
		if err != nil {
			return err
		}
		if err := tx.SetIdentityEpoch(max(epoch, in.LiveEpoch) + 1); err != nil {
			return err
		}
		counts, err := app.Identity.ResetAll(tx)
		if err != nil {
			return err
		}
		out.Credentials, out.RegistrationKeys = counts.Credentials, counts.RegistrationKeys
		if out.StalledWork, err = app.Messaging.StallOpenWork(tx, now); err != nil {
			return err
		}
		// Each newly stalled claim raises one delivery_stalled alert for its epoch.
		out.Alerts = out.StalledWork
		if out.Sessions, err = app.Membership.RetireAll(tx, now); err != nil {
			return err
		}
		if err := app.Membership.CancelRestoreIntents(tx, in.Previous); err != nil {
			return err
		}
		tx.OnCommitting(app.Governance.ResetWorkspaces)
		out.OperatorID, out.OperatorSecret, err = app.Identity.MintOperator(tx)
		return err
	})
	return committed, err
}
