// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

const (
	// maxAPIPlace is the most characters of a name that a note repeats to say
	// where it is about: a path of half a file with a thousand parameters of an
	// unexpected shape would otherwise be copied a thousand times.
	maxAPIPlace = 60

	// maxAPIShared is the most bytes of content types that the operations of a
	// Swagger file take from its root, since each of them draws them again. The
	// longest list seen in 550 files has 298.
	maxAPIShared = 512
)

// apiSpec is what the summary shows of a file. Texts are clean, of one line,
// and lines count from 0. What has a single note keeps the first there is: one
// says that something is missing there, and all of them could be thousands.
type apiSpec struct {
	dialect        apiDialect
	version        string // of the dialect
	title, release string
	line           int      // the first of the root
	notes          []string // of the title and the release
	servers        []apiServer
	sections       []apiSection // in source order
}

// apiServer is an address the API answers at.
type apiServer struct {
	url, text string
	line      int    // that of the header when the servers come after a section
	note      string // in its place, when it cannot be read
}

// apiSection is the paths, the webhooks or the components of a file. Only one
// of paths and counts is used. One with nothing but a note is an entry of the
// root that cannot be read, and may have been any of them.
type apiSection struct {
	title  string // empty for paths
	line   int
	paths  []apiPath
	counts []apiCount
	note   string
}

// apiCount is how many entries a kind of component has, or where they are.
type apiCount struct {
	name, ref string
	count     int
	line      int
	note      string
}

// apiPath is a path or a webhook. It has no name when it stands for a $ref or a
// note in the place of one.
type apiPath struct {
	name, ref  string
	line       int
	operations []apiOperation
	notes      []string
}

// apiOperation is a method of a path.
type apiOperation struct {
	method, text, ref string // the method in capitals
	line              int
	deprecated        bool
	parameters        []apiParameter // may be shared with other operations
	body              *apiBody
	responses         []apiResponse
	notes             []apiNote // of its parts with an unexpected shape, by line
}

// apiParameter is a parameter of an operation, its own or of its path. One of
// the path has the line of the path, since it is drawn under every operation.
type apiParameter struct {
	name, in, ref string
	required      bool
	line          int
	note          string
}

// apiBody is the content types an operation takes.
type apiBody struct {
	types []string // may be shared with other operations
	ref   string
	line  int
	note  string
}

// apiResponse is an answer of an operation, by its code.
type apiResponse struct {
	code, text, ref string
	line            int
	note            string
}

// apiNote is a warning and the line it is about.
type apiNote struct {
	text string
	line int
}

// apiPlace is where in the file something is: the names of the keys down to it.
type apiPlace [6]string

// in is the place of a key right under this one.
func (p apiPlace) in(name string) apiPlace {
	for i := range p {
		if p[i] == "" {
			p[i] = name
			return p
		}
	}
	return p
}

// shape is the note of a value that is not what the format has in its place.
func (p apiPlace) shape(line int) string {
	const before, after = "Unexpected shape in ", " (line "
	size := len(before) + len(after) + 16
	for i, name := range p {
		p[i] = apiShort(name)
		size += len(p[i]) + 1
	}
	var note strings.Builder
	note.Grow(size)
	note.WriteString(before)
	for i, name := range p {
		if name == "" {
			break
		}
		if i > 0 {
			note.WriteByte('.')
		}
		note.WriteString(name)
	}
	note.WriteString(after)
	note.WriteString(strconv.Itoa(line + 1))
	note.WriteString(").")
	return note.String()
}

// apiShort is a name cut at maxAPIPlace, without reading what it leaves out.
func apiShort(name string) string {
	if len(name) <= maxAPIPlace {
		return name
	}
	count := 0
	for i := range name {
		if count == maxAPIPlace {
			return name[:i] + "…"
		}
		count++
	}
	return name
}

// apiSummary reads the parts of a file that depend on its dialect.
type apiSummary struct {
	dialect  apiDialect
	queries  bool     // since 3.2 a path has the method query, and others by name
	consumes []string // of the root of a Swagger file
}

