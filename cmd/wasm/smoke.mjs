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

// assertProblems checks a failed load, resolve, save or create: the list of
// problems, each with a file, a JSON Pointer path, a reason and, when there is
// a line to name, that line, and nothing else.
function assertProblems(result, nulls, message) {
	assertError(result, nulls, message);
	const problems = JSON.parse(result.problems);
	assert(Array.isArray(problems) && problems.length > 0, `${message}: problems is a non-empty array`);
	for (const problem of problems) {
		const keys = Object.keys(problem).sort().filter((key) => key !== "line");
		assertEqual(keys, ["file", "path", "reason"], `${message}: a problem has file, path and reason`);
		assert(problem.line === undefined || Number.isInteger(problem.line), `${message}: a problem's line is a number`);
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
	"pause", "moveList", "dialogue", "results", "continue", "victory", "error",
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

// --- save ---
const decoder = new TextDecoder();
const encoder = new TextEncoder();

// A pack with comments and its own line ends, to see them kept.
const commented = { ...defaultFiles };
commented["screens/pause.json"] = encoder.encode("// my pause screen\r\n" + decoder.decode(defaultFiles["screens/pause.json"]).replace(/\n/g, "\r\n"));
const model = JSON.parse(api.load(commented).screenpack);

const unchanged = api.save(commented, JSON.stringify(model));
assert(unchanged.error === null, `save: an unedited model reports no error (got: ${unchanged.error})`);
assertEqual(JSON.parse(unchanged.changed), [], "save: an unedited model changes no file");
assertEqual(JSON.parse(unchanged.removed), [], "save: an unedited model removes no file");
assert(unchanged.files["screens/pause.json"] instanceof Uint8Array, "save: files are Uint8Array by path");
assert(
	Object.keys(unchanged.files).every((name) => Buffer.compare(Buffer.from(unchanged.files[name]), Buffer.from(commented[name])) === 0),
	"save: every file of an unedited model has the bytes it was read from",
);
assertEqual(Object.keys(unchanged.files).sort(), Object.keys(commented).filter((name) => name.endsWith(".json")).sort(), "save: files are the JSON files");

const edited = structuredClone(model);
edited.name = "Edited pack";
edited.screens.pause.menu.spacing = 9.5;
const saved = api.save(commented, JSON.stringify(edited));
assert(saved.error === null, `save: an edited model reports no error (got: ${saved.error})`);
assertEqual(JSON.parse(saved.changed).sort(), ["screens/pause.json", "screenpack.json"].sort(), "save: only the files that changed are written again");
const pauseText = decoder.decode(saved.files["screens/pause.json"]);
assert(pauseText.startsWith("// my pause screen\r\n"), "save: a comment of a changed file is kept");
assert(/"spacing": 9\.5/.test(pauseText) && !pauseText.replace(/\r\n/g, "").includes("\n"), "save: the edited value is written in place, line ends kept");
assert(decoder.decode(saved.files["screenpack.json"]).includes('"name": "Edited pack"'), "save: the root file has the new name");
const reloaded = api.load({ ...commented, ...saved.files });
assert(reloaded.error === null && JSON.parse(reloaded.screenpack).name === "Edited pack", "save: the written files load, with the edit");

const removedScreen = structuredClone(model);
delete removedScreen.screens.victory;
const without_ = api.save(commented, JSON.stringify(removedScreen));
assertEqual(JSON.parse(without_.removed), ["screens/victory.json"], "save: a screen taken out of the model is removed");
assert(!("screens/victory.json" in without_.files), "save: a removed screen is not in files");

const broken = structuredClone(model);
broken.screens.title.menu.anchor = "nowhere";
const brokenResult = api.save(commented, JSON.stringify(broken));
const brokenProblems = assertProblems(brokenResult, ["files", "changed", "removed"], "save: a value the schema refuses");
assert(brokenProblems.some((p) => p.file === "screens/title.json" && p.path === "/menu/anchor" && p.line > 0), "save: the problem names the file, the pointer and the line");

assertError(api.save(commented), ["files", "changed", "removed", "problems"], "save: no model");
assertError(api.save(commented, "{not json"), ["files", "changed", "removed", "problems"], "save: a model that is not JSON");
assertError(api.save(commented, 12), ["files", "changed", "removed", "problems"], "save: a model that is not a string");
assertProblems(api.save(without(commented, "images/logo.png"), JSON.stringify(model)), ["files", "changed", "removed"], "save: a screenpack that does not load");

// --- create ---
const fresh = {
	name: "New pack", author: "Me", version: "0.1.0",
	fonts: { body: "fonts/NotoSans-Regular.ttf" },
	textStyles: { default: { font: "body", size: 3.5, color: "#ffffff" } },
	sounds: { move: "sounds/move.ogg", confirm: "sounds/confirm.ogg", cancel: "sounds/cancel.ogg", error: "sounds/error.ogg" },
};
const created = api.create(JSON.stringify(fresh));
assert(created.error === null, `create: a minimal model reports no error (got: ${created.error})`);
assertEqual(Object.keys(created.files), ["screenpack.json"], "create: a model with no screen is one file");
const createdText = decoder.decode(created.files["screenpack.json"]);
assert(createdText.startsWith('{\n  "$schema": ') && createdText.includes('\n  "formatVersion": 1,\n  "name": "New pack",'), "create: the file is laid out with its schema and format version first");
assertEqual(JSON.parse(created.changed), ["screenpack.json"], "create: every file is listed as written");
const createdPack = { ...Object.fromEntries(Object.entries(defaultFiles).filter(([name]) => !name.startsWith("screens/"))), ...created.files };
assert(api.load(createdPack).error === null, "create: the file loads beside its assets");
assertProblems(api.create(JSON.stringify({ name: "Only a name" })), ["files", "changed"], "create: a model that lacks what the schema requires");
assertError(api.create(), ["files", "changed", "problems"], "create: no argument");
assertError(api.create("{"), ["files", "changed", "problems"], "create: a model that is not JSON");

// --- defaultFiles ---
const bundled = api.defaultFiles();
assert(bundled.error === null, `defaultFiles: reports no error (got: ${bundled.error})`);
assertEqual(Object.keys(bundled.files).sort(), Object.keys(defaultFiles).sort(), "defaultFiles: every file of the default folder, assets included");
assert(Buffer.compare(Buffer.from(bundled.files["screenpack.json"]), Buffer.from(defaultFiles["screenpack.json"])) === 0, "defaultFiles: the bytes are the folder's");
assertError(api.defaultFiles(1), ["files"], "defaultFiles: an argument");

// --- draw ---
const drawn = api.draw(defaultFiles, JSON.stringify(model), "title", 800, 450, 5000, "{}");
assert(drawn.error === null, `draw: the title screen reports no error (got: ${drawn.error})`);
const drawing = JSON.parse(drawn.drawing);
assertEqual([drawing.width, drawing.height], [800, 450], "draw: the drawing has the size asked");
assert(drawing.ops.length > 0 && drawing.parts.length > 0, "draw: ops and parts are listed");
const logo = drawing.parts.find((p) => p.id === "title/logo");
assert(logo !== undefined && Math.abs(logo.w - 450) < 1 && Math.abs(logo.y - 63) < 1, "draw: the logo is where its anchor, offset and size put it");
for (const name of screenNames) {
	const one = api.draw(defaultFiles, JSON.stringify(model), name, 640, 360, 0, "{}");
	assert(one.error === null && JSON.parse(one.drawing).ops.length > 0, `draw: ${name} is drawn`);
}
const moved = structuredClone(model);
moved.screens.title.logo.offset[1] += 10;
const movedLogo = JSON.parse(api.draw(defaultFiles, JSON.stringify(moved), "title", 800, 450, 5000, "{}").drawing).parts.find((p) => p.id === "title/logo");
assert(Math.abs(movedLogo.y - 108) < 1, "draw: an edited offset moves the part");
assertError(api.draw(defaultFiles, JSON.stringify(model), "credits", 800, 450, 0, "{}"), ["drawing"], "draw: an unknown screen");
assertError(api.draw(defaultFiles, JSON.stringify(model), "title", "wide", 450, 0, "{}"), ["drawing"], "draw: a size that is not a number");
assertError(api.draw(defaultFiles, "{", "title", 800, 450, 0, "{}"), ["drawing"], "draw: a model that is not JSON");
assertError(api.draw(without(defaultFiles, "fonts/NotoSans-Regular.ttf"), JSON.stringify(model), "title", 800, 450, 0, "{}"), ["drawing"], "draw: a font that is missing");

// --- draw: the state shown ---
const pressStart = JSON.parse(api.draw(defaultFiles, JSON.stringify(model), "title", 800, 450, 5000, '{"pressStart":true}').drawing);
assert(pressStart.parts.some((p) => p.id === "title/pressStart") && !pressStart.parts.some((p) => p.id === "title/menu"), "draw: the press-start phase of the title has the prompt and no menu");
const winner1 = JSON.parse(api.draw(defaultFiles, JSON.stringify(model), "results", 800, 450, 5000, '{"side":1}').drawing);
const winner2 = JSON.parse(api.draw(defaultFiles, JSON.stringify(model), "results", 800, 450, 5000, '{"side":2}').drawing);
assert(JSON.stringify(winner1.ops) !== JSON.stringify(winner2.ops), "draw: the results screen wears the colour of the side that won");
const onePlayer = JSON.parse(api.draw(defaultFiles, JSON.stringify(model), "characterSelect", 800, 450, 5000, '{"players":1}').drawing);
assert(!onePlayer.parts.some((p) => p.id === "characterSelect/portrait/p2"), "draw: one player on the select has no second portrait");
const teamMenu = JSON.parse(api.draw(defaultFiles, JSON.stringify(model), "characterSelect", 800, 450, 5000, '{"teamMenu":1}').drawing);
assert(!onePlayer.parts.some((p) => p.id === "characterSelect/teamMenu"), "draw: a side that picks its fighter has no team menu open");
assert(teamMenu.parts.some((p) => p.id === "characterSelect/teamMenu") && !teamMenu.parts.some((p) => p.id === "characterSelect/portrait/p1"), "draw: an open team menu takes the place of its side's portrait");
assertError(api.draw(defaultFiles, JSON.stringify(model), "title", 800, 450, 0, "{"), ["drawing"], "draw: options that are not JSON");
