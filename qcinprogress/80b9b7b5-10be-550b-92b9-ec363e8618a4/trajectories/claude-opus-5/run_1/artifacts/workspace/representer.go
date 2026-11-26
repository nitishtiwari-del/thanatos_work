package yaml

import (
	"fmt"
	"math"
	"math/big"
	"strings"
)

// representer turns Python values into representation nodes.
type representer struct {
	full               bool
	defaultStyle       string
	defaultFlowStyle   *bool
	sortKeys           bool
	representedObjects map[any]*Node
	objectKeeper       []any
	aliasKey           any
}

func newRepresenter(full bool, defaultStyle string, defaultFlowStyle *bool, sortKeys bool) *representer {
	return &representer{
		full: full, defaultStyle: defaultStyle, defaultFlowStyle: defaultFlowStyle,
		sortKeys: sortKeys, representedObjects: map[any]*Node{},
	}
}

func representerError(msg string) {
	raise(&YAMLError{Class: classRepresenterError, Msg: msg})
}

// reset clears what represent() clears once a document is out.
func (r *representer) reset() {
	r.representedObjects = map[any]*Node{}
	r.objectKeeper = nil
	r.aliasKey = nil
}

// ignoreAliases is SafeRepresenter.ignore_aliases.
func (r *representer) ignoreAliases(data any) bool {
	switch t := data.(type) {
	case nil:
		return true
	case *Tuple:
		return len(t.Items) == 0
	case string, []byte, bool, *big.Int, float64:
		return true
	}
	return false
}

// representData is represent_data(data).
func (r *representer) representData(data any) *Node {
	if r.ignoreAliases(data) {
		r.aliasKey = nil
	} else {
		r.aliasKey = data
	}
	if r.aliasKey != nil {
		if node, ok := r.representedObjects[r.aliasKey]; ok {
			return node
		}
		r.objectKeeper = append(r.objectKeeper, data)
	}
	switch t := data.(type) {
	case nil:
		return r.representScalar("tag:yaml.org,2002:null", "null", "")
	case string:
		return r.representScalar("tag:yaml.org,2002:str", t, "")
	case []byte:
		return r.representScalar("tag:yaml.org,2002:binary", b64Encode(t), "|")
	case bool:
		value := "false"
		if t {
			value = "true"
		}
		return r.representScalar("tag:yaml.org,2002:bool", value, "")
	case *big.Int:
		return r.representScalar("tag:yaml.org,2002:int", reprInt(t), "")
	case float64:
		return r.representScalar("tag:yaml.org,2002:float", representFloatValue(t), "")
	case *List:
		return r.representSequence("tag:yaml.org,2002:seq", t.Items, nil)
	case *Tuple:
		if r.full {
			return r.representSequence("tag:yaml.org,2002:python/tuple", t.Items, nil)
		}
		return r.representSequence("tag:yaml.org,2002:seq", t.Items, nil)
	case *Dict:
		return r.representMapping("tag:yaml.org,2002:map", t, nil)
	case *PySet:
		value := NewDict()
		for _, key := range t.Items() {
			value.setItem(key, nil)
		}
		return r.representMapping("tag:yaml.org,2002:set", value, nil)
	case *Date:
		return r.representScalar("tag:yaml.org,2002:timestamp", t.isoformat(), "")
	case *DateTime:
		return r.representScalar("tag:yaml.org,2002:timestamp", t.isoformat(' '), "")
	case *Complex:
		if r.full {
			return r.representScalar("tag:yaml.org,2002:python/complex", representComplexValue(t), "")
		}
	}
	// represent_undefined, the representer registered for None.
	representerError("('cannot represent an object', " + mustRepr(data) + ")")
	return nil
}

// representFloatValue is the scalar represent_float writes.
func representFloatValue(data float64) string {
	switch {
	case math.IsNaN(data):
		return ".nan"
	case data == infValue:
		return ".inf"
	case data == -infValue:
		return "-.inf"
	}
	value := pyLower(reprFloat(data))
	if !strings.Contains(value, ".") && strings.Contains(value, "e") {
		value = strings.Replace(value, "e", ".0e", 1)
	}
	return value
}

