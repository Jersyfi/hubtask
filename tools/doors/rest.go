// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"sort"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// RESTDoor is one operation the REST adapter answers by the generated mapping: an operation
// marked `x-hubtask-rest: generated`, whose use case's output already carries the contract's
// names. Its method signature is the generated ServerInterface's, read from Api.gen.go, so the
// mapping cannot disagree with the router.
type RESTDoor struct {
	OperationID, UseCase, Method, Path string
	Status                             int
	Query                              []string
	PathArgs                           []pathArg
	Params                             []string // the signature after (w, r), as Go source
	ParamsArg                          string   // the params struct's argument, empty for none
	BodyType                           string   // the generated request body type, empty for none
	AnswerType                         string   // the generated answer type, empty for none
	BodyRequired, IfMatch, StepUp      bool
	// IfMatchAs is the input If-Match reaches as text; empty passes it as `expected_version`.
	IfMatchAs string
	// ETag is the answer's member the ETag is drawn from; empty for none.
	ETag string
	// BodyAs is the input the whole body reaches the use case as; empty spreads its members.
	BodyAs string
	// AnswerBy is the adapter's shared mapper that draws the answer (an entry is drawn by one
	// mapper wherever it is answered); empty passes the output through the answer's type.
	AnswerBy string
	// AnswerRows says the answer is a bare array, each of the output's rows drawn by AnswerBy;
	// AnswerPage that it is a page, `data` drawn so and `page` as every page is.
	AnswerRows, AnswerPage bool
	// AnswerData says the answer is a list under `data` without a page, each row drawn by AnswerBy
	// (`x-hubtask-rest-list: data`); without the mark the mapper draws the whole answer.
	AnswerData bool
	// Location is the created resource's path below the API, its `{member}`s filled from the
	// answer.
	Location string
	// NullClears passes a member sent as null as the empty text, which is how the use case reads
	// "clear it" (`x-hubtask-rest-null: empty`).
	NullClears bool
	// Integers are the query's parameters and the body's members the contract types as integers,
	// handed on as Go integers as a hand-written handler's typed values were.
	Integers []string
	// ShownOnce is the member that shows a secret once (`x-hubtask-rest-shown-once`): an answer
	// carrying it is marked `no-store` for a cache and shown once for the idempotency record.
	ShownOnce string
	// QueryAs renames a query parameter to the input the use case reads (`x-hubtask-rest-query`).
	QueryAs map[string]string
	// Request names what the request itself carries that the use case reads - the host, the
	// workspace header, the user agent, the remote address, a first-party client's build
	// (`x-hubtask-rest-request`).
	Request []string
	// Empty says the successful answer has no body, whatever its status.
	Empty bool
	// AlternateWhen is the output's boolean member that turns the answer into the contract's
	// other successful one, AlternateStatus drawn by AlternateBy (`x-hubtask-rest-alternate`): a
	// sign-in answers its session, or the second step it still owes.
	AlternateWhen, AlternateBy string
	AlternateStatus            int
	// NothingFound says the contract declares 204 beside the answer: an empty output answers it.
	NothingFound bool
	// Flatten hands a nested body member's members on as flat inputs (`x-hubtask-rest-flatten`):
	// a use case's field is one value, and MCP has no nested form for one.
	Flatten map[string]map[string]string
	// ReadOnly are the body's members the contract marks read-only: the answer's, sent back by a
	// client that saves what it read, and never an input.
	ReadOnly []string
	// AnswerWhole says the named mapper draws the whole answer, a list or a page with members
	// beside its rows included (`x-hubtask-rest-list: whole`).
	AnswerWhole bool
	// NullAs passes an explicit null member as the named value instead (`x-hubtask-rest-null-as`),
	// or leaves it out where the value is null: a bucket's null limit is the number 0.
	NullAs map[string]any
	// NullTo turns an explicit null member into the boolean input it names
	// (`x-hubtask-rest-null-to`): a default sent as null is the use case's `clear_…` flag, and
	// an absent one leaves it.
	NullTo map[string]string
	// Form is the controller's method a form-encoded body is handed to (`x-hubtask-rest-form`):
	// RFC 6749's own token request, answered in that standard's shape beside this API's JSON.
	Form string
	// Writer is the controller's method that chooses how the output is written
	// (`x-hubtask-rest-writer: { by, members }`): a file in the media type asked for, by
	// `Accept` or by the body's members it names, which stay out of the input.
	Writer        string
	WriterMembers []string
	// Words are boolean members the use case reads as their word, `true` or `false`
	// (`x-hubtask-rest-words`): a preference that has a third state, cleared.
	Words []string
	// DelegateTo is the controller's field that holds the connection (`x-hubtask-rest: delegated`,
	// `x-hubtask-rest-to`): a stream, a live document or the sync protocol is a connection held
	// rather than one use case invoked, and the door hands the request on to that adapter, or to
	// the pending answer where it is not wired.
	DelegateTo string
	// Args are the signature's arguments after (w, r), passed on as they are.
	Args []string
	// Expand turns the `expand` query parameter's words into the boolean inputs they name
	// (`x-hubtask-rest-expand`); a word the door does not name is refused.
	Expand map[string]string
	// UTC are date-time members and query parameters that reach the use case as the instant in
	// UTC (`x-hubtask-rest-utc`), where it keeps the text it was sent.
	UTC []string
	// Dropped are body members the contract declares and the use case does not
	// (`x-hubtask-rest-drop`): accepted and dropped, as the door did before it was generated, until
	// the owner decides the member's fate. Never a member the use case reads.
	Dropped []string
	// NoStore marks the answer `Cache-Control: no-store` (`x-hubtask-rest-cache: no-store`): a
	// read sent as a POST whose answer is made of the caller's words.
	NoStore bool
}

