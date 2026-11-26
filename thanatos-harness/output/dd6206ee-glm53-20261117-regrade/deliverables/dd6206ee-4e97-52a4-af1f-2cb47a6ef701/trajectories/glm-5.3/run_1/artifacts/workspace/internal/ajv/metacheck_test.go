package ajv

import (
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// rep repeats a message n times, joined the way Ajv's errorsText joins errors.
func rep(msg string, n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = msg
	}
	return strings.Join(parts, ", ")
}

func inv(msg string) string { return "schema is invalid: " + msg }

// TestCompileCheckMetaValidation pins the compile errors Ajv produces for
// malformed schemas, in every draft the servers accept, against the wording
// the original reports: its meta-schemas validate schemas first (repeating
// "must be object,boolean" once per meta document for 2019-09 and 2020-12),
// then Ajv resolves references and compiles patterns.
func TestCompileCheckMetaValidation(t *testing.T) {
	cases := []struct {
		name   string
		schema string
		want   map[Draft]string
	}{
		{"type keyword bad string", `{"type":"banana"}`, map[Draft]string{
			Draft7:    inv("data/type must be equal to one of the allowed values, data/type must be array, data/type must match a schema in anyOf"),
			Draft2019: inv("data/type must be equal to one of the allowed values, data/type must be array, data/type must match a schema in anyOf"),
			Draft2020: inv("data/type must be equal to one of the allowed values, data/type must be array, data/type must match a schema in anyOf"),
		}},
		{"nested type bad", `{"properties":{"a":{"items":{"type":"banana"}}}}`, map[Draft]string{
			Draft7:    inv("data/properties/a/items/type must be equal to one of the allowed values, data/properties/a/items/type must be array, data/properties/a/items/type must match a schema in anyOf, data/properties/a/items must be array, data/properties/a/items must match a schema in anyOf"),
			Draft2019: inv("data/properties/a/items/type must be equal to one of the allowed values, data/properties/a/items/type must be array, data/properties/a/items/type must match a schema in anyOf, data/properties/a/items must be array, data/properties/a/items must match a schema in anyOf"),
			Draft2020: inv("data/properties/a/items/type must be equal to one of the allowed values, data/properties/a/items/type must be array, data/properties/a/items/type must match a schema in anyOf"),
		}},
		{"minLength negative", `{"minLength":-1}`, map[Draft]string{
			Draft7: inv("data/minLength must be >= 0"), Draft2019: inv("data/minLength must be >= 0"), Draft2020: inv("data/minLength must be >= 0"),
		}},
		{"maxLength and minLength", `{"maxLength":-1,"minLength":-2}`, map[Draft]string{
			Draft7:    inv("data/maxLength must be >= 0, data/minLength must be >= 0"),
			Draft2019: inv("data/maxLength must be >= 0, data/minLength must be >= 0"),
			Draft2020: inv("data/maxLength must be >= 0, data/minLength must be >= 0"),
		}},
		{"multipleOf and friends", `{"multipleOf":0,"maximum":"x","required":"x"}`, map[Draft]string{
			Draft7:    inv("data/multipleOf must be > 0, data/maximum must be number, data/required must be array"),
			Draft2019: inv("data/multipleOf must be > 0, data/maximum must be number, data/required must be array"),
			Draft2020: inv("data/multipleOf must be > 0, data/maximum must be number, data/required must be array"),
		}},
		{"pattern and maximum", `{"pattern":5,"maximum":"x"}`, map[Draft]string{
			Draft7:    inv("data/maximum must be number, data/pattern must be string"),
			Draft2019: inv("data/maximum must be number, data/pattern must be string"),
			Draft2020: inv("data/maximum must be number, data/pattern must be string"),
		}},
		{"enum not array", `{"enum":5}`, map[Draft]string{
			Draft7: inv("data/enum must be array"), Draft2019: inv("data/enum must be array"), Draft2020: inv("data/enum must be array"),
		}},
		{"examples not array", `{"examples":5}`, map[Draft]string{
			Draft7: inv("data/examples must be array"), Draft2019: inv("data/examples must be array"), Draft2020: inv("data/examples must be array"),
		}},
		{"not a schema", `{"not":5}`, map[Draft]string{
			Draft7:    inv("data/not must be object,boolean"),
			Draft2019: inv(rep("data/not must be object,boolean", 7)),
			Draft2020: inv(rep("data/not must be object,boolean", 8)),
		}},
		{"anyOf not array", `{"anyOf":5}`, map[Draft]string{
			Draft7: inv("data/anyOf must be array"), Draft2019: inv("data/anyOf must be array"), Draft2020: inv("data/anyOf must be array"),
		}},
		{"anyOf empty", `{"anyOf":[]}`, map[Draft]string{
			Draft7: inv("data/anyOf must NOT have fewer than 1 items"), Draft2019: inv("data/anyOf must NOT have fewer than 1 items"), Draft2020: inv("data/anyOf must NOT have fewer than 1 items"),
		}},
		{"oneOf empty", `{"oneOf":[]}`, map[Draft]string{
			Draft7: inv("data/oneOf must NOT have fewer than 1 items"), Draft2019: inv("data/oneOf must NOT have fewer than 1 items"), Draft2020: inv("data/oneOf must NOT have fewer than 1 items"),
		}},
		{"allOf empty", `{"allOf":[]}`, map[Draft]string{
			Draft7: inv("data/allOf must NOT have fewer than 1 items"), Draft2019: inv("data/allOf must NOT have fewer than 1 items"), Draft2020: inv("data/allOf must NOT have fewer than 1 items"),
		}},
		{"anyOf element not schema", `{"anyOf":[5]}`, map[Draft]string{
			Draft7:    inv("data/anyOf/0 must be object,boolean"),
			Draft2019: inv(rep("data/anyOf/0 must be object,boolean", 7)),
			Draft2020: inv(rep("data/anyOf/0 must be object,boolean", 8)),
		}},
		{"required non-string", `{"required":[5]}`, map[Draft]string{
			Draft7: inv("data/required/0 must be string"), Draft2019: inv("data/required/0 must be string"), Draft2020: inv("data/required/0 must be string"),
		}},
		{"minProperties float", `{"minProperties":1.5}`, map[Draft]string{
			Draft7: inv("data/minProperties must be integer"), Draft2019: inv("data/minProperties must be integer"), Draft2020: inv("data/minProperties must be integer"),
		}},
		{"contains non-schema", `{"contains":5}`, map[Draft]string{
			Draft7:    inv("data/contains must be object,boolean"),
			Draft2019: inv(rep("data/contains must be object,boolean", 7)),
			Draft2020: inv(rep("data/contains must be object,boolean", 8)),
		}},
		{"propertyNames non-schema", `{"propertyNames":5}`, map[Draft]string{
			Draft7:    inv("data/propertyNames must be object,boolean"),
			Draft2019: inv(rep("data/propertyNames must be object,boolean", 7)),
			Draft2020: inv(rep("data/propertyNames must be object,boolean", 8)),
		}},
		{"additionalProperties non-schema", `{"additionalProperties":5}`, map[Draft]string{
			Draft7:    inv("data/additionalProperties must be object,boolean"),
			Draft2019: inv(rep("data/additionalProperties must be object,boolean", 7)),
			Draft2020: inv(rep("data/additionalProperties must be object,boolean", 8)),
		}},
		{"additionalItems non-schema", `{"additionalItems":5}`, map[Draft]string{
			Draft7:    inv("data/additionalItems must be object,boolean"),
			Draft2019: inv(rep("data/additionalItems must be object,boolean", 7)),
			Draft2020: "",
		}},
		{"items non-schema", `{"items":5}`, map[Draft]string{
			Draft7:    inv("data/items must be object,boolean, data/items must be array, data/items must match a schema in anyOf"),
			Draft2019: inv(rep("data/items must be object,boolean", 7) + ", data/items must be array, data/items must match a schema in anyOf"),
			Draft2020: inv(rep("data/items must be object,boolean", 8)),
		}},
		{"items array with non-schema", `{"items":[5]}`, map[Draft]string{
			Draft7:    inv("data/items must be object,boolean, data/items/0 must be object,boolean, data/items must match a schema in anyOf"),
			Draft2019: inv(rep("data/items must be object,boolean", 7) + ", " + rep("data/items/0 must be object,boolean", 7) + ", data/items must match a schema in anyOf"),
			Draft2020: inv(rep("data/items must be object,boolean", 8)),
		}},
		{"dependencies value not schema", `{"dependencies":{"a":5}}`, map[Draft]string{
			Draft7:    inv("data/dependencies/a must be object,boolean, data/dependencies/a must be array, data/dependencies/a must match a schema in anyOf"),
			Draft2019: inv(rep("data/dependencies/a must be object,boolean", 7) + ", data/dependencies/a must be array, data/dependencies/a must match a schema in anyOf"),
			Draft2020: inv(rep("data/dependencies/a must be object,boolean", 8) + ", data/dependencies/a must be array, data/dependencies/a must match a schema in anyOf"),
		}},
		{"dependentRequired value not array", `{"dependentRequired":{"a":5}}`, map[Draft]string{
			Draft7: "", Draft2019: inv("data/dependentRequired/a must be array"), Draft2020: inv("data/dependentRequired/a must be array"),
		}},
		{"dependentSchemas value not schema", `{"dependentSchemas":{"a":5}}`, map[Draft]string{
			Draft7:    "",
			Draft2019: inv(rep("data/dependentSchemas/a must be object,boolean", 7)),
			Draft2020: inv(rep("data/dependentSchemas/a must be object,boolean", 8)),
		}},
		{"patternProperties value not schema", `{"patternProperties":{"k":5}}`, map[Draft]string{
			Draft7:    inv("data/patternProperties/k must be object,boolean"),
			Draft2019: inv(rep("data/patternProperties/k must be object,boolean", 7)),
			Draft2020: inv(rep("data/patternProperties/k must be object,boolean", 8)),
		}},
		{"properties value not schema", `{"properties":{"a":5}}`, map[Draft]string{
			Draft7:    inv("data/properties/a must be object,boolean"),
			Draft2019: inv(rep("data/properties/a must be object,boolean", 7)),
			Draft2020: inv(rep("data/properties/a must be object,boolean", 8)),
		}},
		{"definitions value not schema", `{"definitions":{"a":5}}`, map[Draft]string{
			Draft7:    inv("data/definitions/a must be object,boolean"),
			Draft2019: inv(rep("data/definitions/a must be object,boolean", 7)),
			Draft2020: inv(rep("data/definitions/a must be object,boolean", 8)),
		}},
		{"$defs value not schema", `{"$defs":{"a":5}}`, map[Draft]string{
			Draft7:    "",
			Draft2019: inv(rep("data/$defs/a must be object,boolean", 7)),
			Draft2020: inv(rep("data/$defs/a must be object,boolean", 8)),
		}},
		{"unevaluatedProperties non-schema", `{"unevaluatedProperties":5}`, map[Draft]string{
			Draft7:    "",
			Draft2019: inv(rep("data/unevaluatedProperties must be object,boolean", 7)),
			Draft2020: inv(rep("data/unevaluatedProperties must be object,boolean", 8)),
		}},
		{"unevaluatedItems non-schema", `{"unevaluatedItems":5}`, map[Draft]string{
			Draft7:    "",
			Draft2019: inv(rep("data/unevaluatedItems must be object,boolean", 7)),
			Draft2020: inv(rep("data/unevaluatedItems must be object,boolean", 8)),
		}},
		{"contentSchema non-schema", `{"contentSchema":5}`, map[Draft]string{
			Draft7:    "",
			Draft2019: inv(rep("data/contentSchema must be object,boolean", 7)),
			Draft2020: inv(rep("data/contentSchema must be object,boolean", 8)),
		}},
		{"prefixItems not array", `{"prefixItems":5}`, map[Draft]string{
			Draft7: "", Draft2019: "", Draft2020: inv("data/prefixItems must be array"),
		}},
		{"prefixItems element not schema", `{"prefixItems":[5]}`, map[Draft]string{
			Draft7: "", Draft2019: "", Draft2020: inv(rep("data/prefixItems/0 must be object,boolean", 8)),
		}},
		{"if non-schema with then", `{"if":5,"then":true}`, map[Draft]string{
			Draft7:    inv("data/if must be object,boolean"),
			Draft2019: inv(rep("data/if must be object,boolean", 7)),
			Draft2020: inv(rep("data/if must be object,boolean", 8)),
		}},
		{"then non-schema", `{"then":5}`, map[Draft]string{
			Draft7:    inv("data/then must be object,boolean"),
			Draft2019: inv(rep("data/then must be object,boolean", 7)),
			Draft2020: inv(rep("data/then must be object,boolean", 8)),
		}},
		{"else non-schema", `{"else":5}`, map[Draft]string{
			Draft7:    inv("data/else must be object,boolean"),
			Draft2019: inv(rep("data/else must be object,boolean", 7)),
			Draft2020: inv(rep("data/else must be object,boolean", 8)),
		}},
		{"$anchor non-string", `{"$anchor":5}`, map[Draft]string{
			Draft7: "", Draft2019: inv("data/$anchor must be string"), Draft2020: inv("data/$anchor must be string"),
		}},
		{"$dynamicAnchor non-string", `{"$dynamicAnchor":5}`, map[Draft]string{
			Draft7: "", Draft2019: `$dynamicAnchor value must be ["string"]`, Draft2020: inv("data/$dynamicAnchor must be string"),
		}},
		{"$recursiveAnchor non-boolean", `{"$recursiveAnchor":5}`, map[Draft]string{
			Draft7: "", Draft2019: inv("data/$recursiveAnchor must be boolean"), Draft2020: inv("data/$recursiveAnchor must be string"),
		}},
		{"$vocabulary non-object", `{"$vocabulary":5}`, map[Draft]string{
			Draft7: "", Draft2019: inv("data/$vocabulary must be object"), Draft2020: inv("data/$vocabulary must be object"),
		}},
		{"$id with fragment", `{"$id":"a#b"}`, map[Draft]string{
			Draft7: "", Draft2019: inv(`data/$id must match pattern "^[^#]*#?$"`), Draft2020: inv(`data/$id must match pattern "^[^#]*#?$"`),
		}},
		{"deprecated non-boolean", `{"deprecated":5}`, map[Draft]string{
			Draft7: "", Draft2019: inv("data/deprecated must be boolean"), Draft2020: inv("data/deprecated must be boolean"),
		}},
		{"unknown keyword", `{"totallyUnknown":5}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"bool schema true", `true`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"bool schema false", `false`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"bad pattern only", `{"pattern":"("}`, map[Draft]string{
			Draft7:    "Invalid regular expression: /(/u: Unterminated group",
			Draft2019: "Invalid regular expression: /(/u: Unterminated group",
			Draft2020: "Invalid regular expression: /(/u: Unterminated group",
		}},
		{"bad ref", `{"$ref":"#/nope"}`, map[Draft]string{
			Draft7: "can't resolve reference #/nope from id #", Draft2019: "can't resolve reference #/nope from id #", Draft2020: "can't resolve reference #/nope from id #",
		}},
		{"ref before pattern", `{"pattern":"(","$ref":"#/nope"}`, map[Draft]string{
			Draft7: "can't resolve reference #/nope from id #", Draft2019: "can't resolve reference #/nope from id #", Draft2020: "can't resolve reference #/nope from id #",
		}},
		{"meta before pattern", `{"pattern":"(","required":"x"}`, map[Draft]string{
			Draft7: inv("data/required must be array"), Draft2019: inv("data/required must be array"), Draft2020: inv("data/required must be array"),
		}},
		{"unreferenced definition bad ref", `{"definitions":{"a":{"$ref":"#/nope"}}}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"$defs unreferenced bad ref", `{"$defs":{"x":{"$ref":"#/nope"}}}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"referenced definition bad ref", `{"definitions":{"a":{"$ref":"#/nope"}},"$ref":"#/definitions/a"}`, map[Draft]string{
			Draft7: "can't resolve reference #/nope from id #", Draft2019: "can't resolve reference #/nope from id #", Draft2020: "can't resolve reference #/nope from id #",
		}},
		{"unreferenced definition bad pattern", `{"definitions":{"x":{"pattern":"("}}}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"referenced definition bad pattern", `{"definitions":{"x":{"pattern":"("}},"$ref":"#/definitions/x"}`, map[Draft]string{
			Draft7:    "Invalid regular expression: /(/u: Unterminated group",
			Draft2019: "Invalid regular expression: /(/u: Unterminated group",
			Draft2020: "Invalid regular expression: /(/u: Unterminated group",
		}},
		{"properties bad ref", `{"properties":{"a":{"$ref":"#/nope"}}}`, map[Draft]string{
			Draft7: "can't resolve reference #/nope from id #", Draft2019: "can't resolve reference #/nope from id #", Draft2020: "can't resolve reference #/nope from id #",
		}},
		{"patternProperties bad key", `{"patternProperties":{"(":{}}}`, map[Draft]string{
			Draft7:    "",
			Draft2019: "Invalid regular expression: /(/u: Unterminated group",
			Draft2020: "Invalid regular expression: /(/u: Unterminated group",
		}},
		{"patternProperties value pattern", `{"patternProperties":{"^a":{"pattern":"("}}}`, map[Draft]string{
			Draft7:    "Invalid regular expression: /(/u: Unterminated group",
			Draft2019: "Invalid regular expression: /(/u: Unterminated group",
			Draft2020: "Invalid regular expression: /(/u: Unterminated group",
		}},
		{"propertyNames bad pattern", `{"propertyNames":{"pattern":"("}}`, map[Draft]string{
			Draft7:    "Invalid regular expression: /(/u: Unterminated group",
			Draft2019: "Invalid regular expression: /(/u: Unterminated group",
			Draft2020: "Invalid regular expression: /(/u: Unterminated group",
		}},
		{"if without then bad ref", `{"if":{"$ref":"#/nope"}}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"if with then bad ref", `{"if":{"$ref":"#/nope"},"then":{"type":"string"}}`, map[Draft]string{
			Draft7: "can't resolve reference #/nope from id #", Draft2019: "can't resolve reference #/nope from id #", Draft2020: "can't resolve reference #/nope from id #",
		}},
		{"if with always-valid then bad ref", `{"if":{"$ref":"#/nope"},"then":true}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"additionalItems without items", `{"additionalItems":{"$ref":"#/nope"}}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"additionalItems with tuple items", `{"items":[true],"additionalItems":{"$ref":"#/nope"}}`, map[Draft]string{
			Draft7: "can't resolve reference #/nope from id #", Draft2019: "can't resolve reference #/nope from id #", Draft2020: inv(rep("data/items must be object,boolean", 8)),
		}},
		{"draft-04 $schema", `{"$schema":"http://json-schema.org/draft-04/schema#"}`, map[Draft]string{
			Draft7:    `no schema with key or ref "http://json-schema.org/draft-04/schema#"`,
			Draft2019: `no schema with key or ref "http://json-schema.org/draft-04/schema#"`,
			Draft2020: `no schema with key or ref "http://json-schema.org/draft-04/schema#"`,
		}},
		{"draft-06 $schema", `{"$schema":"http://json-schema.org/draft-06/schema#"}`, map[Draft]string{
			Draft7:    `no schema with key or ref "http://json-schema.org/draft-06/schema#"`,
			Draft2019: `no schema with key or ref "http://json-schema.org/draft-06/schema#"`,
			Draft2020: `no schema with key or ref "http://json-schema.org/draft-06/schema#"`,
		}},
		{"foreign 2020 $schema", `{"$schema":"https://json-schema.org/draft/2020-12/schema"}`, map[Draft]string{
			Draft7:    `no schema with key or ref "https://json-schema.org/draft/2020-12/schema"`,
			Draft2019: `no schema with key or ref "https://json-schema.org/draft/2020-12/schema"`,
			Draft2020: "",
		}},
		{"foreign 2019 $schema", `{"$schema":"https://json-schema.org/draft/2019-09/schema"}`, map[Draft]string{
			Draft7: `no schema with key or ref "https://json-schema.org/draft/2019-09/schema"`, Draft2019: "",
			Draft2020: `no schema with key or ref "https://json-schema.org/draft/2019-09/schema"`,
		}},
		{"own 2020 $schema with hash", `{"$schema":"https://json-schema.org/draft/2020-12/schema#"}`, map[Draft]string{
			Draft7:    `no schema with key or ref "https://json-schema.org/draft/2020-12/schema#"`,
			Draft2019: `no schema with key or ref "https://json-schema.org/draft/2020-12/schema#"`, Draft2020: "",
		}},
		{"draft-07 $schema no hash", `{"$schema":"http://json-schema.org/draft-07/schema"}`, map[Draft]string{Draft7: "", Draft2019: `no schema with key or ref "http://json-schema.org/draft-07/schema"`, Draft2020: `no schema with key or ref "http://json-schema.org/draft-07/schema"`}},
		{"dynamicRef without anchor", `{"properties":{"a":{"$dynamicRef":"#meta"}}}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
		{"recursiveRef without anchor", `{"properties":{"a":{"$recursiveRef":"#"}}}`, map[Draft]string{Draft7: "", Draft2019: "", Draft2020: ""}},
	}
	for draft, name := range map[Draft]string{Draft7: "draft-07", Draft2019: "2019-09", Draft2020: "2020-12"} {
		for _, tc := range cases {
			schema, err := jsval.Parse(tc.schema)
			if err != nil {
				t.Fatalf("%s [%s]: parse: %v", tc.name, name, err)
			}
			got := ""
			if err := CompileCheck(schema, draft); err != nil {
				got = err.Error()
			}
			if want := tc.want[draft]; got != want {
				t.Errorf("%s [%s]:\n  got  %q\n  want %q", tc.name, name, got, want)
			}
		}
	}
}
