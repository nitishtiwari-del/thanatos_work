// Package specdb implements the category-ordered specification database that
// both latexwalker.LatexContextDb and latex2text.LatexContextDb are built on.
// It mirrors macrospec.LatexContextDb of the original Python package, keeping
// the insertion order of Python's dictionaries.
package specdb

import (
	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pystr"
)

// ordered is a string-keyed map that remembers its insertion order, like a
// Python dict.
type ordered[T any] struct {
	keys []string
	m    map[string]T
}

func newOrdered[T any]() *ordered[T] {
	return &ordered[T]{m: map[string]T{}}
}

func (o *ordered[T]) set(key string, v T) {
	if _, ok := o.m[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.m[key] = v
}

func (o *ordered[T]) get(key string) (T, bool) {
	v, ok := o.m[key]
	return v, ok
}

func (o *ordered[T]) values() []T {
	out := make([]T, 0, len(o.keys))
	for _, k := range o.keys {
		out = append(out, o.m[k])
	}
	return out
}

type category[M, E, S any] struct {
	macros   *ordered[M]
	envs     *ordered[E]
	specials *ordered[S]
}

// DB is a database of macro, environment and "latex specials" specifications,
// organised in named categories that are searched in order.
type DB[M, E, S any] struct {
	keyM func(M) string
	keyE func(E) string
	keyS func(S) string

	categoryList []string
	d            map[string]*category[M, E, S]

	UnknownMacro    M
	UnknownEnv      E
	UnknownSpecials S
}

// New returns an empty database.  The three functions extract the lookup key
// of a macro, an environment and a specials specification respectively.
func New[M, E, S any](keyM func(M) string, keyE func(E) string, keyS func(S) string) *DB[M, E, S] {
	return &DB[M, E, S]{
		keyM: keyM,
		keyE: keyE,
		keyS: keyS,
		d:    map[string]*category[M, E, S]{},
	}
}

func valueErr(msg string) error {
	return &pylatexenc.BuiltinError{Class: "ValueError", Message: msg}
}

func typeErr(msg string) error {
	return &pylatexenc.BuiltinError{Class: "TypeError", Message: msg}
}

func indexOf(list []string, s string) int {
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
}

// AddCategory registers a new category of definitions.
func (db *DB[M, E, S]) AddCategory(name string, macros []M, envs []E, specials []S,
	at pylatexenc.Placement) error {

	if indexOf(db.categoryList, name) >= 0 {
		return valueErr("Category " + name + " is already registered in the context database")
	}

	n := 0
	if at.Prepend {
		n++
	}
	if at.InsertBefore != "" {
		n++
	}
	if at.InsertAfter != "" {
		n++
	}
	if n > 1 {
		return typeErr("add_context_category(): You may only specify one of " +
			"prepend=True, insert_before=... or insert_after=...")
	}

	switch {
	case at.Prepend:
		db.categoryList = insertAt(db.categoryList, 0, name)
	case at.InsertBefore != "":
		i := indexOf(db.categoryList, at.InsertBefore)
		if i < 0 {
			i = 0
		}
		db.categoryList = insertAt(db.categoryList, i, name)
	case at.InsertAfter != "":
		i := indexOf(db.categoryList, at.InsertAfter)
		if i < 0 {
			i = len(db.categoryList)
		} else {
			i++
		}
		db.categoryList = insertAt(db.categoryList, i, name)
	default:
		db.categoryList = append(db.categoryList, name)
	}

	c := &category[M, E, S]{
		macros:   newOrdered[M](),
		envs:     newOrdered[E](),
		specials: newOrdered[S](),
	}
	for _, m := range macros {
		c.macros.set(db.keyM(m), m)
	}
	for _, e := range envs {
		c.envs.set(db.keyE(e), e)
	}
	for _, s := range specials {
		c.specials.set(db.keyS(s), s)
	}
	db.d[name] = c
	return nil
}

func insertAt(list []string, i int, s string) []string {
	out := make([]string, 0, len(list)+1)
	out = append(out, list[:i]...)
	out = append(out, s)
	out = append(out, list[i:]...)
	return out
}

// Categories returns the category names in search order.
func (db *DB[M, E, S]) Categories() []string {
	out := make([]string, len(db.categoryList))
	copy(out, db.categoryList)
	return out
}

// GetMacro looks a macro specification up by name.
func (db *DB[M, E, S]) GetMacro(name string) M {
	for _, cat := range db.categoryList {
		if v, ok := db.d[cat].macros.get(name); ok {
			return v
		}
	}
	return db.UnknownMacro
}

// GetEnv looks an environment specification up by name.
func (db *DB[M, E, S]) GetEnv(name string) E {
	for _, cat := range db.categoryList {
		if v, ok := db.d[cat].envs.get(name); ok {
			return v
		}
	}
	return db.UnknownEnv
}

// GetSpecials looks a specials specification up by character sequence.
func (db *DB[M, E, S]) GetSpecials(chars string) S {
	for _, cat := range db.categoryList {
		if v, ok := db.d[cat].specials.get(chars); ok {
			return v
		}
	}
	return db.UnknownSpecials
}

// TestForSpecials returns the specials specification with the longest character
// sequence that occurs at position pos of s (counted in code points), or the
// zero value if there is none.
func (db *DB[M, E, S]) TestForSpecials(s []rune, pos int) S {
	var best S
	bestLen := 0
	for _, cat := range db.categoryList {
		o := db.d[cat].specials
		for _, chars := range o.keys {
			rs := []rune(chars)
			if len(rs) > bestLen && hasPrefixAt(s, pos, rs) {
				best = o.m[chars]
				bestLen = len(rs)
			}
		}
	}
	return best
}

func hasPrefixAt(s []rune, pos int, prefix []rune) bool {
	if pos < 0 || pos+len(prefix) > len(s) {
		return false
	}
	for i, r := range prefix {
		if s[pos+i] != r {
			return false
		}
	}
	return true
}

func (db *DB[M, E, S]) checkCategories(categories []string, label string) ([]string, error) {
	if categories == nil {
		return db.categoryList, nil
	}
	for _, c := range categories {
		if indexOf(db.categoryList, c) < 0 {
			return nil, valueErr("Invalid " + label + " spec db category: " + pystr.Repr(c) +
				" (Expected one of " + pystr.ReprStrList(db.categoryList) + ")")
		}
	}
	return categories, nil
}

// IterMacros returns the macro specifications of the given categories, in
// order.  A nil `categories` means every category.
func (db *DB[M, E, S]) IterMacros(categories []string) ([]M, error) {
	cats, err := db.checkCategories(categories, "latex macro")
	if err != nil {
		return nil, err
	}
	out := []M{}
	for _, c := range cats {
		out = append(out, db.d[c].macros.values()...)
	}
	return out, nil
}

// IterEnvs returns the environment specifications of the given categories.
func (db *DB[M, E, S]) IterEnvs(categories []string) ([]E, error) {
	cats, err := db.checkCategories(categories, "latex environment")
	if err != nil {
		return nil, err
	}
	out := []E{}
	for _, c := range cats {
		out = append(out, db.d[c].envs.values()...)
	}
	return out, nil
}

// IterSpecials returns the specials specifications of the given categories.
// The original reports an invalid category with the message it uses for
// environments; that wording is reproduced here.
func (db *DB[M, E, S]) IterSpecials(categories []string) ([]S, error) {
	cats, err := db.checkCategories(categories, "latex environment")
	if err != nil {
		return nil, err
	}
	out := []S{}
	for _, c := range cats {
		out = append(out, db.d[c].specials.values()...)
	}
	return out, nil
}

// Filter returns a new database that keeps only some categories and some kinds
// of definitions.
func (db *DB[M, E, S]) Filter(keepCategories, excludeCategories, keepWhich []string) *DB[M, E, S] {
	nc := New(db.keyM, db.keyE, db.keyS)
	nc.UnknownMacro = db.UnknownMacro
	nc.UnknownEnv = db.UnknownEnv
	nc.UnknownSpecials = db.UnknownSpecials

	keepMacros := len(keepWhich) == 0 || indexOf(keepWhich, "macros") >= 0
	keepEnvs := len(keepWhich) == 0 || indexOf(keepWhich, "environments") >= 0
	keepSpecials := len(keepWhich) == 0 || indexOf(keepWhich, "specials") >= 0

	for _, cat := range db.categoryList {
		if len(keepCategories) > 0 && indexOf(keepCategories, cat) < 0 {
			continue
		}
		if len(excludeCategories) > 0 && indexOf(excludeCategories, cat) >= 0 {
			continue
		}
		var macros []M
		var envs []E
		var specials []S
		if keepMacros {
			macros = db.d[cat].macros.values()
		}
		if keepEnvs {
			envs = db.d[cat].envs.values()
		}
		if keepSpecials {
			specials = db.d[cat].specials.values()
		}
		// AddCategory can only fail on a duplicate category name, which cannot
		// happen here because we iterate over distinct names.
		if err := nc.AddCategory(cat, macros, envs, specials, pylatexenc.Placement{}); err != nil {
			panic(err)
		}
	}
	return nc
}
