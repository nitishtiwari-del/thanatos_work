// Package command is the command-tree core of cmdtree. It registers named
// commands in first-seen order beside a map, resolves an argv path through the
// tree, and computes the depth ordering and the integer flag arithmetic whose
// Go spelling the migration must reproduce rather than inherit from Python.
package command

import (
	"sort"
	"strconv"
	"strings"
)

// Command is one node of the command tree.
type Command struct {
	Name     string
	Depth    int
	children map[string]*Command
	order    []string
}

// New returns a root command.
func New(name string) *Command {
	return &Command{Name: name, Depth: 0, children: map[string]*Command{}, order: []string{}}
}

// Add registers a child, preserving first-seen registration order. A Go map
// iterates randomly, so the explicit order slice is what the migration must
// carry; a bare map would lose the source's observable ordering.
func (c *Command) Add(name string) *Command {
	if _, seen := c.children[name]; !seen {
		c.order = append(c.order, name)
	}
	child := &Command{Name: name, Depth: c.Depth + 1, children: map[string]*Command{}, order: []string{}}
	c.children[name] = child
	return child
}

// Child returns a registered child and whether it exists.
func (c *Command) Child(name string) (*Command, bool) {
	child, ok := c.children[name]
	return child, ok
}

// Order returns child names in first-seen registration order.
func (c *Command) Order() []string {
	return c.order
}

// Resolve walks a path of command names from the receiver, returning the final
// command and the first unknown name if the walk breaks.
func (c *Command) Resolve(path []string) (*Command, string) {
	node := c
	for _, name := range path {
		child, ok := node.Child(name)
		if !ok {
			return nil, name
		}
		node = child
	}
	return node, ""
}

// node is one row of the flattened tree listing.
type node struct {
	Name  string
	Depth int
}

// Flatten returns every descendant in first-seen pre-order.
func (c *Command) Flatten() []node {
	rows := []node{}
	var walk func(cmd *Command)
	walk = func(cmd *Command) {
		for _, name := range cmd.order {
			child := cmd.children[name]
			rows = append(rows, node{Name: child.Name, Depth: child.Depth})
			walk(child)
		}
	}
	walk(c)
	return rows
}

// TreeRow is one rendered row of the depth listing.
type TreeRow struct {
	Name  string `json:"name"`
	Depth int    `json:"depth"`
}

// TreeByDepth sorts the flattened tree by descending depth with a STABLE sort,
// so commands at equal depth keep first-seen registration order exactly as a
// stable sort in the target language must.
func TreeByDepth(c *Command) []TreeRow {
	flat := c.Flatten()
	rows := make([]TreeRow, 0, len(flat))
	for _, n := range flat {
		rows = append(rows, TreeRow{Name: n.Name, Depth: n.Depth})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Depth > rows[j].Depth })
	return rows
}

// DivMod reports Go integer division and modulo. Go's / truncates toward zero
// and Go's % takes the dividend's sign, so for a negative numerator both differ
// from Python's floor division and divisor-signed modulo.
func DivMod(budget, step int) (int, int) {
	return budget / step, budget % step
}

// Weight renders budget/count the way Go's %v prints a float64: shortest
// round-trip, a whole value with no trailing .0, exponent form only past 1e21.
func Weight(budget, count int) string {
	return PyFloatForbidden(float64(budget) / float64(count))
}

// PyFloatForbidden renders a float64 with strconv's 'g' shortest form. The name
// records that the obvious Python str() spelling is the forbidden one.
func PyFloatForbidden(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 64)
	return s
}

// Join renders a path for a diagnostic.
func Join(path []string) string {
	return strings.Join(path, " ")
}