// requestInputs are the inputs a door can draw from the request rather than from its members.
var requestInputs = map[string]bool{
	"host": true, "tenant_header": true, "user_agent": true, "remote_addr": true, "client_build": true,
}

type pathArg struct{ Input, Value string }

type restOperation struct {
	OperationID string                       `yaml:"operationId"`
	REST        string                       `yaml:"x-hubtask-rest"`
	To          string                       `yaml:"x-hubtask-rest-to"`
	IfMatchAs   string                       `yaml:"x-hubtask-rest-if-match"`
	PathAs      map[string]string            `yaml:"x-hubtask-rest-path"`
	BodyAs      string                       `yaml:"x-hubtask-rest-body"`
	AnswerBy    string                       `yaml:"x-hubtask-rest-answer"`
	Location    string                       `yaml:"x-hubtask-rest-location"`
	Null        string                       `yaml:"x-hubtask-rest-null"`
	ETagFrom    string                       `yaml:"x-hubtask-rest-etag"`
	ShownOnce   string                       `yaml:"x-hubtask-rest-shown-once"`
	QueryAs     map[string]string            `yaml:"x-hubtask-rest-query"`
	List        string                       `yaml:"x-hubtask-rest-list"`
	UseCase     string                       `yaml:"x-hubtask-rest-use-case"`
	Request     []string                     `yaml:"x-hubtask-rest-request"`
	Flatten     map[string]map[string]string `yaml:"x-hubtask-rest-flatten"`
	Cache       string                       `yaml:"x-hubtask-rest-cache"`
	Drop        []string                     `yaml:"x-hubtask-rest-drop"`
	NullAs      map[string]any               `yaml:"x-hubtask-rest-null-as"`
	NullTo      map[string]string            `yaml:"x-hubtask-rest-null-to"`
	Form        string                       `yaml:"x-hubtask-rest-form"`
	Status      string                       `yaml:"x-hubtask-rest-status"`
	Writer      *struct {
		By      string   `yaml:"by"`
		Members []string `yaml:"members"`
	} `yaml:"x-hubtask-rest-writer"`
	Words     []string          `yaml:"x-hubtask-rest-words"`
	UTC       []string          `yaml:"x-hubtask-rest-utc"`
	Expand    map[string]string `yaml:"x-hubtask-rest-expand"`
	Alternate *struct {
		When   string `yaml:"when"`
		Answer string `yaml:"answer"`
	} `yaml:"x-hubtask-rest-alternate"`
	Parameters  []parameter `yaml:"parameters"`
	RequestBody *struct {
		Required bool                 `yaml:"required"`
		Content  map[string]mediaType `yaml:"content"`
	} `yaml:"requestBody"`
	Responses map[string]struct {
		Headers map[string]any       `yaml:"headers"`
		Content map[string]mediaType `yaml:"content"`
	} `yaml:"responses"`
}

