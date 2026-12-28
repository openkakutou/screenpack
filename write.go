package screenpack

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing/fstest"
	"time"

	"github.com/openkakutou/screenpack/schema"
	"github.com/tailscale/hujson"
)

// Document is a screenpack kept with the bytes of its JSON files, so that
// writing it back changes nothing that was not edited: Screenpack is the model
// to edit, Save writes it.
//
// A file whose model did not change is written as the bytes it was read from,
// comments, spaces, member order and line endings included. A file that did
// is patched on its syntax tree: the member that changed is replaced in place
// (its comments and spacing kept), a member that was added is put after the
// last one in the layout of its neighbours, a member that was removed goes
// with the comment lines before it, which stay where they were. The files
// are screenpack.json, the screens of screens/ and the sprite sheets.
type Document struct {
	// Screenpack is the model as loaded; edit it, then call Save.
	Screenpack *Screenpack

	fsys  fs.FS
	files map[string][]byte
	base  map[string]*node
}

// Output is what Save and New give: every JSON file of the screenpack, and
// which of them were written again.
type Output struct {
	// Files are the screenpack's JSON files by path, the unchanged ones with
	// the bytes they were read from. A screen the model no longer has is not in it.
	Files map[string][]byte
	// Changed lists the files whose bytes are not those that were read (all of them, for New).
	Changed []string
	// Removed lists the files the screenpack had and the model no longer does.
	Removed []string
}

// LoadDocument reads the screenpack as Load does and keeps the bytes of its
// JSON files.
func LoadDocument(fsys fs.FS) (*Document, error) {
	sp, err := Load(fsys)
	if err != nil {
		return nil, err
	}
	trees, err := fileTrees(sp)
	if err != nil {
		return nil, err
	}
	doc := &Document{Screenpack: sp, fsys: fsys, files: map[string][]byte{}, base: trees}
	for file := range trees {
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("screenpack: reading %s: %w", file, err)
		}
		doc.files[file] = data
	}
	return doc, nil
}

// Save writes the edited model: each file patched, then the whole checked as
// Load checks it (the schemas, then the references between files, the assets
// being those of the screenpack as it was read). A screenpack that does not
// pass is an error of Problems, each with its file, JSON Pointer and line in
// the bytes that would be written.
func (d *Document) Save() (*Output, error) {
	trees, err := fileTrees(d.Screenpack)
	if err != nil {
		return nil, err
	}
	out := &Output{Files: map[string][]byte{}}
	for _, file := range slices.Sorted(maps.Keys(trees)) {
		old, had := d.base[file]
		raw := d.files[file]
		if had && old.equal(trees[file]) {
			out.Files[file] = raw
			continue
		}
		if !had {
			old = &node{kind: kindObject}
			raw = skeleton(file)
		}
		data, err := patchFile(file, raw, old, trees[file])
		if err != nil {
			return nil, err
		}
		out.Files[file] = data
		out.Changed = append(out.Changed, file)
	}
	for _, file := range slices.Sorted(maps.Keys(d.base)) {
		if _, kept := trees[file]; !kept {
			out.Removed = append(out.Removed, file)
		}
	}
	overlay := overlayFS{base: d.fsys, files: out.Files, removed: out.Removed}
	if _, err := Load(overlay); err != nil {
		return nil, locateProblems(err, out.Files)
	}
	return out, nil
}

// New writes a screenpack that has no files yet: each file starts from its
// "$schema" and "formatVersion" and gets the members of the model in the order
// of the format, two spaces of indent, short objects on one line. The schemas
// are checked; the assets the model names are not, as there is no folder.
func New(sp *Screenpack) (*Output, error) {
	trees, err := fileTrees(sp)
	if err != nil {
		return nil, err
	}
	out := &Output{Files: map[string][]byte{}}
	for _, file := range slices.Sorted(maps.Keys(trees)) {
		data, err := patchFile(file, skeleton(file), &node{kind: kindObject}, trees[file])
		if err != nil {
			return nil, err
		}
		out.Files[file] = data
		out.Changed = append(out.Changed, file)
	}
	var problems Problems
	for _, file := range out.Changed {
		err := schema.Validate(kindOf(file), out.Files[file])
		var invalid schema.Invalid
		switch {
		case errors.As(err, &invalid):
			for _, issue := range invalid {
				problems = append(problems, Problem{File: file, Path: issue.Path, Reason: issue.Reason})
			}
		case err != nil:
			problems = append(problems, Problem{File: file, Reason: err.Error()})
		}
	}
	if len(problems) > 0 {
		return nil, locateProblems(problems, out.Files)
	}
	return out, nil
}

