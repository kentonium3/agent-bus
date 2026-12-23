package core

import "testing"

// Risk: the one launch line an operator pastes runs against the wrong client
// profile, or a path with a space or quote splits or injects into the shell
// (C-6). The cases are the entry-profile vector's.
func TestOperatorProfileRendering(t *testing.T) {
	const start = "agent-bus start --seat desk"
	for _, tc := range []struct {
		name       string
		profile    *OperatorProfile
		powershell bool
		want       string
	}{
		{"default", nil, false, start},
		{"default-powershell", nil, true, start},
		{"posix", &OperatorProfile{"/profiles/team/config", "/profiles/team/state"}, false,
			"XDG_CONFIG_HOME=/profiles/team/config XDG_STATE_HOME=/profiles/team/state " + start},
		{"posix-spaces", &OperatorProfile{"/profiles/Team Config", "/profiles/Team State"}, false,
			"XDG_CONFIG_HOME='/profiles/Team Config' XDG_STATE_HOME='/profiles/Team State' " + start},
		{"posix-quote", &OperatorProfile{"/p/it's", "/p/$(x)"}, false,
			`XDG_CONFIG_HOME='/p/it'\''s' XDG_STATE_HOME='/p/$(x)' ` + start},
		{"powershell", &OperatorProfile{`C:\Team Config`, `C:\Team State`}, true,
			`$env:XDG_CONFIG_HOME='C:\Team Config'; $env:XDG_STATE_HOME='C:\Team State'; ` + start},
		{"powershell-quotes", &OperatorProfile{`C:\it's`, `C:\a’b`}, true,
			`$env:XDG_CONFIG_HOME='C:\it''s'; $env:XDG_STATE_HOME='C:\a’’b'; ` + start},
	} {
		if got := OperatorCommand(tc.profile, tc.powershell, start); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, tc.want)
		}
	}
}
