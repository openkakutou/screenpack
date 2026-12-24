# Module: load
**Role:** Reads a screenpack from an `fs.FS`, validates every file against its schema, then checks every cross-file reference (asset files, fonts, text styles, sprite-sheet frames and animations), returning all problems at once.
**Files:** `load.go`
**Exports:** `Load(fsys fs.FS) (*Screenpack, error)`, `RootFile`, `Problem` (file, JSON Pointer path, reason, line), `Problems`
**Depends on:** `modules/model.md`, `modules/schema.md`