func restTable(raw, server []byte) ([]RESTDoor, error) {
	var doc document
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	signatures, bodies, texts, err := serverTypes(server)
	if err != nil {
		return nil, err
	}
	var doors []RESTDoor
	for path, item := range doc.Paths {
		var shared []parameter
		if node, ok := item["parameters"]; ok {
			if err := node.Decode(&shared); err != nil {
				return nil, err
			}
		}
		for _, method := range methods {
			node, ok := item[method]
			if !ok {
				continue
			}
			var op restOperation
			if err := node.Decode(&op); err != nil {
				return nil, err
			}
			switch op.REST {
			case "":
				continue
			case "generated":
			case "delegated":
				door, err := delegatedDoor(path, method, op, signatures)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", op.OperationID, err)
				}
				doors = append(doors, door)
				continue
			default:
				return nil, fmt.Errorf("%s: x-hubtask-rest %q is neither \"generated\" nor \"delegated\"", op.OperationID, op.REST)
			}
			door, err := restDoor(doc, path, method, shared, op, signatures, bodies, texts)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op.OperationID, err)
			}
			doors = append(doors, door)
		}
	}
	sort.Slice(doors, func(i, j int) bool { return doors[i].OperationID < doors[j].OperationID })
	return doors, nil
}

// delegatedDoor is an operation whose connection a named adapter holds.
func delegatedDoor(path, method string, op restOperation, signatures map[string][]*ast.Field) (RESTDoor, error) {
	name := upperFirst(op.OperationID)
	door := RESTDoor{OperationID: op.OperationID, Method: strings.ToUpper(method), Path: path, DelegateTo: op.To}
	if op.To == "" || !token.IsExported(op.To) {
		return door, fmt.Errorf("x-hubtask-rest: delegated needs x-hubtask-rest-to naming the controller's field")
	}
	signature, ok := signatures[name]
	if !ok {
		return door, fmt.Errorf("the ServerInterface has no method %s; run oapi-codegen first", name)
	}
	for _, field := range signature[2:] {
		for _, ident := range field.Names {
			door.Params = append(door.Params, ident.Name+" "+qualified(field.Type))
			door.Args = append(door.Args, ident.Name)
		}
	}
	return door, nil
}

