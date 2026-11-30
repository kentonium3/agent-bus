package slice1contracts

import "embed"

// FS contains the frozen schemas and response catalogue.
//
//go:embed schemas catalogue.json
var FS embed.FS
