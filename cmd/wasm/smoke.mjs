#!/usr/bin/env node
// smoke.mjs is a Node.js verification harness for the WASM entrypoint built
// from this directory (see main.go): it loads the module the way a browser
// consumer would, calls the exposed global functions and reads back the
// results, without a browser. It is not part of `go test`, since syscall/js
// glue cannot run under the plain Go toolchain, and it gates the release:
// it exits non-zero when any assertion fails. The screenpack it loads is the
// repo's default/ folder; the Go suite pins the library's behavior.
//
// Usage: node cmd/wasm/smoke.mjs [path/to/screenpack.wasm]
// (defaults to ./screenpack.wasm, relative to the repo root)

import { execSync } from "node:child_process";
import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..");
const wasmPath = path.resolve(process.argv[2] || path.join(repoRoot, "screenpack.wasm"));

const goroot = execSync("go env GOROOT").toString().trim();
await import(`file://${path.join(goroot, "lib", "wasm", "wasm_exec.js")}`);

const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(wasmPath), go.importObject);
go.run(instance); // does not return: keeps the Go runtime (and its registered functions) alive

const api = globalThis.OpenKakutouScreenpack;

function assert(condition, message) {
	if (!condition) {
		console.error(`FAIL: ${message}`);
		process.exitCode = 1;
	} else {
		console.log(`ok - ${message}`);
	}
}

function assertEqual(actual, expected, message) {
	const matches = JSON.stringify(actual) === JSON.stringify(expected);
	if (!matches) {
		console.error(`FAIL: ${message}: got ${JSON.stringify(actual)}, want ${JSON.stringify(expected)}`);
		process.exitCode = 1;
	} else {
		console.log(`ok - ${message}`);
	}
}

function assertError(result, nulls, message) {
	assert(typeof result.error === "string" && result.error.length > 0, `${message}: error is a non-empty string (got: ${result.error})`);
	for (const name of nulls) {
		assert(result[name] === null, `${message}: ${name} is null`);
	}
}

// assertProblems checks a failed load or resolve: the list of problems, each
// with a file, a JSON Pointer path and a reason, and nothing else.
function assertProblems(result, nulls, message) {
	assertError(result, nulls, message);
	const problems = JSON.parse(result.problems);
	assert(Array.isArray(problems) && problems.length > 0, `${message}: problems is a non-empty array`);
	for (const problem of problems) {
		assertEqual(Object.keys(problem).sort(), ["file", "path", "reason"], `${message}: a problem has file, path and reason`);
		assert(typeof problem.file === "string" && problem.file.length > 0, `${message}: a problem names its file`);
		assert(typeof problem.reason === "string" && problem.reason.length > 0, `${message}: a problem has a reason`);
	}
	return problems;
}

// readFolder returns every file under dir as { relative path: Uint8Array }.
function readFolder(dir) {
	const files = {};
	for (const entry of readdirSync(dir, { recursive: true, withFileTypes: true })) {
		if (entry.isFile()) {
			const full = path.join(entry.parentPath, entry.name);
			files[path.relative(dir, full).split(path.sep).join("/")] = new Uint8Array(readFileSync(full));
		}
	}
	return files;
}

const screenNames = [
	"title", "characterSelect", "stageSelect", "matchSetup", "versus", "options",
	"pause", "moveList", "results", "continue", "victory", "error",
];

const defaultFiles = readFolder(path.join(repoRoot, "default"));
const defaultName = /"name":\s*"([^"]*)"/.exec(readFileSync(path.join(repoRoot, "default", "screenpack.json"), "utf8"))[1];

function without(files, ...names) {
	const copy = { ...files };
	for (const name of names) {
		delete copy[name];
	}
	return copy;
}

// onlyTitle keeps the default's assets and root file but a single screen.
function onlyTitle(files) {
	const copy = {};
	for (const [name, data] of Object.entries(files)) {
		if (!name.startsWith("screens/") || name === "screens/title.json") {
			copy[name] = data;
		}
	}
	return copy;
}

