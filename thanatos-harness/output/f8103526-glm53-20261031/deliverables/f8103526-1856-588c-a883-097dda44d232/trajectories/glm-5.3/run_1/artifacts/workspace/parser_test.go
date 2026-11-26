package nunjucks

import (
	"testing"
)

// astNode is a literal description of an expected AST node: its type name and
// the values of its fields, which are either astNode, slices of astNode for
// node lists, or literal values.
type astNode struct {
	typ string
	// list marks the node as a list of children.
	list []astNode
	// value is the literal for a Literal or Symbol node.
	value Value
	// opType is the operator type of a CompareOperand.
	opType string
	// fields holds the named fields of non-list nodes, in declaration order.
	fields []astField
}

// astField is one expected field of a node.
type astField struct {
	name string
	val  interface{}
}

// literal builds a literal expectation.
func astLiteral(v Value) astNode { return astNode{typ: "Literal", value: v} }

// symbol builds a symbol expectation.
func astSymbol(name string) astNode { return astNode{typ: "Symbol", value: Str(name)} }

// data builds template data.
func astData(s string) astNode { return astNode{typ: "TemplateData", value: Str(s)} }

// output builds an output node from its children.
func astOutput(children ...astNode) astNode {
	return astNode{typ: "Output", list: children}
}

// astEqual reports whether the parsed node matches the expectation.
func astEqual(t *testing.T, n Node, want astNode, path string) {
	t.Helper()
	if n == nil {
		t.Errorf("%s: got nil node, want %s", path, want.typ)
		return
	}
	if n.typename() != want.typ {
		t.Errorf("%s: got %s, want %s", path, n.typename(), want.typ)
		return
	}
	if want.list != nil || isListNode(n) {
		children := nodeChildren(n)
		if len(children) != len(want.list) {
			t.Errorf("%s: got %d children, want %d", path, len(children), len(want.list))
			return
		}
		for i, child := range want.list {
			astEqual(t, children[i], child, path+"/"+child.typ)
		}
		return
	}
	for _, f := range want.fields {
		got := fieldOf(n, f.name)
		wantVal, ok := f.val.(astNode)
		if ok {
			if got == nil {
				t.Errorf("%s.%s: got nil, want %s", path, f.name, wantVal.typ)
				continue
			}
			astEqual(t, got, wantVal, path+"."+f.name)
			continue
		}
		switch g := got.(type) {
		case *Symbol:
			if string(g.Value) != toString(valueFrom(f.val)) {
				t.Errorf("%s.%s: got %q, want %v", path, f.name, g.Value, f.val)
			}
		case *Literal:
			if !looseEqual(g.Value, valueFrom(f.val)) {
				t.Errorf("%s.%s: got %v, want %v", path, f.name, g.Value, f.val)
			}
		case *TemplateData:
			if g.Value != toString(valueFrom(f.val)) {
				t.Errorf("%s.%s: got %q, want %v", path, f.name, g.Value, f.val)
			}
		case *CompareOperand:
			expected, ok := f.val.(*astNode)
			if ok && expected != nil {
				if expected.opType != "" && g.Type != expected.opType {
					t.Errorf("%s.%s: got operator %s, want %s", path, f.name, g.Type, expected.opType)
				}
			}
		default:
			if s, ok := f.val.(string); ok {
				if g := toString(valueFrom(got)); g != s {
					t.Errorf("%s.%s: got %q, want %q", path, f.name, g, s)
				}
			}
		}
	}
}

// isListNode reports whether the node is one of the node list types.
func isListNode(n Node) bool {
	switch n.(type) {
	case *NodeList, *Root, *Group, *ArrayNode, *Dict, *KeywordArgs, *Output:
		return true
	}
	return false
}

// fieldOf reads one field of a node for the comparison.
func fieldOf(n Node, name string) Node {
	switch t := n.(type) {
	case *If:
		switch name {
		case "cond":
			return t.Cond
		case "body":
			return t.Body
		case "else":
			return t.Else
		}
	case *For:
		switch name {
		case "name":
			return t.Name
		case "arr":
			return t.Arr
		case "body":
			return t.Body
		case "else":
			return t.Else
		}
	case *Compare:
		switch name {
		case "expr":
			return t.Expr
		case "ops":
			return t.Ops[0]
		}
	case *CompareOperand:
		return t.Expr
	case *BinOp:
		switch name {
		case "left":
			return t.Left
		case "right":
			return t.Right
		}
	case *UnaryOp:
		return t.Target
	case *LookupVal:
		switch name {
		case "target":
			return t.Target
		case "val":
			return t.Val
		}
	case *Macro:
		switch name {
		case "name":
			return t.Name
		case "args":
			return t.Args
		case "body":
			return t.Body
		}
	case *Pair:
		switch name {
		case "key":
			return t.Key
		case "value":
			return t.Value
		}
	case *Block:
		switch name {
		case "name":
			return t.Name
		case "body":
			return t.Body
		}
	case *Import:
		switch name {
		case "template":
			return t.Template
		case "target":
			return t.Target
		}
	case *Include:
		return t.Template
	case *Extends:
		return t.Template
	}
	return nil
}

