package latexwalker

import (
	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/specdb"
)

// Placement describes where a new category of definitions is inserted in a
// context database.
type Placement = pylatexenc.Placement

type walkerDB = specdb.DB[*MacroSpec, *EnvironmentSpec, *SpecialsSpec]

// LatexContextDb stores a collection of macro, environment and specials
// specifications, organised in categories that are searched in order.
type LatexContextDb struct {
	db *walkerDB
}

// NewLatexContextDb returns an empty context database.
func NewLatexContextDb() *LatexContextDb {
	return &LatexContextDb{db: newWalkerDB()}
}

func newWalkerDB() *walkerDB {
	return specdb.New(
		func(m *MacroSpec) string { return m.MacroName },
		func(e *EnvironmentSpec) string { return e.EnvironmentName },
		func(s *SpecialsSpec) string { return s.SpecialsChars },
	)
}

// AddContextCategory registers a category of specifications.
func (c *LatexContextDb) AddContextCategory(category string, macros []*MacroSpec,
	environments []*EnvironmentSpec, specials []*SpecialsSpec, at Placement) error {
	return c.db.AddCategory(category, macros, environments, specials, at)
}

// mustAddContextCategory is for the built-in categories, whose names are known
// to be distinct, so that AddContextCategory cannot fail.
func (c *LatexContextDb) mustAddContextCategory(category string, macros []*MacroSpec,
	environments []*EnvironmentSpec, specials []*SpecialsSpec, at Placement) {
	if err := c.AddContextCategory(category, macros, environments, specials, at); err != nil {
		panic(err)
	}
}

// SetUnknownMacroSpec sets the specification to use for macros that are not in
// the database.
func (c *LatexContextDb) SetUnknownMacroSpec(spec *MacroSpec) {
	c.db.UnknownMacro = spec
}

// SetUnknownEnvironmentSpec sets the specification to use for environments that
// are not in the database.
func (c *LatexContextDb) SetUnknownEnvironmentSpec(spec *EnvironmentSpec) {
	c.db.UnknownEnv = spec
}

// SetUnknownSpecialsSpec sets the specification to use for specials that are not
// in the database.
func (c *LatexContextDb) SetUnknownSpecialsSpec(spec *SpecialsSpec) {
	c.db.UnknownSpecials = spec
}

// Categories returns the registered category names in search order.
func (c *LatexContextDb) Categories() []string { return c.db.Categories() }

// GetMacroSpec looks a macro specification up by name.
func (c *LatexContextDb) GetMacroSpec(name string) *MacroSpec { return c.db.GetMacro(name) }

// GetEnvironmentSpec looks an environment specification up by name.
func (c *LatexContextDb) GetEnvironmentSpec(name string) *EnvironmentSpec {
	return c.db.GetEnv(name)
}

// GetSpecialsSpec looks a specials specification up by character sequence.
func (c *LatexContextDb) GetSpecialsSpec(chars string) *SpecialsSpec {
	return c.db.GetSpecials(chars)
}

// TestForSpecials returns the specials specification with the longest character
// sequence occurring at position pos of s, or nil if there is none.  Positions
// count code points.
func (c *LatexContextDb) TestForSpecials(s string, pos int) *SpecialsSpec {
	return c.db.TestForSpecials([]rune(s), pos)
}

func (c *LatexContextDb) testForSpecialsRunes(s []rune, pos int) *SpecialsSpec {
	return c.db.TestForSpecials(s, pos)
}

// IterMacroSpecs returns the macro specifications of the given categories; a
// nil `categories` means every category.
func (c *LatexContextDb) IterMacroSpecs(categories []string) ([]*MacroSpec, error) {
	return c.db.IterMacros(categories)
}

// IterEnvironmentSpecs returns the environment specifications of the given
// categories.
func (c *LatexContextDb) IterEnvironmentSpecs(categories []string) ([]*EnvironmentSpec, error) {
	return c.db.IterEnvs(categories)
}

// IterSpecialsSpecs returns the specials specifications of the given categories.
func (c *LatexContextDb) IterSpecialsSpecs(categories []string) ([]*SpecialsSpec, error) {
	return c.db.IterSpecials(categories)
}

// FilterContext returns a new database keeping only some categories and some
// kinds of definitions.
func (c *LatexContextDb) FilterContext(keepCategories, excludeCategories,
	keepWhich []string) *LatexContextDb {
	return &LatexContextDb{db: c.db.Filter(keepCategories, excludeCategories, keepWhich)}
}