// readAPI reads the summary of a file whose root is of that dialect.
func readAPI(root yamlNode, dialect apiDialect, version string) apiSpec {
	spec := apiSpec{dialect: dialect, version: version, line: root.line}
	spec.note(apiNotes(root))
	spec.info(root)
	s := apiSummary{dialect: dialect, queries: dialect == apiOpenAPI && strings.HasPrefix(version, "3.2")}
	if dialect == apiSwagger {
		var note string
		s.consumes, note = apiTypes(root, apiPlace{})
		s.consumes = apiShared(s.consumes)
		spec.note(note)
		spec.servers = apiHosts(root)
	} else {
		spec.servers = apiServers(root)
	}
	spec.sections = s.sections(root)
	if len(spec.sections) == 0 {
		return spec
	}
	// Drawn in the header, a server of a line past the paths would keep them
	// all from having a place in the map between the file and the preview.
	for i := range spec.servers {
		if spec.servers[i].line >= spec.sections[0].line {
			spec.servers[i].line = spec.line
		}
	}
	return spec
}

// note adds a note to the header, when there is one.
func (s *apiSpec) note(text string) {
	if text != "" {
		s.notes = append(s.notes, text)
	}
}

// info reads the title and the release of the API.
func (s *apiSpec) info(root yamlNode) {
	place := apiPlace{"info"}
	info, line, ok := apiValue(root, "info")
	if !ok {
		return
	}
	s.note(apiMapNote(info, line, place))
	skipped, _ := apiSkipped(info)
	s.note(skipped)
	var note string
	s.title, note = apiField(info, "title", place)
	s.note(note)
	s.release, note = apiField(info, "version", place)
	s.note(note)
}

// apiIsNull reports whether a value is null, which is taken as a missing one:
// it is what a key has while its value is not typed yet.
func apiIsNull(n yamlNode) bool { return n.kind == yamlScalar && n.class == yamlNull }

// apiNotes is what the YAML reader says of a value, on one line.
func apiNotes(n yamlNode) string {
	if len(n.notes) == 0 {
		return ""
	}
	texts := make([]string, len(n.notes))
	for i, note := range n.notes {
		texts[i] = note.text
	}
	return strings.Join(texts, " ")
}

// apiMapNote is the note of a value that should be a map: what the YAML reader
// says of it, or that it is not one.
func apiMapNote(n yamlNode, line int, place apiPlace) string {
	if note := apiNotes(n); note != "" || apiIsMap(n) || apiIsNull(n) {
		return note
	}
	return place.shape(line)
}

// apiListNote is apiMapNote for a value that should be a list.
func apiListNote(n yamlNode, line int, place apiPlace) string {
	if note := apiNotes(n); note != "" || apiIsList(n) || apiIsNull(n) {
		return note
	}
	return place.shape(line)
}

// apiSkipped is the first note of the entries of a map that the YAML reader left
// out, as a merge key, and how many they are.
func apiSkipped(n yamlNode) (note string, count int) {
	for i := range n.items {
		if n.items[i].kind == yamlSkipped && apiIsMap(n) && n.keys[i].text == "" {
			note = cmp.Or(note, apiNotes(n.items[i]))
			count++
		}
	}
	return note, count
}

// apiField is the text of a key of a map, and the note of a value that cannot
// be read whole.
func apiField(n yamlNode, key string, place apiPlace) (text, note string) {
	value, line, ok := apiValue(n, key)
	if !ok {
		return "", ""
	}
	if note = apiNotes(value); note == "" && (apiIsMap(value) || apiIsList(value)) {
		note = place.in(key).shape(line)
	}
	return apiText(value), note
}

// apiRef is where the $ref of a map leads. What is beside it is not shown, but
// in a path: the specifications have it ignored, or in 3.1 only change texts.
func apiRef(n yamlNode, place apiPlace) (ref, note string) { return apiField(n, "$ref", place) }

