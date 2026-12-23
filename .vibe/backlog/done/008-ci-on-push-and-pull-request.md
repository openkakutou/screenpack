---
status: done
---
# CI on push and pull request

## Description
Run build, `go test ./...`, `go vet ./...`, `gofmt -l .` and the WASM build on every push and pull request, like the other Go library repos' CI items.

## Acceptance Criteria
- [x] A failing test or lint fails the workflow on push and on pull requests

## Result (2026-12-23)
`.github/workflows/ci.yml`, the lifebar library's workflow with the actions pinned by SHA and the WebAssembly smoke test added: formatting, vet, build, tests, on every push to a branch and every pull request. The release workflow is unchanged. That a failing test fails the workflow was tried once, on a branch of the sff repository.
