package yaml

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

func constructorError(context *string, contextMark *Mark, problem string, problemMark *Mark) *MarkedError {
	return markedError("ConstructorError", context, contextMark, problem, problemMark)
}

// constructor is one BaseConstructor, SafeConstructor or FullConstructor.
type constructor struct {
	ld                 *loader
	kind               Loader
	constructedObjects map[*Node]any
	recursiveObjects   map[*Node]bool
	stateGenerators    []func() error
	deepConstruct      bool
}

func newConstructor(ld *loader, kind Loader) *constructor {
	return &constructor{
		ld:                 ld,
		kind:               kind,
		constructedObjects: make(map[*Node]any),
		recursiveObjects:   make(map[*Node]bool),
	}
}

func (c *constructor) checkData() bool { return c.ld.checkNode() }

func (c *constructor) getData() (any, error) {
	if c.checkData() {
		return c.constructDocument(c.ld.getNode())
	}
	return nil, nil
}

func (c *constructor) getSingleData() (any, error) {
	node := c.ld.getSingleNode()
	if node == nil {
		return nil, nil
	}
	return c.constructDocument(node)
}

func (c *constructor) constructDocument(node *Node) (data any, err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
				return
			}
			panic(r)
		}
	}()
	data = c.constructObject(node, false)
	for len(c.stateGenerators) > 0 {
		generators := c.stateGenerators
		c.stateGenerators = nil
		for _, g := range generators {
			if err := g(); err != nil {
				return data, err
			}
		}
	}
	c.constructedObjects = make(map[*Node]any)
	c.recursiveObjects = make(map[*Node]bool)
	c.deepConstruct = false
	return data, nil
}

// constructObject is BaseConstructor.construct_object. The second result is
// the rest of a two-phase constructor, the generator the original yields.
func (c *constructor) constructObject(node *Node, deep bool) any {
	if data, ok := c.constructedObjects[node]; ok {
		return data
	}
	var oldDeep bool
	if deep {
		oldDeep = c.deepConstruct
		c.deepConstruct = true
	}
	if c.recursiveObjects[node] {
		throw(constructorError(nil, nil, "found unconstructable recursive node", node.StartMark))
	}
	c.recursiveObjects[node] = true

	var data any
	var cont func() error
	if ctor, ok := c.constructorFor(node); ok {
		data, cont = ctor(c, node)
	} else {
		switch node.Kind {
		case ScalarNode:
			data, cont = c.constructScalarBase(node)
		case SequenceNode:
			data, cont = c.constructSequenceBase(node)
		case MappingNode:
			data, cont = c.constructMappingBase(node)
		}
	}
	if cont != nil {
		if c.deepConstruct {
			throw(cont())
		} else {
			c.stateGenerators = append(c.stateGenerators, cont)
		}
	}
	c.constructedObjects[node] = data
	delete(c.recursiveObjects, node)
	if deep {
		c.deepConstruct = oldDeep
	}
	return data
}

// constructorFor returns the constructor registered for the node's tag, the
// None constructor for a tag with no constructor of its own.
func (c *constructor) constructorFor(node *Node) (func(*constructor, *Node) (any, func() error), bool) {
	table := constructorTable(c.kind)
	if ctor, ok := table[node.Tag]; ok {
		return ctor, true
	}
	if ctor, ok := table[""]; ok {
		return ctor, true
	}
	return nil, false
}

func (c *constructor) constructScalarBase(node *Node) (any, func() error) {
	if node.Kind != ScalarNode {
		throw(constructorError(nil, nil,
			"expected a scalar node, but found "+node.ID, node.StartMark))
	}
	return node.Value, nil
}

func (c *constructor) constructSequenceBase(node *Node) (any, func() error) {
	if node.Kind != SequenceNode {
		throw(constructorError(nil, nil,
			"expected a sequence node, but found "+node.ID, node.StartMark))
	}
	items := make([]any, 0, len(node.Items))
	for _, child := range node.Items {
		items = append(items, c.constructObject(child, false))
	}
	return &List{Items: items}, nil
}

