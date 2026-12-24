package contract

import "regexp"

// RestorePendingFile is the name, in a bus root, of the record of a confirmed
// restore that has not finished.
const RestorePendingFile = "restore.pending.json"

// RestorePendingShape validates that record. It is closed: a record with a
// member it does not know is refused, never read in part.
var RestorePendingShape = func() *Shape {
	digest := &Shape{Kind: String, Pattern: regexp.MustCompile(`^[0-9a-f]{64}$`)}
	absent := &Shape{Kind: String, Pattern: digest.Pattern, Nullable: true}
	count := &Shape{Kind: Integer, HasMin: true}
	stamp := `[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}-[0-9]{2}-[0-9]{2}\.[0-9]{3}Z$`
	// A store backup also states the generation of the store it holds.
	backup := func(prefix string) *Shape {
		return &Shape{Kind: ObjectKind, Nullable: true, Members: []Member{
			RequiredMember("sha256", digest),
			RequiredMember("backup", PatternedString(`^`+prefix+stamp)),
		}}
	}
	return &Shape{Kind: ObjectKind, Version: true, Members: []Member{
		RequiredMember("schema_version", &Shape{Kind: Integer}),
		RequiredMember("snapshot", &Shape{Kind: ObjectKind, Members: []Member{
			RequiredMember("name", PatternedString(`^store-f[0-9]+-g[0-9]+-[0-9a-f]{12}\.db$`)),
			RequiredMember("sha256", digest),
			RequiredMember("settings_sha256", absent),
		}}),
		RequiredMember("original", &Shape{Kind: ObjectKind, Members: []Member{
			RequiredMember("store", backup(`store\.db\.replaced-[0-9]+-`)),
			RequiredMember("settings", backup(`admin-settings\.json\.replaced-`)),
		}}),
		RequiredMember("stage", &Shape{Kind: ObjectKind, Members: []Member{
			RequiredMember("directory", PatternedString(`^restore\.stage-[A-Z2-7]{26,64}$`)),
			RequiredMember("store_sha256", digest),
			RequiredMember("settings_sha256", digest),
			RequiredMember("bearer_sha256", digest),
		}}),
		RequiredMember("result", &Shape{Kind: ObjectKind, Members: []Member{
			RequiredMember("credentials_revoked", count),
			RequiredMember("registration_keys_revoked", count),
			RequiredMember("sessions_retired", count),
			RequiredMember("work_stalled", count),
			RequiredMember("alerts", count),
			RequiredMember("identity_epoch_fallback", &Shape{Kind: Boolean}),
		}}),
	}}
}()
