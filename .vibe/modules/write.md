# Module: write
**Role:** Writes an edited model back as JSONC files: unchanged files as read, changed files patched in place, new files laid out from a skeleton; then checks the result like `Load` does.
**Files:** `write.go`, `lines.go`
**Exports:** `Document`, `LoadDocument(fsys)`, `(*Document).Save()`, `New(sp)`, `Output` (`Files`, `Changed`, `Removed`)
**Depends on:** `modules/load.md`, `modules/model.md`, `modules/schema.md`