func restDoor(
	doc document, path, method string, shared []parameter, op restOperation,
	signatures map[string][]*ast.Field, bodies, texts map[string]bool,
) (RESTDoor, error) {
	name := upperFirst(op.OperationID)
	door := RESTDoor{
		OperationID: op.OperationID, UseCase: name, Method: strings.ToUpper(method), Path: path, IfMatchAs: op.IfMatchAs,
		BodyAs: op.BodyAs, AnswerBy: op.AnswerBy, Location: op.Location, ShownOnce: op.ShownOnce, QueryAs: op.QueryAs,
	}
	switch op.Null {
	case "":
	case "empty":
		door.NullClears = true
	default:
		return door, fmt.Errorf("x-hubtask-rest-null %q is not \"empty\"", op.Null)
	}
	for _, name := range op.Request {
		if !requestInputs[name] {
			return door, fmt.Errorf("x-hubtask-rest-request names %s, which a request does not carry", name)
		}
	}
	door.Request = op.Request
	switch op.Cache {
	case "":
	case "no-store":
		door.NoStore = true
	default:
		return door, fmt.Errorf("x-hubtask-rest-cache %q is not \"no-store\"", op.Cache)
	}
	if op.UseCase != "" {
		// Two doors onto one use case - creating and replacing, told apart by an identifier.
		door.UseCase = op.UseCase
	}
	signature, ok := signatures[name]
	if !ok {
		return door, fmt.Errorf("the ServerInterface has no method %s; run oapi-codegen first", name)
	}

	for _, raw := range append(append([]parameter{}, shared...), op.Parameters...) {
		p, err := doc.parameter(raw)
		if err != nil {
			return door, err
		}
		switch {
		case p.In == "query":
			door.Query = append(door.Query, p.Name)
			if doc.kind(p.Schema) == "integer" {
				door.Integers = append(door.Integers, p.Name)
			}
		case p.In == "header" && p.Name == "If-Match":
			door.IfMatch = true
		case p.In == "header" && p.Name == "X-Hubtask-Step-Up":
			// The proof travels as `step_up_token`, as every hand-written door passes it; the use
			// case decides whether it holds (rule 2).
			door.StepUp = true
		}
	}
	sort.Strings(door.Query)
	for name := range op.QueryAs {
		if !slicesContains(door.Query, name) {
			return door, fmt.Errorf("x-hubtask-rest-query renames %s, which is not a query parameter", name)
		}
	}

	for _, field := range signature[2:] {
		typ := qualified(field.Type)
		for _, ident := range field.Names {
			door.Params = append(door.Params, ident.Name+" "+typ)
			if strings.HasSuffix(typ, "Params") {
				door.ParamsArg = ident.Name
				continue
			}
			// A text or a number reaches the use case as it is; an identifier as its text, which is
			// what the descriptor's KindID reads.
			value := ident.Name
			switch {
			case typ == "string" || typ == "int":
			case texts[typ]:
				value = "string(" + value + ")"
			default:
				value += ".String()"
			}
			input := snake(ident.Name)
			if renamed, ok := op.PathAs[ident.Name]; ok {
				// Renamed to nothing: the path places the resource, and its own identifier names
				// it to the use case (a label is named by its id, under its collection).
				if renamed == "" {
					continue
				}
				input = renamed
			}
			door.PathArgs = append(door.PathArgs, pathArg{Input: input, Value: value})
		}
	}

	if op.RequestBody != nil {
		door.BodyRequired = op.RequestBody.Required
		for _, content := range op.RequestBody.Content {
			for name, property := range doc.composed(content.Schema).Properties {
				if doc.kind(property) == "integer" {
					door.Integers = append(door.Integers, name)
				}
				if property.ReadOnly || doc.resolve(property).ReadOnly {
					door.ReadOnly = append(door.ReadOnly, name)
				}
			}
		}
		sort.Strings(door.Integers)
		sort.Strings(door.ReadOnly)
		for _, suffix := range []string{"JSONRequestBody", "ApplicationMergePatchPlusJSONRequestBody"} {
			if bodies[name+suffix] {
				door.BodyType = "openapi." + name + suffix
			}
		}
		if door.BodyType == "" {
			return door, fmt.Errorf("no generated JSON request body type")
		}
		for name, inputs := range op.Flatten {
			held := false
			for _, content := range op.RequestBody.Content {
				var member schema
				member, held = doc.resolve(content.Schema).Properties[name]
				// A nested integer reaches the use case as a Go integer, as a top-level one does.
				for inner, input := range inputs {
					if property, ok := doc.nested(member, inner); ok && doc.kind(property) == "integer" && !slicesContains(door.Integers, input) {
						door.Integers = append(door.Integers, input)
					}
				}
			}
			if !held {
				return door, fmt.Errorf("x-hubtask-rest-flatten names %s, which the body does not hold", name)
			}
		}
		sort.Strings(door.Integers)
		door.Flatten = op.Flatten
		for _, name := range op.Drop {
			held := false
			for _, content := range op.RequestBody.Content {
				// A nested member by its dotted path: a part of an embedded document the use case
				// does not read (an export's query's page).
				_, held = doc.nested(content.Schema, name)
			}
			if !held {
				return door, fmt.Errorf("x-hubtask-rest-drop names %s, which the body does not hold", name)
			}
		}
		door.Dropped = op.Drop
		for name := range op.NullAs {
			held := false
			for _, content := range op.RequestBody.Content {
				_, held = doc.composed(content.Schema).Properties[name]
			}
			if !held {
				return door, fmt.Errorf("x-hubtask-rest-null-as names %s, which the body does not hold", name)
			}
		}
		door.NullAs = op.NullAs
		for name := range op.NullTo {
			held := false
			for _, content := range op.RequestBody.Content {
				_, held = doc.composed(content.Schema).Properties[name]
			}
			if !held {
				return door, fmt.Errorf("x-hubtask-rest-null-to names %s, which the body does not hold", name)
			}
		}
		door.NullTo = op.NullTo
		if op.Writer != nil {
			for _, name := range op.Writer.Members {
				held := false
				for _, content := range op.RequestBody.Content {
					_, held = doc.composed(content.Schema).Properties[name]
				}
				if !held {
					return door, fmt.Errorf("x-hubtask-rest-writer hands on %s, which the body does not hold", name)
				}
			}
			door.WriterMembers = op.Writer.Members
		}
		if op.Form != "" {
			if _, declared := op.RequestBody.Content["application/x-www-form-urlencoded"]; !declared || !token.IsIdentifier(op.Form) || token.IsExported(op.Form) {
				return door, fmt.Errorf("x-hubtask-rest-form names %s, which is no controller method for a form the body declares", op.Form)
			}
			door.Form = op.Form
		}
		for _, name := range op.Words {
			held := false
			for _, content := range op.RequestBody.Content {
				member, ok := doc.composed(content.Schema).Properties[name]
				held = ok && doc.kind(member) == "boolean"
			}
			if !held {
				return door, fmt.Errorf("x-hubtask-rest-words names %s, which is not a boolean member of the body", name)
			}
		}
		door.Words = op.Words
	}
	for _, name := range op.UTC {
		held := slicesContains(door.Query, name)
		if op.RequestBody != nil {
			for _, content := range op.RequestBody.Content {
				if member, ok := doc.composed(content.Schema).Properties[name]; ok && doc.resolve(member).Format == "date-time" {
					held = true
				}
			}
		}
		if !held {
			return door, fmt.Errorf("x-hubtask-rest-utc names %s, which is neither a query parameter nor a date-time member", name)
		}
	}
	door.UTC = op.UTC
	if op.Writer != nil {
		if !token.IsIdentifier(op.Writer.By) || token.IsExported(op.Writer.By) {
			return door, fmt.Errorf("x-hubtask-rest-writer needs by naming the controller's method")
		}
		door.Writer = op.Writer.By
	}
	if len(op.Expand) > 0 && !slicesContains(door.Query, "expand") {
		held := false
		if op.RequestBody != nil {
			for _, content := range op.RequestBody.Content {
				_, held = doc.composed(content.Schema).Properties["expand"]
			}
		}
		if !held {
			return door, fmt.Errorf("x-hubtask-rest-expand needs the expand query parameter or body member")
		}
	}
	door.Expand = op.Expand

	statuses := []string{"200", "201", "202", "204"}
	if op.Status != "" {
		// The door's own answer where the contract declares another beside it - the form's.
		if _, ok := op.Responses[op.Status]; !ok {
			return door, fmt.Errorf("x-hubtask-rest-status names %s, which the contract does not answer", op.Status)
		}
		statuses = []string{op.Status}
	}
	for _, status := range statuses {
		response, ok := op.Responses[status]
		if !ok {
			continue
		}
		if _, err := fmt.Sscan(status, &door.Status); err != nil {
			return door, fmt.Errorf("response status %q is no number: %w", status, err)
		}
		door.Empty = len(response.Content) == 0 && door.Status != 204
		if content, ok := response.Content["application/json"]; ok {
			answer := doc.composed(content.Schema)
			if op.List == "whole" {
				if door.AnswerBy == "" {
					return door, fmt.Errorf("x-hubtask-rest-list: whole needs x-hubtask-rest-answer")
				}
				door.AnswerWhole = true
			}
			door.AnswerRows = answer.Type == "array" && !door.AnswerWhole
			_, paged := answer.Properties["page"]
			if data, listed := answer.Properties["data"]; listed && data.Type == "array" && door.AnswerBy != "" && !door.AnswerWhole {
				door.AnswerPage, door.AnswerData = paged, !paged && op.List == "data"
			}
			if op.List != "" && !door.AnswerData && !door.AnswerWhole {
				return door, fmt.Errorf("x-hubtask-rest-list %q needs an answer listed under data, without a page, and its mapper", op.List)
			}
			if door.AnswerRows && door.AnswerBy == "" {
				return door, fmt.Errorf("an answer that is a bare array needs x-hubtask-rest-answer")
			}
			if version, versioned := answer.Properties["version"]; versioned && doc.kind(version) == "integer" {
				door.ETag = "version"
			}
			if op.ETagFrom != "" {
				// A nested part's member, `item.version`, is named by its part; a version the answer
				// does not show is the output's, where the contract declares the ETag header.
				_, tagged := response.Headers["ETag"]
				if _, held := answer.Properties[strings.SplitN(op.ETagFrom, ".", 2)[0]]; !held && !tagged {
					return door, fmt.Errorf("x-hubtask-rest-etag names %s, which the answer does not hold", op.ETagFrom)
				}
				door.ETag = op.ETagFrom
			}
			// Typed by the contract: the answer passes through its generated type, so it holds
			// the contract's shape whatever else the use case's output carries. An answer written
			// inline has no type of its own and is written as the output.
			if ref := strings.TrimPrefix(content.Schema.Ref, "#/components/schemas/"); ref != "" && bodies[ref] {
				door.AnswerType = "openapi." + ref
			}
		}
		break
	}
	if door.Status == 0 {
		return door, fmt.Errorf("no successful answer")
	}
	if _, ok := op.Responses["204"]; ok && door.Status != 204 {
		door.NothingFound = true
	}
	if op.Alternate != nil {
		if op.Alternate.When == "" || op.Alternate.Answer == "" {
			return door, fmt.Errorf("x-hubtask-rest-alternate needs when and answer")
		}
		for _, status := range []string{"200", "201", "202"} {
			if _, ok := op.Responses[status]; ok && status != fmt.Sprint(door.Status) {
				if _, err := fmt.Sscan(status, &door.AlternateStatus); err != nil {
					return door, fmt.Errorf("response status %q is no number: %w", status, err)
				}
				break
			}
		}
		if door.AlternateStatus == 0 {
			return door, fmt.Errorf("x-hubtask-rest-alternate needs a second successful answer")
		}
		door.AlternateWhen, door.AlternateBy = op.Alternate.When, op.Alternate.Answer
	}
	return door, nil
}

