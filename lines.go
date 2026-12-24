package screenpack

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/tailscale/hujson"
)

// lineOf is the line (from 1) of the value a JSON Pointer names in a JSON file
// with comments: of the nearest value the file has when the pointer goes past
// it (a missing member is reported at its object); 0 for a file that does not
// parse or an empty one.
func lineOf(data []byte, pointer string) int {
	root, err := hujson.Parse(data)
	if err != nil || len(data) == 0 {
		return 0
	}
	at := root.StartOffset
	cur := &root
	if pointer != "" {
		for _, segment := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
			segment = strings.NewReplacer("~1", "/", "~0", "~").Replace(segment)
			next, offset := child(cur, segment)
			if next == nil {
				break
			}
			cur, at = next, offset
		}
	}
	return 1 + bytes.Count(data[:at], []byte{'\n'})
}

// child is the member or element of a value that a pointer segment names,
// with the offset where it starts (a member's name).
func child(v *hujson.Value, segment string) (*hujson.Value, int) {
	switch t := v.Value.(type) {
	case *hujson.Object:
		if i := memberIndex(t, segment); i >= 0 {
			return &t.Members[i].Value, t.Members[i].Name.StartOffset
		}
	case *hujson.Array:
		i, err := strconv.Atoi(segment)
		if err == nil && i >= 0 && i < len(t.Elements) {
			return &t.Elements[i], t.Elements[i].StartOffset
		}
	}
	return nil, 0
}