func (c *constructor) constructMappingBase(node *Node) (any, func() error) {
	if node.Kind != MappingNode {
		throw(constructorError(nil, nil,
			"expected a mapping node, but found "+node.ID, node.StartMark))
	}
	mapping := NewDict()
	for _, pair := range node.Pairs {
		key := c.constructObject(pair[0], false)
		if !isHashable(key) {
			throw(constructorError(strPtr("while constructing a mapping"), node.StartMark,
				"found unhashable key", pair[0].StartMark))
		}
		value := c.constructObject(pair[1], false)
		if err := mapping.Set(key, value); err != nil {
			throw(err)
		}
	}
	return mapping, nil
}

func (c *constructor) constructPairsBase(node *Node) (any, func() error) {
	if node.Kind != MappingNode {
		throw(constructorError(nil, nil,
			"expected a mapping node, but found "+node.ID, node.StartMark))
	}
	items := make([]any, 0, len(node.Pairs))
	for _, pair := range node.Pairs {
		key := c.constructObject(pair[0], false)
		value := c.constructObject(pair[1], false)
		items = append(items, &Tuple{Items: []any{key, value}})
	}
	return &List{Items: items}, nil
}

// isHashable is isinstance(key, collections.abc.Hashable): it looks at the
// type only, so a tuple with an unhashable item still passes.
func isHashable(key any) bool {
	switch key.(type) {
	case *List, *Dict, *PySet:
		return false
	}
	return true
}

// The SafeConstructor.

func (c *constructor) constructScalar(node *Node) string {
	if node.Kind == MappingNode {
		for _, pair := range node.Pairs {
			if pair[0].Tag == "tag:yaml.org,2002:value" {
				return c.constructScalar(pair[1])
			}
		}
	}
	if node.Kind != ScalarNode {
		throw(constructorError(nil, nil,
			"expected a scalar node, but found "+node.ID, node.StartMark))
	}
	return node.Value
}

// mergeKeyID is id(pair[0].value) of the original: CPython shares one object
// for every one-character Latin-1 string and for the empty string, so two keys
// holding such a value are one object, while every other string object belongs
// to the node that carries it.
func mergeKeyID(keyNode *Node) any {
	rs := decodePyString(keyNode.Value)
	if len(rs) == 0 || (len(rs) == 1 && rs[0] <= 0xFF) {
		return keyNode.Value
	}
	return keyNode
}

func (c *constructor) flattenMapping(node *Node) {
	var merge [][2]*Node
	mergeKeyIDs := make(map[any]bool)
	index := 0
	for index < len(node.Pairs) {
		keyNode, valueNode := node.Pairs[index][0], node.Pairs[index][1]
		if keyNode.Tag == "tag:yaml.org,2002:merge" {
			node.Pairs = append(node.Pairs[:index], node.Pairs[index+1:]...)
			switch valueNode.Kind {
			case MappingNode:
				c.flattenMapping(valueNode)
				for _, pair := range valueNode.Pairs {
					if !mergeKeyIDs[mergeKeyID(pair[0])] {
						mergeKeyIDs[mergeKeyID(pair[0])] = true
						merge = append(merge, pair)
					}
				}
			case SequenceNode:
				for _, subnode := range valueNode.Items {
					if subnode.Kind != MappingNode {
						throw(constructorError(strPtr("while constructing a mapping"),
							node.StartMark,
							"expected a mapping for merging, but found "+subnode.ID,
							subnode.StartMark))
					}
					c.flattenMapping(subnode)
					for _, pair := range subnode.Pairs {
						if !mergeKeyIDs[mergeKeyID(pair[0])] {
							mergeKeyIDs[mergeKeyID(pair[0])] = true
							merge = append(merge, pair)
						}
					}
				}
			default:
				throw(constructorError(strPtr("while constructing a mapping"), node.StartMark,
					"expected a mapping or list of mappings for merging, but found "+
						valueNode.ID, valueNode.StartMark))
			}
		} else if keyNode.Tag == "tag:yaml.org,2002:value" {
			keyNode.Tag = "tag:yaml.org,2002:str"
			index++
		} else {
			index++
		}
	}
	if len(merge) > 0 {
		node.Pairs = append(merge, node.Pairs...)
	}
}

