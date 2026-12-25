//go:build js && wasm

// Command wasm is the WASM entrypoint for the screenpack library: thin
// syscall/js glue exposing the root package to a browser (or any JS host)
// as the global OpenKakutouScreenpack, so a web app can load and resolve a
// screenpack without a Go toolchain of its own.
//
// Every function is stateless (see
// .vibe/decisions/004-wasm-entrypoint-api-shape.md), takes the screenpack's
// files as an object { relative path: Uint8Array } and returns an object
// whose fields are JSON strings or null, plus error: string | null. A wrong
// argument, a screenpack with problems or a panic sets error, never throws;
// a screenpack with problems also sets problems, a JSON list of
// {file, path, reason}. JSON field names are the json tags of the root
// package's types.
//
//	load(files)     Load: { screenpack, warnings, problems, error }
//	resolve(files)  Load then Resolve against the default screenpack:
//	                { screens, fromDefault, default, warnings, problems, error };
//	                fromDefault lists the screens and "screen/part" parts that
//	                come from the default
//	save(files, screenpackJSON)
//	                writes an edited model back: files are the screenpack as it
//	                was loaded, screenpackJSON the model (the "screenpack" of
//	                load) with the edits. Gives { files, changed, removed,
//	                problems, error }: files is an object of Uint8Array by path
//	                of every JSON file of the screenpack (the unchanged ones
//	                with the bytes they were read from, comments included),
//	                changed and removed JSON lists of paths. The written screenpack
//	                is checked as load checks it: problems lists {file, path,
//	                reason, line}.
//	create(screenpackJSON)
//	                writes a screenpack that has no files yet: { files, changed,
//	                problems, error }, the schemas checked (the assets are not)
//
//	defaultFiles()  the default screenpack's files, every file of it, assets
//	                included: { files, error }, files as in save
//	draw(files, screenpackJSON, screen, width, height, elapsedMs, optionsJSON)
//	                draws a screen of the model over the files' assets, as the
//	                game draws it, with sample content: { drawing, error }.
//	                optionsJSON picks the state shown: {"pressStart": bool,
//	                "players": 1|2, "teamMenu": 1|2, "side": 1|2}, "{}" for the
//	                usual one; teamMenu is the side whose team menu is open on
//	                the character select (none without it); side
//	                is the winner on the results and victory screens and the
//	                player continuing on the continue screen.
//	                drawing is JSON {width, height, ops, glyphs, parts}: the
//	                list to paint (view.Op, view.Glyph) and the parts with
//	                their id and box in pixels. Screens the model leaves out
//	                are drawn from the default screenpack.
//
// It adds no behavior: all of it lives in the root package, tested apart
// from this file. smoke.mjs checks this file by loading the built module
// the way a JS consumer does.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"syscall/js"
	"testing/fstest"

	"github.com/openkakutou/screenpack"
	"github.com/openkakutou/screenpack/view"
)

const globalName = "OpenKakutouScreenpack"

func main() {
	js.Global().Set(globalName, js.ValueOf(map[string]any{
		"load":         export("load", 1, []string{"screenpack", "warnings", "problems"}, withFiles(load)),
		"resolve":      export("resolve", 1, []string{"screens", "fromDefault", "default", "warnings", "problems"}, withFiles(resolve)),
		"save":         export("save", 2, []string{"files", "changed", "removed", "problems"}, save),
		"create":       export("create", 1, []string{"files", "changed", "problems"}, create),
		"defaultFiles": export("defaultFiles", 0, []string{"files"}, defaultFiles),
		"draw":         export("draw", 7, []string{"drawing"}, draw),
	}))

	// Registered js.Func callbacks do not keep the Go runtime alive.
	select {}
}

