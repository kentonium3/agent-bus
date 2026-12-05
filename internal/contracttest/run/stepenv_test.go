package run

import (
	"slices"
	"testing"
)

func TestWindowsStepEnv(t *testing.T) {
	dirs := actorDirs{home: "actor-home", config: "actor-config", state: "actor-state"}
	base := []string{"PATH=runner-path", "HOME=actor-home", "XDG_CONFIG_HOME=actor-config", "XDG_STATE_HOME=actor-state"}
	windows := append(slices.Clone(base), "SystemRoot=runner-root")
	cache, empty := "runner-cache", ""
	withCache := append(slices.Clone(windows), "PSModuleAnalysisCachePath=runner-cache")
	runner := []string{
		"PATH=runner-path", "HOME=runner-home", "SystemRoot=runner-root", "PSModuleAnalysisCachePath=runner-cache",
		"LOCALAPPDATA=runner-local", "USERPROFILE=runner-profile", "PSModulePath=runner-modules", "TEMP=runner-temp",
	}

	for _, tt := range []struct {
		name, goos string
		args       []string
		service    bool
		cache      *string
		want       []string
	}{
		{"install register", "windows", []string{"install", "register"}, false, &cache, withCache},
		{"controller start", "windows", []string{"controller", "start"}, false, &cache, withCache},
		{"controller stop", "windows", []string{"controller", "stop"}, false, &cache, withCache},
		{"start", "windows", []string{"start"}, false, &cache, windows},
		{"install without subcommand", "windows", []string{"install"}, false, &cache, windows},
		{"controller status", "windows", []string{"controller", "status"}, false, &cache, windows},
		{"cache unset", "windows", []string{"install", "register"}, false, nil, windows},
		{"cache empty", "windows", []string{"install", "register"}, false, &empty, windows},
		{"linux", "linux", []string{"install", "register"}, false, &cache, base},
		{"darwin", "darwin", []string{"install", "register"}, false, &cache, base},
		// Characterisation of pre-existing behaviour for service scheduler steps.
		{"service install register", "windows", []string{"install", "register"}, true, &cache, slices.Concat(runner, base)},
		{"service controller status", "windows", []string{"controller", "status"}, true, &cache, windows},
	} {
		t.Run(tt.name, func(t *testing.T) {
			values := map[string]string{
				"PATH": "runner-path", "SystemRoot": "runner-root", "LOCALAPPDATA": "runner-local",
				"USERPROFILE": "runner-profile", "PSModulePath": "runner-modules", "TEMP": "runner-temp",
			}
			if tt.cache != nil {
				values["PSModuleAnalysisCachePath"] = *tt.cache
			}
			getenv := func(key string) string { return values[key] }
			environ := func() []string { return runner }
			if got := baseEnv(tt.goos, tt.args, tt.service, dirs, getenv, environ); !slices.Equal(got, tt.want) {
				t.Errorf("baseEnv = %q, want %q", got, tt.want)
			}
		})
	}
}