func (c *constructor) constructMapping(node *Node, deep bool) *Dict {
	if node.Kind == MappingNode && c.kind != BaseLoader {
		c.flattenMapping(node)
	}
	if node.Kind != MappingNode {
		throw(constructorError(nil, nil,
			"expected a mapping node, but found "+node.ID, node.StartMark))
	}
	mapping := NewDict()
	for _, pair := range node.Pairs {
		key := c.constructObject(pair[0], deep)
		if !isHashable(key) {
			throw(constructorError(strPtr("while constructing a mapping"), node.StartMark,
				"found unhashable key", pair[0].StartMark))
		}
		value := c.constructObject(pair[1], deep)
		if err := mapping.Set(key, value); err != nil {
			throw(err)
		}
	}
	return mapping
}

func (c *constructor) constructSequence(node *Node, deep bool) *List {
	if node.Kind != SequenceNode {
		throw(constructorError(nil, nil,
			"expected a sequence node, but found "+node.ID, node.StartMark))
	}
	items := make([]any, 0, len(node.Items))
	for _, child := range node.Items {
		items = append(items, c.constructObject(child, deep))
	}
	return &List{Items: items}
}

func (c *constructor) constructYAMLNull(node *Node) (any, func() error) {
	c.constructScalar(node)
	return nil, nil
}

var boolValues = map[string]bool{
	"yes":   true,
	"no":    false,
	"true":  true,
	"false": false,
	"on":    true,
	"off":   false,
}

func (c *constructor) constructYAMLBool(node *Node) (any, func() error) {
	value := pyLower(c.constructScalar(node))
	got, ok := boolValues[value]
	if !ok {
		throw(&PyError{Class: "KeyError", Msg: pyReprStringOf(value)})
	}
	return got, nil
}

// stringIndex0 is value[0]: Python raises IndexError on an empty string.
func stringIndex0(value string) rune {
	if value == "" {
		throw(&PyError{Class: "IndexError", Msg: "string index out of range"})
	}
	return firstRune(value)
}

// stripSign applies the sign handling of the int and float constructors.
func stripSign(value string) (string, int) {
	sign := 1
	first := stringIndex0(value)
	if first == '-' || first == '+' {
		if first == '-' {
			sign = -1
		}
		value = value[1:]
	}
	return value, sign
}

func (c *constructor) constructYAMLInt(node *Node) (any, func() error) {
	value := strings.ReplaceAll(c.constructScalar(node), "_", "")
	value, signInt := stripSign(value)
	sign := big.NewInt(int64(signInt))
	if value == "0" {
		return big.NewInt(0), nil
	}
	switch {
	case strings.HasPrefix(value, "0b"):
		n, err := pyIntFromString(value[2:], 2)
		if err != nil {
			throw(err)
		}
		return n.Mul(n, sign), nil
	case strings.HasPrefix(value, "0x"):
		n, err := pyIntFromString(value[2:], 16)
		if err != nil {
			throw(err)
		}
		return n.Mul(n, sign), nil
	case strings.HasPrefix(value, "0"):
		n, err := pyIntFromString(value, 8)
		if err != nil {
			throw(err)
		}
		return n.Mul(n, sign), nil
	case strings.Contains(value, ":"):
		total := new(big.Int)
		base := new(big.Int).SetInt64(1)
		parts := strings.Split(value, ":")
		for i := len(parts) - 1; i >= 0; i-- {
			digit, err := pyIntFromString(parts[i], 10)
			if err != nil {
				throw(err)
			}
			total.Add(total, new(big.Int).Mul(digit, base))
			base.Mul(base, big.NewInt(60))
		}
		return total.Mul(total, sign), nil
	default:
		n, err := pyIntFromString(value, 10)
		if err != nil {
			throw(err)
		}
		return n.Mul(n, sign), nil
	}
}

