package cli

var slice2Commands = []command{
	define("session.offer", post, sessionOrOperatorBearer, 200, true, "[conversation:C] selection:HANDLE project:P role:R", ""),
	define("session.cancel", post, baseBearer, 200, true, "intent:J", ""),
	define("governance.inspect", get, sessionOrOperatorBearer, 200, false, "[conversation:C] [project:P] [role:R] [scope:SCOPE] [base:C]", ""),
	define("governance.status", get, sessionOrOperatorBearer, 200, false, "[conversation:C] [project:P]", ""),
	define("program.configure", post, operatorBearer, 200, true, "export-file:F", ""),
	define("program.read", get, sessionBearer, 200, false, "conversation:C program:P [after:SEQ] [limit:N] [wait:S]", ""),
	define("program.status", get, sessionOrOperatorBearer, 200, false, "[conversation:C] program:P", ""),
	define("identity.renew", post, baseOrSessionBearer, 200, true, "[conversation:C]", ""),
	define("identity.list", get, operatorBearer, 200, false, "", ""),
}

func init() {
	for _, cmd := range slice2Commands {
		resultShapes[cmd.operation] = resultDefs.forms(readResultSchema("cli", cmd.operation), false)
	}
}
