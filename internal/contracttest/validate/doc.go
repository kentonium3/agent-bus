// Package validate checks contract packages offline. The package README and
// the WP11 contract define the behavior of this replacement for the external
// Python validator.
//
// The registry reads schemas only from schemas/. A non-empty string $id
// identifies each document. Check 1 applies the bundled 2020-12 metaschema
// and Go's default RE2 compiler. The old tool required an exact $schema
// declaration and a versioned contract URN and separately asserted JSON
// Schema formats on instances. This validator uses the default draft and
// vocabulary behavior of the Go library.
//
// Reference checking visits every definition, including unused definitions.
// Unlike the Python registry's general URI resolution, the package requires
// a local document and a JSON pointer fragment when a fragment is supplied.
// The index is checked in the same command and only Vector-headed tables
// contribute rows.
//
// Instance checking validates the written placeholders and reports each leaf
// failure without quoting instance values. Check 4 uses the HTTP body when
// request_schema is present. The old tool selected a query object for non-POST
// requests and added checks for matcher pointer existence, store record
// counts, and store read schema naming. Those are outside WP11's offline
// checks. Structured writes default to schema-valid. For a write explicitly
// marked schema_valid:false, malformed raw_text fails the schema by
// construction and valid JSON is evaluated against the family schema.
//
// Catalogue matching skips fields governed by ignore, vars, or templates.
// Every HTTP status comes from the catalogue, including the ok code. A null
// next_step must be explicit in an expected envelope.
//
// Coverage pairs CLI and HTTP response schemas by operation name and identifies
// server codes from the matching HTTP schema. Fixture expectations count
// toward catalogue coverage. Operation coverage requires vectors, with the
// README's shared-layer codes covered across operations and internal_error
// covered on the CLI. A matching server code covers the CLI via its HTTP
// vector. Other CLI codes need one CLI vector each. The old tool combined
// fixture and vector coverage and accepted same-operation CLI vectors for
// paired server codes.
//
// Variable checking follows declaration order, including nested actions. A
// step's inputs can only use definitions from earlier steps. Within a body
// comparison, the README's bind-first ordering allows vars, templates, and
// differs to read bindings already made by that comparison. Differs does
// not bind a value. The old tool
// allowed same-step outputs to satisfy input references and treated any
// harness into as a definition. This validator follows the specified actions
// and their derived names and checks explicit references, including typed
// substitutions and log assertions. Implicit reads such as write_cli_state's
// actor-derived variables are outside the check.
package validate
