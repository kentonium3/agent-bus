package main

import (
	"strings"
	"testing"
)

const testFixture = `{
  "fixture": "example-root",
  "steps": [
    {
      "http": {"method": "POST", "path": "/v1/session/refresh", "auth": {"bearer": "worker.session_bearer"}},
      "expect": {
        "body": {
          "data": {
            "session": {
              "id": "s-example",
              "role": "worker",
              "conversation_ref": "example-conv-worker",
              "seat": null
            }
          }
        },
        "bind": {
          "/data/session/id": "worker.session"
        },
        "vars": {
          "/scope/session": "worker.session"
        }
      }
    }
  ]
}
`

// One vector for each class. The fixture step above is class C.
const testVectors = `{
  "setup": "example-root",
  "vectors": [
    {
      "id": "example-a",
      "steps": [
        {
          "http": {"method": "POST", "path": "/v1/session/refresh", "auth": {"bearer": "worker.session_bearer"}},
          "expect": {
            "body": {
              "data": {
                "session": {
                  "id": "s-example",
                  "seat": null
                }
              }
            },
            "vars": {
              "/data/session/id": "worker.session"
            }
          }
        }
      ]
    },
    {
      "id": "example-b",
      "steps": [
        {
          "http": {"method": "GET", "path": "/v1/session/status", "auth": {"bearer": "worker.session_bearer"}},
          "expect": {
            "body": {
              "data": {
                "sessions": [
                  {
                    "id": "s-example",
                    "seat": null
                  }
                ]
              }
            },
            "vars": {
              "/data/sessions/0/id": "worker.session"
            }
          }
        }
      ]
    },
    {
      "id": "example-d",
      "steps": [
        {
          "harness": {"action": "server_start", "args": {"secondary_executable": "example-earlier-binary"}}
        },
        {
          "http": {"method": "POST", "path": "/v1/governance/acknowledge", "auth": {"bearer": "old.base_bearer"}},
          "expect": {
            "body": {
              "data": {
                "session": {
                  "id": "s-example-old",
                  "seat": null
                }
              }
            },
            "bind": {
              "/data/session/id": "old.session"
            }
          }
        }
      ]
    },
    {
      "id": "example-e",
      "steps": [
        {
          "http": {"method": "GET", "path": "/v1/message/read", "auth": {"bearer": "worker.session_bearer"}},
          "expect": {
            "body": {
              "data": {
                "items": [
                  {
                    "body": "Session s-example (worker) is away, seat none.",
                    "alert": {
                      "session": "s-example",
                      "away": {
                        "seat": null
                      }
                    }
                  }
                ]
              }
            },
            "vars": {
              "/data/items/0/alert/session": "worker.session"
            },
            "templates": {
              "/data/items/0/body": "Session {worker.session} (worker) is away, seat none."
            }
          }
        }
      ]
    },
    {
      "id": "example-f",
      "steps": [
        {
          "http": {"method": "GET", "path": "/v1/project/roster", "auth": {"bearer": "worker.session_bearer"}},
          "expect": {
            "body": {
              "data": {
                "eligible": [
                  {
                    "session": "s-example",
                    "seat": null
                  }
                ]
              }
            },
            "vars": {
              "/data/eligible/0/session": "worker.session"
            }
          }
        }
      ]
    },
    {
      "id": "example-g",
      "steps": [
        {
          "store": {
            "records": [
              {
                "body": {
                  "id": "s-example",
                  "seat": null
                },
                "vars": {
                  "/id": "worker.session"
                }
              }
            ]
          }
        }
      ]
    },
    {
      "id": "example-h-i",
      "steps": [
        {
          "http": {"method": "POST", "path": "/v1/wait/declare", "auth": {"bearer": "worker.session_bearer"}},
          "expect": {
            "body": {
              "data": {
                "wait": {
                  "id": "w-example",
                  "declared_by": {
                    "role": "worker"
                  }
                }
              }
            },
            "bind": {
              "/data/wait/id": "wait.one"
            }
          }
        },
        {
          "http": {"method": "POST", "path": "/v1/wait/clear", "auth": {"bearer": "worker.session_bearer"}},
          "expect": {
            "body": {
              "data": {
                "wait": {
                  "id": "w-example",
                  "declared_by": {
                    "role": "worker"
                  },
                  "end": {
                    "by": "worker"
                  }
                }
              }
            },
            "vars": {
              "/data/wait/id": "wait.one"
            }
          }
        }
      ]
    },
    {
      "id": "example-j",
      "steps": [
        {
          "http": {"method": "POST", "path": "/v1/commitment/create", "auth": {"bearer": "worker.session_bearer"}, "body": {"owner_role": "worker"}},
          "expect": {
            "body": {
              "code": "role_owner_ambiguous",
              "data": null,
              "next_step": {
                "text": "example",
                "command": null
              }
            }
          }
        }
      ]
    }
  ]
}
`

// The one seat no class describes: a null seat in a member the script does not know.
const testUnclassified = `{
  "setup": "example-root",
  "vectors": [
    {
      "id": "example-unclassified",
      "steps": [
        {
          "http": {"method": "GET", "path": "/v1/example", "auth": {"bearer": "worker.session_bearer"}},
          "expect": {
            "body": {
              "data": {
                "example": {
                  "seat": null
                }
              }
            }
          }
        }
      ]
    }
  ]
}
`

