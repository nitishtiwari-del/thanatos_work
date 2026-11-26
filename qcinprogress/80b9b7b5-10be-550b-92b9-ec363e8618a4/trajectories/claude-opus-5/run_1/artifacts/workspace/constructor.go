package yaml

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// The three constructors in scope.
type constructorKind int

const (
	kindBase constructorKind = iota
	kindSafe
	kindFull
)

// generator stands for one of the constructor's generator functions: the
// container has been yielded and rest fills it in.
type generator struct {
	rest func()
}

// nodeConstructor is one entry of yaml_constructors; it returns the object and,
// for a generator function, the part that still has to run.
type nodeConstructor func(c *constructor, node *Node) (any, *generator)

// constructor builds Python values from a representation graph.
type constructor struct {
	*composer
	kind               constructorKind
	constructedObjects map[*Node]any
	recursiveObjects   map[*Node]bool
	stateGenerators    []*generator
	deepConstruct      bool
}

func newConstructor(stream any, loader Loader) *constructor {
	kind := kindBase
	hasImplicit := false
	switch loader {
	case SafeLoader:
		kind = kindSafe
		hasImplicit = true
	case FullLoader:
		kind = kindFull
		hasImplicit = true
	}
	return &constructor{
		composer:           newComposer(stream, hasImplicit),
		kind:               kind,
		constructedObjects: map[*Node]any{},
		recursiveObjects:   map[*Node]bool{},
	}
}

func constructorError(context *string, contextMark *Mark, problem string, problemMark *Mark) {
	raise(markedError(classConstructorError, context, contextMark, str(problem), problemMark, nil))
}

// checkData is check_data().
func (c *constructor) checkData() bool { return c.checkNode() }

// getData is get_data().
func (c *constructor) getData() (any, bool) {
	if c.checkNode() {
		return c.constructDocument(c.getNode()), true
	}
	return nil, false
}

// getSingleData is get_single_data().
func (c *constructor) getSingleData() any {
	node := c.getSingleNode()
	if node != nil {
		return c.constructDocument(node)
	}
	return nil
}

func (c *constructor) constructDocument(node *Node) any {
	data := c.constructObject(node, false)
	for len(c.stateGenerators) > 0 {
		generators := c.stateGenerators
		c.stateGenerators = nil
		for _, gen := range generators {
			gen.rest()
		}
	}
	c.constructedObjects = map[*Node]any{}
	c.recursiveObjects = map[*Node]bool{}
	c.deepConstruct = false
	return data
}

func (c *constructor) constructObject(node *Node, deep bool) any {
	if data, ok := c.constructedObjects[node]; ok {
		return data
	}
	oldDeep := c.deepConstruct
	if deep {
		c.deepConstruct = true
	}
	if c.recursiveObjects[node] {
		constructorError(nil, nil, "found unconstructable recursive node", node.StartMark)
	}
	c.recursiveObjects[node] = true
	data, gen := c.dispatch(node)
	if gen != nil {
		if c.deepConstruct {
			gen.rest()
		} else {
			c.stateGenerators = append(c.stateGenerators, gen)
		}
	}
	c.constructedObjects[node] = data
	delete(c.recursiveObjects, node)
	if deep {
		c.deepConstruct = oldDeep
	}
	return data
}

// dispatch finds the constructor for the node's tag, as construct_object does.
func (c *constructor) dispatch(node *Node) (any, *generator) {
	if c.kind != kindBase {
		if construct, ok := c.constructors()[node.Tag]; ok {
			return construct(c, node)
		}
		// The multi-constructors of FullConstructor are out of scope, so the
		// constructor registered for None is next.
		return constructUndefined(c, node)
	}
	switch node.Kind {
	case ScalarNode:
		return c.constructScalar(node), nil
	case SequenceNode:
		return c.constructSequence(node, false), nil
	default:
		return c.constructMapping(node, false), nil
	}
}

func (c *constructor) constructors() map[string]nodeConstructor {
	if c.kind == kindFull {
		return fullConstructors
	}
	return safeConstructors
}

// constructScalar is construct_scalar: the safe constructors first look for the
// '=' key of a mapping node.
func (c *constructor) constructScalar(node *Node) string {
	if c.kind != kindBase && node.Kind == MappingNode {
		for _, pair := range node.Pairs {
			if pair[0].Tag == "tag:yaml.org,2002:value" {
				return c.constructScalar(pair[1])
			}
		}
	}
	if node.Kind != ScalarNode {
		constructorError(nil, nil, "expected a scalar node, but found "+node.idText(), node.StartMark)
	}
	return node.Value
}

