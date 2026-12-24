package migrate

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	if err := Register(Step{From: 6, To: 7, Name: "format-7", Apply: applyFormat7}); err != nil {
		panic(err)
	}
}

// applyFormat7 takes the admin settings out of the store (D112): policies
// become version-3 exports, roles lose their limit and capacity, and programs
// their floors. Those values are in the settings file, which migrate publishes
// before this step runs. The digests no longer cover them, so every
// acknowledgement that was current, or will be once an exception expires, takes
// the matching new digest. Every other acknowledgement keeps a digest no new
// rule can produce, and so stays stale. The digest rules here are this step's
// own copies.
func applyFormat7(tx *storage.Tx) error {
	governance, err := tx.MigrationBucket("governance")
	if err != nil {
		return err
	}
	// The acknowledgements come first: they are matched against the old records.
	carry, err := newCarrier(tx)
	if err != nil {
		return err
	}
	for _, conversion := range []struct {
		bucket *storage.Bucket
		family string
		apply  func(*contract.Object) error
	}{
		{carry.membership, "membership/acknowledgements", carry.convert},
		{governance, "governance/policies", convertPolicy},
		{governance, "governance/roles", func(row *contract.Object) error {
			role, _ := row.Get("role")
			remove(role.(*contract.Object), "limit", "capacity")
			return nil
		}},
		{governance, "governance/programs", convertProgram},
	} {
		if err := convertFamily(conversion.bucket, conversion.family, conversion.apply); err != nil {
			return err
		}
	}
	// Only a final step is validated by migrate; the signals format follows this one.
	return tx.ValidateMigrationTarget(format7)
}

func convertFamily(bucket *storage.Bucket, name string, apply func(*contract.Object) error) error {
	owner, family, _ := strings.Cut(name, "/")
	var keys [][]any
	if err := bucket.Scan(family, nil, func(key []any, _ []byte) error {
		keys = append(keys, key)
		return nil
	}); err != nil {
		return corruptRow(owner, family)
	}
	for _, key := range keys {
		raw, exists, err := bucket.Get(family, key)
		if err != nil {
			return err
		}
		value, refusal := contract.Decode(raw, familyShape(format6, name))
		if !exists || refusal != nil {
			return corruptRow(owner, family)
		}
		if err := apply(value.(*contract.Object)); err != nil {
			return err
		}
		updated, err := contract.Canonical(value)
		if err != nil {
			return corruptRow(owner, family)
		}
		if _, refusal := contract.Decode(updated, familyShape(format7, name)); refusal != nil {
			return corruptRow(owner, family)
		}
		// As in formats 3 to 6, write the validated bytes directly so revision,
		// generation, timestamps and last_change are preserved. A new policy
		// generation would turn on grants that a restore turned off.
		if err := bucket.Put(family, key, updated); err != nil {
			return err
		}
	}
	return nil
}

func set(row *contract.Object, name string, value any) {
	i := slices.IndexFunc(row.Fields, func(f contract.Field) bool { return f.Name == name })
	row.Fields[i].Value = value
}

func remove(row *contract.Object, names ...string) {
	row.Fields = slices.DeleteFunc(row.Fields, func(f contract.Field) bool { return slices.Contains(names, f.Name) })
}

func list(row *contract.Object, name string) []any {
	value, _ := row.Get(name)
	items, _ := value.([]any)
	return items
}

// digestOf hashes the canonical form of fields. Canonical reads a stored
// object inside another object, but not inside a map.
func digestOf(fields map[string]any) (string, error) {
	object := &contract.Object{}
	for name, value := range fields {
		object.Fields = append(object.Fields, contract.Field{Name: name, Value: value})
	}
	raw, err := contract.Canonical(object)
	return digestHex(raw), err
}

// convertPolicy makes the row's policy a version-3 export and recomputes its
// published digests by the format-7 rule. A repos list is part of what the
// operator approves, and of no acknowledgement.
func convertPolicy(row *contract.Object) error {
	value, _ := row.Get("policy")
	policy := value.(*contract.Object)
	remove(policy, "expiry")
	set(policy, "schema_version", json.Number("3"))
	project, _ := policy.Get("project")
	fields := map[string]any{"schema_version": 1, "project": project}
	for _, name := range []string{"exceptions", "programs"} {
		if items := list(policy, name); len(items) != 0 {
			fields["schema_version"], fields[name] = 2, items
		}
	}
	roles, digests := list(policy, "roles"), []any{}
	for _, item := range roles {
		role := item.(*contract.Object)
		remove(role, "limit", "capacity")
		fields["role"] = role
		digest, err := digestOf(fields)
		if err != nil {
			return err
		}
		name, _ := role.Get("role")
		digests = append(digests, map[string]any{"role": name, "digest": digest})
	}
	delete(fields, "role")
	fields["roles"] = roles
	if repos := list(policy, "repos"); len(repos) != 0 {
		fields["repos"] = repos
	}
	digest, err := digestOf(fields)
	set(row, "project_digest", digest)
	set(row, "roles", digests)
	return err
}