// pyInfValue and pyNaNValue are the class attributes of SafeConstructor.
var (
	pyInfValue = func() float64 {
		v := 1e300
		for v != v*v {
			v *= v
		}
		return v
	}()
	pyNaNValue = -pyInfValue / pyInfValue
)

func (c *constructor) constructYAMLFloat(node *Node) (any, func() error) {
	value := pyLower(strings.ReplaceAll(c.constructScalar(node), "_", ""))
	value, signInt := stripSign(value)
	sign := float64(signInt)
	if value == ".inf" {
		return sign * pyInfValue, nil
	}
	if value == ".nan" {
		return pyNaNValue, nil
	}
	if strings.Contains(value, ":") {
		total := 0.0
		base := 1.0
		parts := strings.Split(value, ":")
		for i := len(parts) - 1; i >= 0; i-- {
			digit, err := pyFloatFromString(parts[i])
			if err != nil {
				throw(err)
			}
			total += digit * base
			base *= 60
		}
		return sign * total, nil
	}
	v, err := pyFloatFromString(value)
	if err != nil {
		throw(err)
	}
	return sign * v, nil
}

func (c *constructor) constructYAMLBinary(node *Node) (any, func() error) {
	value := c.constructScalar(node)
	encoded, perr := asciiEncode(value)
	if perr != nil {
		throw(constructorError(nil, nil,
			"failed to convert base64 data into ascii: "+perr.Msg, node.StartMark))
	}
	decoded, derr := pyB64Decode(encoded)
	if derr != nil {
		throw(constructorError(nil, nil,
			"failed to decode base64 data: "+derr.Msg, node.StartMark))
	}
	return decoded, nil
}

var timestampRegexp = regexp.MustCompile(
	`^(?P<year>[0-9][0-9][0-9][0-9])` +
		`-(?P<month>[0-9][0-9]?)` +
		`-(?P<day>[0-9][0-9]?)` +
		`(?:(?:[Tt]|[ \t]+)` +
		`(?P<hour>[0-9][0-9]?)` +
		`:(?P<minute>[0-9][0-9])` +
		`:(?P<second>[0-9][0-9])` +
		`(?:\.(?P<fraction>[0-9]*))?` +
		`(?:[ \t]*(?P<tz>Z|(?P<tz_sign>[-+])(?P<tz_hour>[0-9][0-9]?)` +
		`(?::(?P<tz_minute>[0-9][0-9]))?))?)?(?:\n?$)`)

func (c *constructor) constructYAMLTimestamp(node *Node) (any, func() error) {
	c.constructScalar(node)
	match := timestampRegexp.FindStringSubmatch(node.Value)
	if match == nil {
		throw(&PyError{Class: "AttributeError",
			Msg: "'NoneType' object has no attribute 'groupdict'"})
	}
	names := timestampRegexp.SubexpNames()
	groups := make(map[string]string)
	for i, name := range names {
		if name != "" {
			groups[name] = match[i]
		}
	}
	year, _ := strconv.Atoi(groups["year"])
	month, _ := strconv.Atoi(groups["month"])
	day, _ := strconv.Atoi(groups["day"])
	if groups["hour"] == "" {
		d, err := pyDateNew(year, month, day)
		if err != nil {
			throw(err)
		}
		return d, nil
	}
	hour, _ := strconv.Atoi(groups["hour"])
	minute, _ := strconv.Atoi(groups["minute"])
	second, _ := strconv.Atoi(groups["second"])
	fraction := 0
	var tz *Timezone
	if groups["fraction"] != "" {
		f := groups["fraction"]
		if len(f) > 6 {
			f = f[:6]
		}
		for len(f) < 6 {
			f += "0"
		}
		fraction, _ = strconv.Atoi(f)
	}
	if groups["tz_sign"] != "" {
		tzHour, _ := strconv.Atoi(groups["tz_hour"])
		tzMinute := 0
		if groups["tz_minute"] != "" {
			tzMinute, _ = strconv.Atoi(groups["tz_minute"])
		}
		micros := int64(tzHour)*3600000000 + int64(tzMinute)*60000000
		if groups["tz_sign"] == "-" {
			micros = -micros
		}
		var err error
		tz, err = pyTimezoneNew(micros)
		if err != nil {
			throw(err)
		}
	} else if groups["tz"] != "" {
		tz = &Timezone{}
	}
	dt, err := pyDateTimeNew(year, month, day, hour, minute, second, fraction, tz)
	if err != nil {
		throw(err)
	}
	return dt, nil
}

