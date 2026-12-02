package service

import (
	"errors"
	"testing"
)

func TestUnitName(t *testing.T) {
	const root = "/example/bus root"
	for _, tt := range []struct {
		prefix string
		want   string
	}{
		{DefaultPrefix, "agent-bus-controller-02f6032c5e2f"},
		{"agent-bus-test-abc123-", "agent-bus-test-abc123-controller-02f6032c5e2f"},
		{"agent-bus-test-abc-", ""},
		{"", ""},
	} {
		got, err := UnitName(tt.prefix, root)
		if got != tt.want || (err != nil) != (tt.want == "") {
			t.Errorf("UnitName(%q, %q) = %q, %v; want %q", tt.prefix, root, got, err, tt.want)
		}
	}
}

func TestValidTestPrefix(t *testing.T) {
	for _, prefix := range []string{
		"agent-bus-test-abc123-",
		"agent-bus-test-0123456789abcdef-",
	} {
		if !ValidTestPrefix(prefix) {
			t.Errorf("valid test prefix refused: %q", prefix)
		}
	}
	for _, prefix := range []string{
		DefaultPrefix,
		"agent-bus-test-abc-",
		"agent-bus-test-abc12-",
		"agent-bus-test-0123456789abcdef0-",
		"agent-bus-test-Abc123-",
		"agent-bus-test-abc_123-",
		"agent-bus-test-abc123",
		"agent-bus-test-abc123-\n",
	} {
		if ValidTestPrefix(prefix) {
			t.Errorf("invalid test prefix accepted: %q", prefix)
		}
	}
}

func TestUnitCheck(t *testing.T) {
	unit := Unit{
		Name: "agent-bus-test-abc123-controller-02f6032c5e2f",
		Exe:  "/example/install/current/agent-bus", BusRoot: "/example/bus",
		InstallRoot: "/example/install", Log: "/example/install/logs/controller.log",
	}
	for _, field := range []struct {
		name string
		get  func(*Unit) *string
	}{
		{"Exe", func(u *Unit) *string { return &u.Exe }},
		{"BusRoot", func(u *Unit) *string { return &u.BusRoot }},
		{"InstallRoot", func(u *Unit) *string { return &u.InstallRoot }},
		{"Log", func(u *Unit) *string { return &u.Log }},
	} {
		t.Run(field.name, func(t *testing.T) {
			for _, goos := range []string{"linux", "darwin", "windows"} {
				for _, invalid := range []string{"\x00", "\x01", "\t", "\n", "\x1f", "\x7f"} {
					u := unit
					*field.get(&u) += invalid
					reason := "control_character"
					if goos == "linux" && field.name == "Exe" {
						reason = "unrepresentable_path"
					}
					requirePathRefusal(t, u.Check(goos), reason)
				}
				u := unit
				*field.get(&u) += "%"
				err := u.Check(goos)
				if goos == "windows" {
					requirePathRefusal(t, err, "unrepresentable_path")
				} else if err != nil {
					t.Errorf("%% in %s on %s: %v", field.name, goos, err)
				}
			}
		})
	}

	for _, u := range []Unit{
		{Exe: unit.Exe, BusRoot: unit.BusRoot},
		{Name: unit.Name, BusRoot: unit.BusRoot},
		{Name: unit.Name, Exe: unit.Exe},
	} {
		if err := u.Check("linux"); err == nil {
			t.Errorf("missing required field accepted: %+v", u)
		}
	}
	u := Unit{Name: unit.Name, Exe: unit.Exe, BusRoot: unit.BusRoot}
	if err := u.Check("linux"); err != nil {
		t.Errorf("unit with optional fields empty: %v", err)
	}
}

func requirePathRefusal(t *testing.T, err error, reason string) {
	t.Helper()
	var refusal *ErrUnrepresentable
	if !errors.As(err, &refusal) || refusal.Reason != reason {
		t.Fatalf("got %v, want path refusal %q", err, reason)
	}
}