// apiServers reads the servers of an OpenAPI file.
func apiServers(root yamlNode) []apiServer {
	place := apiPlace{"servers"}
	list, line, ok := apiValue(root, "servers")
	if !ok || apiIsNull(list) {
		return nil
	}
	var servers []apiServer
	if note := apiListNote(list, line, place); note != "" {
		servers = append(servers, apiServer{line: line, note: note})
	}
	if !apiIsList(list) {
		return servers
	}
	noted := -1 // the line of the last note, which another there would repeat
	for i := range list.items {
		item, line := apiItem(list, i)
		server := apiServer{line: line, note: apiNotes(item)}
		if apiIsMap(item) {
			var url, text string
			server.url, url = apiField(item, "url", place)
			server.text, text = apiField(item, "description", place)
			skipped, _ := apiSkipped(item)
			server.note = cmp.Or(server.note, url, text, skipped)
		}
		if server.url == "" && server.note == "" {
			// An empty address is where the file is served from, and says nothing.
			_, _, given := apiValue(item, "url")
			if server.text == "" && (given || line == noted) {
				continue
			}
			if !given {
				server.note, noted = place.shape(line), line
			}
		}
		servers = append(servers, server)
	}
	return servers
}

// apiHosts are the addresses of a Swagger file: its host and base path under
// each scheme. With no scheme they are those of where the file is served from,
// which it does not say, and with no host only the base path is known.
func apiHosts(root yamlNode) []apiServer {
	host, hostNote := apiField(root, "host", apiPlace{})
	base, baseNote := apiField(root, "basePath", apiPlace{})
	schemes, line, schemesNote := apiSchemes(root)
	for _, key := range [...]string{"basePath", "host"} {
		if _, at, ok := apiValue(root, key); ok {
			line = at
		}
	}
	var servers []apiServer
	switch {
	case host != "" && len(schemes) > 0:
		for _, scheme := range schemes {
			servers = append(servers, apiServer{url: scheme + "://" + host + base, line: line})
		}
	case host+base != "":
		servers = append(servers, apiServer{url: host + base, line: line})
	}
	if note := cmp.Or(hostNote, baseNote, schemesNote); note != "" {
		servers = append(servers, apiServer{line: line, note: note})
	}
	return servers
}

// apiSchemes are the schemes of a Swagger file: the four of the specification,
// each one once, since any text any number of times would repeat a long host
// without end.
func apiSchemes(root yamlNode) (schemes []string, line int, note string) {
	place := apiPlace{"schemes"}
	list, line, ok := apiValue(root, "schemes")
	if !ok {
		return nil, line, ""
	}
	note = apiListNote(list, line, place)
	if !apiIsList(list) {
		return nil, line, note
	}
	for i := range list.items {
		item, at := apiItem(list, i)
		switch scheme := apiText(item); scheme {
		case "http", "https", "ws", "wss":
			if !slices.Contains(schemes, scheme) {
				schemes = append(schemes, scheme)
			}
		default:
			if note == "" {
				note = cmp.Or(apiNotes(item), place.shape(at))
			}
		}
	}
	return schemes, line, note
}

// apiTypes reads the content types a Swagger file has under consumes.
func apiTypes(n yamlNode, place apiPlace) (types []string, note string) {
	place = place.in("consumes")
	list, line, ok := apiValue(n, "consumes")
	if !ok || apiIsNull(list) {
		return nil, ""
	}
	note = apiListNote(list, line, place)
	if !apiIsList(list) {
		return nil, note
	}
	types = make([]string, 0, len(list.items))
	for i := range list.items {
		item, line := apiItem(list, i)
		text := apiText(item)
		if text != "" {
			types = append(types, text)
		}
		if note == "" {
			if note = apiNotes(item); note == "" && text == "" {
				note = place.shape(line)
			}
		}
	}
	return types, note
}

// apiShared cuts the content types that every operation repeats at
// maxAPIShared, with a sign that there are more.
func apiShared(types []string) []string {
	size := 0
	for i, text := range types {
		if size += len(text); size > maxAPIShared {
			return append(types[:i:i], "…")
		}
	}
	return types
}

