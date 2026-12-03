package contract

import "regexp"

// EndpointFile is the on-disk representation of endpoint.json.
type EndpointFile struct {
	SchemaVersion int    `json:"schema_version"`
	Hat           string `json:"hat"`
	Origin        string `json:"origin"`
	Listen        string `json:"listen"`
	TrustRoot     string `json:"trust_root_file"`
	Certificate   string `json:"tls_certificate_file"`
	PrivateKey    string `json:"tls_private_file"`
}

// EndpointFileShape validates endpoint.json before callers convert paths.
var EndpointFileShape = func() *Shape {
	path := &Shape{Kind: String, Pattern: regexp.MustCompile(`^/[^\r\n\x{2028}\x{2029}]*$`), HasMaxLen: true, MaxLen: 4096}
	return &Shape{Kind: ObjectKind, Version: true, Members: []Member{
		{Name: "schema_version", Required: true, Shape: &Shape{Kind: Integer}},
		{Name: "hat", Required: true, Shape: &Shape{Kind: String, Pattern: regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)}},
		{Name: "origin", Required: true, Shape: &Shape{Kind: String, Pattern: regexp.MustCompile(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)}},
		{Name: "listen", Required: true, Shape: &Shape{Kind: String, Pattern: regexp.MustCompile(`^[A-Za-z0-9.-]+:[0-9]{1,5}$`)}},
		{Name: "trust_root_file", Required: true, Shape: path},
		{Name: "tls_certificate_file", Required: true, Shape: path},
		{Name: "tls_private_file", Required: true, Shape: path},
	}}
}()
