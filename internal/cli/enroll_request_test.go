package cli

import (
	"os"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestRememberedEnrollRequestIsClosedAndBound(t *testing.T) {
	// Risk (R2-1): a remembered request that is malformed, carries an extra
	// member such as a credential, or was written for another conversation
	// decides the role of an enrolment.
	l := localFixture(t)
	t.Setenv("HOME", t.TempDir())
	if got, err := l.readEnrollRequest(wpConversation); err != nil || got != (JoinScope{}) {
		t.Fatalf("nothing remembered must read as no scope, got %v and %v", got, err)
	}
	if err := l.writeEnrollRequest(wpConversation, JoinScope{Role: "lead"}); err != nil {
		t.Fatal(err)
	}
	path, err := l.stateFile(enrollRequestRole, wpConversation, ".json", false)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := platform.ReadOwnerFile(path)
	want := `{"conversation_ref":"` + wpConversation + `","project":null,"role":"lead","schema_version":1}`
	if err != nil || string(raw) != want || platform.CheckOwnerOnly(path) != nil {
		t.Fatalf("the remembered request must be owner-only and hold only the scope, got %s", raw)
	}
	if got, err := l.readEnrollRequest(wpConversation); err != nil || got != (JoinScope{Role: "lead"}) {
		t.Fatalf("the remembered role did not round-trip: %v, %v", got, err)
	}
	other, err := l.stateFile(enrollRequestRole, "example-other", ".json", false)
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"another conversation": want,
		"malformed":            `{`,
		"an extra member":      `{"bearer":"example","conversation_ref":"example-other","project":null,"role":"lead","schema_version":1}`,
	} {
		if err := platform.WriteAtomic(other, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := l.readEnrollRequest("example-other"); err == nil || got != (JoinScope{}) {
			t.Errorf("%s was used: %v", name, got)
		}
	}
	// Risk (review 8): on a volume that ignores case two conversations share
	// a file name, and clearing one erases the other's request. The file
	// here holds the first conversation's request under the second's name.
	if err := platform.WriteAtomic(other, []byte(want), 0600); err != nil {
		t.Fatal(err)
	}
	if err := l.removeEnrollRequest("example-other"); err != nil {
		t.Fatal(err)
	}
	if raw, err := platform.ReadOwnerFile(other); err != nil || string(raw) != want {
		t.Fatal("clearing one conversation removed a request written for another")
	}
	if err := platform.WriteAtomic(other, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	// A refused file can still be removed, so leave and cancel always clear it.
	if err := l.removeEnrollRequest("example-other"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(other); !os.IsNotExist(err) {
		t.Fatal("a refused remembered request was not removed")
	}
}