func (c *constructor) constructSequence(node *Node, deep bool) *List {
	if node.Kind != SequenceNode {
		constructorError(nil, nil, "expected a sequence node, but found "+node.idText(), node.StartMark)
	}
	items := make([]any, 0, len(node.Items))
	for _, child := range node.Items {
		items = append(items, c.constructObject(child, deep))
	}
	return &List{Items: items}
}

func (c *constructor) constructMapping(node *Node, deep bool) *Dict {
	if c.kind != kindBase && node.Kind == MappingNode {
		c.flattenMapping(node)
	}
	if node.Kind != MappingNode {
		constructorError(nil, nil, "expected a mapping node, but found "+node.idText(), node.StartMark)
	}
	mapping := NewDict()
	for _, pair := range node.Pairs {
		key := c.constructObject(pair[0], deep)
		if !pyIsHashable(key) {
			constructorError(str("while constructing a mapping"), node.StartMark,
				"found unhashable key", pair[0].StartMark)
		}
		value := c.constructObject(pair[1], deep)
		mapping.setItem(key, value)
	}
	return mapping
}

// mergeKeyID stands for id(key_node.value), which decides what a merge key
// hides. A node's value is its own object, except that CPython keeps one
// object for the empty string and one for every single Latin-1 character, so
// such keys compare equal by identity across nodes.
func mergeKeyID(node *Node) any {
	if node.Kind != ScalarNode {
		return node
	}
	rs := pyRunes(node.Value)
	switch {
	case len(rs) == 0:
		return "\x00empty"
	case len(rs) == 1 && rs[0] < 256:
		return "\x00latin1" + node.Value
	}
	return node
}

func (c *constructor) flattenMapping(node *Node) {
	var merge [][2]*Node
	mergeKeyIDs := map[any]bool{}
	index := 0
	for index < len(node.Pairs) {
		keyNode, valueNode := node.Pairs[index][0], node.Pairs[index][1]
		switch keyNode.Tag {
		case "tag:yaml.org,2002:merge":
			node.Pairs = append(node.Pairs[:index:index], node.Pairs[index+1:]...)
			switch valueNode.Kind {
			case MappingNode:
				c.flattenMapping(valueNode)
				for _, pair := range valueNode.Pairs {
					if id := mergeKeyID(pair[0]); !mergeKeyIDs[id] {
						mergeKeyIDs[id] = true
						merge = append(merge, pair)
					}
				}
			case SequenceNode:
				for _, subnode := range valueNode.Items {
					if subnode.Kind != MappingNode {
						constructorError(str("while constructing a mapping"), node.StartMark,
							"expected a mapping for merging, but found "+subnode.idText(),
							subnode.StartMark)
					}
					c.flattenMapping(subnode)
					for _, pair := range subnode.Pairs {
						if id := mergeKeyID(pair[0]); !mergeKeyIDs[id] {
							mergeKeyIDs[id] = true
							merge = append(merge, pair)
						}
					}
				}
			default:
				constructorError(str("while constructing a mapping"), node.StartMark,
					"expected a mapping or list of mappings for merging, but found "+
						valueNode.idText(), valueNode.StartMark)
			}
		case "tag:yaml.org,2002:value":
			keyNode.Tag = "tag:yaml.org,2002:str"
			index++
		default:
			index++
		}
	}
	if len(merge) > 0 {
		node.Pairs = append(merge, node.Pairs...)
	}
}

// The constructors of SafeConstructor.

func constructYAMLNull(c *constructor, node *Node) (any, *generator) {
	c.constructScalar(node)
	return nil, nil
}

// boolValues is SafeConstructor.bool_values.
var boolValues = map[string]bool{
	"yes": true, "no": false, "true": true, "false": false, "on": true, "off": false,
}

func constructYAMLBool(c *constructor, node *Node) (any, *generator) {
	value := c.constructScalar(node)
	result, ok := boolValues[pyLower(value)]
	if !ok {
		raise(keyError(pyLower(value)))
	}
	return result, nil
}

func constructYAMLInt(c *constructor, node *Node) (any, *generator) {
	return c.constructYAMLIntValue(node), nil
}