// serverTypes reads the generated router's method signatures, every generated type's name, and
// the types that are text (`type Module string`).
func serverTypes(source []byte) (map[string][]*ast.Field, map[string]bool, map[string]bool, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "Api.gen.go", source, parser.SkipObjectResolution)
	if err != nil {
		return nil, nil, nil, err
	}
	signatures := map[string][]*ast.Field{}
	bodies := map[string]bool{}
	texts := map[string]bool{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			bodies[typeSpec.Name.Name] = true
			if ident, ok := typeSpec.Type.(*ast.Ident); ok && ident.Name == "string" {
				texts["openapi."+typeSpec.Name.Name] = true
			}
			iface, ok := typeSpec.Type.(*ast.InterfaceType)
			if !ok || typeSpec.Name.Name != "ServerInterface" {
				continue
			}
			for _, method := range iface.Methods.List {
				fn, ok := method.Type.(*ast.FuncType)
				if !ok || len(method.Names) != 1 {
					continue
				}
				// w and r are one field each in the generated source, so [2:] is what follows them.
				signatures[method.Names[0].Name] = fn.Params.List
			}
		}
	}
	return signatures, bodies, texts, nil
}

// qualified names a generated type from the rest package: `ItemId` is `openapi.ItemId`.
func qualified(expr ast.Expr) string {
	text := types.ExprString(expr)
	if ident, ok := expr.(*ast.Ident); ok && types.Universe.Lookup(ident.Name) == nil {
		return "openapi." + text
	}
	return text
}