// Risk: the amendment changes a byte outside its classes. Every class is run
// on a small fixture and must write exactly its rewrite; a "seat": null that no
// class describes, and a companion row whose count is wrong, must be refused
// and not passed over.
func TestAmendD135Classes(t *testing.T) {
	const fixture, vectors, other = "example-contracts/vectors/fixtures/example-root.json", "example-contracts/vectors/example.json", "example-contracts/vectors/other.json"
	files := map[string][]byte{fixture: []byte(testFixture), vectors: []byte(testVectors)}
	out, counts, refusals := amend(files, nil)
	if len(refusals) != 0 {
		t.Fatalf("the classes were refused: %v", refusals)
	}
	got := []int{counts.a, counts.b, counts.c, counts.d, counts.e, counts.f, counts.g, counts.h, counts.i, counts.j, counts.eTexts, counts.eTemplates}
	want := []int{1, 1, 1, 1, 1, 1, 1, 2, 1, 1, 1, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("class counts = %v, want %v", got, want)
			break
		}
	}
	for _, tc := range []struct{ file, class, text string }{
		{fixture, "C binds the seat where the session is bound", `"/data/session/seat": "worker.session.seat"`},
		{fixture, "C writes the sample", `"seat": "example-seat"`},
		{vectors, "A and B compare the bound seat", `"/data/session/seat": "worker.session.seat"`},
		{vectors, "B", `"/data/sessions/0/seat": "worker.session.seat"`},
		{vectors, "D stays null", `"id": "s-example-old",
                  "seat": null`},
		{vectors, "E alert seat", `"/data/items/0/alert/away/seat": "worker.session.seat"`},
		{vectors, "E sample text", `"body": "Session s-example (worker) is away, seat example-seat."`},
		{vectors, "E template", `"Session {worker.session} (worker) is away, seat {worker.session.seat}."`},
		{vectors, "F seat object", `"/data/eligible/0/seat/id": "worker.session.seat"`},
		{vectors, "F state", `"state": "ready"`},
		{vectors, "G stored record", `"/seat": "worker.session.seat"`},
		{vectors, "H declarer seat", `"/data/wait/declared_by/seat": "worker.session.seat"`},
		{vectors, "I end.by", `"/data/wait/end/by": "worker.session.seat"`},
		{vectors, "I sample", `"by": "example-seat"`},
		{vectors, "J command sample", `"command": "agent-bus commitment create --conversation example-conv-worker --owner-seat example-seat --statement '<statement>'"`},
		{vectors, "J template", `--owner-seat {worker.session.seat} --statement`},
	} {
		if !strings.Contains(string(out[tc.file]), tc.text) {
			t.Errorf("%s: %s is not in the rewritten %s", tc.class, tc.text, tc.file)
		}
	}
	if n := strings.Count(string(out[vectors]), `"seat": null`); n != 1 {
		t.Errorf("%d null seats remain, want the one of class D", n)
	}
	// The rewrite removes nothing but the nulls, the old text and the role in
	// end.by: every other line of the input is still there, in order.
	rest := string(out[vectors])
	for _, line := range strings.Split(testVectors, "\n") {
		if strings.Contains(line, `"seat": null`) || strings.Contains(line, "seat none") || strings.Contains(line, `"by": "worker"`) || strings.Contains(line, `"command": null`) {
			continue
		}
		// A line that ended an object may gain a comma where a member was added.
		index := strings.Index(rest, strings.TrimRight(line, ","))
		if index < 0 {
			t.Fatalf("the rewrite lost or reordered the line %q", line)
		}
		rest = rest[index+len(strings.TrimRight(line, ",")):]
	}

	files[other] = []byte(testUnclassified)
	_, _, refusals = amend(files, nil)
	if len(refusals) == 0 || !strings.Contains(strings.Join(refusals, "\n"), `a "seat": null outside the classes A to G`) {
		t.Errorf("an unclassified seat was not refused: %v", refusals)
	}
	delete(files, other)

	// The same seat with nothing that says whose it is.
	nameless := strings.Replace(testVectors, `"/data/session/id": "worker.session"`, `"/data/session/agent": "worker.agent"`, 1)
	_, _, refusals = amend(map[string][]byte{fixture: []byte(testFixture), vectors: []byte(nameless)}, nil)
	if len(refusals) == 0 || !strings.Contains(strings.Join(refusals, "\n"), "no session variable identifies this seat") {
		t.Errorf("a seat of no known session was not refused: %v", refusals)
	}

	// The companion table changes whole strings, the stated number of times.
	table := []machineChange{{vectors, "example-b", "s-example", "s-example-b", 1}}
	out, counts, refusals = amend(files, table)
	if len(refusals) != 0 || counts.machines != 1 || strings.Count(string(out[vectors]), `"s-example-b"`) != 1 {
		t.Errorf("companion change: refusals %v, %d strings", refusals, counts.machines)
	}
	table[0].count = 2
	if _, _, refusals = amend(files, table); len(refusals) != 1 || !strings.Contains(refusals[0], "appears 1 times") {
		t.Errorf("a companion row with the wrong count was not refused: %v", refusals)
	}
	table[0] = machineChange{"example-contracts/vectors/absent.json", "", "s-example", "s-example-b", 1}
	if _, _, refusals = amend(files, table); len(refusals) != 1 || !strings.Contains(refusals[0], "does not exist") {
		t.Errorf("a companion row for a missing file was not refused: %v", refusals)
	}
}