// kindOf is the schema kind of a screenpack JSON file by its path.
func kindOf(file string) string {
	switch {
	case file == RootFile:
		return "screenpack"
	case strings.HasPrefix(file, screensDir+"/"):
		return strings.TrimSuffix(strings.TrimPrefix(file, screensDir+"/"), ".json")
	}
	return "spriteSheet"
}

// skeleton is the text a new file starts from.
func skeleton(file string) []byte {
	kind := kindOf(file)
	if kind == "spriteSheet" {
		return []byte("{\n}\n")
	}
	return []byte("{\n  \"$schema\": \"" + schema.BaseURL + kind + ".schema.json\",\n  \"formatVersion\": 1\n}\n")
}

// overlayFS is the screenpack folder with its JSON files replaced by the
// ones being written, and the removed ones gone.
type overlayFS struct {
	base    fs.FS
	files   map[string][]byte
	removed []string
}

func (o overlayFS) Open(name string) (fs.File, error) {
	if data, ok := o.files[name]; ok {
		return fstest.MapFS{name: {Data: data}}.Open(name)
	}
	if slices.Contains(o.removed, name) {
		return nil, fs.ErrNotExist
	}
	if o.base == nil {
		return nil, fs.ErrNotExist
	}
	return o.base.Open(name)
}

