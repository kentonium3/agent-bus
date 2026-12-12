package validate

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

var (
	secretName   = regexp.MustCompile(`(?:bearer|proof)[0-9]*$`)
	templateName = regexp.MustCompile(`\{([^{}]+)\}`)
	agoSource    = regexp.MustCompile(`^ago:[0-9]+(?:\.[0-9]+)?$`)
)

func (v *validation) checkVariables() []model.Finding {
	var findings []model.Finding
	fixtureGroups := make(map[string]vectorSteps)
	for _, group := range v.groups {
		if group.inFixture {
			fixtureGroups[group.file] = group
		}
	}
	fixtureVars := make(map[string]map[string]bool)
	var visit func(string) map[string]bool
	visit = func(name string) map[string]bool {
		if defined, exists := fixtureVars[name]; exists {
			return defined
		}
		fixture := v.pkg.Fixtures[name]
		if fixture == nil {
			return nil
		}
		fixtureVars[name] = nil // The loader reports cycles.
		defined := make(map[string]bool)
		if fixture.Extends != nil {
			maps.Copy(defined, visit(*fixture.Extends))
		}
		findings = append(findings, v.checkStepVariables(fixtureGroups[fixture.File], defined)...)
		fixtureVars[name] = defined
		return defined
	}

	for _, name := range slices.Sorted(maps.Keys(v.pkg.Fixtures)) {
		visit(name)
	}
	for _, group := range v.groups {
		if group.inFixture {
			continue
		}
		parent := visit(group.setup)
		if group.setup != "" && v.pkg.Fixtures[group.setup] == nil {
			findings = append(findings, finding(group.file, group.setupPointer, "8", fmt.Sprintf("unknown setup fixture %q", group.setup)))
		}
		defined := make(map[string]bool, len(parent))
		maps.Copy(defined, parent)
		findings = append(findings, v.checkStepVariables(group, defined)...)
	}
	return findings
}

func serviceVariable(name string) bool {
	return name == "unit.prefix" || name == "service.runtime_dir"
}

func (v *validation) checkStepVariables(group vectorSteps, defined map[string]bool) []model.Finding {
	for _, name := range []string{
		"root", "server.listen", "other.listen", "relay.connect", "missing.root", "loose.root", "closed.addr",
		"workspace.dir", "provider.program", "launch.wakefile", "worker.keyfile", "worker.keyfile2", "worker4.regfile", match.CurrentFormat,
	} {
		defined[name] = true
	}
	var findings []model.Finding
	for _, step := range group.steps {
		use := func(pointer, name string) {
			if serviceVariable(name) {
				if !strings.HasPrefix(pointer, "/subst/") && !strings.HasPrefix(pointer, "/cli/env/") &&
					!strings.HasPrefix(pointer, "/harness/args/env/") {
					findings = append(findings, finding(group.file, step.Pointer+pointer, "8", "service variable may only be used in env or subst"))
				}
				return
			}
			if name == match.CurrentFormat && v.formatErr != nil {
				findings = append(findings, finding(group.file, step.Pointer+pointer, "8", "cannot resolve current_format: "+v.formatErr.Error()))
				return
			}
			if !defined[name] && !strings.HasPrefix(name, "o.") && !secretName.MatchString(name) {
				findings = append(findings, finding(group.file, step.Pointer+pointer, "8", "variable used before it is defined"))
			}
		}
		define := func(pointer, name string) {
			if name == match.CurrentFormat || serviceVariable(name) {
				message := fmt.Sprintf("%s cannot bind reserved variable %s", group.subject(), name)
				findings = append(findings, finding(group.file, step.Pointer+pointer, "8", message))
				return
			}
			defined[name] = true
		}
		template := func(pointer, value string) {
			for _, match := range templateName.FindAllStringSubmatch(value, -1) {
				use(pointer, match[1])
			}
		}
		for selector, value := range step.Subst {
			pointer := "/subst/" + pointerPart(selector)
			prefix, name, typed := strings.Cut(value, ":")
			switch {
			case agoSource.MatchString(value):
				// Built-in substitution (slice 5), not a variable.
			case typed && prefix == "template":
				template(pointer, name)
			case typed && (prefix == "sha256" || prefix == "unix_ms" || prefix == "argv"):
				use(pointer, name)
			default:
				use(pointer, value)
			}
		}
		if step.CLI != nil {
			for key, value := range step.CLI.Env {
				pointer := "/cli/env/" + pointerPart(key)
				if serviceVariable(value) {
					use(pointer, value)
				}
				template(pointer, value)
			}
		}
		if step.HTTP != nil {
			var auth struct{ Bearer *string }
			if json.Unmarshal(step.HTTP.Auth, &auth) == nil && auth.Bearer != nil {
				use("/http/auth/bearer", *auth.Bearer)
			}
		}

		// Body matching binds first. Step inputs above can only use variables
		// that existed before the step.
		checkMatch := func(pointer string, bind, vars, templates, differs map[string]string) {
			for _, selector := range slices.Sorted(maps.Keys(bind)) {
				name := bind[selector]
				placeholder := "{" + name + "}"
				if before, after, capture := strings.Cut(templates[selector], placeholder); capture {
					location := pointer + "/templates/" + pointerPart(selector)
					if strings.Contains(after, placeholder) {
						findings = append(findings, finding(group.file, step.Pointer+location, "8", "template must contain the binding once"))
					} else {
						template(location, before)
						template(location, after)
					}
				}
				define(pointer+"/bind/"+pointerPart(selector), name)
			}
			for selector, name := range vars {
				use(pointer+"/vars/"+pointerPart(selector), name)
			}
			for selector, value := range templates {
				name, bound := bind[selector]
				if !bound || !strings.Contains(value, "{"+name+"}") {
					template(pointer+"/templates/"+pointerPart(selector), value)
				}
			}
			for selector, name := range differs {
				use(pointer+"/differs/"+pointerPart(selector), name)
			}
		}
		if step.Expect != nil {
			checkMatch("/expect", step.Expect.Bind, step.Expect.Vars, step.Expect.Templates, step.Expect.Differs)
		}
		if step.Store != nil {
			for i, record := range step.Store.Records {
				checkMatch(fmt.Sprintf("/store/records/%d", i), record.Bind, record.Vars, record.Templates, record.Differs)
			}
		}
		if step.Harness != nil {
			checkHarnessVariables(step.Harness, use, define)
		}
	}
	return findings
}

