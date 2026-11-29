// Package run executes contract vectors against one managed or external target.
//
// Pending is determined before setup. on_launch needs the fake provider, a
// relay_reply signal needs the relay, and write_cli_state with programs needs
// fake programs. The ordinary relay connection is a TCP pass-through.
// External HTTP still requires a bound or preset trust_root_file.
//
// replace_trust_root writes an unrelated CA in the actor's config directory and
// updates that actor's client.json. The bus root's trust file is shared.
// On Windows server_stop kills the child and the isolated CLI environment
// includes SystemRoot. File mode and timed signal steps are pending there.
//
// Successful bindings replace earlier entries, including differs rebinds.
// CLI state uses project and role from the previously matched session record.
// OI-44 applies to all matcher bindings until a vector requires an explicitly
// named exemption for a value echoed by the target.
package run
