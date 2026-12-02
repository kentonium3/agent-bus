package platform

import "testing"

func TestPowerShellDiagnosticRedaction(t *testing.T) {
	const private = `C:\private\path TEST_SECRET`
	for _, tc := range []struct {
		stderr, reason string
	}{
		{"FullyQualifiedErrorId : CouldNotAutoloadMatchingModule", "module_load_failed"},
		{"FullyQualifiedErrorId : Modules_ModuleNotFound", "module_load_failed"},
		{"CommandNotFoundException", "module_load_failed"},
		{"PermissionDenied: (:) [Get-ScheduledTask], CimException", "access_denied"},
		{"HRESULT 0x80070005,Get-ScheduledTask", "access_denied"},
		{"HRESULT 0x80041003,Get-ScheduledTask", "access_denied"},
		{"CimException", "cim_failed"},
		{"HRESULT 0x8004100E,Get-ScheduledTask", "cim_failed"},
		{"Unrecognized error", "command_failed"},
	} {
		t.Run(tc.stderr, func(t *testing.T) {
			input := []byte(tc.stderr + " " + private)
			failure := &PowerShellError{code: 1, reason: powerShellReason(input)}
			if failure.ExitCode() != 1 || failure.Reason() != tc.reason ||
				failure.Error() != "powershell.exe exit 1 ("+tc.reason+")" {
				t.Fatal("unexpected redacted PowerShell diagnostic")
			}
		})
	}
}
