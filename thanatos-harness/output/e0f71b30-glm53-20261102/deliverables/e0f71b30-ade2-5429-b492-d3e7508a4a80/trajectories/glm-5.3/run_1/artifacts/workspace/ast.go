package jsonata

import (
	"strings"
)

// Node is a node of the JSONata syntax tree. The reference implementation
// represents nodes as plain JavaScript objects, and both the tree printed by
// ast() and the error objects collected in recovery mode reproduce the order
// in which properties were added, so properties are kept in insertion order
// here. The symbol identity (id) and binding power (lbp) that the parser
// attaches to nodes are not properties and so are not printed, and neither is
// the parsed form of a signature node.
type Node struct {
	id    string
	lbp   int
	sig   *Signature
	props []nodeProp
}

type nodeProp struct {
	key string
	val nodeVal
}

// nodeValKind identifies the shape of a property value.
type nodeValKind uint8

const (
	nvUndefined nodeValKind = iota
	nvValue                 // a JSONata scalar or regex value
	nvNode                  // a child node
	nvArray                 // an array of values, nodes or nested arrays
)

// nodeVal is the value of a node property. Scalars are held as JSONata
// values, child nodes as nodes, and sequences of things (steps, arguments,
// name/value pairs) as arrays.
type nodeVal struct {
	kind nodeValKind
	val  Value
	node *Node
	arr  []nodeVal
}

// nvVal wraps a scalar value.
func nvVal(v Value) nodeVal { return nodeVal{kind: nvValue, val: v} }

// nvStr wraps a string value.
func nvStr(s string) nodeVal { return nvVal(Str(s)) }

// nvNum wraps a number value.
func nvNum(f float64) nodeVal { return nvVal(Num(f)) }

// nvBool wraps a boolean value.
func nvBool(b bool) nodeVal { return nvVal(Bool(b)) }

// nvNodeVal wraps a child node.
func nvNodeVal(n *Node) nodeVal {
	if n == nil {
		return nodeVal{kind: nvUndefined}
	}
	return nodeVal{kind: nvNode, node: n}
}

// nvNodes wraps an array of child nodes.
func nvNodes(nodes []*Node) nodeVal {
	arr := make([]nodeVal, len(nodes))
	for i, n := range nodes {
		arr[i] = nvNodeVal(n)
	}
	return nodeVal{kind: nvArray, arr: arr}
}

// nvArrayVal wraps a raw array of node values.
func nvArrayVal(arr []nodeVal) nodeVal { return nodeVal{kind: nvArray, arr: arr} }

// IsUndefined reports whether the value is absent.
func (v nodeVal) IsUndefined() bool { return v.kind == nvUndefined }

// Value returns the scalar value, or the undefined value.
func (v nodeVal) Value() Value {
	if v.kind != nvValue {
		return Undefined()
	}
	return v.val
}

// Str returns the string value of a property.
func (v nodeVal) Str() string {
	if v.kind != nvValue || v.val.Kind != KindString {
		return ""
	}
	return v.val.S
}

// Num returns the numeric value of a property.
func (v nodeVal) Num() float64 {
	if v.kind != nvValue || v.val.Kind != KindNumber {
		return 0
	}
	return v.val.N
}

// Int returns the integer value of a property, or -1 when it is absent.
func (v nodeVal) Int() int {
	if v.kind != nvValue || v.val.Kind != KindNumber {
		return -1
	}
	return int(v.val.N)
}

// Bool reports whether a property holds the value true.
func (v nodeVal) Bool() bool {
	return v.kind == nvValue && v.val.Kind == KindBool && v.val.B
}

// Node returns the child node of a property, or nil.
func (v nodeVal) Node() *Node {
	if v.kind != nvNode {
		return nil
	}
	return v.node
}

// Nodes returns the child nodes of an array property.
func (v nodeVal) Nodes() []*Node {
	if v.kind != nvArray {
		return nil
	}
	nodes := make([]*Node, 0, len(v.arr))
	for _, item := range v.arr {
		if item.kind == nvNode {
			nodes = append(nodes, item.node)
		}
	}
	return nodes
}

// Array returns the raw array of a property.
func (v nodeVal) Array() []nodeVal {
	if v.kind != nvArray {
		return nil
	}
	return v.arr
}

// Get returns the value of a property, or the undefined value when the node
// does not have it.
func (n *Node) Get(key string) nodeVal {
	if n == nil {
		return nodeVal{kind: nvUndefined}
	}
	for i := range n.props {
		if n.props[i].key == key {
			return n.props[i].val
		}
	}
	return nodeVal{kind: nvUndefined}
}

// Has reports whether the node has the property, even if it is undefined.
func (n *Node) Has(key string) bool {
	if n == nil {
		return false
	}
	for i := range n.props {
		if n.props[i].key == key {
			return true
		}
	}
	return false
}

// Set adds a property, or replaces one that is already present in place.
func (n *Node) Set(key string, v nodeVal) {
	for i := range n.props {
		if n.props[i].key == key {
			n.props[i].val = v
			return
		}
	}
	n.props = append(n.props, nodeProp{key: key, val: v})
}

// Delete removes a property, if present.
func (n *Node) Delete(key string) {
	for i := range n.props {
		if n.props[i].key == key {
			n.props = append(n.props[:i], n.props[i+1:]...)
			return
		}
	}
}

// Keys returns the property names in insertion order.
func (n *Node) Keys() []string {
	keys := make([]string, len(n.props))
	for i := range n.props {
		keys[i] = n.props[i].key
	}
	return keys
}

