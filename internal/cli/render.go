package cli

import (
	"bytes"
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return MainWithHandlers(args, stdin, stdout, stderr, nil)
}

func MainWithHandlers(args []string, stdin io.Reader, stdout, stderr io.Writer, handlers Handlers) int {
	return MainWithClock(args, stdin, stdout, stderr, handlers, nil)
}

func MainWithClock(args []string, stdin io.Reader, stdout, stderr io.Writer, handlers Handlers, clock platform.Clock) int {
	inv, refusal := parseArgs(args)
	if inv.help {
		return printHelp(stdout, inv.command)
	}
	if refusal != nil {
		return render(stdout, inv.operation, Reply{}, refusal, inv.json)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if inv.method == "" {
		handler, ok := handlers[inv.operation]
		if !ok {
			return render(stdout, inv.operation, Reply{}, contract.ErrNotBuilt, inv.json)
		}
		options := make(map[string]string, len(inv.values))
		for key, values := range inv.values {
			options[key] = values[0]
		}
		result, err := handler(ctx, options, stdin)
		var reply Reply
		if err == nil {
			if text, ok := result.Data.(interface{ TextOutput() string }); ok && !inv.json {
				// Plain output stays pasteable, so warnings go to stderr first (D101).
				for _, warning := range result.Warnings {
					printWarning(stderr, Warning{Code: warning.Code, Message: contract.Message(warning.Code), Command: warning.Command})
				}
				return writeOutput(stdout, []byte(text.TextOutput()+"\n"), contract.ExitCode(result.Code))
			}
			reply = resultReply(inv.operation, result)
		}
		return render(stdout, inv.operation, reply, err, inv.json)
	}

	reply, err := inv.call(ctx, stdin, stderr, clock)
	reply = inv.exportRepair(reply, runtime.GOOS == "windows")
	if early, ok := errors.AsType[stderrRefusal](err); ok && !inv.json {
		var text bytes.Buffer
		exit := render(&text, inv.operation, Reply{}, early.Refusal, false)
		return writeOutput(stderr, append([]byte("agent-bus: "), text.Bytes()...), exit)
	}
	return render(stdout, inv.operation, reply, err, inv.json)
}

// A stderrRefusal is reported before any protocol output: plain output puts
// it on stderr and leaves stdout empty. Only the attended start's
// terminal_required refusal uses it. JSON output is unchanged.
type stderrRefusal struct{ *contract.Refusal }

func (r stderrRefusal) Unwrap() error { return r.Refusal }

func (inv invocation) call(ctx context.Context, stdin io.Reader, stderr io.Writer, clock platform.Clock) (Reply, error) {
	if stdin != nil {
		stdin = interruptibleReader{ctx, stdin}
	}
	req, err := inv.request(stdin)
	if err != nil {
		if ctx.Err() != nil {
			return Reply{}, contract.Refuse(contract.CodeInterrupted)
		}
		return Reply{}, err
	}
	local, err := DefaultLocal()
	if err != nil {
		if stderr != nil { // A host hook often runs with no home folder set.
			_, _ = io.WriteString(stderr, "agent-bus: this account has no home folder set. Set HOME, or XDG_CONFIG_HOME and XDG_STATE_HOME.\n")
		}
		return Reply{}, err
	}
	local.markParticipant(inv.operation)
	client := NewClient(local, clock)
	if inv.operation == "signal.emit" {
		return client.emitSignal(ctx, inv.command, req, inv.values["credential-file"][0], inv.values["root"] != nil)
	}
	if inv.keyed {
		options := make(map[string]string, len(inv.values))
		for key, values := range inv.values {
			options[key] = values[0]
		}
		w := writeCommand{Request: req, Options: options, Stdin: stdin, Stderr: stderr}
		if inv.operation == "seat.start" || inv.operation == "session.stop" {
			// Only a seat and --new that were both typed name a seat whose unknown
			// history the start may replace (S4). A seat the menu picks is never captured.
			if inv.operation == "seat.start" && options["seat"] != "" && inv.values["new"] != nil {
				options[explicitNewOption] = options["seat"]
			}
			return seatWrite(client, ctx, w)
		}
		return client.executeWrite(ctx, w)
	}
	if inv.operation == "seat.status" && inv.values["conversation"] == nil {
		return client.reconcileSeat(ctx, req)
	}
	reply, err := client.callUnkeyed(ctx, inv.command, req, inv.values["root"] != nil, inv.values["conversation"] != nil)
	if inv.operation == "seat.questions" && err == nil && reply.Code == contract.CodeOK {
		return client.localQuestions(reply)
	}
	return reply, err
}

// The typed start and stop. Tests read the options they are given.
var seatWrite = (*Client).seatWrite

type interruptibleReader struct {
	ctx context.Context
	src io.Reader
}

func (r interruptibleReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	type result struct {
		n   int
		err error
	}
	buf := make([]byte, len(p))
	done := make(chan result, 1)
	go func() {
		n, err := r.src.Read(buf)
		done <- result{n, err}
	}()
	select {
	case <-r.ctx.Done():
		return 0, r.ctx.Err()
	case res := <-done:
		return copy(p, buf[:res.n]), res.err
	}
}

func resultReply(operation string, result contract.Result) Reply {
	return Reply{Code: result.Code, Raw: contract.Envelope(operation, result), humanCommand: result.HumanCommand}
}

func render(w io.Writer, operation string, reply Reply, err error, asJSON bool) int {
	if operation == "" {
		operation = "cli.unresolved"
	}
	if err != nil || reply.Code == "" {
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) {
			refusal = contract.Refuse(contract.CodeInternalError)
		}
		reply = Reply{Code: refusal.Code, Raw: contract.RefusalEnvelope(operation, refusal)}
	}
	if len(reply.Raw) == 0 {
		result := contract.Result{Code: reply.Code, Scope: reply.Scope, Replayed: reply.Replayed}
		if len(reply.Data) != 0 {
			result.Data = reply.Data
		}
		var attempt []any
		if len(reply.Attempt) != 0 {
			attempt = []any{reply.Attempt}
		}
		if contract.Status(reply.Code) == "ok" {
			reply.Raw = contract.Envelope(operation, result, attempt...)
			if len(reply.Warnings) > 0 {
				var envelope map[string]json.RawMessage
				_ = json.Unmarshal(reply.Raw, &envelope)
				envelope["warnings"] = jsonValue(reply.Warnings)
				reply.Raw = jsonValue(envelope)
			}
		} else {
			refusal := contract.Refuse(reply.Code).WithData(result.Data).WithCommand(reply.Command).WithScope(result.Scope)
			refusal.RetryAfter = reply.RetryAfter
			reply.Raw = contract.RefusalEnvelope(operation, refusal, attempt...)
		}
	}
	exit := contract.ExitCode(reply.Code)
	if asJSON {
		line := append(bytes.Clone(bytes.TrimRight(reply.Raw, " \t\r\n")), '\n')
		return writeOutput(w, line, exit)
	}

	if operation == "enroll.advance" {
		return renderEnroll(w, reply, exit)
	}
	if operation == "seat.questions" && reply.Code == contract.CodeOK {
		return writeOutput(w, []byte(questionsText(reply.Raw)), exit)
	}

	var decoded decodedReply
	if err := jsonv2.Unmarshal(reply.Raw, &decoded); err != nil {
		return writeOutput(w, []byte(contract.Message(reply.Code)+"\n"), exit)
	}
	var human bytes.Buffer
	fmt.Fprintf(&human, "%s: %s\n", reply.Code, contract.Message(reply.Code))
	for _, warning := range decoded.Warnings {
		printWarning(&human, warning)
	}
	if operation == "signal.status" && reply.Code == contract.CodeOK {
		writeSignalStatus(&human, decoded.Data)
	} else if len(decoded.Data) != 0 && !bytes.Equal(bytes.TrimSpace(decoded.Data), []byte("null")) {
		if json.Indent(&human, decoded.Data, "", "  ") == nil {
			human.WriteByte('\n')
		}
	}
	if operation == "install.configure" && contract.Status(reply.Code) == "ok" {
		writeAgents(&human, decoded.Data)
	}
	var confirm struct {
		Digest string `json:"expected_digest"`
	}
	if operation == "controller.restore" && reply.Code == contract.CodeConfirmationRequired &&
		json.Unmarshal(decoded.Data, &confirm) == nil && confirm.Digest != "" {
		// Restore has no --dry-run: its preview is this refusal. The JSON
		// reply keeps the catalogue's sentence, which is frozen.
		fmt.Fprintf(&human, "Rerun the same restore command with --confirm %s.\n", confirm.Digest)
	} else if decoded.NextStep != nil {
		fmt.Fprintln(&human, decoded.NextStep.Text)
		if decoded.NextStep.Command != "" {
			fmt.Fprintln(&human, decoded.NextStep.Command)
		}
	}
	var refused struct{ Role, Reason, Backup string }
	if operation == "install.configure" && reply.Code == contract.CodeUnsafeLocation && json.Unmarshal(decoded.Data, &refused) == nil {
		switch refused.Role {
		case "rc_file":
			fmt.Fprintln(&human, "The shell startup file is a link or is not a regular file, or it changed during the run, so it was left as it is. "+
				"Run again without --alias to see the alias line, then add the alias line to the file the link points at.")
		case "skill":
			if decoded.NextStep != nil && decoded.NextStep.Command != "" {
				// Refused after the checks: the config and the registration are written.
				fmt.Fprintln(&human, "A skill file became a link or could not be read or written, so it was left as it is. "+
					"The client config and the agent's registration are in place. Fix the cause, then run the same command again: a re-run is safe.")
				break
			}
			fmt.Fprintln(&human, "A skill folder or file is a link, or overlaps a file this run reads, so nothing was written. "+
				"If CLAUDE_CONFIG_DIR names a tree whose skills folder is a link to another tree's, run again without CLAUDE_CONFIG_DIR: "+
				"that tree already gets the skill through the link. Otherwise replace the link with a real folder.")
		case "codex_config":
			if refused.Reason == "unsupported_form" {
				fmt.Fprintln(&human, "The installer stopped at the agent-bus server entry in Codex's config.toml. Either the entry is in a form the installer does not edit, "+
					"or config.toml is a link (for example one managed by dotfiles) or cannot be read, the backup could not be made, "+
					"the file changed during the install, or the write failed. The file may or may not have changed: check it. "+
					"Fix the cause, then run the same command again: a re-run is safe.")
			}
			if refused.Backup != "" {
				fmt.Fprintf(&human, "The copy of config.toml from before the write is %s\n", refused.Backup)
			}
		}
	}
	var attempt string
	if (decoded.NextStep == nil || decoded.NextStep.Command == "") && json.Unmarshal(decoded.Attempt, &attempt) == nil && attempt != "" {
		// No command carries the attempt id, so print it for the operator (D111).
		fmt.Fprintf(&human, "attempt: %s\n", attempt)
	}
	if reply.humanCommand != "" {
		fmt.Fprintln(&human, reply.humanCommand)
	}
	return writeOutput(w, human.Bytes(), exit)
}