// --- load ---
const loaded = api.load(defaultFiles);
assert(loaded.error === null, `load: the default pack reports no error (got: ${loaded.error})`);
assert(loaded.problems === null, "load: the default pack has no problems");
const pack = JSON.parse(loaded.screenpack);
assertEqual(pack.name, defaultName, "load: the screenpack carries the default pack's name");
assertEqual(Object.keys(pack.screens).sort(), [...screenNames].sort(), "load: every screen is present");
assert(Array.isArray(JSON.parse(loaded.warnings)), "load: warnings is a JSON array");
assert(pack.screens.pause.silent === true, "load: a screen with \"music\": null is silent");
assert(pack.screens.title.silent === undefined, "load: a screen with music left out has no silent key");

// A screen file with no recognized name is a warning, not a failure.
const warned = api.load({ ...defaultFiles, "screens/credits.json": new TextEncoder().encode("{}") });
assert(warned.error === null, `load: an unknown screen file reports no error (got: ${warned.error})`);
assertEqual(JSON.parse(warned.warnings).map((w) => w.file), ["screens/credits.json"], "load: the unknown screen file is one warning");
const warnedPack = JSON.parse(warned.screenpack);
assert(!("silent" in warnedPack), "load: the screenpack JSON has no silent key");
assert(!("warnings" in warnedPack), "load: the screenpack JSON has no warnings key");

const loadNulls = ["screenpack", "warnings"];
const resolveNulls = ["screens", "fromDefault", "default", "warnings"];

const noRoot = api.load(without(defaultFiles, "screenpack.json"));
const rootProblems = assertProblems(noRoot, loadNulls, "load: no screenpack.json");
assertEqual(rootProblems.map((p) => p.file), ["screenpack.json"], "load: no screenpack.json: the problem names the root file");

const noLogo = api.load(without(defaultFiles, "images/logo.png"));
const logoProblems = assertProblems(noLogo, loadNulls, "load: a screen referencing a missing image");
assert(logoProblems.some((p) => p.file === "screens/title.json" && p.path.startsWith("/logo")), "load: the missing image is reported on screens/title.json under /logo");

assertError(api.load(), ["screenpack", "warnings", "problems"], "load: no argument");
assertError(api.load("not an object"), ["screenpack", "warnings", "problems"], "load: a string instead of files");
assertError(api.load({ "screenpack.json": "not bytes" }), ["screenpack", "warnings", "problems"], "load: a file that is not a Uint8Array");

// A Proxy whose ownKeys trap throws makes the Object.keys call of syscall/js
// panic inside the Go side: export must turn the panic into an error.
const throwing = new Proxy({}, {
	ownKeys() {
		throw new Error("boom");
	},
});
assertError(api.load(throwing), ["screenpack", "warnings", "problems"], "load: a files object that throws");
assert(api.load(defaultFiles).error === null, "load: module still works after errors");

// --- resolve ---
const resolved = api.resolve(onlyTitle(defaultFiles));
assert(resolved.error === null, `resolve: a pack with one screen reports no error (got: ${resolved.error})`);
assertEqual(JSON.parse(resolved.fromDefault), screenNames.filter((n) => n !== "title").sort(), "resolve: fromDefault lists every screen the pack lacks");
assertEqual(Object.keys(JSON.parse(resolved.screens)).sort(), [...screenNames].sort(), "resolve: every screen is present");
assertEqual(JSON.parse(resolved.default).name, defaultName, "resolve: default is the default screenpack");
assert(Array.isArray(JSON.parse(resolved.warnings)), "resolve: warnings is a JSON array");
const resolvedScreens = JSON.parse(resolved.screens);
assert(resolvedScreens.pause.silent === true, "resolve: a borrowed silent screen is silent");
assert(resolvedScreens.title.silent === undefined, "resolve: a screen with music left out has no silent key");

const complete = api.resolve(defaultFiles);
assert(complete.error === null, `resolve: the default pack reports no error (got: ${complete.error})`);
assertEqual(JSON.parse(complete.fromDefault), [], "resolve: a complete pack borrows nothing");

assertProblems(api.resolve(without(defaultFiles, "screenpack.json")), resolveNulls, "resolve: no screenpack.json");
assertError(api.resolve(), ["screens", "fromDefault", "default", "warnings", "problems"], "resolve: no argument");
