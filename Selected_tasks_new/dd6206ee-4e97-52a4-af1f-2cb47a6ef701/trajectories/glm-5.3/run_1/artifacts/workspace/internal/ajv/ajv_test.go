package ajv

import (
	"os"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// TestRealSchemaCompiles pins that the repository's own registry schema passes
// the compile checks (the checker refuses to run on a schema Ajv would reject).
func TestRealSchemaCompiles(t *testing.T) {
	data, err := os.ReadFile("../../scripts/server.schema.json")
	if err != nil {
		t.Skipf("schema not available: %v", err)
	}
	v, perr := jsval.ParseBytes(data)
	if perr != nil {
		t.Fatalf("parse: %v", perr)
	}
	if err := CompileCheck(v, Draft7); err != nil {
		t.Fatalf("CompileCheck failed on the real schema: %v", err)
	}
}

// TestValidateServerJSON checks one valid and several broken server.json
// documents against the registry schema. The expected error lines were produced
// by the reference checker (Ajv) on the same documents.
func TestValidateServerJSON(t *testing.T) {
	data, err := os.ReadFile("../../scripts/server.schema.json")
	if err != nil {
		t.Skipf("schema not available: %v", err)
	}
	schema, perr := jsval.ParseBytes(data)
	if perr != nil {
		t.Fatalf("parse: %v", perr)
	}

	doc := func(s string) jsval.Value {
		v, perr := jsval.ParseBytes([]byte(s))
		if perr != nil {
			t.Fatalf("parse doc: %v", perr)
		}
		return v
	}
	lines := func(v jsval.Value) []string {
		_, errs := Validate(schema, v, Draft7)
		out := []string{}
		for _, e := range errs {
			p := e.InstancePath
			if p == "" {
				p = "/"
			}
			out = append(out, p+" "+e.Message)
		}
		return out
	}

	// A valid document (from packages/cron-tools/server.json) reports nothing.
	valid, err := os.ReadFile("../../packages/cron-tools/server.json")
	if err != nil {
		t.Skipf("server.json not available: %v", err)
	}
	if got := lines(doc(string(valid))); len(got) != 0 {
		t.Errorf("valid server.json gave errors: %v", got)
	}

	cases := []struct {
		name string
		doc  string
		want []string
	}{
		{
			"bad name pattern",
			`{"name":"bad","description":"x","version":"0.1.0","packages":[],"repository":{"url":"https://github.com/a/b","source":"github","subfolder":"packages/x"}}`,
			[]string{`/name must match pattern "^[a-zA-Z0-9.-]+/[a-zA-Z0-9._-]+$"`},
		},
		{
			"missing description",
			`{"name":"io.github.basitalisandhu/x","version":"0.1.0"}`,
			[]string{"/ must have required property 'description'"},
		},
		{
			"missing description and version",
			`{"name":"io.github.basitalisandhu/x"}`,
			[]string{
				"/ must have required property 'description'",
				"/ must have required property 'version'",
			},
		},
		{
			"transport type",
			`{"name":"io.github.basitalisandhu/x","description":"x","version":"0.1.0","packages":[{"registryType":"oci","identifier":"i","version":"0.1.0","transport":{"type":"http"}}],"repository":{"url":"https://github.com/a/b","source":"github","subfolder":"packages/x"}}`,
			[]string{
				`/packages/0/transport/type must be equal to one of the allowed values`,
				`/packages/0/transport must have required property 'url'`,
				`/packages/0/transport/type must be equal to one of the allowed values`,
				`/packages/0/transport must have required property 'url'`,
				`/packages/0/transport/type must be equal to one of the allowed values`,
				`/packages/0/transport must match a schema in anyOf`,
			},
		},
		{
			"empty transport",
			`{"name":"io.github.basitalisandhu/x","description":"x","version":"0.1.0","packages":[{"registryType":"oci","identifier":"i","version":"0.1.0","transport":{}}],"repository":{"url":"https://github.com/a/b","source":"github","subfolder":"packages/x"}}`,
			[]string{
				`/packages/0/transport must have required property 'type'`,
				`/packages/0/transport must have required property 'type'`,
				`/packages/0/transport must have required property 'url'`,
				`/packages/0/transport must have required property 'type'`,
				`/packages/0/transport must have required property 'url'`,
				`/packages/0/transport must match a schema in anyOf`,
			},
		},
		{
			"packages not an array",
			`{"name":"io.github.basitalisandhu/x","description":"x","version":"0.1.0","packages":"x","repository":{"url":"https://github.com/a/b","source":"github","subfolder":"packages/x"}}`,
			[]string{`/packages must be array`},
		},
		{
			"long description",
			`{"name":"io.github.basitalisandhu/x","description":"` + strings.Repeat("y", 120) + `","version":"0.1.0","packages":[],"repository":{"url":"https://github.com/a/b","source":"github","subfolder":"packages/x"}}`,
			[]string{"/description must NOT have more than 100 characters"},
		},
		{
			"environment variable without a name",
			`{"name":"io.github.basitalisandhu/x","description":"x","version":"0.1.0","packages":[{"registryType":"oci","identifier":"i","version":"0.1.0","transport":{"type":"stdio"},"environmentVariables":[{"value":"v"}]}],"repository":{"url":"https://github.com/a/b","source":"github","subfolder":"packages/x"}}`,
			[]string{`/packages/0/environmentVariables/0 must have required property 'name'`},
		},
	}
	for _, c := range cases {
		got := lines(doc(c.doc))
		if len(got) != len(c.want) {
			t.Errorf("%s: got %d errors %v, want %d %v", c.name, len(got), got, len(c.want), c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: error %d = %q, want %q", c.name, i, got[i], c.want[i])
			}
		}
	}
}
