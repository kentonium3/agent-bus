package api

// Later seat packages register their owner wiring from their own files (WP09
// seat_alert_wiring.go, WP10 seat_questions_wiring.go). wire runs each once.
var wireSeatAlerts, wireSeatQuestions func(*components)

// wireSeatEntry connects the seat owner and governance for the seat grant,
// then runs the later seat packages' wiring.
func wireSeatEntry(app *components) *components {
	app.Governance.SetSeats(app.Membership)
	app.Membership.SetSeatGrants(app.Governance)
	for _, register := range []func(*components){wireSeatAlerts, wireSeatQuestions} {
		if register != nil {
			register(app)
		}
	}
	return app
}