// export wraps body as a JS function taking argc arguments. On a wrong
// argument, an error or a panic it returns the fields as null and the error
// message, so the page never sees an exception; the problems of a
// screenpack that fails to load go in the problems field.
func export(name string, argc int, fields []string, body func(args []js.Value) (map[string]any, error)) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) (result any) {
		fail := func(err error) any {
			out := nullFields(fields)
			out["error"] = fmt.Sprintf("%s.%s: %v", globalName, name, err)
			var problems screenpack.Problems
			if errors.As(err, &problems) {
				encoded, encodeErr := field(problems)
				if encodeErr != nil {
					out["error"] = fmt.Sprintf("%s.%s: %v", globalName, name, encodeErr)
					return out
				}
				out["problems"] = encoded
			}
			return out
		}
		defer func() {
			// A panic escaping a js.Func would tear down the page's WASM
			// instance.
			if r := recover(); r != nil {
				result = fail(fmt.Errorf("invalid argument: %v", r))
			}
		}()
		if len(args) != argc {
			return fail(fmt.Errorf("expected %d argument(s), got %d", argc, len(args)))
		}
		values, err := body(args)
		if err != nil {
			return fail(err)
		}
		out := nullFields(fields)
		for key, value := range values {
			out[key] = value
		}
		return out
	})
}

// withFiles makes a body of the files argument a body of the arguments.
func withFiles(body func(files fstest.MapFS) (map[string]any, error)) func(args []js.Value) (map[string]any, error) {
	return func(args []js.Value) (map[string]any, error) {
		files, err := filesArg(args[0])
		if err != nil {
			return nil, err
		}
		return body(files)
	}
}

// nullFields is a result with every field and error null.
func nullFields(fields []string) map[string]any {
	out := map[string]any{"error": nil}
	for _, f := range fields {
		out[f] = nil
	}
	return out
}

// field encodes v as the JSON string of one result field.
func field(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encoding result: %w", err)
	}
	return string(data), nil
}

// filesArg copies the object { path: Uint8Array } into an in-memory file set.
func filesArg(arg js.Value) (fstest.MapFS, error) {
	if arg.Type() != js.TypeObject {
		return nil, errors.New("files: expected an object of Uint8Array by path")
	}
	uint8Array := js.Global().Get("Uint8Array")
	names := js.Global().Get("Object").Call("keys", arg)
	files := fstest.MapFS{}
	for i := range names.Length() {
		name := names.Index(i).String()
		value := arg.Get(name)
		if !value.InstanceOf(uint8Array) {
			return nil, fmt.Errorf("files: %s is not a Uint8Array", name)
		}
		size := value.Get("length").Int()
		data := make([]byte, size)
		if copied := js.CopyBytesToGo(data, value); copied != size {
			return nil, fmt.Errorf("files: %s: copied %d of %d bytes", name, copied, size)
		}
		files[name] = &fstest.MapFile{Data: data}
	}
	return files, nil
}

// warningsOf is the screenpack's warnings, an empty list rather than null.
func warningsOf(sp *screenpack.Screenpack) screenpack.Problems {
	if sp.Warnings == nil {
		return screenpack.Problems{}
	}
	return sp.Warnings
}

func load(files fstest.MapFS) (map[string]any, error) {
	sp, err := screenpack.Load(files)
	if err != nil {
		return nil, err
	}
	screenpackJSON, err := field(sp)
	if err != nil {
		return nil, err
	}
	warningsJSON, err := field(warningsOf(sp))
	if err != nil {
		return nil, err
	}
	return map[string]any{"screenpack": screenpackJSON, "warnings": warningsJSON}, nil
}

func resolve(files fstest.MapFS) (map[string]any, error) {
	pack, err := screenpack.Load(files)
	if err != nil {
		return nil, err
	}
	def, err := screenpack.Load(screenpack.DefaultFS())
	if err != nil {
		return nil, fmt.Errorf("loading the default screenpack: %w", err)
	}
	resolved, err := screenpack.Resolve(pack, def)
	if err != nil {
		return nil, err
	}
	screensJSON, err := field(resolved.Screens)
	if err != nil {
		return nil, err
	}
	fromDefaultJSON, err := field(resolved.FromDefault())
	if err != nil {
		return nil, err
	}
	defaultJSON, err := field(def)
	if err != nil {
		return nil, err
	}
	warningsJSON, err := field(warningsOf(pack))
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"screens": screensJSON, "fromDefault": fromDefaultJSON,
		"default": defaultJSON, "warnings": warningsJSON,
	}, nil
}

