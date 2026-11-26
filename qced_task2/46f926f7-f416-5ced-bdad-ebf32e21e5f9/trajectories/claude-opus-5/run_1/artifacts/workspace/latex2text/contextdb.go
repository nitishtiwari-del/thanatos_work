package latex2text

import (
	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/specdb"
)

// Placement describes where a new category of definitions is inserted in a
// context database.
type Placement = pylatexenc.Placement

type textDB = specdb.DB[*MacroTextSpec, *EnvironmentTextSpec, *SpecialsTextSpec]

// LatexContextDb stores a collection of text replacement rules for macros,
// environments and latex specials, organised in categories that are searched
// in order.
type LatexContextDb struct {
	db *textDB
}

// NewLatexContextDb returns an empty context database.
func NewLatexContextDb() *LatexContextDb {
	return &LatexContextDb{db: newTextDB()}
}

func newTextDB() *textDB {
	return specdb.New(
		func(m *MacroTextSpec) string { return m.MacroName },
		func(e *EnvironmentTextSpec) string { return e.EnvironmentName },
		func(s *SpecialsTextSpec) string { return s.SpecialsChars },
	)
}

// AddContextCategory registers a category of text replacement rules.
func (c *LatexContextDb) AddContextCategory(category string, macros []*MacroTextSpec,
	environments []*EnvironmentTextSpec, specials []*SpecialsTextSpec, at Placement) error {
	return c.db.AddCategory(category, macros, environments, specials, at)
}

// mustAddContextCategory is for the built-in categories, whose names are known
// to be distinct, so that AddContextCategory cannot fail.
func (c *LatexContextDb) mustAddContextCategory(category string, macros []*MacroTextSpec,
	environments []*EnvironmentTextSpec, specials []*SpecialsTextSpec, at Placement) {
	if err := c.AddContextCategory(category, macros, environments, specials, at); err != nil {
		panic(err)
	}
}

// SetUnknownMacroSpec sets the rule to use for macros that are not in the
// database.
func (c *LatexContextDb) SetUnknownMacroSpec(spec *MacroTextSpec) {
	c.db.UnknownMacro = spec
}

// SetUnknownEnvironmentSpec sets the rule to use for environments that are not
// in the database.
func (c *LatexContextDb) SetUnknownEnvironmentSpec(spec *EnvironmentTextSpec) {
	c.db.UnknownEnv = spec
}

// SetUnknownSpecialsSpec sets the rule to use for latex specials that are not in
// the database.
func (c *LatexContextDb) SetUnknownSpecialsSpec(spec *SpecialsTextSpec) {
	c.db.UnknownSpecials = spec
}

// Categories returns the registered category names in search order.
func (c *LatexContextDb) Categories() []string { return c.db.Categories() }

// GetMacroSpec looks a macro rule up by name.
func (c *LatexContextDb) GetMacroSpec(name string) *MacroTextSpec { return c.db.GetMacro(name) }

// GetEnvironmentSpec looks an environment rule up by name.
func (c *LatexContextDb) GetEnvironmentSpec(name string) *EnvironmentTextSpec {
	return c.db.GetEnv(name)
}

// GetSpecialsSpec looks a specials rule up by character sequence.
func (c *LatexContextDb) GetSpecialsSpec(chars string) *SpecialsTextSpec {
	return c.db.GetSpecials(chars)
}

// IterMacroSpecs returns the macro rules of the given categories; a nil
// `categories` means every category.
func (c *LatexContextDb) IterMacroSpecs(categories []string) ([]*MacroTextSpec, error) {
	return c.db.IterMacros(categories)
}

// IterEnvironmentSpecs returns the environment rules of the given categories.
func (c *LatexContextDb) IterEnvironmentSpecs(categories []string) ([]*EnvironmentTextSpec, error) {
	return c.db.IterEnvs(categories)
}

// IterSpecialsSpecs returns the specials rules of the given categories.
func (c *LatexContextDb) IterSpecialsSpecs(categories []string) ([]*SpecialsTextSpec, error) {
	return c.db.IterSpecials(categories)
}

// FilterContext returns a new database keeping only some categories and some
// kinds of rules.
func (c *LatexContextDb) FilterContext(keepCategories, excludeCategories,
	keepWhich []string) *LatexContextDb {
	return &LatexContextDb{db: c.db.Filter(keepCategories, excludeCategories, keepWhich)}
}