// writeAgents adds the lines of install configure --agents: the agent's
// registration, one line for each skill, and the claude alias.
func writeAgents(w io.Writer, raw json.RawMessage) {
	var data struct {
		Registration string `json:"registration"`
		Command      string `json:"registration_command"`
		Skills       []struct{ Provider, File, Result, Backup string }
		Alias        *struct {
			State, Line string
			File        string `json:"rc_file"`
		}
		Codex *struct{ File, Case, Backup, Readback string } `json:"codex_config"`
	}
	if json.Unmarshal(raw, &data) != nil || data.Registration == "" {
		return
	}
	fmt.Fprintf(w, "agent: %s\n", data.Registration)
	if data.Command != "" {
		fmt.Fprintf(w, "To register it, run:\n  %s\n", data.Command)
	}
	for _, skill := range data.Skills {
		fmt.Fprintf(w, "%s skill: %s %s", skill.Provider, skill.Result, skill.File)
		if skill.Backup != "" {
			fmt.Fprintf(w, " (backup: %s)", skill.Backup)
		}
		fmt.Fprintln(w)
	}
	switch alias := data.Alias; {
	case alias == nil:
	case alias.State == "unavailable":
		fmt.Fprintln(w, "claude alias: not offered on Windows.")
	case alias.State != "offered":
		fmt.Fprintf(w, "claude alias: %s in %s:\n  %s\n", alias.State, alias.File, alias.Line)
	case alias.File == "":
		fmt.Fprintf(w, "claude alias: not applied. To use it, add this line to your shell's startup file:\n  %s\n", alias.Line)
	default:
		fmt.Fprintf(w, "claude alias: not applied. To use it, add this line to %s, or run again with --alias:\n  %s\n", alias.File, alias.Line)
	}
	if codex := data.Codex; codex != nil { // D134: the case, the file, the backup when there is one, the readback
		fmt.Fprintf(w, "codex server entry: %s %s", codex.Case, codex.File)
		if codex.Backup != "" {
			fmt.Fprintf(w, " (backup: %s)", codex.Backup)
		}
		fmt.Fprintf(w, ", readback: %s\n", codex.Readback)
	}
}

