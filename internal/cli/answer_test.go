package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestAnswerWriteOrder(t *testing.T) {
	for _, writer := range []string{"attach", "governance"} {
		stops := []string{"removal fails", "submission_removed", "candidate_written", "complete"}
		if writer == "attach" {
			stops = append(stops, "submission_written")
		}
		for _, stop := range stops {
			t.Run(writer+"/"+stop, func(t *testing.T) {
				local := holdLocal(t)
				old, _ := GenerateSecret()
				next, _ := GenerateSecret()
				oldID, _ := GenerateSecret()
				if err := local.WriteNonce(holdConv, old); err != nil {
					t.Fatal("setup nonce")
				}
				base := filepath.Join(local.stateDir, "channel", holdConv)
				sub := base + ".submission"
				if stop == "removal fails" {
					if os.Mkdir(sub, 0700) != nil || platform.WriteAtomic(filepath.Join(sub, "entry"), []byte("blocked"), 0600) != nil {
						t.Fatal("setup nonempty directory")
					}
				} else if platform.WriteAtomic(sub, []byte(oldID+"\n"), 0600) != nil {
					t.Fatal("setup submission")
				}
				interrupted := false
				func() {
					defer func() {
						crashPoint = nil
						if r := recover(); r != nil {
							if r != stop {
								panic(r)
							}
							interrupted = true
						}
					}()
					crashPoint = func(step string) {
						if step == stop {
							panic(stop)
						}
					}
					var err error
					if writer == "attach" {
						_, err = local.SubmitNonce(holdConv, next, time.Now().Add(time.Second))
					} else {
						err = local.WriteNonce(holdConv, next)
					}
					if (err != nil) != (stop == "removal fails") {
						t.Fatal("writer did not stop at the required step")
					}
				}()
				if interrupted != (stop == "submission_removed" || stop == "candidate_written" || stop == "submission_written") {
					t.Fatal("writer missed the crash boundary")
				}
				want := next
				if stop == "removal fails" || stop == "submission_removed" {
					want = old
				}
				raw, err := platform.ReadOwnerFile(base + ".nonce")
				if err != nil || string(raw) != want+"\n" {
					t.Fatal("wrong nonce at the write boundary")
				}
				if stop == "removal fails" {
					return
				}
				raw, err = platform.ReadOwnerFile(sub)
				hasID := (stop == "complete" || stop == "submission_written") && writer == "attach"
				if hasID {
					if err != nil || len(raw) != 44 || string(raw) == oldID+"\n" || string(raw) == next+"\n" {
						t.Fatal("new submission was not published independently")
					}
				} else if !os.IsNotExist(err) {
					t.Fatal("submission present at the wrong write boundary")
				}
				seen := false
				err = local.CompareNonce(holdConv, func(value string) string { seen = value == want; return "accepted" })
				if err != nil || !seen {
					t.Fatal("listener did not take the expected candidate")
				}
				receipts, err := filepath.Glob(base + ".*.receipt")
				if err != nil || hasID && (len(receipts) != 1 || receipts[0] != base+"."+string(raw[:len(raw)-1])+".receipt") || !hasID && len(receipts) != 0 {
					t.Fatal("receipt credited at the wrong write boundary")
				}
			})
		}
	}
}
