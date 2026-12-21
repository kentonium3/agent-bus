package cli

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/docs/design/slice-1-contracts"
	"github.com/kentonium3/agent-bus/internal/contract"
)

const commonRef = "urn:agent-bus:contract:common:1#/$defs/"
const alertRef = "urn:agent-bus:contract:event.alert:1"

type resultSchema struct {
	Ref        string `json:"$ref"`
	Type       json.RawMessage
	Const      any
	Enum       []string
	Properties map[string]*resultSchema
	Required   []string
	Items      *resultSchema
	Minimum    *int64
	Maximum    *int64
	OneOf      []*resultSchema
	AllOf      []*resultSchema
}

type schemaDefs map[string]*resultSchema

var resultDefs = loadSchemaDefs()
var resultShapes = loadResultShapes()
var rosterResultShapes = loadRosterResultShapes()

func loadResultShapes() map[string][]*contract.Shape {
	rows := make(map[string][]*contract.Shape)
	for _, operation := range strings.Fields(
		"governance.acknowledge governance.plan governance.publish health.live health.ready " +
			"identity.issue identity.register identity.revoke message.ack message.delivery message.plan " +
			"message.read message.reconcile message.reply message.send observation.report project.configure " +
			"project.roster session.join session.leave session.refresh session.remove session.status " +
			"work.assign work.begin work.defer work.cancel work.finish work.read capacity.request capacity.read " +
			"commitment.create commitment.read commitment.keep commitment.withdraw commitment.pause commitment.resume",
	) {
		surface := "cli"
		switch operation {
		case "health.live", "health.ready", "observation.report":
			surface = "http"
		}
		rows[operation] = resultDefs.forms(readResultSchema(surface, operation), false)
	}
	return rows
}

var handoverResultShapes = func() map[string]*contract.Shape {
	delivery := resultDefs.shape(&resultSchema{Ref: commonRef + "delivery_detail"})
	return map[string]*contract.Shape{
		"wake.handover_claim": object(
			contract.RequiredMember("delivery", delivery),
			contract.RequiredMember("effect_key", hexDigest),
			contract.RequiredMember("handover_lease", object(
				contract.RequiredMember("epoch", resultDefs.shape(resultDefs["epoch"])),
				contract.RequiredMember("deadline", attemptTime),
			)),
		),
		"wake.handover_confirm": object(contract.RequiredMember("delivery", delivery)),
	}
}()

func loadRosterResultShapes() map[bearerKind]*contract.Shape {
	// The embedded roster schema lists the session form before the operator form.
	session, operator := resultShapes["project.roster"][0], resultShapes["project.roster"][1]
	operator.Check = func(obj *contract.Object) *contract.Refusal {
		if obj.Has("eligible") || obj.Has("excluded") {
			return contract.Refuse(contract.CodeResponseInvalid)
		}
		return nil
	}
	return map[bearerKind]*contract.Shape{sessionBearer: session, operatorBearer: operator}
}

func readSchema(path string, target any) {
	data, err := slice1contracts.FS.ReadFile(path)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		panic(path + ": " + err.Error())
	}
}

// CommonSchemaDefinitions reads the frozen common subschemas by definition name.
func CommonSchemaDefinitions() map[string]json.RawMessage {
	var common struct {
		Defs map[string]json.RawMessage `json:"$defs"`
	}
	readSchema("schemas/common.schema.json", &common)
	return common.Defs
}

func loadSchemaDefs() schemaDefs {
	var common struct {
		Defs schemaDefs `json:"$defs"`
	}
	readSchema("schemas/common.schema.json", &common)
	var envelope struct {
		Defs schemaDefs `json:"$defs"`
	}
	readSchema("schemas/envelope.schema.json", &envelope)
	common.Defs["urn:agent-bus:contract:envelope:1#/$defs/hosted_backend"] = envelope.Defs["hosted_backend"]
	var alert resultSchema
	readSchema("schemas/events/alert.schema.json", &alert)
	common.Defs[alertRef] = &alert
	return common.Defs
}