func (c *constructor) constructYAMLOmap(node *Node) (any, func() error) {
	omap := &List{}
	return omap, func() error {
		if node.Kind != SequenceNode {
			throw(constructorError(strPtr("while constructing an ordered map"), node.StartMark,
				"expected a sequence, but found "+node.ID, node.StartMark))
		}
		for _, subnode := range node.Items {
			if subnode.Kind != MappingNode {
				throw(constructorError(strPtr("while constructing an ordered map"), node.StartMark,
					"expected a mapping of length 1, but found "+subnode.ID, subnode.StartMark))
			}
			if len(subnode.Pairs) != 1 {
				throw(constructorError(strPtr("while constructing an ordered map"), node.StartMark,
					"expected a single mapping item, but found "+
						strconv.Itoa(len(subnode.Pairs))+" items", subnode.StartMark))
			}
			keyNode, valueNode := subnode.Pairs[0][0], subnode.Pairs[0][1]
			key := c.constructObject(keyNode, false)
			value := c.constructObject(valueNode, false)
			omap.Items = append(omap.Items, &Tuple{Items: []any{key, value}})
		}
		return nil
	}
}

func (c *constructor) constructYAMLPairs(node *Node) (any, func() error) {
	pairs := &List{}
	return pairs, func() error {
		if node.Kind != SequenceNode {
			throw(constructorError(strPtr("while constructing pairs"), node.StartMark,
				"expected a sequence, but found "+node.ID, node.StartMark))
		}
		for _, subnode := range node.Items {
			if subnode.Kind != MappingNode {
				throw(constructorError(strPtr("while constructing pairs"), node.StartMark,
					"expected a mapping of length 1, but found "+subnode.ID, subnode.StartMark))
			}
			if len(subnode.Pairs) != 1 {
				throw(constructorError(strPtr("while constructing pairs"), node.StartMark,
					"expected a single mapping item, but found "+
						strconv.Itoa(len(subnode.Pairs))+" items", subnode.StartMark))
			}
			keyNode, valueNode := subnode.Pairs[0][0], subnode.Pairs[0][1]
			key := c.constructObject(keyNode, false)
			value := c.constructObject(valueNode, false)
			pairs.Items = append(pairs.Items, &Tuple{Items: []any{key, value}})
		}
		return nil
	}
}

func (c *constructor) constructYAMLSet(node *Node) (any, func() error) {
	data := NewSet()
	return data, func() error {
		value := c.constructMapping(node, false)
		for _, key := range value.Keys() {
			if err := data.Add(key); err != nil {
				return err
			}
		}
		return nil
	}
}

func (c *constructor) constructYAMLStr(node *Node) (any, func() error) {
	return c.constructScalar(node), nil
}

func (c *constructor) constructYAMLSeq(node *Node) (any, func() error) {
	data := &List{}
	return data, func() error {
		items := c.constructSequence(node, false)
		data.Items = append(data.Items, items.Items...)
		return nil
	}
}

func (c *constructor) constructYAMLMap(node *Node) (any, func() error) {
	data := NewDict()
	return data, func() error {
		value := c.constructMapping(node, false)
		for _, e := range value.entries {
			if err := data.Set(e.key, e.value); err != nil {
				return err
			}
		}
		return nil
	}
}

