package ajv

import (
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// CompileError reports a schema Ajv refuses to compile.
type CompileError struct{ Message string }

func (e *CompileError) Error() string { return e.Message }

// resolveRef resolves a local "#" pointer against a root schema value.
func resolveRef(root jsval.Value, ref string) (jsval.Value, string, bool) {
	if !strings.HasPrefix(ref, "#") {
		return nil, "", false
	}
	pointer := strings.TrimPrefix(ref, "#")
	if pointer == "" {
		return root, "#", true
	}
	cur := root
	pointer = strings.TrimPrefix(pointer, "/")
	tokens := strings.Split(pointer, "/")
	for _, token := range tokens {
		if pointer == "" {
			// A ref like "#/" points at the root.
			break
		}
		token = strings.ReplaceAll(token, "~1", "/")
		token = strings.ReplaceAll(token, "~0", "~")
		if o, isObj := cur.(*jsval.Obj); isObj {
			next, ok := o.Get(token)
			if !ok {
				return nil, "", false
			}
			cur = next
			continue
		}
		if arr, isArr := cur.(*jsval.Arr); isArr {
			idx := 0
			for _, c := range token {
				if c < '0' || c > '9' {
					return nil, "", false
				}
				idx = idx*10 + int(c-'0')
			}
			if idx >= arr.Len() {
				return nil, "", false
			}
			cur = arr.Get(idx)
			continue
		}
		return nil, "", false
	}
	return cur, ref, true
}

// escapeToken escapes a JSON Pointer token per RFC 6901.
func escapeToken(s string) string {
	s = strings.ReplaceAll(s, "~", "~0")
	return strings.ReplaceAll(s, "/", "~1")
}
