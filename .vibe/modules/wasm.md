# Module: wasm
**Role:** WASM entrypoint exposing `load`, `resolve`, `save`, `create`, `defaultFiles` and `draw` to JavaScript as the global `OpenKakutouScreenpack`, plus a Node.js smoke test that runs the built module.
**Files:** `cmd/wasm/main.go`, `cmd/wasm/smoke.mjs`
**Exports:** JS global `OpenKakutouScreenpack.load(files)`, `OpenKakutouScreenpack.resolve(files)`, `OpenKakutouScreenpack.save(files, screenpackJSON)`, `OpenKakutouScreenpack.create(screenpackJSON)` — `files` is `{ path: Uint8Array }`, results are JSON strings or null plus `error`
**Depends on:** `modules/view.md`, `modules/write.md`, `modules/load.md`, `modules/resolve.md`, `modules/default.md`
