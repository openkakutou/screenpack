---
date: 2026-12-24
status: accepted
---
# Writing patches the JSONC syntax tree

**Context:** Backlog item 005: `screenpack-editor` edits the model and saves it. Roadmap decision `029` wants unchanged files byte for byte, comments included, and an edit to rewrite its own lines only. The files are JSON with comments.
**Decision:** `LoadDocument` keeps the bytes of every JSON file and, beside the model, a plain tree of each file's content (members in file order). `Save` builds the same trees from the edited model and compares them file by file. A file with no difference is returned as read. A file with a difference is parsed with `hujson` and its syntax tree is patched: a changed scalar is replaced in place, a member or element that was added is inserted after its siblings with the indent and line end of the file, one that was removed is cut with the comments before it moved to what follows, and a part that is the same is left alone. The tree is packed back, so every space and comment outside the edit stays. A new file starts from a skeleton (`$schema` and `formatVersion`) and receives the whole model as a patch; an object that fits in 90 columns is written on one line, a longer one over several with two spaces of indent. An unset field of the model is a member left out of the file, except the few the schema requires even at zero (`demo` fields, a frame's `ms`, an outline's `width`). `"music": null` is written for a silent screen. Before returning, `Save` loads the written files (with the unchanged ones of the folder) and turns each problem into `file:line: path: reason`, the line found from the JSON Pointer in the new text.
**Reason:** A model printed with `json.Marshal` loses every comment and reorders the file, so every save would be a diff over the whole screenpack. Patching the syntax tree keeps what the user wrote with no list of what to keep. Comparing trees, not model values, means a field the model cannot show (an unknown key, a comment) is never touched.
**Rejected alternatives:** *`hujson.Patch` with JSON Patch operations*: it takes the layout of an inserted value from the library, not from the file, and the wish was to choose where a value is written on one line or over several (not tried). *Printing the model and merging the comments back*: a comment belongs to a place in the text, which moves when members are added or removed. *Editing by byte offsets*: a second edit in the same file shifts every offset the first one left.

```mermaid
flowchart LR
    F[files as read] --> LD[LoadDocument]
    LD --> M[model]
    LD --> B[base trees + bytes]
    M -->|editor edits| E[edited model]
    E --> T[trees of the edited model]
    B --> D{differs per file}
    T --> D
    D -->|no| K[bytes as read]
    D -->|yes| P[patch the syntax tree, pack]
    N[new file] --> S[skeleton + patch]
    K --> V[Load of the written files]
    P --> V
    S --> V
    V -->|problems| X[file:line: path: reason]
    V -->|ok| O[Output: files, changed, removed]
```