// parseAst parses a template for the AST tests.
func parseAst(t *testing.T, src string) *Root {
	t.Helper()
	root, err := parse(src, &Options{})
	if err != nil {
		t.Fatalf("parse %q: %s", src, err.Error())
	}
	return root
}

func TestParserParsesBasicTypes(t *testing.T) {
	cases := []struct {
		src  string
		want astNode
	}{
		{"{{ 1 }}", astNode{typ: "Root", list: []astNode{astOutput(astLiteral(Num(1)))}}},
		{"{{ 4.567 }}", astNode{typ: "Root", list: []astNode{astOutput(astLiteral(Num(4.567)))}}},
		{"{{ \"foo\" }}", astNode{typ: "Root", list: []astNode{astOutput(astLiteral(Str("foo")))}}},
		{"{{ 'foo' }}", astNode{typ: "Root", list: []astNode{astOutput(astLiteral(Str("foo")))}}},
		{"{{ true }}", astNode{typ: "Root", list: []astNode{astOutput(astLiteral(Bool(true)))}}},
		{"{{ false }}", astNode{typ: "Root", list: []astNode{astOutput(astLiteral(Bool(false)))}}},
		{"{{ none }}", astNode{typ: "Root", list: []astNode{astOutput(astLiteral(Null{}))}}},
		{"{{ foo }}", astNode{typ: "Root", list: []astNode{astOutput(astSymbol("foo"))}}},
	}
	for _, tc := range cases {
		root := parseAst(t, tc.src)
		astEqual(t, root, tc.want, "root")
	}
}

func TestParserParsesAggregateTypes(t *testing.T) {
	root := parseAst(t, "{{ [1,2,3] }}")
	out := root.Children[0].(*Output)
	arr := out.Children[0].(*ArrayNode)
	if len(arr.Children) != 3 {
		t.Fatalf("got %d children, want 3", len(arr.Children))
	}
	for i, want := range []float64{1, 2, 3} {
		lit, ok := arr.Children[i].(*Literal)
		if !ok {
			t.Fatalf("child %d is %s, want Literal", i, arr.Children[i].typename())
		}
		if n, ok := lit.Value.(Num); !ok || float64(n) != want {
			t.Errorf("child %d = %v, want %v", i, lit.Value, want)
		}
	}

	root = parseAst(t, "{{ (1,2,3) }}")
	out = root.Children[0].(*Output)
	grp := out.Children[0].(*Group)
	if len(grp.Children) != 3 {
		t.Errorf("got %d children in the group, want 3", len(grp.Children))
	}

	root = parseAst(t, "{{ {foo: 1, 'two': 2} }}")
	out = root.Children[0].(*Output)
	dict := out.Children[0].(*Dict)
	if len(dict.Children) != 2 {
		t.Fatalf("got %d pairs, want 2", len(dict.Children))
	}
	first := dict.Children[0].(*Pair)
	if sym, ok := first.Key.(*Symbol); !ok || sym.Value != "foo" {
		t.Errorf("first key = %v, want symbol foo", first.Key)
	}
	second := dict.Children[1].(*Pair)
	if lit, ok := second.Key.(*Literal); !ok || toString(lit.Value) != "two" {
		t.Errorf("second key = %v, want literal two", second.Key)
	}
}

func TestParserParsesVariables(t *testing.T) {
	root := parseAst(t, "hello {{ foo }}, how are you")
	if len(root.Children) != 3 {
		t.Fatalf("got %d children, want 3", len(root.Children))
	}
	data := root.Children[0].(*Output).Children[0].(*TemplateData)
	if data.Value != "hello " {
		t.Errorf("first data = %q, want %q", data.Value, "hello ")
	}
	sym := root.Children[1].(*Output).Children[0].(*Symbol)
	if sym.Value != "foo" {
		t.Errorf("symbol = %q, want foo", sym.Value)
	}
	data = root.Children[2].(*Output).Children[0].(*TemplateData)
	if data.Value != ", how are you" {
		t.Errorf("last data = %q, want %q", data.Value, ", how are you")
	}
}