// sections reads what the root has besides the header, in source order.
func (s apiSummary) sections(root yamlNode) []apiSection {
	var sections []apiSection
	// Swagger has the kinds of component at the root, often on both sides of
	// the paths. They are one section, where the last of them is.
	components, place := apiSection{title: "components"}, -1
	for i := range root.items {
		value, line := apiItem(root, i)
		name := apiName(root, i)
		section := apiSection{line: line}
		switch {
		case name == "" && value.kind == yamlSkipped:
			section.note = apiNotes(value)
		case name == "paths":
			s.paths(&section, value, name)
		case s.dialect == apiSwagger:
			if name == "definitions" || name == "parameters" || name == "responses" || name == "securityDefinitions" {
				if place != len(sections) {
					place, components.line = len(sections), line
				}
				components.counts = append(components.counts, apiCounted(value, name, line, apiPlace{}))
			}
			continue
		case name == "webhooks":
			section.title = name
			s.paths(&section, value, name)
		case name == "components":
			section.title = name
			section.count(value)
		default:
			continue
		}
		if len(section.paths)+len(section.counts) > 0 || section.note != "" {
			sections = append(sections, section)
		}
	}
	if place >= 0 {
		sections = slices.Insert(sections, place, components)
	}
	return sections
}

// count reads how many components of each kind an OpenAPI file has.
func (s *apiSection) count(n yamlNode) {
	place := apiPlace{"components"}
	s.note = apiMapNote(n, s.line, place)
	if !apiIsMap(n) {
		return
	}
	for i := range n.items {
		value, line := apiItem(n, i)
		name := apiName(n, i)
		switch {
		case strings.HasPrefix(name, "x-"):
		case name == "$ref" && apiText(value) != "":
			s.counts = append(s.counts, apiCount{ref: apiText(value), line: line})
		case name == "" && value.kind == yamlSkipped:
			s.counts = append(s.counts, apiCount{line: line, note: apiNotes(value)})
		default:
			s.counts = append(s.counts, apiCounted(value, name, line, place))
		}
	}
}

// apiCounted counts the entries of a kind of component. An entry that cannot be
// read is not counted but noted, since it may stand for any number of them.
func apiCounted(n yamlNode, name string, line int, place apiPlace) apiCount {
	c := apiCount{name: name, line: line, note: apiMapNote(n, line, place.in(name))}
	if ref, _, ok := apiValue(n, "$ref"); ok && len(n.items) == 1 && apiText(ref) != "" {
		c.ref = apiText(ref)
		return c
	}
	if apiIsMap(n) {
		note, skipped := apiSkipped(n)
		c.note, c.count = cmp.Or(c.note, note), len(n.items)-skipped
	}
	return c
}

// paths reads the paths or the webhooks of a file, which name says.
func (s apiSummary) paths(section *apiSection, n yamlNode, name string) {
	place := apiPlace{name}
	section.note = apiMapNote(n, section.line, place)
	if !apiIsMap(n) {
		return
	}
	section.paths = make([]apiPath, 0, len(n.items))
	for i := range n.items {
		value, line := apiItem(n, i)
		name := apiName(n, i)
		if strings.HasPrefix(name, "x-") {
			continue
		}
		var path apiPath
		switch {
		case name == "$ref" && apiText(value) != "":
			path = apiPath{ref: apiText(value), line: line}
		case name == "":
			path = apiPath{line: line, notes: []string{apiNotes(value)}}
			if value.kind != yamlSkipped {
				path.notes[0] = place.shape(line)
			}
		default:
			path = s.path(value, name, line, place.in(name))
		}
		section.paths = append(section.paths, path)
	}
}

// path reads the operations of a path, each with the parameters of the path.
func (s apiSummary) path(n yamlNode, name string, line int, place apiPlace) apiPath {
	path := apiPath{name: name, line: line}
	if note := apiMapNote(n, line, place); note != "" {
		path.notes = append(path.notes, note)
	}
	if !apiIsMap(n) {
		return path
	}
	var note string
	if path.ref, note = apiRef(n, place); note != "" {
		path.notes = append(path.notes, note)
	}
	shared := s.parameters(n, place)
	for _, note := range shared.notes {
		path.notes = append(path.notes, note.text)
	}
	for i := range shared.list {
		shared.list[i].line = line
	}
	if shared.body != nil {
		shared.body.line = line
	}
	for i := range n.items {
		value, line := apiItem(n, i)
		key := apiName(n, i)
		switch key {
		case "get", "put", "post", "delete", "options", "head", "patch", "trace":
			path.operations = append(path.operations, s.operation(value, key, line, place.in(key), shared))
		case "query":
			if s.queries {
				path.operations = append(path.operations, s.operation(value, key, line, place.in(key), shared))
			}
		case "additionalOperations":
			// Any number of methods of any name, which are said and not drawn.
			if s.queries && !apiIsNull(value) && (!apiIsMap(value) || len(value.items) > 0) {
				path.notes = append(path.notes, "additionalOperations not shown (line "+strconv.Itoa(line+1)+").")
			}
		case "":
			if value.kind == yamlSkipped {
				path.notes = append(path.notes, apiNotes(value))
			}
		}
	}
	return path
}

