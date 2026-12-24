package cli

// seat add runs on the seat's machine and has no bus route of its own: its
// handler orchestrates existing operations (C-5). The seats root and the clone
// settings are constants, never options (C-001).
func init() {
	commands = append(commands, define("seat.add", "", noBearer, 0, false, "project:P role:R [seat:SEAT] [repo:OWNER/NAME] [workspace:P] [conversation:C] [provider-exited]", ""))
	commandDescriptions["seat.add"] = "Add a seat on this machine: record it, clone its workspace from the project's repo list (or use --workspace), approve it, and print the one launch line that starts it. With --conversation and --workspace it adopts the hand-started session on that conversation as the seat; --provider-exited declares that the session's provider has exited, so its credential moves to the seat."
}
