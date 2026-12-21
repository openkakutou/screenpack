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
//
// It adds no behavior: all of it lives in the root package, tested apart
// from this file. smoke.mjs checks this file by loading the built module
// the way a JS consumer does.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"syscall/js"
	"testing/fstest"

	"github.com/openkakutou/screenpack"
)

const globalName = "OpenKakutouScreenpack"

func main() {
	js.Global().Set(globalName, js.ValueOf(map[string]any{
		"load":    export("load", []string{"screenpack", "warnings", "problems"}, load),
		"resolve": export("resolve", []string{"screens", "fromDefault", "default", "warnings", "problems"}, resolve),
	}))

	// Registered js.Func callbacks do not keep the Go runtime alive.
	select {}
}

// export wraps body as a JS function taking the files argument. On a wrong
// argument, an error or a panic it returns the fields as null and the error
// message, so the page never sees an exception; the problems of a
// screenpack that fails to load go in the problems field.
func export(name string, fields []string, body func(files fstest.MapFS) (map[string]any, error)) js.Func {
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
		if len(args) != 1 {
			return fail(fmt.Errorf("expected 1 argument, got %d", len(args)))
		}
		files, err := filesArg(args[0])
		if err != nil {
			return fail(err)
		}
		values, err := body(files)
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