func TestParserParsesOperators(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"{{ x == y }}", "Compare"},
		{"{{ x or y }}", "Or"},
		{"{{ x in y }}", "In"},
		{"{{ x is callable }}", "Is"},
		{"{{ 2 ~ 3 }}", "Concat"},
		{"{{ 2 + 3 }}", "Add"},
		{"{{ 2 - 3 }}", "Sub"},
		{"{{ 2 * 3 }}", "Mul"},
		{"{{ 2 / 3 }}", "Div"},
		{"{{ 2 // 3 }}", "FloorDiv"},
		{"{{ 2 % 3 }}", "Mod"},
		{"{{ 2 ** 3 }}", "Pow"},
	}
	for _, tc := range cases {
		root := parseAst(t, tc.src)
		expr := root.Children[0].(*Output).Children[0]
		if expr.typename() != tc.want {
			t.Errorf("parse %q: got %s, want %s", tc.src, expr.typename(), tc.want)
		}
	}

	// Negated operators wrap the node in a Not.
	root := parseAst(t, "{{ x not in y }}")
	not := root.Children[0].(*Output).Children[0]
	if not.typename() != "Not" {
		t.Fatalf("got %s, want Not", not.typename())
	}
	inner := not.(*Not).Target
	if inner.typename() != "In" {
		t.Errorf("got %s, want In", inner.typename())
	}

	root = parseAst(t, "{{ x is not callable }}")
	not = root.Children[0].(*Output).Children[0]
	if not.typename() != "Not" {
		t.Fatalf("got %s, want Not", not.typename())
	}
	if inner := not.(*Not).Target; inner.typename() != "Is" {
		t.Errorf("got %s, want Is", inner.typename())
	}
}

func TestParserParsesBlocks(t *testing.T) {
	root := parseAst(t, "{% block foo %}bar{% endblock %}")
	if len(root.Children) != 1 {
		t.Fatalf("got %d children, want 1", len(root.Children))
	}
	block, ok := root.Children[0].(*Block)
	if !ok {
		t.Fatalf("got %s, want Block", root.Children[0].typename())
	}
	if sym, ok := block.Name.(*Symbol); !ok || sym.Value != "foo" {
		t.Errorf("block name = %v, want foo", block.Name)
	}
	if len(block.Body.Children) != 1 {
		t.Errorf("got %d children in the block body, want 1", len(block.Body.Children))
	}
}

func TestParserParsesMacros(t *testing.T) {
	root := parseAst(t, "{% macro foo(bar) %}body{% endmacro %}")
	macro, ok := root.Children[0].(*Macro)
	if !ok {
		t.Fatalf("got %s, want Macro", root.Children[0].typename())
	}
	if sym, ok := macro.Name.(*Symbol); !ok || sym.Value != "foo" {
		t.Errorf("macro name = %v, want foo", macro.Name)
	}
	if len(macro.Args.Children) != 1 {
		t.Fatalf("got %d args, want 1", len(macro.Args.Children))
	}
	if arg, ok := macro.Args.Children[0].(*Symbol); !ok || arg.Value != "bar" {
		t.Errorf("arg = %v, want bar", macro.Args.Children[0])
	}
}

func TestParserParsesIf(t *testing.T) {
	root := parseAst(t, "{% if foo %}bar{% endif %}")
	ifn, ok := root.Children[0].(*If)
	if !ok {
		t.Fatalf("got %s, want If", root.Children[0].typename())
	}
	if sym, ok := ifn.Cond.(*Symbol); !ok || sym.Value != "foo" {
		t.Errorf("condition = %v, want foo", ifn.Cond)
	}
	if len(ifn.Body.Children) != 1 {
		t.Errorf("got %d children in the body, want 1", len(ifn.Body.Children))
	}
	if ifn.Else != nil {
		t.Error("got an else branch, want none")
	}
}

func TestParserParsesFor(t *testing.T) {
	root := parseAst(t, "{% for i in x %}{{ i }}{% endfor %}")
	forNode, ok := root.Children[0].(*For)
	if !ok {
		t.Fatalf("got %s, want For", root.Children[0].typename())
	}
	if sym, ok := forNode.Name.(*Symbol); !ok || sym.Value != "i" {
		t.Errorf("loop name = %v, want i", forNode.Name)
	}
	if sym, ok := forNode.Arr.(*Symbol); !ok || sym.Value != "x" {
		t.Errorf("loop source = %v, want x", forNode.Arr)
	}
}

func TestParserParsesLookupVal(t *testing.T) {
	root := parseAst(t, "{{ foo.bar }}")
	lookup, ok := root.Children[0].(*Output).Children[0].(*LookupVal)
	if !ok {
		t.Fatalf("got %s, want LookupVal", root.Children[0].(*Output).Children[0].typename())
	}
	if sym, ok := lookup.Target.(*Symbol); !ok || sym.Value != "foo" {
		t.Errorf("target = %v, want foo", lookup.Target)
	}
	if lit, ok := lookup.Val.(*Literal); !ok || toString(lit.Value) != "bar" {
		t.Errorf("value = %v, want literal bar", lookup.Val)
	}
}
