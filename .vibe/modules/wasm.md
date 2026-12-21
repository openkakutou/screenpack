# Module: wasm
**Role:** WASM entrypoint exposing `load` and `resolve` to JavaScript as the global `OpenKakutouScreenpack`, plus a Node.js smoke test that runs the built module.
**Files:** `cmd/wasm/main.go`, `cmd/wasm/smoke.mjs`
**Exports:** JS global `OpenKakutouScreenpack.load(files)`, `OpenKakutouScreenpack.resolve(files)` — `files` is `{ path: Uint8Array }`, results are JSON strings or null plus `error`
**Depends on:** `modules/load.md`, `modules/resolve.md`, `modules/default.md`