func convertProgram(row *contract.Object) error {
	digest, err := format7ProgramDigest(row)
	remove(row, "floors")
	set(row, "digest", digest)
	return err
}

// format7ProgramDigest covers the program without floors. The format tag keeps
// it apart from every older digest: without the tag, an acknowledgement of a
// version from before the floors were set would become current again.
func format7ProgramDigest(row *contract.Object) (string, error) {
	fields := map[string]any{"format": 2}
	for from, to := range map[string]string{"id": "program", "projects": "projects", "directives": "directives"} {
		fields[to], _ = row.Get(from)
	}
	if filter := list(row, "role_filter"); len(filter) != 0 {
		fields["role_filter"] = filter
	}
	return digestOf(fields)
}

// acknowledgementCarrier translates acknowledged and notified digests from the
// format-6 rules to the format-7 ones.
type acknowledgementCarrier struct {
	governance, membership *storage.Bucket
	now                    time.Time
	restored               uint64
	projects               map[[3]string]map[string]string // by project, role and base
}

func newCarrier(tx *storage.Tx) (*acknowledgementCarrier, error) {
	governance, governanceErr := tx.MigrationBucket("governance")
	membership, membershipErr := tx.MigrationBucket("membership")
	restored, err := tx.LastRestoreGeneration()
	return &acknowledgementCarrier{governance: governance, membership: membership, now: tx.Now(), restored: restored,
		projects: map[[3]string]map[string]string{}}, errors.Join(governanceErr, membershipErr, err)
}

// checkAcknowledgements translates every acknowledgement without writing it.
// The translation parses the dates of the exceptions, and a row's pattern lets
// an impossible date through.
func checkAcknowledgements(tx *storage.Tx) error {
	carry, err := newCarrier(tx)
	if err != nil {
		return err
	}
	return carry.membership.Scan("acknowledgements", nil, func(_ []any, raw []byte) error {
		value, refusal := contract.Decode(raw, familyShape(format6, "membership/acknowledgements"))
		if refusal != nil {
			return corruptRow("membership", "acknowledgements")
		}
		return carry.convert(value.(*contract.Object))
	})
}

func (c *acknowledgementCarrier) convert(row *contract.Object) error {
	session, _ := row.Get("session")
	scope, _ := row.Get("scope")
	var digests map[string]string
	var err error
	if program, isProgram := strings.CutPrefix(scope.(string), "program:"); isProgram {
		digests, err = c.program(program)
	} else {
		digests, err = c.project(session.(string))
	}
	if err != nil {
		return err
	}
	for _, name := range []string{"digest", "notified_digest"} {
		if old, exists := row.Get(name); exists {
			if carried, matches := digests[old.(string)]; matches {
				set(row, name, carried)
			}
		}
	}
	return nil
}

func (c *acknowledgementCarrier) program(id string) (map[string]string, error) {
	raw, exists, err := c.governance.Get("programs", []any{id})
	if err != nil || !exists {
		return nil, err
	}
	value, refusal := contract.Decode(raw, familyShape(format6, "governance/programs"))
	if refusal != nil {
		return nil, corruptRow("governance", "programs")
	}
	row := value.(*contract.Object)
	old, _ := row.Get("digest")
	digest, err := format7ProgramDigest(row)
	return map[string]string{old.(string): digest}, err
}

