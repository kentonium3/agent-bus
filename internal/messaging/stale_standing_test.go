package messaging

import "testing"

// Risk: a seat whose project acknowledgement went stale is locked out of its
// own writes (AD-4, K-3). Project standing is advisory: every gated write by a
// stale caller succeeds. The real lifecycle (republish, then write) is owned by
// the gov-stale-* vectors; this pins each handler without a standing gate.
func TestStaleProjectStandingGatesNoWrite(t *testing.T) {
	for _, name := range []string{"message.send", "message.reply", "work.assign", "work.begin", "work.finish", "work.defer"} {
		t.Run(name, func(t *testing.T) {
			f := newWorkTest(t)
			question := f.publish("question", workerID)
			actor, grant := workerID, "respond"
			var body data
			switch name {
			case "message.send":
				actor, grant = leadID, "send"
				body = discussionBody("question", workerID)
			case "message.reply":
				body = data{"reply_to": question.ID, "body": "Example reply."}
			case "work.assign":
				actor = leadID
				body = data{"assignee": workerID, "subject": "Example task", "body": "Example request."}
			case "work.begin", "work.finish", "work.defer":
				request, delivery := f.assign(nil)
				body = data{"delivery": delivery}
				switch name {
				case "work.finish":
					f.begin(delivery)
					body = data{"request": request.ID, "outcome": "completed", "body": "Example result."}
				case "work.defer":
					f.begin(delivery)
					body["no_external_effect"] = true
				}
			}

			setCurrent(f.messagingTest, false)
			switch name {
			case "message.send", "message.reply":
				f.messagingTest.ok(name, principal(actor, grant), body, nil)
			default:
				f.ok(name, actor, body)
			}
		})
	}
}
