package yaml

import "regexp"

// The tags a resolver falls back on.
const (
	defaultScalarTag   = "tag:yaml.org,2002:str"
	defaultSequenceTag = "tag:yaml.org,2002:seq"
	defaultMappingTag  = "tag:yaml.org,2002:map"
)

// implicitResolver is one entry of yaml_implicit_resolvers.
type implicitResolver struct {
	tag    string
	regexp *regexp.Regexp
}

// pyPattern compiles a pattern of resolver.py. Python's '$' also matches just
// before a trailing line break, which Go's does not, so the pattern carries
// that break itself.
func pyPattern(pattern string) *regexp.Regexp {
	return regexp.MustCompile(`\A(?:` + pattern + `)\n?\z`)
}

// addImplicitResolver is Resolver.add_implicit_resolver(tag, regexp, first).
func addImplicitResolver(table map[string][]implicitResolver, tag, pattern string, first []string) {
	compiled := pyPattern(pattern)
	for _, ch := range first {
		table[ch] = append(table[ch], implicitResolver{tag: tag, regexp: compiled})
	}
}

func chars(set string) []string {
	var out []string
	for _, ch := range set {
		out = append(out, string(ch))
	}
	return out
}

// implicitResolvers is Resolver.yaml_implicit_resolvers, in the order the
// resolvers are added.
var implicitResolvers = func() map[string][]implicitResolver {
	table := map[string][]implicitResolver{}
	addImplicitResolver(table, "tag:yaml.org,2002:bool",
		`yes|Yes|YES|no|No|NO|true|True|TRUE|false|False|FALSE|on|On|ON|off|Off|OFF`,
		chars("yYnNtTfFoO"))
	addImplicitResolver(table, "tag:yaml.org,2002:float",
		`[-+]?(?:[0-9][0-9_]*)\.[0-9_]*(?:[eE][-+][0-9]+)?`+
			`|\.[0-9][0-9_]*(?:[eE][-+][0-9]+)?`+
			`|[-+]?[0-9][0-9_]*(?::[0-5]?[0-9])+\.[0-9_]*`+
			`|[-+]?\.(?:inf|Inf|INF)`+
			`|\.(?:nan|NaN|NAN)`,
		chars("-+0123456789."))
	addImplicitResolver(table, "tag:yaml.org,2002:int",
		`[-+]?0b[0-1_]+`+
			`|[-+]?0[0-7_]+`+
			`|[-+]?(?:0|[1-9][0-9_]*)`+
			`|[-+]?0x[0-9a-fA-F_]+`+
			`|[-+]?[1-9][0-9_]*(?::[0-5]?[0-9])+`,
		chars("-+0123456789"))
	addImplicitResolver(table, "tag:yaml.org,2002:merge", `<<`, []string{"<"})
	addImplicitResolver(table, "tag:yaml.org,2002:null", `~|null|Null|NULL|`,
		[]string{"~", "n", "N", ""})
	addImplicitResolver(table, "tag:yaml.org,2002:timestamp",
		`[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]`+
			`|[0-9][0-9][0-9][0-9]-[0-9][0-9]?-[0-9][0-9]?`+
			`(?:[Tt]|[ \t]+)[0-9][0-9]?`+
			`:[0-9][0-9]:[0-9][0-9](?:\.[0-9]*)?`+
			`(?:[ \t]*(?:Z|[-+][0-9][0-9]?(?::[0-9][0-9])?))?`,
		chars("0123456789"))
	addImplicitResolver(table, "tag:yaml.org,2002:value", `=`, []string{"="})
	addImplicitResolver(table, "tag:yaml.org,2002:yaml", `!|&|\*`, chars("!&*"))
	return table
}()

// resolver gives an untagged node its tag. BaseResolver has no implicit
// resolvers at all, which is what hasImplicit switches off.
type resolver struct {
	hasImplicit bool
}

// resolve is resolve(kind, value, implicit), whose implicit argument is the
// plain flag of a scalar and True for a collection.
func (r *resolver) resolve(kind, value string, implicitPlain bool) string {
	if kind == ScalarNode && implicitPlain && r.hasImplicit {
		key := ""
		if len(value) > 0 {
			_, size := decodeRune(value)
			key = value[:size]
		}
		for _, entry := range implicitResolvers[key] {
			if entry.regexp.MatchString(value) {
				return entry.tag
			}
		}
	}
	switch kind {
	case ScalarNode:
		return defaultScalarTag
	case SequenceNode:
		return defaultSequenceTag
	default:
		return defaultMappingTag
	}
}
