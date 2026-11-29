package validate

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

var (
	secretName   = regexp.MustCompile(`(?:bearer|proof)[0-9]*$`)
	templateName = regexp.MustCompile(`\{([^{}]+)\}`)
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
		findings = append(findings, checkStepVariables(fixtureGroups[fixture.File], defined)...)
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
		findings = append(findings, checkStepVariables(group, defined)...)
	}
	return findings
}

func checkStepVariables(group vectorSteps, defined map[string]bool) []model.Finding {
	for _, name := range []string{
		"root", "server.listen", "other.listen", "relay.connect", "missing.root", "loose.root", "closed.addr",
		"workspace.dir", "provider.program", "worker.keyfile", "worker.keyfile2", "worker4.regfile",
	} {
		defined[name] = true
	}
	var findings []model.Finding
	for _, step := range group.steps {
		use := func(name string) {
			if !defined[name] && !strings.HasPrefix(name, "o.") && !secretName.MatchString(name) {
				message := fmt.Sprintf("variable %q used before it is defined", name)
				findings = append(findings, finding(group.file, step.Pointer, "8", message))
			}
		}
		template := func(value string) {
			for _, match := range templateName.FindAllStringSubmatch(value, -1) {
				use(match[1])
			}
		}
		for _, value := range step.Subst {
			prefix, name, typed := strings.Cut(value, ":")
			switch {
			case typed && prefix == "template":
				template(name)
			case typed && (prefix == "sha256" || prefix == "unix_ms" || prefix == "argv"):
				use(name)
			default:
				use(value)
			}
		}
		if step.HTTP != nil {
			var auth struct{ Bearer *string }
			if json.Unmarshal(step.HTTP.Auth, &auth) == nil && auth.Bearer != nil {
				use(*auth.Bearer)
			}
		}

		// Body matching binds first. Step inputs above can only use variables
		// that existed before the step.
		match := func(bind, vars, templates, differs map[string]string) {
			for _, name := range bind {
				defined[name] = true
			}
			for _, name := range vars {
				use(name)
			}
			for _, value := range templates {
				template(value)
			}
			for _, name := range differs {
				use(name)
			}
			for _, name := range differs {
				defined[name] = true
			}
		}
		if step.Expect != nil {
			match(step.Expect.Bind, step.Expect.Vars, step.Expect.Templates, step.Expect.Differs)
		}
		if step.Store != nil {
			for _, record := range step.Store.Records {
				match(record.Bind, record.Vars, record.Templates, record.Differs)
			}
		}
		if step.Harness != nil {
			checkHarnessVariables(step.Harness, defined, use)
		}
	}
	return findings
}

func checkHarnessVariables(h *model.HarnessStep, defined map[string]bool, use func(string)) {
	var args struct {
		Into            string
		NotContainsVars []string `json:"not_contains_vars"`
	}
	if json.Unmarshal(h.Args, &args) != nil {
		return
	}
	switch h.Action {
	case "server_log_assert", "stderr_assert":
		for _, name := range args.NotContainsVars {
			use(name)
		}
	}
	if args.Into == "" {
		return
	}
	var suffixes []string
	switch h.Action {
	case "read_file", "set_time", "proxy_start":
		suffixes = []string{""}
	case "read_attempt":
		suffixes = []string{"", ".retry_key"}
	case "on_launch":
		suffixes = []string{"", ".conv", ".intent", ".digest", ".nonce"}
	case "fake_provider":
		suffixes = []string{".conv", ".intent", ".digest", ".nonce"}
	case "provider_handover":
		suffixes = []string{"", ".receipt"}
	}
	for _, suffix := range suffixes {
		defined[args.Into+suffix] = true
	}
}