// modelArg decodes the model a page sends back, the JSON `load` gave with its edits.
func modelArg(arg js.Value) (*screenpack.Screenpack, error) {
	if arg.Type() != js.TypeString {
		return nil, errors.New("screenpackJSON: expected a string")
	}
	var sp screenpack.Screenpack
	if err := json.Unmarshal([]byte(arg.String()), &sp); err != nil {
		return nil, fmt.Errorf("screenpackJSON: %w", err)
	}
	return &sp, nil
}

// outputOf is the result fields of an Output: the files as an object of Uint8Array.
func outputOf(out *screenpack.Output, withRemoved bool) (map[string]any, error) {
	files := js.Global().Get("Object").New()
	for path, data := range out.Files {
		bytes := js.Global().Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(bytes, data)
		files.Set(path, bytes)
	}
	changed, err := field(nonNil(out.Changed))
	if err != nil {
		return nil, err
	}
	values := map[string]any{"files": files, "changed": changed}
	if withRemoved {
		removed, err := field(nonNil(out.Removed))
		if err != nil {
			return nil, err
		}
		values["removed"] = removed
	}
	return values, nil
}

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

func save(args []js.Value) (map[string]any, error) {
	files, err := filesArg(args[0])
	if err != nil {
		return nil, err
	}
	edited, err := modelArg(args[1])
	if err != nil {
		return nil, err
	}
	doc, err := screenpack.LoadDocument(files)
	if err != nil {
		return nil, err
	}
	doc.Screenpack = edited
	out, err := doc.Save()
	if err != nil {
		return nil, err
	}
	return outputOf(out, true)
}

func create(args []js.Value) (map[string]any, error) {
	model, err := modelArg(args[0])
	if err != nil {
		return nil, err
	}
	out, err := screenpack.New(model)
	if err != nil {
		return nil, err
	}
	return outputOf(out, false)
}

func defaultFiles(_ []js.Value) (map[string]any, error) {
	files := js.Global().Get("Object").New()
	err := fs.WalkDir(screenpack.DefaultFS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(screenpack.DefaultFS(), name)
		if err != nil {
			return err
		}
		bytes := js.Global().Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(bytes, data)
		files.Set(name, bytes)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"files": files}, nil
}

func draw(args []js.Value) (map[string]any, error) {
	files, err := filesArg(args[0])
	if err != nil {
		return nil, err
	}
	own, err := modelArg(args[1])
	if err != nil {
		return nil, err
	}
	if args[2].Type() != js.TypeString {
		return nil, errors.New("screen: expected a string")
	}
	if args[6].Type() != js.TypeString {
		return nil, errors.New("options: expected a string")
	}
	var opts view.Options
	if err := json.Unmarshal([]byte(args[6].String()), &opts); err != nil {
		return nil, fmt.Errorf("options: %w", err)
	}
	for i := 3; i < 6; i++ {
		if args[i].Type() != js.TypeNumber {
			return nil, fmt.Errorf("argument %d: expected a number", i+1)
		}
	}
	def, err := screenpack.Load(screenpack.DefaultFS())
	if err != nil {
		return nil, fmt.Errorf("loading the default screenpack: %w", err)
	}
	pack, err := view.NewPack(own, def, files, screenpack.DefaultFS())
	if err != nil {
		return nil, err
	}
	drawing, err := pack.DrawWith(args[2].String(), args[3].Int(), args[4].Int(), args[5].Int(), opts)
	if err != nil {
		return nil, err
	}
	out, err := field(drawing)
	if err != nil {
		return nil, err
	}
	return map[string]any{"drawing": out}, nil
}