// project maps every digest the session is served, now and after each
// exception's expiry, to the digest served for the same rules by format 7.
func (c *acknowledgementCarrier) project(sessionID string) (map[string]string, error) {
	var session struct{ Project, Role, Agent string }
	if found, err := c.read(c.membership, "membership/sessions", &session, sessionID); err != nil || !found {
		return nil, err
	}
	var agent struct{ Base string }
	if found, err := c.read(c.membership, "membership/agents", &agent, session.Agent); err != nil || !found {
		return nil, err
	}
	key := [3]string{session.Project, session.Role, agent.Base}
	if digests, known := c.projects[key]; known {
		return digests, nil
	}
	digests := map[string]string{}
	c.projects[key] = digests
	var current struct{ Target uint64 }
	if found, err := c.read(c.governance, "governance/policy_current", &current, session.Project); err != nil || !found {
		return nil, err
	}
	raw, exists, err := c.governance.Get("policies", []any{session.Project, current.Target})
	if err != nil {
		return nil, err
	}
	value, refusal := contract.Decode(raw, familyShape(format6, "governance/policies"))
	if !exists || refusal != nil {
		return nil, corruptRow("governance", "policies")
	}
	var stamp struct{ Generation uint64 }
	if err := json.Unmarshal(raw, &stamp); err != nil {
		return nil, corruptRow("governance", "policies")
	}
	exported, _ := value.(*contract.Object).Get("policy")
	policy := exported.(*contract.Object)
	i := slices.IndexFunc(list(policy, "roles"), func(item any) bool {
		name, _ := item.(*contract.Object).Get("role")
		return name == session.Role
	})
	if i < 0 {
		return digests, nil // The role has left the policy: every session in it is stale.
	}
	applies, err := effectiveExceptions(policy, session.Role, agent.Base, stamp.Generation > c.restored)
	if err != nil {
		return nil, err
	}
	moments := []time.Time{c.now}
	for _, exception := range applies {
		if exception.until.After(c.now) {
			moments = append(moments, exception.until)
		}
	}
	for _, at := range moments {
		old, carried, err := effectiveDigests(policy, list(policy, "roles")[i].(*contract.Object), applies, at)
		if err != nil {
			return nil, err
		}
		digests[old] = carried
	}
	return digests, nil
}

func (c *acknowledgementCarrier) read(bucket *storage.Bucket, name string, out any, key string) (bool, error) {
	_, family, _ := strings.Cut(name, "/")
	raw, exists, err := bucket.Get(family, []any{key})
	if err != nil || !exists {
		return false, err
	}
	return true, decodeRow(raw, format6, name, out)
}

type effectiveException struct {
	exported      any
	grant, effect string
	until         time.Time
}

// effectiveExceptions returns the policy's exceptions that reach role and base,
// expired ones included. A restore turns off the base allow exceptions of the
// policies published before it.
func effectiveExceptions(policy *contract.Object, role, base string, afterRestore bool) ([]effectiveException, error) {
	var out []effectiveException
	for _, item := range list(policy, "exceptions") {
		exception := item.(*contract.Object)
		scope, _ := exception.Get("scope")
		rule, _ := exception.Get("rule")
		grant, _ := rule.(*contract.Object).Get("grant")
		effect, _ := rule.(*contract.Object).Get("effect")
		if scope != "project" && scope != "role:"+role && (scope != "base:"+base || effect == "allow" && !afterRestore) {
			continue
		}
		valid, _ := exception.Get("valid_until")
		until, err := contract.ParseTime(valid.(string))
		if err != nil {
			return nil, corruptRow("governance", "policies")
		}
		out = append(out, effectiveException{exception, grant.(string), effect.(string), until})
	}
	return out, nil
}

// effectiveDigests returns the project acknowledgement digest served at a time,
// by the format-6 rule and by the format-7 one. They differ in one thing: the
// old role entry stated its limit and capacity.
func effectiveDigests(policy, role *contract.Object, exceptions []effectiveException, at time.Time) (old, carried string, err error) {
	grants := slices.Clone(list(role, "grants"))
	var live, denied []any
	for _, exception := range exceptions {
		if !at.Before(exception.until) {
			continue
		}
		live = append(live, exception.exported)
		if exception.effect == "deny" {
			denied = append(denied, exception.grant)
		} else if !slices.Contains(grants, any(exception.grant)) {
			grants = append(grants, exception.grant)
		}
	}
	grants = slices.DeleteFunc(grants, func(grant any) bool { return slices.Contains(denied, grant) })
	entry := &contract.Object{Fields: slices.Clone(role.Fields)}
	set(entry, "grants", append([]any{}, grants...))
	project, _ := policy.Get("project")
	fields := map[string]any{"schema_version": 1, "project": project, "role": entry}
	if len(live) != 0 {
		fields["schema_version"], fields["exceptions"] = 2, live
	}
	old, oldErr := digestOf(fields)
	remove(entry, "limit", "capacity")
	carried, err = digestOf(fields)
	return old, carried, errors.Join(oldErr, err)
}