func slicesContains(list []string, s string) bool {
	for _, each := range list {
		if each == s {
			return true
		}
	}
	return false
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func snake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

func renderREST(doors []RESTDoor) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// Code generated by tools/doors from api/openapi.yaml. DO NOT EDIT.\n\npackage rest\n\n")
	b.WriteString("import (\n\t\"net/http\"\n\n")
	if strings.Contains(fmt.Sprint(doors), "openapi_types.") {
		b.WriteString("\topenapi_types \"github.com/oapi-codegen/runtime/types\"\n\n")
	}
	b.WriteString("\t\"github.com/Jersyfi/hubtask/core/application/usecase\"\n")
	b.WriteString("\t\"github.com/Jersyfi/hubtask/presentation/openapi\"\n)\n\n")
	b.WriteString("// restDoors is every operation answered by the generated mapping, by operationId.\n")
	b.WriteString("var restDoors = map[string]restDoor{\n")
	for _, d := range doors {
		if d.DelegateTo != "" {
			continue
		}
		extra := ""
		if d.ShownOnce != "" {
			extra += fmt.Sprintf(", ShownOnce: %q", d.ShownOnce)
		}
		if len(d.QueryAs) > 0 {
			keys := make([]string, 0, len(d.QueryAs))
			for key := range d.QueryAs {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			pairs := make([]string, 0, len(keys))
			for _, key := range keys {
				pairs = append(pairs, fmt.Sprintf("%q: %q", key, d.QueryAs[key]))
			}
			extra += ", QueryAs: map[string]string{" + strings.Join(pairs, ", ") + "}"
		}
		if len(d.Request) > 0 {
			extra += fmt.Sprintf(", Request: %#v", d.Request)
		}
		if d.Empty {
			extra += ", Empty: true"
		}
		if d.NothingFound {
			extra += ", NothingFound: true"
		}
		if len(d.ReadOnly) > 0 {
			extra += fmt.Sprintf(", ReadOnly: %#v", d.ReadOnly)
		}
		if len(d.Flatten) > 0 {
			outer := make([]string, 0, len(d.Flatten))
			for name := range d.Flatten {
				outer = append(outer, name)
			}
			sort.Strings(outer)
			parts := make([]string, 0, len(outer))
			for _, name := range outer {
				inner := make([]string, 0, len(d.Flatten[name]))
				for member := range d.Flatten[name] {
					inner = append(inner, member)
				}
				sort.Strings(inner)
				pairs := make([]string, 0, len(inner))
				for _, member := range inner {
					pairs = append(pairs, fmt.Sprintf("%q: %q", member, d.Flatten[name][member]))
				}
				parts = append(parts, fmt.Sprintf("%q: {%s}", name, strings.Join(pairs, ", ")))
			}
			extra += ", Flatten: map[string]map[string]string{" + strings.Join(parts, ", ") + "}"
		}
		if len(d.NullAs) > 0 {
			keys := make([]string, 0, len(d.NullAs))
			for key := range d.NullAs {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			pairs := make([]string, 0, len(keys))
			for _, key := range keys {
				value := "nil"
				if d.NullAs[key] != nil {
					value = fmt.Sprintf("%#v", d.NullAs[key])
				}
				pairs = append(pairs, fmt.Sprintf("%q: %s", key, value))
			}
			extra += ", NullAs: map[string]any{" + strings.Join(pairs, ", ") + "}"
		}
		if d.Writer != "" {
			extra += fmt.Sprintf(", Writer: (*RestController).%s, WriterMembers: %#v", d.Writer, d.WriterMembers)
		}
		if len(d.NullTo) > 0 {
			extra += ", NullTo: " + stringMap(d.NullTo)
		}
		if len(d.Expand) > 0 {
			keys := make([]string, 0, len(d.Expand))
			for key := range d.Expand {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			pairs := make([]string, 0, len(keys))
			for _, key := range keys {
				pairs = append(pairs, fmt.Sprintf("%q: %q", key, d.Expand[key]))
			}
			extra += ", Expand: map[string]string{" + strings.Join(pairs, ", ") + "}"
		}
		if len(d.UTC) > 0 {
			extra += fmt.Sprintf(", UTC: %#v", d.UTC)
		}
		if len(d.Words) > 0 {
			extra += fmt.Sprintf(", Words: %#v", d.Words)
		}
		if len(d.Dropped) > 0 {
			extra += fmt.Sprintf(", Dropped: %#v", d.Dropped)
		}
		if d.NoStore {
			extra += ", NoStore: true"
		}
		if d.AlternateWhen != "" {
			extra += fmt.Sprintf(", AlternateWhen: %q, AlternateStatus: %d, AlternateBy: answerBy(%s)", d.AlternateWhen, d.AlternateStatus, d.AlternateBy)
		}
		fmt.Fprintf(&b, "\t%q: {UseCase: %q, Status: %d, Query: %#v, IfMatch: %t, IfMatchAs: %q, StepUp: %t, BodyRequired: %t, ETag: %q, BodyAs: %q, Location: %q, NullClears: %t, Integers: %#v%s},\n",
			d.OperationID, d.UseCase, d.Status, d.Query, d.IfMatch, d.IfMatchAs, d.StepUp, d.BodyRequired, d.ETag, d.BodyAs, d.Location, d.NullClears, d.Integers, extra)
	}
	b.WriteString("}\n")
	for _, d := range doors {
		if d.DelegateTo != "" {
			signature := strings.Join(append([]string{"w http.ResponseWriter", "r *http.Request"}, d.Params...), ", ")
			args := strings.Join(append([]string{"w", "r"}, d.Args...), ", ")
			fmt.Fprintf(&b, "\n// %s answers %s %s by the adapter in %s, which holds the connection.\n", upperFirst(d.OperationID), d.Method, d.Path, d.DelegateTo)
			fmt.Fprintf(&b, "func (c *RestController) %s(%s) {\n\tif c.%s == nil {\n\t\tc.pending.%s(%s)\n\t\treturn\n\t}\n\tc.%s.%s(%s)\n}\n",
				upperFirst(d.OperationID), signature, d.DelegateTo, upperFirst(d.OperationID), args, d.DelegateTo, upperFirst(d.OperationID), args)
			continue
		}
		fmt.Fprintf(&b, "\n// %s answers %s %s by the generated mapping.\n", upperFirst(d.OperationID), d.Method, d.Path)
		fmt.Fprintf(&b, "func (c *RestController) %s(%s) {\n", upperFirst(d.OperationID),
			strings.Join(append([]string{"w http.ResponseWriter", "r *http.Request"}, d.Params...), ", "))
		in := make([]string, 0, len(d.PathArgs))
		for _, arg := range d.PathArgs {
			in = append(in, fmt.Sprintf("%q: %s", arg.Input, arg.Value))
		}
		params := "nil"
		if d.ParamsArg != "" {
			params = d.ParamsArg
		}
		if d.Form != "" {
			fmt.Fprintf(&b, "\tif formEncoded(r) {\n\t\tc.%s(w, r)\n\t\treturn\n\t}\n", d.Form)
		}
		body, answer := "nil", "nil"
		if d.BodyType != "" {
			fmt.Fprintf(&b, "\tvar body %s\n", d.BodyType)
			body = "&body"
		}
		switch {
		case d.AnswerBy != "" && d.AnswerRows:
			answer = "answerRows(" + d.AnswerBy + ")"
		case d.AnswerBy != "" && d.AnswerPage:
			answer = "answerPage(" + d.AnswerBy + ")"
		case d.AnswerBy != "" && d.AnswerData:
			answer = "answerData(" + d.AnswerBy + ")"
		case d.AnswerBy != "":
			answer = "answerBy(" + d.AnswerBy + ")"
		case d.AnswerType != "":
			fmt.Fprintf(&b, "\tvar answer %s\n", d.AnswerType)
			answer = "&answer"
		}
		fmt.Fprintf(&b, "\tc.door(w, r, restDoors[%q], usecase.Input{%s}, %s, %s, %s)\n}\n",
			d.OperationID, strings.Join(in, ", "), params, body, answer)
	}
	return format.Source(b.Bytes())
}

// stringMap renders a map of names as Go source, its keys sorted.
func stringMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, fmt.Sprintf("%q: %q", key, m[key]))
	}
	return "map[string]string{" + strings.Join(pairs, ", ") + "}"
}
