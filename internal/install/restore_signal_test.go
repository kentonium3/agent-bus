package install

import (
	"bytes"
	"os"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

// Risk: a snapshot or a restore drops or rewrites the signal group of the
// settings file, so a restored bus has the power signal off, or on with
// another policy than the admin chose.
func TestSignalDeliverySurvivesSnapshotAndRestore(t *testing.T) {
	const hat = "example-hat"
	root := maintenanceRoot(t, migrate.Families(), hat, testOrigin)
	want := settingstest.Write(t, root, adminsettings.File{Hat: hat, SignalDelivery: map[string]map[string]adminsettings.SignalLevel{
		"power": {"urgent": {Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 45}}}})
	f := takeRestoreFixture(t, root, root)
	if _, carried, err := migrate.ReadSnapshot(f.dir, f.name); err != nil || !bytes.Equal(carried, want) {
		t.Fatalf("snapshot settings = %s, %v", carried, err)
	}
	// A later edit turns the type off; the restore brings the snapshot's file back.
	settingstest.Write(t, root, adminsettings.Default(hat))
	live, err := os.ReadFile(f.live())
	maintenanceOK(t, err)
	_, err = ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(), f.opts(expectedConfirmation(f, live)), nil)
	maintenanceOK(t, err)
	settings, failures, err := adminsettings.Load(root, hat)
	if err != nil || len(failures) != 0 || !bytes.Equal(settings.Bytes(), want) {
		t.Fatalf("restored settings = %s, %+v, %v", settings.Bytes(), failures, err)
	}
	urgent, on := settings.SignalPolicy("power", "urgent")
	if !on || urgent.Deliver.Value != core.DeliverLeadsThenSeats || urgent.LeadStepSeconds.Value != 45 {
		t.Errorf("restored urgent policy = %+v, on %t", urgent, on)
	}
}
