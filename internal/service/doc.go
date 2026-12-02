// Package service owns controller unit names, rendering, manager adapters, and
// lifecycle primitives for the install component.
//
// A systemd executable must be an absolute file path accepted by ExecStart.
// Check reports unrepresentable_path for invalid executable paths. Render
// doubles percent signs for systemd specifier expansion. When the executable
// contains a dollar sign, Render uses the ExecStart colon prefix to disable
// environment expansion and leaves all dollar signs literal. Otherwise it
// doubles dollar signs in arguments.
package service