func (o overlayFS) ReadDir(name string) ([]fs.DirEntry, error) {
	// screens/ lists the files that will be there.
	entries, err := fs.ReadDir(o.base, name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var out []fs.DirEntry
	seen := map[string]bool{}
	for _, e := range entries {
		full := name + "/" + e.Name()
		if name == "." {
			full = e.Name()
		}
		if slices.Contains(o.removed, full) {
			continue
		}
		seen[full] = true
		out = append(out, e)
	}
	for _, file := range slices.Sorted(maps.Keys(o.files)) {
		dir, base, ok := cutLast(file)
		if ok && dir == name && !seen[file] {
			out = append(out, fs.FileInfoToDirEntry(fileInfo{name: base, size: int64(len(o.files[file]))}))
		}
	}
	slices.SortFunc(out, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return out, nil
}

func cutLast(file string) (dir, base string, ok bool) {
	i := strings.LastIndex(file, "/")
	if i < 0 {
		return ".", file, true
	}
	return file[:i], file[i+1:], true
}

type fileInfo struct {
	name string
	size int64
}

func (f fileInfo) Name() string       { return f.name }
func (f fileInfo) Size() int64        { return f.size }
func (f fileInfo) Mode() fs.FileMode  { return 0o644 }
func (f fileInfo) ModTime() time.Time { return time.Time{} }
func (f fileInfo) IsDir() bool        { return false }
func (f fileInfo) Sys() any           { return nil }

// locateProblems gives each problem the line of its JSON Pointer in the bytes of its file.
func locateProblems(err error, files map[string][]byte) error {
	problems, ok := err.(Problems)
	if !ok {
		return err
	}
	out := make(Problems, len(problems))
	for i, p := range problems {
		if p.Line == 0 {
			p.Line = lineOf(files[p.File], p.Path)
		}
		out[i] = p
	}
	return out
}

// --- the syntax tree of a file ----------------------------------------------------------------

type nodeKind byte

const (
	kindScalar nodeKind = iota
	kindObject
	kindArray
)

// node is a JSON value with its members in order: what a model writes as, and what a file holds.
type node struct {
	kind    nodeKind
	raw     string // a scalar's JSON text
	keys    []string
	members map[string]*node
	items   []*node
}

func (n *node) equal(o *node) bool {
	if n == nil || o == nil {
		return n == o
	}
	if n.kind != o.kind {
		return false
	}
	switch n.kind {
	case kindScalar:
		return n.raw == o.raw
	case kindArray:
		return slices.EqualFunc(n.items, o.items, func(a, b *node) bool { return a.equal(b) })
	}
	if len(n.keys) != len(o.keys) {
		return false
	}
	for _, k := range n.keys {
		other, ok := o.members[k]
		if !ok || !n.members[k].equal(other) {
			return false
		}
	}
	return true
}

// empty is what a model writes as nothing: null, an empty list, an empty object.
func (n *node) empty() bool {
	switch n.kind {
	case kindScalar:
		return n.raw == "null"
	case kindArray:
		return len(n.items) == 0
	}
	return len(n.keys) == 0
}

// decode reads JSON text into a tree keeping the order of the members.
func decode(data []byte) (*node, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	n, err := decodeNext(dec)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func decodeNext(dec *json.Decoder) (*node, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	delim, isDelim := tok.(json.Delim)
	if !isDelim {
		raw, err := json.Marshal(tok)
		if err != nil {
			return nil, err
		}
		if number, ok := tok.(json.Number); ok {
			raw = []byte(number)
		}
		return &node{kind: kindScalar, raw: string(raw)}, nil
	}
	if delim == '[' {
		n := &node{kind: kindArray}
		for dec.More() {
			item, err := decodeNext(dec)
			if err != nil {
				return nil, err
			}
			n.items = append(n.items, item)
		}
		_, err := dec.Token()
		return n, err
	}
	n := &node{kind: kindObject, members: map[string]*node{}}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := keyTok.(string)
		member, err := decodeNext(dec)
		if err != nil {
			return nil, err
		}
		n.keys = append(n.keys, key)
		n.members[key] = member
	}
	_, err = dec.Token()
	return n, err
}

// keepZero lists the fields a file has to say even at their zero value, as the
// schemas require them: a demo part sets all four of its fields, an
// animation frame its duration and an outline its width. Any other field at its
// zero value (an empty string, 0, false, nothing) is left out, as a file leaves it out.
var keepZero = map[string]bool{
	"Demo.Enabled": true, "Demo.IdleMs": true, "Demo.FightMs": true, "Demo.Lifebar": true,
	"AnimationFrame.Ms": true, "Outline.Width": true,
}

// treeOf is the tree a value writes as: the members the json tags name, in the
// order of the fields, without what a file leaves out when it is at its zero value.
func treeOf(v any) (*node, error) {
	return toNode(reflect.ValueOf(v), "")
}

func toNode(v reflect.Value, owner string) (*node, error) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return &node{kind: kindScalar, raw: "null"}, nil
		}
		if v.Kind() == reflect.Interface {
			data, err := json.Marshal(v.Interface())
			if err != nil {
				return nil, err
			}
			return decode(data)
		}
		return toNode(v.Elem(), owner)
	case reflect.Slice, reflect.Array:
		n := &node{kind: kindArray}
		for i := range v.Len() {
			item, err := toNode(v.Index(i), owner)
			if err != nil {
				return nil, err
			}
			n.items = append(n.items, item)
		}
		return n, nil
	case reflect.Map:
		n := &node{kind: kindObject, members: map[string]*node{}}
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
		for _, k := range keys {
			member, err := toNode(v.MapIndex(k), owner)
			if err != nil {
				return nil, err
			}
			n.keys = append(n.keys, k.String())
			n.members[k.String()] = member
		}
		n.prune()
		return n, nil
	case reflect.Struct:
		n := &node{kind: kindObject, members: map[string]*node{}}
		if err := addFields(n, v); err != nil {
			return nil, err
		}
		n.prune()
		return n, nil
	}
	data, err := json.Marshal(v.Interface())
	if err != nil {
		return nil, err
	}
	return decode(data)
}

// addFields puts the exported fields of a struct in an object, an embedded struct's among them.
func addFields(n *node, v reflect.Value) error {
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if !f.IsExported() || name == "-" {
			continue
		}
		if f.Anonymous && name == "" {
			if err := addFields(n, v.Field(i)); err != nil {
				return err
			}
			continue
		}
		if name == "" {
			name = f.Name
		}
		member, err := toNode(v.Field(i), t.Name())
		if err != nil {
			return err
		}
		if member.kind == kindScalar && isZeroScalar(v.Field(i)) && !keepZero[t.Name()+"."+f.Name] {
			continue
		}
		n.keys = append(n.keys, name)
		n.members[name] = member
	}
	return nil
}

