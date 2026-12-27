package contract

// Returned commands: the command lines that a refusal's next step, a notice or
// the wake hint tells the reader to run (D111).
//
// Every argument is a plain string that the caller has already validated: an
// id, a program id or a kind that has passed its closed pattern or list. The
// builders do not quote or check them. Never pass caller text such as a
// subject or a body; a value only the agent can choose is a placeholder.

// Placeholders are the values in a returned command that need the agent's
// judgment. A builder writes each one in single quotes, because an unquoted
// one is a shell redirection.
const (
	PlaceholderOutcome   = "<outcome>"
	PlaceholderAssignee  = "<assignee>"
	PlaceholderSubject   = "<subject>"
	PlaceholderMessage   = "<message>"
	PlaceholderStatement = "<statement>" // D135: the role_owner_ambiguous command.
)

var Placeholders = []string{PlaceholderOutcome, PlaceholderAssignee, PlaceholderSubject, PlaceholderMessage, PlaceholderStatement}

const bodyFromStdin = " --body-file -"

func placeholder(name string) string { return "'" + name + "'" }

func BeginWorkCommand(conversation, delivery string) string {
	return "agent-bus work begin --conversation " + conversation + " --delivery " + delivery
}

func FinishWorkCommand(conversation, request string) string {
	return "agent-bus work finish --conversation " + conversation + " --request " + request +
		" --outcome " + placeholder(PlaceholderOutcome) + bodyFromStdin
}

func ReplyCommand(conversation string) string {
	return "agent-bus message reply --conversation " + conversation +
		" --reply-to " + placeholder(PlaceholderMessage) + bodyFromStdin
}

// AssignWorkCommand names the assignee placeholder when assignee is empty,
// which is when no single session is known.
func AssignWorkCommand(conversation, assignee string) string {
	if assignee == "" {
		assignee = placeholder(PlaceholderAssignee)
	}
	return "agent-bus work assign --conversation " + conversation + " --assignee " + assignee +
		" --subject " + placeholder(PlaceholderSubject) + bodyFromStdin
}

func ProgramSendCommand(conversation, program, kind string) string {
	return "agent-bus message send --conversation " + conversation + " --program " + program +
		" --kind " + kind + bodyFromStdin
}

func ReadMessagesCommand(conversation string) string {
	return "agent-bus message read --conversation " + conversation
}

func InspectInstructionsCommand(conversation string) string {
	return "agent-bus governance inspect --conversation " + conversation
}

// RemovalPreviewCommand leaves out --conversation when conversation is empty,
// which is the operator's form. A session caller must pass its own, or the
// preview runs with the operator's credential.
func RemovalPreviewCommand(conversation, session string) string {
	if conversation != "" {
		conversation = " --conversation " + conversation
	}
	return "agent-bus session remove" + conversation + " --session " + session + " --dry-run"
}