// operation reads a method of a path.
func (s apiSummary) operation(n yamlNode, method string, line int, place apiPlace, shared apiParameters) apiOperation {
	op := apiOperation{method: strings.ToUpper(method), line: line}
	op.note(apiMapNote(n, line, place), line)
	if !apiIsMap(n) && !apiIsNull(n) { // a null one still has the parameters of its path
		return op
	}
	var refNote string
	op.ref, refNote = apiRef(n, place)
	op.note(refNote, line)
	if op.ref != "" {
		return op
	}
	for _, key := range [...]string{"summary", "description", "operationId"} {
		var note string
		op.text, note = apiField(n, key, place)
		if note != "" {
			_, at, _ := apiValue(n, key)
			op.note(note, at)
		}
		if op.text != "" {
			break
		}
	}
	if value, at, ok := apiValue(n, "deprecated"); ok {
		op.deprecated = apiTrue(value)
		op.note(apiNotes(value), at)
	}
	own := s.parameters(n, place)
	op.notes = append(op.notes, own.notes...)
	op.parameters = apiMerge(shared.list, own.list)
	if s.dialect == apiSwagger {
		op.body = own.body
		if op.body == nil {
			op.body = shared.body
		}
		op.body = s.typed(op.body, n, place)
	} else {
		op.body = apiRequestBody(n, place)
	}
	op.answers(n, place)
	for i := range n.items {
		if n.items[i].kind == yamlSkipped && n.keys[i].text == "" {
			value, at := apiItem(n, i)
			op.note(apiNotes(value), at)
		}
	}
	slices.SortStableFunc(op.notes, func(a, b apiNote) int { return a.line - b.line })
	return op
}

// note adds a note to the operation, when there is one.
func (o *apiOperation) note(text string, line int) {
	if text != "" {
		o.notes = append(o.notes, apiNote{text, line})
	}
}

// apiParameters is what a path or an operation has under parameters: in a
// Swagger file, the body too.
type apiParameters struct {
	list  []apiParameter
	body  *apiBody
	notes []apiNote
}

// parameters reads those of a path or of an operation.
func (s apiSummary) parameters(n yamlNode, place apiPlace) apiParameters {
	var all apiParameters
	place = place.in("parameters")
	list, line, ok := apiValue(n, "parameters")
	if !ok || apiIsNull(list) {
		return all
	}
	if ref, note := apiRef(list, place); ref != "" {
		all.list = []apiParameter{{ref: ref, line: line, note: cmp.Or(apiNotes(list), note)}}
		return all
	}
	if note := apiListNote(list, line, place); note != "" {
		all.notes = []apiNote{{note, line}}
	}
	if !apiIsList(list) {
		return all
	}
	noted := -1 // the line of the last note, which another there would repeat
	for i := range list.items {
		item, line := apiItem(list, i)
		p := apiReadParameter(item, line, place)
		// A $ref to a body cannot be told from one to any other parameter. The
		// name of a body has no use, and is often left empty.
		if s.dialect == apiSwagger && p.in == "body" {
			if all.body == nil {
				all.body = &apiBody{line: line, note: p.note}
			} else if line != noted { // there can be one
				all.notes, noted = append(all.notes, apiNote{place.shape(line), line}), line
			}
			continue
		}
		if p.name+p.ref+p.note == "" {
			if p.in == "" && line == noted {
				continue
			}
			p.note, noted = place.shape(line), line
		}
		all.list = append(all.list, p)
	}
	return all
}