// isZeroScalar is a string, number or bool field at its zero value (not a pointer, which says nothing by being nil).
func isZeroScalar(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Float64:
		return v.IsZero()
	}
	return false
}

// prune removes what a model writes as nothing from the members of an object:
// null, an empty list, an empty object.
func (n *node) prune() {
	var keys []string
	for _, k := range n.keys {
		if n.members[k].empty() {
			delete(n.members, k)
			continue
		}
		keys = append(keys, k)
	}
	n.keys = keys
}

// fileTrees is each JSON file of a screenpack as the model writes it: the root
// file, the screens it has and its sprite sheets.
func fileTrees(sp *Screenpack) (map[string]*node, error) {
	out := map[string]*node{}
	root, err := treeOf(rootFile{
		Name: sp.Name, Author: sp.Author, Version: sp.Version, Fonts: sp.Fonts, TextStyles: sp.TextStyles,
		Sounds: sp.Sounds, Music: sp.Music, WarningColor: sp.WarningColor,
	})
	if err != nil {
		return nil, err
	}
	out[RootFile] = root
	screens := reflectScreens(&sp.Screens)
	for _, name := range slices.Sorted(maps.Keys(screens)) {
		screen := screens[name]
		tree, err := treeOf(screen)
		if err != nil {
			return nil, err
		}
		delete(tree.members, "silent")
		tree.keys = slices.DeleteFunc(tree.keys, func(k string) bool { return k == "silent" })
		if screen.(screenFile).base().Silent {
			// "music": null asks for no music, which leaving it out does not.
			if _, has := tree.members["music"]; !has {
				tree.keys = append(tree.keys, "music")
			}
			tree.members["music"] = &node{kind: kindScalar, raw: "null"}
		}
		out[screensDir+"/"+name+".json"] = tree
	}
	for _, p := range slices.Sorted(maps.Keys(sp.Sheets)) {
		tree, err := treeOf(sp.Sheets[p])
		if err != nil {
			return nil, err
		}
		out[string(p)] = tree
	}
	return out, nil
}

// reflectScreens is the screens a Screens holds, by name.
func reflectScreens(s *Screens) map[string]any {
	out := map[string]any{}
	add := func(name string, present bool, v any) {
		if present {
			out[name] = v
		}
	}
	add("title", s.Title != nil, s.Title)
	add("characterSelect", s.CharacterSelect != nil, s.CharacterSelect)
	add("stageSelect", s.StageSelect != nil, s.StageSelect)
	add("matchSetup", s.MatchSetup != nil, s.MatchSetup)
	add("versus", s.Versus != nil, s.Versus)
	add("options", s.Options != nil, s.Options)
	add("pause", s.Pause != nil, s.Pause)
	add("moveList", s.MoveList != nil, s.MoveList)
	add("dialogue", s.Dialogue != nil, s.Dialogue)
	add("results", s.Results != nil, s.Results)
	add("continue", s.Continue != nil, s.Continue)
	add("victory", s.Victory != nil, s.Victory)
	add("error", s.Error != nil, s.Error)
	return out
}

// --- patching a file ------------------------------------------------------------------------------

// patchFile applies the difference between two trees to the text of a file.
func patchFile(file string, raw []byte, old, updated *node) ([]byte, error) {
	root, err := hujson.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("screenpack: %s: %w", file, err)
	}
	p := patcher{nl: "\n"}
	if bytes.Contains(raw, []byte("\r\n")) {
		p.nl = "\r\n"
	}
	if err := p.patch(&root, old, updated, ""); err != nil {
		return nil, fmt.Errorf("screenpack: %s: %w", file, err)
	}
	return root.Pack(), nil
}

type patcher struct{ nl string }