func (c *constructor) constructYAMLIntValue(node *Node) *big.Int {
	value := strings.ReplaceAll(c.constructScalar(node), "_", "")
	rs := pyRunes(value)
	if len(rs) == 0 {
		raise(&PyError{Class: "IndexError", Msg: "string index out of range"})
	}
	sign := int64(1)
	if rs[0] == '-' {
		sign = -1
	}
	if rs[0] == '+' || rs[0] == '-' {
		rs = rs[1:]
		value = pyString(rs)
	}
	signed := func(magnitude *big.Int) *big.Int {
		return new(big.Int).Mul(big.NewInt(sign), magnitude)
	}
	switch {
	case value == "0":
		return big.NewInt(0)
	case strings.HasPrefix(value, "0b"):
		return signed(pyInt(pyString(rs[2:]), 2))
	case strings.HasPrefix(value, "0x"):
		return signed(pyInt(pyString(rs[2:]), 16))
	case len(rs) == 0:
		raise(&PyError{Class: "IndexError", Msg: "string index out of range"})
		return nil
	case rs[0] == '0':
		return signed(pyInt(value, 8))
	case strings.ContainsRune(value, ':'):
		total := big.NewInt(0)
		base := big.NewInt(1)
		parts := strings.Split(value, ":")
		for i := len(parts) - 1; i >= 0; i-- {
			digit := pyInt(parts[i], 10)
			total.Add(total, new(big.Int).Mul(digit, base))
			base = new(big.Int).Mul(base, big.NewInt(60))
		}
		return signed(total)
	default:
		return signed(pyInt(value, 10))
	}
}

func constructYAMLFloat(c *constructor, node *Node) (any, *generator) {
	value := pyLower(strings.ReplaceAll(c.constructScalar(node), "_", ""))
	rs := pyRunes(value)
	if len(rs) == 0 {
		raise(&PyError{Class: "IndexError", Msg: "string index out of range"})
	}
	sign := 1.0
	if rs[0] == '-' {
		sign = -1
	}
	if rs[0] == '+' || rs[0] == '-' {
		rs = rs[1:]
		value = pyString(rs)
	}
	switch {
	case value == ".inf":
		return sign * infValue, nil
	case value == ".nan":
		return nanValue, nil
	case strings.ContainsRune(value, ':'):
		total := 0.0
		base := 1.0
		parts := strings.Split(value, ":")
		for i := len(parts) - 1; i >= 0; i-- {
			total += pyFloat(parts[i]) * base
			base *= 60
		}
		return sign * total, nil
	default:
		return sign * pyFloat(value), nil
	}
}

func constructYAMLBinary(c *constructor, node *Node) (any, *generator) {
	return c.constructBinary(node), nil
}

func (c *constructor) constructBinary(node *Node) []byte {
	text := pyRunes(c.constructScalar(node))
	value, err := pyEncode(text, "ascii")
	if err != nil {
		constructorError(nil, nil, "failed to convert base64 data into ascii: "+err.Msg,
			node.StartMark)
	}
	data, decodeErr := b64Decode(value)
	if decodeErr != nil {
		constructorError(nil, nil, "failed to decode base64 data: "+decodeErr.Msg, node.StartMark)
	}
	return data
}

// timestampRegexp is SafeConstructor.timestamp_regexp.
var timestampRegexp = regexp.MustCompile(`\A(?:` +
	`(?P<year>[0-9][0-9][0-9][0-9])` +
	`-(?P<month>[0-9][0-9]?)` +
	`-(?P<day>[0-9][0-9]?)` +
	`(?:(?:[Tt]|[ \t]+)` +
	`(?P<hour>[0-9][0-9]?)` +
	`:(?P<minute>[0-9][0-9])` +
	`:(?P<second>[0-9][0-9])` +
	`(?:\.(?P<fraction>[0-9]*))?` +
	`(?:[ \t]*(?P<tz>Z|(?P<tz_sign>[-+])(?P<tz_hour>[0-9][0-9]?)` +
	`(?::(?P<tz_minute>[0-9][0-9]))?))?)?` +
	`)\n?\z`)

