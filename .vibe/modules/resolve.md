# Module: resolve
**Role:** Fills a pack's missing screens, and the parts its screens leave out, from the default screenpack, and records where each one comes from.
**Files:** `resolve.go`
**Exports:** `Resolve(pack, def *Screenpack) (*Resolved, error)`, `Resolved`, `(*Resolved).Source(screen, part string) Source`, `(*Resolved).FromDefault() []string`, `Source`, `FromPack`, `FromDefault`
**Depends on:** `modules/model.md`