// representComplexValue is the scalar represent_complex writes.
func representComplexValue(data *Complex) string {
	switch {
	case data.Imag == 0:
		return reprFloat(data.Real)
	case data.Real == 0:
		return reprFloat(data.Imag) + "j"
	case data.Imag > 0:
		return reprFloat(data.Real) + "+" + reprFloat(data.Imag) + "j"
	default:
		return reprFloat(data.Real) + reprFloat(data.Imag) + "j"
	}
}

func (r *representer) representScalar(tag, value, style string) *Node {
	if style == "" {
		style = r.defaultStyle
	}
	node := &Node{Kind: ScalarNode, ID: nodeIDs[ScalarNode], Tag: tag, Value: value, Style: style}
	if r.aliasKey != nil {
		r.representedObjects[r.aliasKey] = node
	}
	return node
}

func (r *representer) representSequence(tag string, sequence []any, flowStyle *bool) *Node {
	node := &Node{Kind: SequenceNode, ID: nodeIDs[SequenceNode], Tag: tag, FlowStyle: flowStyle}
	if r.aliasKey != nil {
		r.representedObjects[r.aliasKey] = node
	}
	bestStyle := true
	for _, item := range sequence {
		nodeItem := r.representData(item)
		if !(nodeItem.Kind == ScalarNode && nodeItem.Style == "") {
			bestStyle = false
		}
		node.Items = append(node.Items, nodeItem)
	}
	if flowStyle == nil {
		if r.defaultFlowStyle != nil {
			node.FlowStyle = r.defaultFlowStyle
		} else {
			node.FlowStyle = &bestStyle
		}
	}
	return node
}

func (r *representer) representMapping(tag string, mapping *Dict, flowStyle *bool) *Node {
	node := &Node{Kind: MappingNode, ID: nodeIDs[MappingNode], Tag: tag, FlowStyle: flowStyle}
	if r.aliasKey != nil {
		r.representedObjects[r.aliasKey] = node
	}
	bestStyle := true
	pairs := make([][2]any, 0, mapping.Len())
	for i, key := range mapping.Keys() {
		pairs = append(pairs, [2]any{key, mapping.Values()[i]})
	}
	if r.sortKeys {
		// A pair Python cannot compare leaves the order alone.
		sortPairs(pairs)
	}
	for _, pair := range pairs {
		nodeKey := r.representData(pair[0])
		nodeValue := r.representData(pair[1])
		if !(nodeKey.Kind == ScalarNode && nodeKey.Style == "") {
			bestStyle = false
		}
		if !(nodeValue.Kind == ScalarNode && nodeValue.Style == "") {
			bestStyle = false
		}
		node.Pairs = append(node.Pairs, [2]*Node{nodeKey, nodeValue})
	}
	if flowStyle == nil {
		if r.defaultFlowStyle != nil {
			node.FlowStyle = r.defaultFlowStyle
		} else {
			node.FlowStyle = &bestStyle
		}
	}
	return node
}

// isoformat is date.isoformat().
func (d *Date) isoformat() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// isoformat is datetime.isoformat(sep).
func (dt *DateTime) isoformat(sep rune) string {
	text := fmt.Sprintf("%04d-%02d-%02d%c%02d:%02d:%02d",
		dt.Year, dt.Month, dt.Day, sep, dt.Hour, dt.Minute, dt.Second)
	if dt.Microsecond != 0 {
		text += fmt.Sprintf(".%06d", dt.Microsecond)
	}
	if dt.TZ != nil {
		text += dt.TZ.isoformatOffset()
	}
	return text
}

// isoformatOffset is the "+HH:MM[:SS[.ffffff]]" a fixed offset prints.
func (tz *Timezone) isoformatOffset() string {
	micros := tz.OffsetMicroseconds
	sign := "+"
	if micros < 0 {
		sign = "-"
		micros = -micros
	}
	hours := micros / 3600000000
	micros %= 3600000000
	minutes := micros / 60000000
	micros %= 60000000
	seconds := micros / 1000000
	micros %= 1000000
	text := fmt.Sprintf("%s%02d:%02d", sign, hours, minutes)
	if seconds != 0 || micros != 0 {
		text += fmt.Sprintf(":%02d", seconds)
		if micros != 0 {
			text += fmt.Sprintf(".%06d", micros)
		}
	}
	return text
}