func constructYAMLTimestamp(c *constructor, node *Node) (any, *generator) {
	c.constructScalar(node)
	if node.Kind != ScalarNode {
		// The original matches the regexp against node.value, which is a list
		// for a collection node.
		raise(typeError("expected string or bytes-like object, got '%s'", nodeValueTypeName(node)))
	}
	match := timestampRegexp.FindStringSubmatch(node.Value)
	if match == nil {
		raise(&PyError{Class: "AttributeError",
			Msg: "'NoneType' object has no attribute 'groupdict'"})
	}
	group := func(name string) string {
		return match[timestampRegexp.SubexpIndex(name)]
	}
	year := atoi(group("year"))
	month := atoi(group("month"))
	day := atoi(group("day"))
	if group("hour") == "" {
		return newDate(year, month, day), nil
	}
	hour := atoi(group("hour"))
	minute := atoi(group("minute"))
	second := atoi(group("second"))
	fraction := 0
	var tzinfo *Timezone
	if digits := group("fraction"); digits != "" {
		if len(digits) > 6 {
			digits = digits[:6]
		}
		for len(digits) < 6 {
			digits += "0"
		}
		fraction = atoi(digits)
	}
	if sign := group("tz_sign"); sign != "" {
		tzHour := atoi(group("tz_hour"))
		tzMinute := 0
		if group("tz_minute") != "" {
			tzMinute = atoi(group("tz_minute"))
		}
		delta := int64(tzHour)*3600000000 + int64(tzMinute)*60000000
		if sign == "-" {
			delta = -delta
		}
		tzinfo = newTimezone(delta)
	} else if group("tz") != "" {
		tzinfo = &Timezone{}
	}
	return newDateTime(year, month, day, hour, minute, second, fraction, tzinfo), nil
}

// nodeValueTypeName is type(node.value).__name__ for the message Python's re
// raises for a collection node.
func nodeValueTypeName(node *Node) string {
	if node.Kind == ScalarNode {
		return "str"
	}
	return "list"
}

func atoi(text string) int {
	value := 0
	for _, ch := range text {
		value = value*10 + int(ch-'0')
	}
	return value
}

// newDate is datetime.date(year, month, day).
func newDate(year, month, day int) *Date {
	checkDateArgs(year, month, day)
	return &Date{Year: year, Month: month, Day: day}
}

// newDateTime is datetime.datetime(...).
func newDateTime(year, month, day, hour, minute, second, microsecond int, tz *Timezone) *DateTime {
	checkDateArgs(year, month, day)
	checkTimeArgs(hour, minute, second, microsecond)
	return &DateTime{Year: year, Month: month, Day: day, Hour: hour, Minute: minute,
		Second: second, Microsecond: microsecond, TZ: tz}
}

func checkDateArgs(year, month, day int) {
	if year < 1 || year > 9999 {
		raise(valueError("year %d is out of range", year))
	}
	if month < 1 || month > 12 {
		raise(valueError("month must be in 1..12"))
	}
	if day < 1 || day > daysInMonth(year, month) {
		raise(valueError("day is out of range for month"))
	}
}

func checkTimeArgs(hour, minute, second, microsecond int) {
	switch {
	case hour < 0 || hour > 23:
		raise(valueError("hour must be in 0..23"))
	case minute < 0 || minute > 59:
		raise(valueError("minute must be in 0..59"))
	case second < 0 || second > 59:
		raise(valueError("second must be in 0..59"))
	case microsecond < 0 || microsecond > 999999:
		raise(valueError("microsecond must be in 0..999999"))
	}
}

// newTimezone is datetime.timezone(offset).
func newTimezone(micros int64) *Timezone {
	if micros <= -86400000000 || micros >= 86400000000 {
		raise(valueError("offset must be a timedelta strictly between -timedelta(hours=24) and timedelta(hours=24), not %s.",
			reprTimedelta(micros)))
	}
	return &Timezone{OffsetMicroseconds: micros}
}

func constructYAMLOmap(c *constructor, node *Node) (any, *generator) {
	omap := &List{}
	return omap, &generator{rest: func() {
		if node.Kind != SequenceNode {
			constructorError(str("while constructing an ordered map"), node.StartMark,
				"expected a sequence, but found "+node.idText(), node.StartMark)
		}
		for _, subnode := range node.Items {
			if subnode.Kind != MappingNode {
				constructorError(str("while constructing an ordered map"), node.StartMark,
					"expected a mapping of length 1, but found "+subnode.idText(),
					subnode.StartMark)
			}
			if len(subnode.Pairs) != 1 {
				constructorError(str("while constructing an ordered map"), node.StartMark,
					fmt.Sprintf("expected a single mapping item, but found %d items",
						len(subnode.Pairs)), subnode.StartMark)
			}
			key := c.constructObject(subnode.Pairs[0][0], false)
			value := c.constructObject(subnode.Pairs[0][1], false)
			omap.Items = append(omap.Items, &Tuple{Items: []any{key, value}})
		}
	}}
}