// patch makes the value hold updated where it held old. indent is the indentation of the line the value starts on.
func (p patcher) patch(v *hujson.Value, old, updated *node, indent string) error {
	if old.equal(updated) {
		return nil
	}
	switch {
	case old.kind == kindObject && updated.kind == kindObject:
		if obj, ok := v.Value.(*hujson.Object); ok {
			return p.patchObject(obj, old, updated, indent)
		}
	case old.kind == kindArray && updated.kind == kindArray:
		if arr, ok := v.Value.(*hujson.Array); ok {
			return p.patchArray(arr, old, updated, indent)
		}
	}
	rendered, err := p.value(updated, indent)
	if err != nil {
		return err
	}
	v.Value = rendered.Value
	return nil
}

// value is a tree as the text of a new value.
func (p patcher) value(n *node, indent string) (hujson.Value, error) {
	return hujson.Parse([]byte(p.render(n, indent)))
}

const inlineWidth = 90

// render writes a tree on one line when it is short, else over several lines.
func (p patcher) render(n *node, indent string) string {
	one := inline(n)
	if n.kind == kindScalar || len(one)+len(indent) <= inlineWidth {
		return one
	}
	inner := indent + "  "
	var b strings.Builder
	switch n.kind {
	case kindArray:
		b.WriteString("[" + p.nl)
		for i, item := range n.items {
			b.WriteString(inner + p.render(item, inner))
			if i < len(n.items)-1 {
				b.WriteString(",")
			}
			b.WriteString(p.nl)
		}
		b.WriteString(indent + "]")
	default:
		b.WriteString("{" + p.nl)
		for i, k := range n.keys {
			b.WriteString(inner + strconv.Quote(k) + ": " + p.render(n.members[k], inner))
			if i < len(n.keys)-1 {
				b.WriteString(",")
			}
			b.WriteString(p.nl)
		}
		b.WriteString(indent + "}")
	}
	return b.String()
}

