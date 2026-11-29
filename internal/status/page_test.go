package status

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestRenderPage(t *testing.T) {
	store, service := controllerFixture(t)
	data := readControllerStatus(t, store, service, StatusQuery{Family: statusMessages, Limit: 1})
	data.StalledPending[0].Project = "<script>example</script>"
	var page bytes.Buffer
	requireNoStatusError(t, RenderPage(&page, data))
	assertStatusPrivate(t, page.Bytes(), service.deps.Root)
	for _, heading := range []string{"Server", "Store", "Sessions", "Components", "Counters", "Families",
		"Retention", "Migrations", "Stalled pending", "Records"} {
		if !strings.Contains(page.String(), "<h2>"+heading+"</h2>") {
			t.Errorf("missing %s heading", heading)
		}
	}
	for _, marker := range []string{"&lt;script&gt;example&lt;/script&gt;", contract.FormatTime(testTime),
		"<td>unknown</td>", "<td>—</td>", "Next: message-one", "<td>12345</td>", "<td>requests.ok</td>"} {
		if !strings.Contains(page.String(), marker) {
			t.Errorf("missing rendered value %q", marker)
		}
	}
	if strings.Contains(page.String(), "<script") {
		t.Error("status page contains a script tag")
	}
}

type statusPageErrorWriter struct{ err error }

func (w statusPageErrorWriter) Write([]byte) (int, error) { return 0, w.err }

func TestRenderPageWriteError(t *testing.T) {
	errWrite := errors.New("write failed")
	if err := RenderPage(statusPageErrorWriter{errWrite}, StatusData{}); !errors.Is(err, errWrite) {
		t.Errorf("RenderPage error = %v, want %v", err, errWrite)
	}
}