func (c *constructor) constructUndefined(node *Node) (any, func() error) {
	throw(constructorError(nil, nil,
		"could not determine a constructor for the tag "+pyReprStringOf(node.Tag),
		node.StartMark))
	return nil, nil
}

// The FullConstructor's Python value constructors.

func (c *constructor) constructPythonBytes(node *Node) (any, func() error) {
	value := c.constructScalar(node)
	encoded, perr := asciiEncode(value)
	if perr != nil {
		throw(constructorError(nil, nil,
			"failed to convert base64 data into ascii: "+perr.Msg, node.StartMark))
	}
	decoded, derr := pyB64Decode(encoded)
	if derr != nil {
		throw(constructorError(nil, nil,
			"failed to decode base64 data: "+derr.Msg, node.StartMark))
	}
	return decoded, nil
}

func (c *constructor) constructPythonTuple(node *Node) (any, func() error) {
	seq := c.constructSequence(node, false)
	items := make([]any, len(seq.Items))
	copy(items, seq.Items)
	return &Tuple{Items: items}, nil
}

func (c *constructor) constructPythonComplex(node *Node) (any, func() error) {
	value, err := pyComplexFromString(c.constructScalar(node))
	if err != nil {
		throw(err)
	}
	return value, nil
}

// constructorTable is the yaml_constructors of the loader class.
func constructorTable(kind Loader) map[string]func(*constructor, *Node) (any, func() error) {
	if kind == BaseLoader {
		return nil
	}
	table := map[string]func(*constructor, *Node) (any, func() error){
		"tag:yaml.org,2002:null":      (*constructor).constructYAMLNull,
		"tag:yaml.org,2002:bool":      (*constructor).constructYAMLBool,
		"tag:yaml.org,2002:int":       (*constructor).constructYAMLInt,
		"tag:yaml.org,2002:float":     (*constructor).constructYAMLFloat,
		"tag:yaml.org,2002:binary":    (*constructor).constructYAMLBinary,
		"tag:yaml.org,2002:timestamp": (*constructor).constructYAMLTimestamp,
		"tag:yaml.org,2002:omap":      (*constructor).constructYAMLOmap,
		"tag:yaml.org,2002:pairs":     (*constructor).constructYAMLPairs,
		"tag:yaml.org,2002:set":       (*constructor).constructYAMLSet,
		"tag:yaml.org,2002:str":       (*constructor).constructYAMLStr,
		"tag:yaml.org,2002:seq":       (*constructor).constructYAMLSeq,
		"tag:yaml.org,2002:map":       (*constructor).constructYAMLMap,
		"":                            (*constructor).constructUndefined,
	}
	if kind == FullLoader {
		table["tag:yaml.org,2002:python/none"] = (*constructor).constructYAMLNull
		table["tag:yaml.org,2002:python/bool"] = (*constructor).constructYAMLBool
		table["tag:yaml.org,2002:python/str"] = (*constructor).constructYAMLStr
		table["tag:yaml.org,2002:python/unicode"] = (*constructor).constructYAMLStr
		table["tag:yaml.org,2002:python/bytes"] = (*constructor).constructPythonBytes
		table["tag:yaml.org,2002:python/int"] = (*constructor).constructYAMLInt
		table["tag:yaml.org,2002:python/long"] = (*constructor).constructYAMLInt
		table["tag:yaml.org,2002:python/float"] = (*constructor).constructYAMLFloat
		table["tag:yaml.org,2002:python/complex"] = (*constructor).constructPythonComplex
		table["tag:yaml.org,2002:python/list"] = (*constructor).constructYAMLSeq
		table["tag:yaml.org,2002:python/tuple"] = (*constructor).constructPythonTuple
		table["tag:yaml.org,2002:python/dict"] = (*constructor).constructYAMLMap
	}
	return table
}