func printWarning(w io.Writer, warning Warning) {
	fmt.Fprintf(w, "agent-bus: %s: %s\n", warning.Code, warning.Message)
	if warning.Command != "" {
		fmt.Fprintln(w, warning.Command)
	}
}

func writeOutput(w io.Writer, data []byte, exit int) int {
	if w == os.Stdout {
		// Let a broken stdout pipe reach the write error and exit-code path.
		_, stop := signal.NotifyContext(context.Background(), syscall.SIGPIPE)
		defer stop()
	}
	if n, err := w.Write(data); err != nil || n != len(data) {
		return 1
	}
	return exit
}

// seatAttachHandler runs seat attach. Until a file's init sets it, the
// command has no handler and answers that it is not built.
var seatAttachHandler Handler

// LocalHandlers adapts the controller runner and defers server family wiring
// until controller configure has passed grammar validation.
func LocalHandlers(configure func() Handler, run func(context.Context, string) error, install, migrate, restore, compact Handler, additional ...Handlers) Handlers {
	handlers := Handlers{
		"controller.configure": func(
			ctx context.Context,
			opts map[string]string,
			stdin io.Reader,
		) (result contract.Result, err error) {
			defer func() {
				switch failure := recover(); failure {
				case nil:
				case contract.ErrNotBuilt:
					err = contract.ErrNotBuilt
				default:
					panic(failure)
				}
			}()
			return configure()(ctx, opts, stdin)
		},
		"controller.run": func(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
			root := opts["root"]
			return contract.Result{Code: contract.CodeOK, Data: map[string]string{"root": root}}, run(ctx, root)
		},
		"controller.migrate": migrate,
		"controller.restore": restore,
		"controller.compact": compact,
		"install.configure":  install,
		"enroll.advance":     enrollAdvance,
		"autostart.run":      autostartRun,
		"status.line":        statusLine,
		"seat.list":          seatList,
	}
	if seatAttachHandler != nil {
		handlers["seat.attach"] = seatAttachHandler
	}
	for _, group := range additional {
		for operation, handler := range group {
			handlers[operation] = handler
		}
	}
	return handlers
}
