package main

import (
	"maps"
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
    },
    {
      "id": "example-m",
      "steps": [
        {
          "http": {"method": "GET", "path": "/v1/controller/status", "auth": {"bearer": "operator.bearer"}},
          "expect": {
            "body": {
              "data": {
                "families": [
                  {"name": "membership/agents", "kind": "record", "records": 0},
                  {"name": "membership/join_intents", "kind": "record", "records": 0},
                  {"name": "membership/seats", "kind": "record", "records": 0},
                  {"name": "storage/meta", "kind": "record", "records": 1}
                ]
              }
            },
            "ignore": ["/data/families/0/records", "/data/families/2/records"],
            "bind": {
              "/data/families/3/records": "example.count"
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
		{vectors, "M rows after join_intents", `{"name": "membership/join_intents", "kind": "record", "records": 0},
                  {"name": "membership/join_seats", "kind": "index", "records": 0},
                  {"name": "membership/seat_numbers", "kind": "record", "records": 0},
                  {"name": "membership/seats", "kind": "record", "records": 0},`},
		{vectors, "M ignores the new counts where the seats count is ignored, and moves it", `"ignore": ["/data/families/0/records", "/data/families/2/records", "/data/families/3/records", "/data/families/4/records"],`},
		{vectors, "M moves a later count pointer", `"/data/families/5/records": "example.count"`},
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
		if strings.Contains(line, `"seat": null`) || strings.Contains(line, "seat none") || strings.Contains(line, `"by": "worker"`) || strings.Contains(line, `"command": null`) ||
			strings.Contains(line, `"/data/families/`) {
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

	// Class M: one array, one moved bind pointer and one moved ignore pointer,
	// two new ignored counts; a read that compares the seats count is refused.
	if counts.m != 1 || counts.mMoved != 2 || counts.mIgnored != 2 || len(counts.mFiles) != 1 {
		t.Errorf("class M counts = %d arrays, %d moved, %d ignored, %d files", counts.m, counts.mMoved, counts.mIgnored, len(counts.mFiles))
	}
	compared := strings.Replace(testVectors, `, "/data/families/2/records"],`, `],`, 1)
	_, _, refusals = amend(map[string][]byte{fixture: []byte(testFixture), vectors: []byte(compared)}, nil)
	if len(refusals) != 1 || !strings.Contains(refusals[0], "class M: this read compares the count of membership/seats") {
		t.Errorf("a compared seats count was not refused: %v", refusals)
	}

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

// Two of the vectors class N lists, cut down: a plan, and a migration with its journal.
const testFormatNine = `{
  "vectors": [
    {
      "id": "mig-plan-format-2",
      "steps": [
        {
          "expect": {
            "body": {
              "data": {
                "to_version": 8,
                "pending": [
                  {"from": 6, "to": 7, "name": "format-7"},
                  {"from": 7, "to": 8, "name": "format-8"}
                ]
              }
            }
          }
        }
      ]
    },
    {
      "id": "mig-journal-applied",
      "steps": [
        {
          "expect": {
            "body": {
              "data": {
                "to_version": 8,
                "steps": [
                  {"from": 7, "to": 8, "name": "format-8", "generation_before": 6, "generation_after": 7}
                ]
              }
            },
            "ignore": ["/data/steps/0/generation_after"]
          }
        },
        {
          "expect": {
            "body": {
              "data": {
                "rows": [
                  {"sequence": 6, "from_version": 6, "to_version": 7, "generation_after": 6, "result": "applied"},
                  {"sequence": 7, "from_version": 7, "to_version": 8, "generation_after": 7, "result": "applied"}
                ]
              }
            },
            "ignore": [
              "/data/rows/0/result",
              "/data/rows/1/result"
            ]
          }
        }
      ]
    }
  ]
}
`

// Risk: class N changes a byte that is not the format-9 step, its journal row,
// the ignore rules of the entry before it or a listed value; or passes over a
// listed vector that names no format-8 site.
func TestAmendD135FormatNine(t *testing.T) {
	const file = "slice-5-contracts/vectors/migrate-report.json"
	out, counts, refusals := amend(map[string][]byte{file: []byte(testFormatNine)}, nil)
	if len(refusals) != 0 {
		t.Fatalf("class N was refused: %v", refusals)
	}
	if counts.nVectors != 2 || counts.nSteps != 2 || counts.nRows != 1 || counts.nIgnored != 2 || counts.nLiterals != 2 {
		t.Errorf("class N counts = %+v", counts)
	}
	want := testFormatNine
	for _, change := range [][2]string{
		{"\"to_version\": 8,\n", "\"to_version\": 9,\n"},
		{`{"from": 7, "to": 8, "name": "format-8"}`, `{"from": 7, "to": 8, "name": "format-8"},
                  {"from": 8, "to": 9, "name": "format-9"}`},
		{`"generation_before": 6, "generation_after": 7}`, `"generation_before": 6, "generation_after": 7}, {"from": 8, "to": 9, "name": "format-9", "generation_before": 7, "generation_after": 8}`},
		{`["/data/steps/0/generation_after"]`, `["/data/steps/0/generation_after", "/data/steps/1/generation_after"]`},
		{`"to_version": 8, "generation_after": 7, "result": "applied"}`, `"to_version": 8, "generation_after": 7, "result": "applied"},
                  {"sequence": 8, "from_version": 8, "to_version": 9, "generation_after": 8, "result": "applied"}`},
		{`"/data/rows/1/result"`, `"/data/rows/1/result",
              "/data/rows/2/result"`},
	} {
		if !strings.Contains(want, change[0]) {
			t.Fatalf("the test input lacks %s", change[0])
		}
		want = strings.ReplaceAll(want, change[0], change[1])
	}
	if got := string(out[file]); got != want {
		t.Errorf("class N wrote:\n%s\nwant:\n%s", got, want)
	}
	stale := strings.ReplaceAll(testFormatNine, `"to": 8, "name": "format-8"`, `"to": 7, "name": "format-7"`)
	if _, _, refusals = amend(map[string][]byte{file: []byte(stale)}, nil); len(refusals) != 1 || !strings.Contains(refusals[0], "mig-plan-format-2: class N: the vector names no format-8 site") {
		t.Errorf("a listed vector with no format-8 site was not refused: %v", refusals)
	}
}

const testFormatNineSix = `{
  "vectors": [
    {
      "id": "in-rollback-store-written",
      "title": "Example with 8 in the title",
      "steps": [
        {"harness": {"action": "release_fixture", "args": {"into": "old", "binary": "secondary", "version": "1.0.0", "store_format": 2}}},
        {"harness": {"action": "release_fixture", "args": {"into": "new", "binary": "primary", "version": "1.1.0", "store_format": 9}}},
        {"expect": {"body": {"data": {"plan": {"target_format": 8, "release": {"store_format": 8}, "store": {"format": 8, "generation": 8}}, "live": {"binary_format": 8}, "count": 8}}}},
        {}, {}, {}, {}, {}, {}, {},
        {"harness": {"action": "store_record_replace_member", "args": {"member": "generation", "expect": 7, "value": 8}}},
        {"harness": {"action": "store_stamp", "args": {"expect": {"format": 8, "generation": 8}}}}
      ]
    },
    {"id": "example-no-format", "steps": [{"harness": {"args": {"value": 8}}}]}
  ]
}
`

// Risk: class N raises a slice-6 number that is not a store format, or leaves
// one that is.
func TestAmendD135FormatNineSliceSix(t *testing.T) {
	const file = "slice-6-contracts/vectors/install-rollback.json"
	out, counts, refusals := amend(map[string][]byte{file: []byte(testFormatNineSix)}, nil)
	if len(refusals) != 0 {
		t.Fatalf("class N was refused: %v", refusals)
	}
	if counts.nSixVectors != 1 || counts.nVectors != 0 || counts.nLiterals != 3 ||
		!maps.Equal(counts.nSix, map[string]int{"store_format": 2, "target_format": 1, "format": 2, "binary_format": 1}) {
		t.Errorf("class N counts = %+v", counts)
	}
	want := testFormatNineSix
	for _, change := range [][2]string{
		{`"store_format": 9`, `"store_format": 10`},
		{`"target_format": 8, "release": {"store_format": 8}, "store": {"format": 8,`, `"target_format": 9, "release": {"store_format": 9}, "store": {"format": 9,`},
		{`"binary_format": 8`, `"binary_format": 9`},
		{`"expect": 7, "value": 8`, `"expect": 8, "value": 9`},
		{`{"format": 8, "generation": 8}}}}`, `{"format": 9, "generation": 9}}}}`},
	} {
		if !strings.Contains(want, change[0]) {
			t.Fatalf("the test input lacks %s", change[0])
		}
		want = strings.ReplaceAll(want, change[0], change[1])
	}
	if got := string(out[file]); got != want {
		t.Errorf("class N wrote:\n%s\nwant:\n%s", got, want)
	}
	odd := strings.ReplaceAll(testFormatNineSix, `"store_format": 2`, `"store_format": 7`)
	if _, _, refusals = amend(map[string][]byte{file: []byte(odd)}, nil); len(refusals) != 1 || !strings.Contains(refusals[0], "class N: a store format that is not 2, 8 or 9") {
		t.Errorf("an unknown store format was not refused: %v", refusals)
	}
}
