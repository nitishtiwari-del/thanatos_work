// Package openapilint loads OpenAPI 3.x documents (JSON or YAML), lists their operations
// and lints them. Only local (#/...) references are resolved.
package openapilint

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// MaxDocumentBytes is the largest document the loader accepts.
const MaxDocumentBytes = 5 * 1024 * 1024

// Methods are the HTTP methods an OpenAPI path item may hold, in specification order.
var Methods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

// ParseDocument reads a document that may be JSON or YAML.
func ParseDocument(text string) (jsval.Value, error) {
	if len(text) > MaxDocumentBytes {
		return jsval.Undef(), fmt.Errorf("document exceeds %d characters", MaxDocumentBytes)
	}
	var doc jsval.Value
	if strings.HasPrefix(strings.TrimLeft(text, " \t\n\r\v\f"), "{") {
		parsed, err := jsval.Parse(text)
		if err != nil {
			return jsval.Undef(), fmt.Errorf("not valid JSON: %s", err)
		}
		doc = parsed
	} else {
		parsed, err := parseYAML(text)
		if err != nil {
			return jsval.Undef(), fmt.Errorf("not valid YAML: %s", err)
		}
		doc = parsed
	}
	if !doc.IsObject() {
		return jsval.Undef(), fmt.Errorf("the document is not an object")
	}
	return doc, nil
}

func parseYAML(text string) (jsval.Value, error) {
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(text), &node); err != nil {
		return jsval.Undef(), err
	}
	if node.Kind == 0 {
		return jsval.NullValue(), nil
	}
	return yamlToValue(&node, 0)
}

func yamlToValue(node *yaml.Node, depth int) (jsval.Value, error) {
	if depth > 100 {
		return jsval.Undef(), fmt.Errorf("document is nested too deeply")
	}
	switch node.Kind {
	case yaml.DocumentNode:
		if len(node.Content) == 0 {
			return jsval.NullValue(), nil
		}
		return yamlToValue(node.Content[0], depth+1)
	case yaml.AliasNode:
		return yamlToValue(node.Alias, depth+1)
	case yaml.MappingNode:
		o := jsval.NewObj()
		for i := 0; i+1 < len(node.Content); i += 2 {
			key, err := yamlKey(node.Content[i])
			if err != nil {
				return jsval.Undef(), err
			}
			value, err := yamlToValue(node.Content[i+1], depth+1)
			if err != nil {
				return jsval.Undef(), err
			}
			o.Set(key, value)
		}
		return o.Value(), nil
	case yaml.SequenceNode:
		items := make([]jsval.Value, 0, len(node.Content))
		for _, child := range node.Content {
			value, err := yamlToValue(child, depth+1)
			if err != nil {
				return jsval.Undef(), err
			}
			items = append(items, value)
		}
		return jsval.A(items...), nil
	default:
		return yamlScalar(node), nil
	}
}

func yamlKey(node *yaml.Node) (string, error) {
	if node.Kind != yaml.ScalarNode {
		return "", fmt.Errorf("only scalar keys are supported")
	}
	value := yamlScalar(node)
	if value.IsString() {
		return value.Str(), nil
	}
	if value.IsNumber() {
		return jsval.NumberString(value.Num()), nil
	}
	if value.IsBool() {
		if value.Bool() {
			return "true", nil
		}
		return "false", nil
	}
	return node.Value, nil
}

func yamlScalar(node *yaml.Node) jsval.Value {
	switch node.Tag {
	case "!!null":
		return jsval.NullValue()
	case "!!bool":
		return jsval.B(strings.EqualFold(node.Value, "true") || strings.EqualFold(node.Value, "yes") || strings.EqualFold(node.Value, "on"))
	case "!!int":
		text := strings.ReplaceAll(node.Value, "_", "")
		if n, err := strconv.ParseInt(text, 0, 64); err == nil {
			return jsval.N(float64(n))
		}
		if f, err := strconv.ParseFloat(text, 64); err == nil {
			return jsval.N(f)
		}
		return jsval.S(node.Value)
	case "!!float":
		text := strings.ReplaceAll(node.Value, "_", "")
		if f, err := strconv.ParseFloat(text, 64); err == nil {
			return jsval.N(f)
		}
		switch strings.ToLower(strings.TrimPrefix(text, "+")) {
		case ".inf":
			return jsval.N(math.Inf(1))
		case "-.inf":
			return jsval.N(math.Inf(-1))
		}
		return jsval.S(node.Value)
	default:
		return jsval.S(node.Value)
	}
}

// Source is a loaded document and where it came from.
type Source struct {
	Doc  jsval.Value
	Name string
}

// LoadDocument reads the document from a path or from the inline value.
func LoadDocument(path string, hasPath bool, document jsval.Value, hasDocument bool) (Source, error) {
	given := 0
	if hasPath {
		given++
	}
	if hasDocument {
		given++
	}
	if given != 1 {
		return Source{}, fmt.Errorf("supply exactly one of path or document")
	}
	if hasPath {
		abs := nodefs.Resolve(path)
		info, err := nodefs.Stat(abs)
		if err != nil {
			return Source{}, fmt.Errorf("cannot read %s: %s", abs, err)
		}
		if !info.Mode().IsRegular() {
			return Source{}, fmt.Errorf("%s is not a file", abs)
		}
		if info.Size() > MaxDocumentBytes {
			return Source{}, fmt.Errorf("%s is %d bytes; the limit is %d", abs, info.Size(), MaxDocumentBytes)
		}
		data, err := nodefs.ReadFile(abs)
		if err != nil {
			return Source{}, err
		}
		doc, err := ParseDocument(string(data))
		if err != nil {
			return Source{}, err
		}
		return Source{Doc: doc, Name: abs}, nil
	}
	if document.IsString() {
		doc, err := ParseDocument(document.Str())
		if err != nil {
			return Source{}, err
		}
		return Source{Doc: doc, Name: "inline"}, nil
	}
	if !document.IsObject() {
		return Source{}, fmt.Errorf("document must be an object or a string")
	}
	if len(document.Stringify(0)) > MaxDocumentBytes {
		return Source{}, fmt.Errorf("document exceeds %d characters", MaxDocumentBytes)
	}
	return Source{Doc: document, Name: "inline"}, nil
}

// Deref resolves a local JSON pointer reference such as #/components/parameters/Id.
func Deref(doc, value jsval.Value, depth int) jsval.Value {
	if !value.IsObject() || !value.Get("$ref").IsString() || depth > 16 {
		return value
	}
	ref := value.Get("$ref").Str()
	if !strings.HasPrefix(ref, "#/") {
		return value
	}
	node := doc
	for _, part := range strings.Split(ref[2:], "/") {
		key := strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		if !node.IsObject() || !node.Has(key) {
			return value
		}
		node = node.Get(key)
	}
	return Deref(doc, node, depth+1)
}