func readResultSchema(surface, operation string) *resultSchema {
	var envelope struct {
		AllOf []struct {
			Then struct {
				Properties struct{ Data *resultSchema }
			}
		}
	}
	readSchema("schemas/"+surface+"/"+operation+".response.schema.json", &envelope)
	for _, branch := range envelope.AllOf {
		if branch.Then.Properties.Data != nil {
			return branch.Then.Properties.Data
		}
	}
	panic("missing success data schema: " + operation)
}

func (defs schemaDefs) forms(schema *resultSchema, includeDiscard bool) []*contract.Shape {
	if !includeDiscard && schema.Ref == commonRef+"discard_result" {
		return nil // The CLI adds this form locally after settling the bus reply.
	}
	if len(schema.OneOf) == 0 {
		return []*contract.Shape{defs.shape(schema)}
	}
	var forms []*contract.Shape
	for _, branch := range schema.OneOf {
		forms = append(forms, defs.forms(branch, includeDiscard)...)
	}
	return forms
}

func (defs schemaDefs) shape(schema *resultSchema) *contract.Shape {
	if schema.Ref != "" {
		name := strings.TrimPrefix(schema.Ref, commonRef)
		switch name {
		case "sender":
			return senderShape()
		case "effect":
			shape := defs.shape(defs[name])
			shape.Open = false
			return shape
		case "delivery_detail":
			// Both views have the same receipt members. Validate evidence when present.
			views := defs[name].OneOf
			shape := defs.shape(views[1])
			shape.Members = append(shape.Members, optional("evidence", defs.shape(views[0].Properties["evidence"])))
			return shape
		}
		return defs.shape(defs[name])
	}
	if len(schema.AllOf) > 0 {
		// message.ack narrows the values of the common effect members.
		return defs.shape(schema.AllOf[0])
	}
	if len(schema.OneOf) == 2 {
		first, second := schema.OneOf[0], schema.OneOf[1]
		if string(first.Type) == `"null"` {
			return nullable(defs.shape(second))
		}
		if string(second.Type) == `"null"` {
			return nullable(defs.shape(first))
		}
		if first.Ref == commonRef+"message_view" && second.Ref == commonRef+"message_header" {
			return defs.shape(second) // Full messages also satisfy the open header shape.
		}
	}
	if len(schema.OneOf) > 0 {
		return nil // Other alternatives (commitment owner, creator, end): presence only; the contract tests check the form.
	}
	// The reply decoder checks wire types and required fields. The frozen
	// contract tests enforce value constraints and closed object schemas.
	switch string(schema.Type) {
	case `"object"`:
		shape := open()
		for _, name := range schema.Required {
			shape.Members = append(shape.Members, contract.RequiredMember(name, defs.shape(schema.Properties[name])))
		}
		return shape
	case `"array"`:
		return array(defs.shape(schema.Items))
	case `"string"`:
		return str
	case `"integer"`:
		return integer
	case `"boolean"`:
		return boolean
	case `"null"`:
		return &contract.Shape{Kind: contract.Null}
	}
	var types []string
	if json.Unmarshal(schema.Type, &types) == nil && slices.Contains(types, "string") && slices.Contains(types, "null") {
		return nullable(str)
	}
	switch schema.Const.(type) {
	case string:
		return str
	case bool:
		return boolean
	case float64:
		return integer
	}
	if len(schema.Enum) > 0 {
		return str
	}
	panic("unsupported result schema")
}

func senderShape() *contract.Shape {
	shape := open(contract.RequiredMember("kind", str), optional("agent", str), optional("session", str),
		optional("role", str), optional("component", str))
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		kind, _ := obj.Get("kind")
		switch kind {
		case "session":
			if obj.Has("agent") && obj.Has("session") && obj.Has("role") {
				return nil
			}
		case "system":
			if obj.Has("component") {
				return nil
			}
		}
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	return shape
}
