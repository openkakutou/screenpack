# Module: schema
**Role:** Embeds the format's JSON Schemas (`schema/v1/*.schema.json`), compiles them once, and validates a JSONC document against the schema of its kind.
**Files:** `schema/schema.go`
**Exports:** `Validate(kind string, jsonc []byte) error`, `Screens() []string`, `BaseURL`, `Issue`, `Invalid`
**Depends on:** none