// Type returns the node's type property.
func (n *Node) Type() string { return n.Get("type").Str() }

// Str returns a string property.
func (n *Node) Str(key string) string { return n.Get(key).Str() }

// Num returns a number property, or 0.
func (n *Node) Num(key string) float64 { return n.Get(key).Num() }

// Int returns an integer property, or -1 when absent.
func (n *Node) Int(key string) int { return n.Get(key).Int() }

// Bool reports whether a property holds true.
func (n *Node) Bool(key string) bool { return n.Get(key).Bool() }

// Child returns a child node property, or nil.
func (n *Node) Child(key string) *Node { return n.Get(key).Node() }

// Children returns the child nodes of an array property.
func (n *Node) Children(key string) []*Node { return n.Get(key).Nodes() }

// Pairs returns the name/value pairs of an object constructor's pairs
// property: each pair is an array holding the key and the value expression.
func (n *Node) Pairs(key string) [][2]*Node {
	arr := n.Get(key).Array()
	if arr == nil {
		return nil
	}
	pairs := make([][2]*Node, 0, len(arr))
	for _, pair := range arr {
		items := pair.Array()
		if len(items) < 2 {
			continue
		}
		pairs = append(pairs, [2]*Node{items[0].Node(), items[1].Node()})
	}
	return pairs
}

// Value returns the node's value property as a JSONata value.
func (n *Node) Value() Value { return n.Get("value").Value() }

// Position returns the node's position property, or -1 when absent.
func (n *Node) Position() int { return n.Get("position").Int() }

// SetStr sets a string property.
func (n *Node) SetStr(key, s string) { n.Set(key, nvStr(s)) }

// SetNum sets a number property.
func (n *Node) SetNum(key string, f float64) { n.Set(key, nvNum(f)) }

// SetBool sets a boolean property.
func (n *Node) SetBool(key string, b bool) { n.Set(key, nvBool(b)) }

// SetNode sets a child node property.
func (n *Node) SetNode(key string, child *Node) { n.Set(key, nvNodeVal(child)) }

// SetNodes sets an array of child nodes as a property.
func (n *Node) SetNodes(key string, children []*Node) { n.Set(key, nvNodes(children)) }

// SetValue sets the node's value property.
func (n *Node) SetValue(v Value) { n.Set("value", nvVal(v)) }

// SetPosition sets the node's position property.
func (n *Node) SetPosition(pos int) { n.Set("position", nvNum(float64(pos))) }

// NewNode builds a node with the given type, value and position, in the
// order that the reference implementation uses.
func NewNode(typ string, value Value, position int) *Node {
	n := &Node{}
	n.SetValue(value)
	n.SetStr("type", typ)
	n.SetPosition(position)
	return n
}

// nodeToObject converts a syntax tree into a JSONata value so that it can be
// serialised with the same rules that JSON.stringify applies.
func nodeToObject(n *Node) Value {
	o := NewObject()
	for i := range n.props {
		o.Set(n.props[i].key, nodeValToValue(n.props[i].val))
	}
	return Obj(o)
}

// nodeValToValue converts one property value.
func nodeValToValue(v nodeVal) Value {
	switch v.kind {
	case nvValue:
		if v.val.Kind == KindRegex {
			// the syntax tree holds a regular expression where the reference
			// implementation holds a RegExp object, which serialises as an
			// empty object
			return Obj(NewObject())
		}
		return v.val
	case nvNode:
		return nodeToObject(v.node)
	case nvArray:
		items := make([]Value, 0, len(v.arr))
		for _, item := range v.arr {
			items = append(items, nodeValToValue(item))
		}
		return Arr(&Array{Items: items})
	}
	return Undefined()
}

// valueToNode converts a JSONata value back into a syntax tree node, as
// JSON.parse does when the reference implementation clones a subtree.
func valueToNode(v Value) *Node {
	switch v.Kind {
	case KindObject:
		n := &Node{}
		for _, k := range v.O.Keys() {
			n.Set(k, valueToNodeVal(v.O.Get(k)))
		}
		return n
	case KindArray:
		n := &Node{}
		for i, item := range v.A.Items {
			n.Set(itoa(i), valueToNodeVal(item))
		}
		return n
	}
	return &Node{}
}

// valueToNodeVal converts a JSONata value into a property value.
func valueToNodeVal(v Value) nodeVal {
	switch v.Kind {
	case KindObject:
		return nvNodeVal(valueToNode(v))
	case KindArray:
		arr := make([]nodeVal, 0, len(v.A.Items))
		for _, item := range v.A.Items {
			arr = append(arr, valueToNodeVal(item))
		}
		return nvArrayVal(arr)
	case KindUndefined:
		return nodeVal{kind: nvUndefined}
	default:
		return nvVal(v)
	}
}

// cloneNode makes a deep copy of a node the way the reference implementation
// does for the coalescing and default operators: by serialising it as JSON
// and parsing the result back.
func cloneNode(n *Node) *Node {
	v := nodeToObject(n)
	s, ok, err := jsonStringify(v, plainStringify, 0)
	if err != nil || !ok {
		return &Node{}
	}
	parsed, ok := jsonParse(s)
	if !ok {
		return &Node{}
	}
	return valueToNode(parsed)
}

// nodeToJSONString serialises a node for the command line output.

// errorNodeToValue converts an error object collected by the parser into a
// value for printing.

// newNodeFromObject builds a node from the properties of a value object.

// stringifyNodeProps renders the property names of a node, for diagnostics.
func stringifyNodeProps(n *Node) string {
	return strings.Join(n.Keys(), ",")
}
