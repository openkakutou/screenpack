---
date: 2026-12-21
status: accepted
---
# WASM entrypoint API shape

**Context:** Backlog item 006 exposes loading and resolving a screenpack to JavaScript, for `screenpack-editor`, a web app with no Go toolchain.
**Decision:** The global `OpenKakutouScreenpack` has two stateless functions, `load(files)` and `resolve(files)`, where `files` is an object `{ relative path: Uint8Array }`. Each returns JSON strings and an `error` that is never thrown; a screenpack with problems sets `problems` to the `{file, path, reason}` list. `resolve` returns the resolved screens, `fromDefault` (the screens and `screen/part` parts taken from the default) and the default screenpack itself. The release workflow runs `cmd/wasm/smoke.mjs` on the built module and publishes only if it passes.
**Reason:** The files cross as bytes because the browser has no folder to read, and a stateless call needs nothing kept in Go. The editor needs to tell which screens and parts the pack lacks, so the library names them rather than leaving the consumer to compare.
**Rejected alternatives:** *`resolve` taking the screenpack JSON back from `load`*: the JSON does not round-trip asset bytes and sprite sheets, so the files are sent again. *One call returning both the pack and its resolution*: a consumer that only validates would pay for a resolution it does not use.
