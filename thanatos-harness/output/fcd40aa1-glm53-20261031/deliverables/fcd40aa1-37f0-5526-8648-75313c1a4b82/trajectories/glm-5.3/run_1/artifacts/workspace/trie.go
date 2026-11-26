package sanitizer

import (
	"sort"
	"strings"
)

// A trie used to separate punctuation tokens in a run of non-whitespace
// characters by preferring the longest punctuation string possible in a
// greedy left-to-right scan.
type trie[T any] struct {
	childMap []rune
	children []*trie[T]
	terminal bool
	value    T
	hasValue bool
}

// newTrie builds a trie of the given non-empty set of elements.
func newTrie[T any](elements map[string]T) *trie[T] {
	keys := make([]string, 0, len(elements))
	for k := range elements {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	entries := make([]entry[T], 0, len(keys))
	for _, k := range keys {
		entries = append(entries, entry[T]{k, elements[k]})
	}
	return subTrie(entries, 0, 0, len(entries))
}

// entry is one key and the value the trie holds for it.
type entry[T any] struct {
	key   string
	value T
}

// subTrie builds the trie for the entries in [start, end) that share the first
// depth characters of their keys.
func subTrie[T any](elements []entry[T], depth, start, end int) *trie[T] {
	var t trie[T]
	pos := start
	t.terminal = depth == len(elements[pos].key)
	if t.terminal {
		t.value = elements[pos].value
		t.hasValue = true
		if pos+1 == end { // base case
			return &t
		}
		pos++
	}
	childCount := 0
	{
		last := rune(-1)
		for i := pos; i < end; i++ {
			ch := charAt(elements[i].key, depth)
			if ch != last {
				childCount++
				last = ch
			}
		}
	}
	t.childMap = make([]rune, childCount)
	t.children = make([]*trie[T], childCount)
	childStart := pos
	childIndex := 0
	lastCh := charAt(elements[pos].key, depth)
	for i := pos + 1; i < end; i++ {
		ch := charAt(elements[i].key, depth)
		if ch != lastCh {
			t.childMap[childIndex] = lastCh
			t.children[childIndex] = subTrie(elements, depth+1, childStart, i)
			childIndex++
			childStart = i
			lastCh = ch
		}
	}
	t.childMap[childIndex] = lastCh
	t.children[childIndex] = subTrie(elements, depth+1, childStart, end)
	return &t
}

// isTerminal reports whether this node corresponds to a complete key.
func (t *trie[T]) isTerminal() bool {
	return t.terminal
}

// getValue returns the value at a terminal node.
func (t *trie[T]) getValue() T {
	return t.value
}

// hasValueOK reports whether the node holds a value, mirroring the original's
// nullable getValue on non-terminals.
func (t *trie[T]) hasValueOK() bool {
	return t.hasValue
}

// lookupChar returns the child for the given character, or nil if the trie has
// none.
func (t *trie[T]) lookupChar(ch rune) *trie[T] {
	i := sort.Search(len(t.childMap), func(i int) bool { return t.childMap[i] >= ch })
	if i < len(t.childMap) && t.childMap[i] == ch {
		return t.children[i]
	}
	return nil
}

// lookup returns the descendant of this trie for this trie's key with s
// appended, or nil if the trie has none.
func (t *trie[T]) lookup(s string) *trie[T] {
	cur := t
	for _, ch := range s {
		cur = cur.lookupChar(ch)
		if cur == nil {
			break
		}
	}
	return cur
}

// contains reports whether the trie has a child for the given character.
func (t *trie[T]) contains(ch rune) bool {
	i := sort.Search(len(t.childMap), func(i int) bool { return t.childMap[i] >= ch })
	return i < len(t.childMap) && t.childMap[i] == ch
}

// appendKeys appends every key s such that this.lookup(s).isTerminal() to
// strings, in lexical order.
func (t *trie[T]) appendKeys(strings *[]string) {
	t.appendKeysRec("", strings)
}

func (t *trie[T]) appendKeysRec(prefix string, strings *[]string) {
	if t.terminal {
		*strings = append(*strings, prefix)
	}
	for i := range t.childMap {
		t.children[i].appendKeysRec(prefix+string(t.childMap[i]), strings)
	}
}

// String renders the trie's shape, one child per line.
func (t *trie[T]) String() string {
	var sb strings.Builder
	t.writeString(0, &sb)
	return sb.String()
}

func (t *trie[T]) writeString(depth int, sb *strings.Builder) {
	if t.terminal {
		sb.WriteString("terminal")
	} else {
		sb.WriteString("nonterminal")
	}
	childDepth := depth + 1
	for i := range t.childMap {
		sb.WriteByte('\n')
		for d := 0; d < childDepth; d++ {
			sb.WriteByte('\t')
		}
		sb.WriteByte('\'')
		sb.WriteRune(t.childMap[i])
		sb.WriteString("' ")
		t.children[i].writeString(childDepth, sb)
	}
}
