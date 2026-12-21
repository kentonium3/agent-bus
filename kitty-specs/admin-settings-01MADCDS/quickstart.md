# Quickstart: check the admin settings mission

Use a scratch root and a candidate binary. Never run these against the live bus.

1. **New root:** `agent-bus controller configure --root <scratch>`, then `agent-bus controller settings check --root <scratch>`. Expect a complete default file and `valid: true`.
2. **Several mistakes:** set one value out of bounds, misspell one member, and run the check. Expect both failures, each with its pointer.
3. **Safe restart:** with the controller running, break the file and run `controller start --root <scratch> --restart`. Expect `admin_settings_invalid` and a controller that is still running.
4. **Lowered limit:** let two sessions hold a role, set its limit to 1 and restart. Both can rejoin. A third is refused with the limit and the occupancy.
5. **Migration:** migrate a copy of a format 6 store with two differing projects. Compare effective values and acknowledgement standing before and after.
6. **Leftover file:** put a different `admin-settings.json` beside a format 6 store and migrate. Expect it renamed aside and both paths reported.
7. **Restore:** interrupt a restore after the store is replaced, then start. Expect a refusal that names the restore command. Rerun the restore, then start.
8. **Old export:** publish a version 2 export. Expect every obsolete member and a convert command. Run it, plan the converted file, then publish it with the digest and revision that plan returned.
9. **Surfaces:** `agent-bus --help` lists no admin command. `agent-bus --help admin` lists them all.