func inline(n *node) string {
	switch n.kind {
	case kindScalar:
		return n.raw
	case kindArray:
		parts := make([]string, len(n.items))
		for i, item := range n.items {
			parts[i] = inline(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	if len(n.keys) == 0 {
		return "{}"
	}
	parts := make([]string, len(n.keys))
	for i, k := range n.keys {
		parts[i] = strconv.Quote(k) + ": " + inline(n.members[k])
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// nameOf is the text of a member's name.
func nameOf(m hujson.ObjectMember) string {
	lit, _ := m.Name.Value.(hujson.Literal)
	var s string
	_ = json.Unmarshal(lit, &s)
	return s
}

func memberIndex(obj *hujson.Object, name string) int {
	return slices.IndexFunc(obj.Members, func(m hujson.ObjectMember) bool { return nameOf(m) == name })
}

func (p patcher) patchObject(obj *hujson.Object, old, updated *node, indent string) error {
	for _, k := range old.keys {
		if _, kept := updated.members[k]; kept {
			continue
		}
		if at := memberIndex(obj, k); at >= 0 {
			p.removeMember(obj, at, indent)
		}
	}
	for _, k := range updated.keys {
		at := memberIndex(obj, k)
		oldMember, had := old.members[k]
		switch {
		case had && at >= 0:
			member := indentOf(obj, indent)
			if err := p.patch(&obj.Members[at].Value, oldMember, updated.members[k], member); err != nil {
				return err
			}
		case at >= 0:
			// the file wrote it as something the model does not tell from nothing
			rendered, err := p.value(updated.members[k], indentOf(obj, indent))
			if err != nil {
				return err
			}
			obj.Members[at].Value.Value = rendered.Value
		case had && oldMember.equal(updated.members[k]):
			// the file leaves it out and the edit did not touch it (an offset of [0, 0])
		default:
			if err := p.insertMember(obj, k, updated.members[k], indent); err != nil {
				return err
			}
		}
	}
	return nil
}

// indentOf is the indentation the members of an object have: that of the last
// one when the object is over several lines, else the object's own plus two.
func indentOf(obj *hujson.Object, indent string) string {
	if n := len(obj.Members); n > 0 {
		if line, ok := lastLineIndent(obj.Members[n-1].Name.BeforeExtra); ok {
			return line
		}
	}
	return indent + "  "
}

// lastLineIndent is the whitespace after the last line break of an Extra, when it has one.
func lastLineIndent(extra hujson.Extra) (string, bool) {
	at := bytes.LastIndexByte(extra, '\n')
	if at < 0 {
		return "", false
	}
	rest := string(extra[at+1:])
	return rest[:len(rest)-len(strings.TrimLeft(rest, " \t"))], true
}

func (p patcher) insertMember(obj *hujson.Object, key string, n *node, indent string) error {
	memberIndent := indentOf(obj, indent)
	rendered, err := p.value(n, memberIndent)
	if err != nil {
		return err
	}
	rendered.BeforeExtra = hujson.Extra(" ")
	name := hujson.Value{Value: hujson.String(key)}
	multiline := false
	if count := len(obj.Members); count > 0 {
		_, multiline = lastLineIndent(obj.Members[count-1].Name.BeforeExtra)
	} else {
		multiline = bytes.IndexByte(obj.AfterExtra, '\n') >= 0
	}
	trailing := len(obj.Members) > 0 && obj.Members[len(obj.Members)-1].Value.AfterExtra != nil
	if multiline {
		head, closing := splitClosing(obj.AfterExtra, indent, p.nl)
		name.BeforeExtra = hujson.Extra(string(head) + p.nl + memberIndent)
		obj.AfterExtra = closing
	} else {
		name.BeforeExtra = hujson.Extra(" ")
		if len(obj.Members) == 0 {
			obj.AfterExtra = hujson.Extra(" ")
		}
	}
	if trailing {
		rendered.AfterExtra = hujson.Extra{}
	}
	obj.Members = append(obj.Members, hujson.ObjectMember{Name: name, Value: rendered})
	return nil
}

// splitClosing cuts the extra before a closing bracket into what belongs to the
// last member (a comment after it) and the line break and indentation of the bracket.
func splitClosing(after hujson.Extra, indent, nl string) (head, closing hujson.Extra) {
	at := bytes.LastIndexByte(after, '\n')
	if at < 0 {
		return after, hujson.Extra(nl + indent)
	}
	head, closing = after[:at], after[at:]
	if len(head) > 0 && head[len(head)-1] == '\r' {
		head = head[:len(head)-1]
		closing = append(hujson.Extra("\r"), closing...)
	}
	return head, closing
}

// removeMember takes a member out; the comments before it stay, moved to what follows.
func (p patcher) removeMember(obj *hujson.Object, at int, indent string) {
	member := obj.Members[at]
	if comment := commentsOf(member.Name.BeforeExtra); len(comment) > 0 {
		if at+1 < len(obj.Members) {
			next := &obj.Members[at+1].Name
			next.BeforeExtra = p.keep(comment, next.BeforeExtra, indent)
		} else {
			obj.AfterExtra = p.keep(comment, obj.AfterExtra, indent)
		}
	}
	if at == len(obj.Members)-1 && at > 0 && member.Value.AfterExtra != nil && obj.Members[at-1].Value.AfterExtra == nil {
		obj.Members[at-1].Value.AfterExtra = hujson.Extra{}
	}
	obj.Members = slices.Delete(obj.Members, at, at+1)
}

// keep puts comments before what follows them. A line comment ends at a line
// break, so one is added when the comments end with one and what follows does
// not start with a break: the closing bracket or the next name is not
// commented out.
func (p patcher) keep(comments []byte, following hujson.Extra, indent string) hujson.Extra {
	out := append(hujson.Extra{}, comments...)
	lastLine := comments[bytes.LastIndexByte(comments, '\n')+1:]
	if bytes.Contains(lastLine, []byte("//")) && !bytes.HasPrefix(bytes.TrimLeft(following, " \t"), []byte("\n")) && !bytes.HasPrefix(bytes.TrimLeft(following, " \t"), []byte("\r\n")) {
		out = append(out, p.nl+indent...)
	}
	return append(out, following...)
}

// commentsOf is the comments of an Extra as they were laid out, without the
// line break and indentation that end it, or nothing when it has none.
func commentsOf(extra hujson.Extra) []byte {
	if bytes.Contains(extra, []byte("//")) || bytes.Contains(extra, []byte("/*")) {
		return bytes.TrimRight(extra, " \t\r\n")
	}
	return nil
}

// listItem is an element of a list with the text around it: lead is what comes before it from its own
// line on (its comments, the line break, the indentation), tail what follows it on its line.
type listItem struct {
	element    hujson.Value
	lead, tail hujson.Extra
}

// splitLine cuts the text between two elements after its first line: the line's comment is about the
// element before, the rest about the one after. Without a line break it is all the second's.
func splitLine(extra hujson.Extra) (tail, lead hujson.Extra) {
	from := 0
	for {
		at := bytes.IndexByte(extra[from:], '\n')
		if at < 0 {
			return nil, extra
		}
		at += from
		line := extra[from:at]
		block := bytes.Index(line, []byte("/*"))
		if block >= 0 && !bytes.Contains(line[:block], []byte("//")) && !bytes.Contains(line[block:], []byte("*/")) {
			// The break is inside a block comment: look after the end of it.
			from += block + bytes.Index(extra[from+block:], []byte("*/")) + len("*/")
			continue
		}
		if at > 0 && extra[at-1] == '\r' {
			at--
		}
		return extra[:at], extra[at:]
	}
}

// matchItems says, for each item of updated, which item of old it is: an equal one first, wherever it
// was; one left over is an old one edited, the next after its neighbour's; -1 for a new one.
func matchItems(old, updated []*node) []int {
	from := make([]int, len(updated))
	used := make([]bool, len(old))
	for i, item := range updated {
		from[i] = -1
		for j := range old {
			if !used[j] && old[j].equal(item) {
				from[i], used[j] = j, true
				break
			}
		}
	}
	unused := func(start int) int {
		for j := start; j < len(old); j++ {
			if !used[j] {
				return j
			}
		}
		return -1
	}
	for i := range updated {
		if from[i] >= 0 {
			continue
		}
		start := 0
		if i > 0 {
			start = from[i-1] + 1
		}
		j := unused(start)
		if j < 0 {
			j = unused(0)
		}
		if j >= 0 {
			from[i], used[j] = j, true
		}
	}
	return from
}

func allObjects(items []*node) bool {
	return !slices.ContainsFunc(items, func(n *node) bool { return n.kind != kindObject })
}

// patchList writes a list of objects (a screen's background): an element that was only moved keeps
// its text and its comments, one that is taken out leaves its comments to what follows.
func (p patcher) patchList(arr *hujson.Array, old, updated *node, indent string) error {
	items := make([]listItem, len(arr.Elements))
	open, lead := splitLine(arr.Elements[0].BeforeExtra)
	for i, element := range arr.Elements {
		after := arr.AfterExtra
		if i+1 < len(arr.Elements) {
			after = arr.Elements[i+1].BeforeExtra
		}
		items[i].element, items[i].lead = element, lead
		items[i].tail, lead = splitLine(after)
	}
	closing := lead
	trailing := items[len(items)-1].element.AfterExtra != nil
	itemIndent, multiline := lastLineIndent(items[0].lead)
	if !multiline {
		itemIndent = indent + "  "
	}
	from := matchItems(old.items, updated.items)

	var out []listItem
	var left []byte // the comments of the elements taken out, for the next one
	place := func(i int) {
		item := items[i]
		for _, comment := range [][]byte{commentsOf(item.lead), commentsOf(item.tail)} {
			comment = bytes.TrimLeft(comment, " \t\r\n")
			if len(comment) > 0 {
				left = append(left, p.nl+itemIndent...)
				left = append(left, comment...)
			}
		}
	}
	removed := func(i int) bool { return !slices.Contains(from, i) }
	next := 0
	for i, item := range updated.items {
		if from[i] < 0 {
			element, err := p.value(item, itemIndent)
			if err != nil {
				return err
			}
			before := hujson.Extra(" ")
			if multiline {
				before = hujson.Extra(p.nl + itemIndent)
			}
			out = append(out, listItem{element: element, lead: before})
			continue
		}
		for ; next <= from[i]; next++ {
			if removed(next) {
				place(next)
			}
		}
		kept := items[from[i]]
		if err := p.patch(&kept.element, old.items[from[i]], item, itemIndent); err != nil {
			return err
		}
		if len(left) > 0 {
			kept.lead = append(hujson.Extra(left), p.newLine(kept.lead, itemIndent)...)
			left = nil
		}
		out = append(out, kept)
	}
	for ; next < len(items); next++ {
		if removed(next) {
			place(next)
		}
	}
	if len(left) > 0 {
		closing = append(hujson.Extra(left), p.newLine(closing, indent)...)
	}

	arr.Elements = arr.Elements[:0]
	before := open
	for i, item := range out {
		lead := item.lead
		if i > 0 && multiline && !bytes.Contains(lead, []byte("\n")) {
			lead = p.newLine(lead, itemIndent)
		}
		if i == 0 && !multiline {
			lead = items[0].lead
		}
		element := item.element
		element.BeforeExtra = slices.Concat(before, lead)
		if i == len(out)-1 {
			element.AfterExtra = nil
			if trailing {
				element.AfterExtra = hujson.Extra{}
			}
		}
		arr.Elements = append(arr.Elements, element)
		before = item.tail
	}
	arr.AfterExtra = slices.Concat(before, closing)
	return nil
}

// newLine is an extra that starts with a line break: itself, or a new line when it does not.
func (p patcher) newLine(extra hujson.Extra, indent string) hujson.Extra {
	if bytes.HasPrefix(extra, []byte("\n")) || bytes.HasPrefix(extra, []byte("\r\n")) {
		return extra
	}
	return append(hujson.Extra(p.nl+indent), bytes.TrimLeft(extra, " \t")...)
}

func (p patcher) patchArray(arr *hujson.Array, old, updated *node, indent string) error {
	list := len(arr.Elements) == len(old.items) && len(old.items) > 0 && len(updated.items) > 0
	if list && allObjects(old.items) && allObjects(updated.items) {
		return p.patchList(arr, old, updated, indent)
	}
	common := min(len(old.items), len(updated.items))
	for i := range common {
		itemIndent := indent + "  "
		if line, ok := lastLineIndent(arr.Elements[i].BeforeExtra); ok {
			itemIndent = line
		}
		if err := p.patch(&arr.Elements[i], old.items[i], updated.items[i], itemIndent); err != nil {
			return err
		}
	}
	for i := len(old.items); i > len(updated.items); i-- {
		last := len(arr.Elements) - 1
		if last >= 0 {
			removed := arr.Elements[last]
			if comment := commentsOf(removed.BeforeExtra); len(comment) > 0 {
				arr.AfterExtra = p.keep(comment, arr.AfterExtra, indent)
			}
			if last > 0 && removed.AfterExtra != nil && arr.Elements[last-1].AfterExtra == nil {
				arr.Elements[last-1].AfterExtra = hujson.Extra{}
			}
			arr.Elements = arr.Elements[:last]
		}
	}
	for _, item := range updated.items[common:] {
		if err := p.appendElement(arr, item, indent); err != nil {
			return err
		}
	}
	return nil
}

func (p patcher) appendElement(arr *hujson.Array, n *node, indent string) error {
	elementIndent := indent + "  "
	multiline := false
	if count := len(arr.Elements); count > 0 {
		if line, ok := lastLineIndent(arr.Elements[count-1].BeforeExtra); ok {
			elementIndent, multiline = line, true
		}
	} else {
		multiline = bytes.IndexByte(arr.AfterExtra, '\n') >= 0
	}
	rendered, err := p.value(n, elementIndent)
	if err != nil {
		return err
	}
	trailing := len(arr.Elements) > 0 && arr.Elements[len(arr.Elements)-1].AfterExtra != nil
	if multiline {
		head, closing := splitClosing(arr.AfterExtra, indent, p.nl)
		rendered.BeforeExtra = hujson.Extra(string(head) + p.nl + elementIndent)
		arr.AfterExtra = closing
	} else {
		rendered.BeforeExtra = hujson.Extra(" ")
		if len(arr.Elements) == 0 {
			rendered.BeforeExtra = nil
		}
	}
	if trailing {
		rendered.AfterExtra = hujson.Extra{}
	}
	arr.Elements = append(arr.Elements, rendered)
	return nil
}
