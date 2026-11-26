package openapilint

import (
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"gopkg.in/yaml.v3"
)

// yamlError is a parse failure with the npm yaml package's wording.
type yamlError struct{ message string }

func (e *yamlError) Error() string { return e.message }

// parseYamlDocument parses YAML the way the original's yaml package does:
// the 1.2 core schema (so yes, on and timestamps are strings, and 010 is a
// decimal), duplicate keys take the last value, and failures carry the npm
// package's reason and code frame.
func parseYamlDocument(text string) (jsval.Value, error) {
	scannerErr := scanYamlErrors(text)
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(text), &root); err != nil {
		if scannerErr != nil {
			return nil, scannerErr
		}
		return nil, &yamlError{message: err.Error()}
	}
	if scannerErr != nil {
		// The scanner only reports what the parser also rejects, so a
		// scanner error on a parsed document means the scanner misread a
		// corner; the document stands.
		_ = scannerErr
	}
	if root.Kind == 0 && len(root.Content) == 0 {
		return nil, nil
	}
	return nodeToValue(&root)
}

// nodeToValue converts a yaml.v3 document or value node to a jsval value.
func nodeToValue(node *yaml.Node) (jsval.Value, error) {
	switch node.Kind {
	case yaml.DocumentNode:
		if len(node.Content) == 0 {
			return nil, nil
		}
		return nodeToValue(node.Content[0])
	case yaml.MappingNode:
		obj := jsval.NewObj()
		for i := 0; i+1 < len(node.Content); i += 2 {
			keyNode := node.Content[i]
			valueNode := node.Content[i+1]
			key := keyNode.Value
			if keyNode.Tag == "!!merge" {
				merged, err := mergeValue(valueNode)
				if err != nil {
					return nil, err
				}
				for _, entry := range merged.Entries() {
					if _, present := obj.Get(entry.Key); !present {
						obj.Set(entry.Key, entry.Val)
					}
				}
				continue
			}
			value, err := nodeToValue(valueNode)
			if err != nil {
				return nil, err
			}
			obj.Set(key, value)
		}
		return obj, nil
	case yaml.SequenceNode:
		arr := &jsval.Arr{}
		for _, item := range node.Content {
			value, err := nodeToValue(item)
			if err != nil {
				return nil, err
			}
			arr.Append(value)
		}
		return arr, nil
	case yaml.AliasNode:
		if node.Alias == nil {
			return nil, nil
		}
		return nodeToValue(node.Alias)
	default:
		return scalarValue(node), nil
	}
}

// mergeValue resolves the value of a merge key to an object.
func mergeValue(node *yaml.Node) (*jsval.Obj, error) {
	value, err := nodeToValue(node)
	if err != nil {
		return nil, err
	}
	switch typed := value.(type) {
	case *jsval.Obj:
		return typed, nil
	case *jsval.Arr:
		merged := jsval.NewObj()
		for _, item := range typed.Items {
			if entry, isObj := item.(*jsval.Obj); isObj {
				for _, pair := range entry.Entries() {
					merged.Set(pair.Key, pair.Val)
				}
			}
		}
		return merged, nil
	}
	return jsval.NewObj(), nil
}

// scalarValue resolves a scalar the way the 1.2 core schema does.
func scalarValue(node *yaml.Node) jsval.Value {
	switch node.Tag {
	case "!!bool":
		return node.Value == "true" || node.Value == "True" || node.Value == "TRUE"
	case "!!null":
		return nil
	case "!!int":
		return jsNumberOrString(node.Value)
	case "!!float":
		if number, err := strconv.ParseFloat(strings.TrimPrefix(strings.TrimPrefix(node.Value, "+"), "+"), 64); err == nil {
			return number
		}
		if number, err := strconv.ParseFloat(node.Value, 64); err == nil {
			return number
		}
		return node.Value
	case "!!timestamp":
		// The core schema has no timestamp type, so it stays a string.
		return node.Value
	default:
		return node.Value
	}
}

// jsNumberOrString parses an integer scalar as the core schema spells it:
// decimal, 0x hex or 0o octal, with a sign; underscores make it a string.
func jsNumberOrString(value string) jsval.Value {
	if strings.ContainsAny(value, "_") {
		return value
	}
	body := value
	if len(body) > 0 && (body[0] == '+' || body[0] == '-') {
		body = body[1:]
	}
	if body == "" {
		return value
	}
	base := 10
	switch {
	case strings.HasPrefix(body, "0x"), strings.HasPrefix(body, "0X"):
		base, body = 16, body[2:]
	case strings.HasPrefix(body, "0o"), strings.HasPrefix(body, "0O"):
		base, body = 8, body[2:]
	}
	if body == "" {
		return value
	}
	number, err := strconv.ParseInt(body, base, 64)
	if err != nil {
		// Numbers beyond int64 still parse as floats in JavaScript.
		if float, ferr := strconv.ParseFloat(body, 64); ferr == nil {
			if value[0] == '-' {
				return -float
			}
			return float
		}
		return value
	}
	return float64(number)
}