func constructYAMLPairs(c *constructor, node *Node) (any, *generator) {
	pairs := &List{}
	return pairs, &generator{rest: func() {
		if node.Kind != SequenceNode {
			constructorError(str("while constructing pairs"), node.StartMark,
				"expected a sequence, but found "+node.idText(), node.StartMark)
		}
		for _, subnode := range node.Items {
			if subnode.Kind != MappingNode {
				constructorError(str("while constructing pairs"), node.StartMark,
					"expected a mapping of length 1, but found "+subnode.idText(),
					subnode.StartMark)
			}
			if len(subnode.Pairs) != 1 {
				constructorError(str("while constructing pairs"), node.StartMark,
					fmt.Sprintf("expected a single mapping item, but found %d items",
						len(subnode.Pairs)), subnode.StartMark)
			}
			key := c.constructObject(subnode.Pairs[0][0], false)
			value := c.constructObject(subnode.Pairs[0][1], false)
			pairs.Items = append(pairs.Items, &Tuple{Items: []any{key, value}})
		}
	}}
}

func constructYAMLSet(c *constructor, node *Node) (any, *generator) {
	data := NewSet()
	return data, &generator{rest: func() {
		value := c.constructMapping(node, false)
		for _, key := range value.Keys() {
			if err := data.Add(key); err != nil {
				raise(err)
			}
		}
	}}
}

func constructYAMLStr(c *constructor, node *Node) (any, *generator) {
	return c.constructScalar(node), nil
}

func constructYAMLSeq(c *constructor, node *Node) (any, *generator) {
	data := &List{}
	return data, &generator{rest: func() {
		data.Items = append(data.Items, c.constructSequence(node, false).Items...)
	}}
}

func constructYAMLMap(c *constructor, node *Node) (any, *generator) {
	data := NewDict()
	return data, &generator{rest: func() {
		value := c.constructMapping(node, false)
		for i, key := range value.Keys() {
			data.setItem(key, value.Values()[i])
		}
	}}
}

func constructUndefined(c *constructor, node *Node) (any, *generator) {
	constructorError(nil, nil,
		"could not determine a constructor for the tag "+reprStr(node.Tag), node.StartMark)
	return nil, nil
}

// The constructors FullConstructor adds.

func constructPythonComplex(c *constructor, node *Node) (any, *generator) {
	return pyComplex(c.constructScalar(node)), nil
}

func constructPythonTuple(c *constructor, node *Node) (any, *generator) {
	return &Tuple{Items: c.constructSequence(node, false).Items}, nil
}

func constructPythonBytes(c *constructor, node *Node) (any, *generator) {
	return c.constructBinary(node), nil
}

// safeConstructors is SafeConstructor.yaml_constructors, and fullConstructors is
// FullConstructor.yaml_constructors: the safe ones and the python/ tags in
// scope. They are filled in by init because the constructors reach back into
// them through construct_object.
var (
	safeConstructors = map[string]nodeConstructor{}
	fullConstructors = map[string]nodeConstructor{}
)

func init() {
	safe := map[string]nodeConstructor{
		"tag:yaml.org,2002:null":      constructYAMLNull,
		"tag:yaml.org,2002:bool":      constructYAMLBool,
		"tag:yaml.org,2002:int":       constructYAMLInt,
		"tag:yaml.org,2002:float":     constructYAMLFloat,
		"tag:yaml.org,2002:binary":    constructYAMLBinary,
		"tag:yaml.org,2002:timestamp": constructYAMLTimestamp,
		"tag:yaml.org,2002:omap":      constructYAMLOmap,
		"tag:yaml.org,2002:pairs":     constructYAMLPairs,
		"tag:yaml.org,2002:set":       constructYAMLSet,
		"tag:yaml.org,2002:str":       constructYAMLStr,
		"tag:yaml.org,2002:seq":       constructYAMLSeq,
		"tag:yaml.org,2002:map":       constructYAMLMap,
	}
	for tag, construct := range safe {
		safeConstructors[tag] = construct
		fullConstructors[tag] = construct
	}
	table := fullConstructors
	table["tag:yaml.org,2002:python/none"] = constructYAMLNull
	table["tag:yaml.org,2002:python/bool"] = constructYAMLBool
	table["tag:yaml.org,2002:python/str"] = constructYAMLStr
	table["tag:yaml.org,2002:python/unicode"] = constructYAMLStr
	table["tag:yaml.org,2002:python/bytes"] = constructPythonBytes
	table["tag:yaml.org,2002:python/int"] = constructYAMLInt
	table["tag:yaml.org,2002:python/long"] = constructYAMLInt
	table["tag:yaml.org,2002:python/float"] = constructYAMLFloat
	table["tag:yaml.org,2002:python/complex"] = constructPythonComplex
	table["tag:yaml.org,2002:python/list"] = constructYAMLSeq
	table["tag:yaml.org,2002:python/tuple"] = constructPythonTuple
	table["tag:yaml.org,2002:python/dict"] = constructYAMLMap
}