func checkHarnessVariables(h *model.HarnessStep, use, define func(string, string)) {
	var args struct {
		Into            string
		NotContainsVars []string `json:"not_contains_vars"`
		ChannelNonce    *string  `json:"channel_nonce"`
		StartRequest    bool     `json:"start_request"`
		Nonce           *string
	}
	if json.Unmarshal(h.Args, &args) != nil {
		return
	}
	switch h.Action {
	case "hosted_base_seed":
		// The managed action runs the inherited team_cli fixture chain.
		for _, name := range []string{"lead.agent", "lead.session", "worker.session"} {
			define("/harness/action", name)
		}
	case "hosted_fixture":
		var fixture struct{ Kind string }
		if json.Unmarshal(h.Args, &fixture) == nil && fixture.Kind == "target" {
			define("/harness/action", "hosted.program")
			define("/harness/action", "hosted.home")
		}
	case "server_log_assert", "stderr_assert":
		for i, name := range args.NotContainsVars {
			use(fmt.Sprintf("/harness/args/not_contains_vars/%d", i), name)
		}
	case "read_attempt":
		if args.ChannelNonce != nil {
			use("/harness/args/channel_nonce", *args.ChannelNonce)
		}
	case "channel_candidate_assert":
		if args.Nonce != nil {
			use("/harness/args/nonce", *args.Nonce)
		}
	case "file_inspect":
		var inspection struct {
			Expect struct {
				SHA256Var string `json:"sha256_var"`
			}
		}
		if json.Unmarshal(h.Args, &inspection) == nil && inspection.Expect.SHA256Var != "" {
			define("/harness/args/expect/sha256_var", inspection.Expect.SHA256Var)
		}
	}
	if args.Into == "" {
		return
	}
	var suffixes []string
	switch h.Action {
	case "read_file", "set_time", "proxy_start", "install_inspect":
		suffixes = []string{""}
	case "read_attempt":
		suffixes = []string{"", ".retry_key"}
		if args.StartRequest {
			suffixes = append(suffixes, ".request")
		}
	case "on_launch":
		suffixes = []string{"", ".conv", ".intent", ".digest", ".nonce", ".socket", ".terminal"}
	case "fake_provider":
		suffixes = []string{".conv", ".intent", ".digest", ".nonce"}
	case "provider_handover":
		suffixes = []string{"", ".receipt"}
	case "snapshot_inspect":
		suffixes = []string{"", ".sha256_12"}
	case "log_capture":
		suffixes = []string{""}
	case "release_fixture":
		suffixes = []string{".dir", ".manifest_sha256", ".release_id"}
	case "store_stamp":
		suffixes = []string{".format", ".generation"}
	case "run_until_marker":
		suffixes = []string{".pid", ".marker"}
	}
	for _, suffix := range suffixes {
		define("/harness/args/into", args.Into+suffix)
	}
}
