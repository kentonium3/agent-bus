//go:build hostedintegration && (linux || darwin)

package install

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func pairingCanaryForms(secret string) []string {
	quoted, _ := json.Marshal(secret)
	return []string{secret, string(quoted[1 : len(quoted)-1]), url.QueryEscape(secret), base64.StdEncoding.EncodeToString([]byte(secret))}
}

func TestT3Pairing(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := maintenanceRoot(t, migrate.Families(), "example-hat", testOrigin)
	leaf := filepath.Join(root, t3PairingFile)
	secret, replacement, canary := rand.Text(), rand.Text()+` "+`, rand.Text()+` "+`
	future := time.Now().Add(time.Hour).Truncate(time.Millisecond)
	publish := func(descriptor, bearer string, expiry time.Time) contract.Code {
		return PublishT3Pairing(root, "", "", func() (string, string, time.Time, contract.Code) {
			return "selected", bearer, expiry, contract.CodeOK
		}, func() (string, contract.Code) { return descriptor, contract.CodeOK })
	}
	if publish("selected", secret, future) != contract.CodeOK {
		t.Fatal("initial publication failed")
	}
	old, err := platform.OpenOwnerOnly(leaf)
	maintenanceOK(t, err)
	defer old.Close()
	for _, tc := range []struct {
		name, descriptor, wantBearer string
		expiry                       time.Time
		want                         contract.Code
	}{
		{"descriptor changed", "other", secret, future, contract.CodeStateConflict},
		{"expiry boundary", "selected", secret, time.Now(), contract.CodeRePairRequired},
		{"atomic replacement", "selected", replacement, future, contract.CodeOK},
	} {
		published := publish(tc.descriptor, replacement, tc.expiry)
		got, expiry, code := LoadT3Pairing(root, "", "", "selected")
		if published != tc.want || got != tc.wantBearer || code != contract.CodeOK || !expiry.Equal(future) {
			t.Fatalf("%s failed publication or the fresh owner-only load", tc.name)
		}
	}
	raw, err := io.ReadAll(io.LimitReader(old, hostedFileLimit+1))
	if record, _, valid := decodeT3Pairing(raw); err != nil || !valid || record.Bearer != secret {
		t.Fatal("replacement altered the old descriptor")
	}
	valid := string(snapshot(t, leaf).data)
	deadline := contract.FormatTime(future)
	target := filepath.Join(t.TempDir(), "capture")
	maintenanceOK(t, os.Rename(leaf, target))
	for _, tc := range []struct {
		name, body string
		mode       os.FileMode
		want       contract.Code
	}{
		{"absent", "", 0, contract.CodeRePairRequired},
		{"symlink", "", 0, contract.CodeUnsafeLocation},
		{"hard link", "", 0, contract.CodeUnsafeLocation},
		{"expired", strings.Replace(valid, deadline, contract.FormatTime(time.Now().Add(-time.Hour)), 1), 0600, contract.CodeRePairRequired},
		{"expiry boundary", strings.Replace(valid, deadline, contract.FormatTime(time.Now()), 1), 0600, contract.CodeRePairRequired},
		{"environment", strings.Replace(valid, "selected", "other", 1), 0600, contract.CodeStateConflict},
		{"truncated", valid[:len(valid)-1], 0600, contract.CodeRecordCorrupt},
		{"oversized", valid + strings.Repeat(" ", hostedFileLimit), 0600, contract.CodeRecordCorrupt},
		{"extra", `{"extra":0,` + valid[1:], 0600, contract.CodeRecordCorrupt},
		{"duplicate", `{"schema_version":1,` + valid[1:], 0600, contract.CodeRecordCorrupt},
		{"missing", strings.Replace(valid, `"environment_id":"selected",`, "", 1), 0600, contract.CodeRecordCorrupt},
		{"version", strings.Replace(valid, ":1,", ":2,", 1), 0600, contract.CodeRecordCorrupt},
		{"grants", strings.Replace(valid, "orchestration:operate", "orchestration:read", 1), 0600, contract.CodeRecordCorrupt},
		{"expiry format", strings.Replace(valid, deadline, "invalid", 1), 0600, contract.CodeRecordCorrupt},
		{"mode", valid, 0644, contract.CodeUnsafeLocation},
	} {
		switch tc.name {
		case "absent":
		case "symlink":
			maintenanceOK(t, os.Symlink(target, leaf))
		case "hard link":
			maintenanceOK(t, os.Remove(leaf))
			maintenanceOK(t, os.Link(target, leaf))
		default:
			maintenanceOK(t, platform.WriteAtomicStrict(leaf, []byte(tc.body), tc.mode))
		}
		if got, expiry, code := LoadT3Pairing(root, "", "", "selected"); got != "" || !expiry.IsZero() || code != tc.want {
			t.Fatalf("%s failed the load refusal", tc.name)
		}
	}
	maintenanceOK(t, os.Rename(target, leaf))
	f := takeRestoreFixture(t, root, root)
	channels := []string{"database", "manifest", "result", "error", "log"}
	check := func(channel, path, secret string, plant int) {
		data := string(snapshot(t, path).data)
		found := slices.ContainsFunc(pairingCanaryForms(secret), func(form string) bool { return strings.Contains(data, form) })
		if found != (plant >= 0) {
			t.Fatalf("%s failed canary case %d", channel, plant)
		}
	}
	for _, channel := range channels {
		for i, form := range pairingCanaryForms(canary) {
			maintenanceOK(t, os.WriteFile(target+"-"+channel, []byte(form), 0600))
			check(channel, target+"-"+channel, canary, i)
		}
	}
	locked, release, err := lockMaintenanceRoot(root, unsafeLocation("root"))
	maintenanceOK(t, err)
	defer release()
	for outcome, confirm := range []string{"", expectedConfirmation(f, snapshot(t, f.live()).data)} {
		var log strings.Builder
		result, err := restore(locked, f.name, confirm, migrate.Families(), api.Reset, &log)
		refusal, _ := err.(*contract.Refusal)
		_, leafErr := os.Lstat(leaf)
		if confirm == "" && (refusal == nil || refusal.Code != contract.CodeConfirmationRequired || leafErr != nil) ||
			confirm != "" && (err != nil || result.Code != contract.CodeOK || !os.IsNotExist(leafErr)) {
			t.Fatal("restore outcome or pairing invalidation differs")
		}
		check(channels[0], f.db(), replacement, -1-outcome)
		check(channels[1], f.db()+".manifest.json", replacement, -1-outcome)
		for i, data := range []string{fmt.Sprintf("%#v", result), fmt.Sprintf("%#v\n%v", err, err), log.String()} {
			maintenanceOK(t, os.WriteFile(target+"-"+channels[i+2], []byte(data), 0600))
			check(channels[i+2], target+"-"+channels[i+2], replacement, -1-outcome)
		}
	}
}