// apiReadParameter reads an item of a list of parameters.
func apiReadParameter(n yamlNode, line int, place apiPlace) apiParameter {
	p := apiParameter{line: line}
	var note string
	p.ref, note = apiRef(n, place)
	if p.note = cmp.Or(apiNotes(n), note); p.ref != "" {
		return p
	}
	if apiIsMap(n) {
		var name, in string
		p.name, name = apiField(n, "name", place)
		p.in, in = apiField(n, "in", place)
		required, _, _ := apiValue(n, "required")
		p.required = apiTrue(required)
		skipped, _ := apiSkipped(n)
		p.note = cmp.Or(p.note, name, in, apiNotes(required), skipped)
	}
	return p
}

// apiMerge is the parameters of a path followed by those of an operation, which
// replace the ones of the same name and place. What is shared is copied only
// when both have some, which for the few methods of a path stays linear.
func apiMerge(shared, own []apiParameter) []apiParameter {
	if len(shared) == 0 {
		return own
	}
	if len(own) == 0 {
		return shared
	}
	type id struct{ name, in string }
	replaced := make(map[id]struct{}, len(own))
	for _, p := range own {
		if p.name != "" {
			replaced[id{p.name, p.in}] = struct{}{}
		}
	}
	all := make([]apiParameter, 0, len(shared)+len(own))
	for _, p := range shared {
		if _, ok := replaced[id{p.name, p.in}]; !ok {
			all = append(all, p)
		}
	}
	return append(all, own...)
}

// typed is the body of an operation of a Swagger file with the content types it
// takes: its own, even if an empty list, or else those of the root.
func (s apiSummary) typed(body *apiBody, n yamlNode, place apiPlace) *apiBody {
	if body == nil {
		return nil
	}
	typed := *body // one of the path is shared by its operations
	types, note := apiTypes(n, place)
	typed.note = cmp.Or(typed.note, note)
	if typed.types = types; types == nil && note == "" {
		typed.types = s.consumes
	}
	return &typed
}

// apiRequestBody reads the body of an operation of an OpenAPI file.
func apiRequestBody(n yamlNode, place apiPlace) *apiBody {
	place = place.in("requestBody")
	value, line, ok := apiValue(n, "requestBody")
	if !ok || apiIsNull(value) {
		return nil
	}
	body := &apiBody{line: line}
	var note string
	body.ref, note = apiRef(value, place)
	if body.note = cmp.Or(apiMapNote(value, line, place), note); body.ref != "" {
		return body
	}
	skipped, _ := apiSkipped(value)
	body.note = cmp.Or(body.note, skipped)
	content, at, ok := apiValue(value, "content")
	if !ok {
		return body
	}
	skipped, _ = apiSkipped(content)
	body.note = cmp.Or(body.note, apiMapNote(content, at, place.in("content")), skipped)
	if !apiIsMap(content) {
		return body
	}
	body.types = make([]string, 0, len(content.items))
	for i := range content.items {
		name := apiName(content, i)
		switch {
		case name == "$ref":
			body.types = append(body.types, "→ "+apiText(content.items[i]))
		case name != "" && !strings.HasPrefix(name, "x-"):
			body.types = append(body.types, name)
		}
	}
	return body
}

// answers reads the responses of an operation.
func (o *apiOperation) answers(n yamlNode, place apiPlace) {
	place = place.in("responses")
	all, line, ok := apiValue(n, "responses")
	if !ok {
		return
	}
	o.note(apiMapNote(all, line, place), line)
	if !apiIsMap(all) {
		return
	}
	o.responses = make([]apiResponse, 0, len(all.items))
	for i := range all.items {
		value, line := apiItem(all, i)
		code := apiName(all, i)
		if strings.HasPrefix(code, "x-") {
			continue
		}
		if ref := apiText(value); code == "$ref" && ref != "" {
			o.responses = append(o.responses, apiResponse{ref: ref, line: line})
			continue
		}
		at := place.in(code)
		response := apiResponse{code: code, line: line}
		var note, textNote, skipped string
		if response.ref, note = apiRef(value, at); response.ref == "" {
			response.text, textNote = apiField(value, "description", at)
			skipped, _ = apiSkipped(value)
		}
		response.note = cmp.Or(apiMapNote(value, line, at), note, textNote, skipped)
		if code == "" && response.note == "" {
			response.note = place.shape(line)
		}
		o.responses = append(o.responses, response)
	}
}
