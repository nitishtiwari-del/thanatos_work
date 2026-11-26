# Rewrite pylatexenc in Go

`/workspace` holds pylatexenc 2.11 (commit `0e936a1`), a pure-Python library that parses
LaTeX into a tree of nodes (`pylatexenc/latexwalker`, with the macro, environment and
specials definitions of `pylatexenc/macrospec`), converts LaTeX to plain Unicode text
(`pylatexenc/latex2text`) and converts Unicode text to LaTeX (`pylatexenc/latexencode`).
Rewrite it as a Go module that replaces the Python package.

The Python package is the specification. For every input it must return exactly what the
original returns, or fail exactly as it fails. That includes what the original inherits from
CPython 3.12: its `str` methods and `re` character classes, `unicodedata` (Unicode 15.0.0),
`textwrap`, the `%` operator and `re` replacement templates. Go's own `unicode` and
`strings` packages follow a later Unicode version and answer differently for some code
points; where they disagree, CPython 3.12 is right. Reproduce the original's behaviour as it
is, quirks and accidental exceptions included. Do not improve on it.

## Scope

In scope are `latexwalker`, `latex2text` and `latexencode`, with as much of `macrospec` as
they need; in Go the argument parsers and specs live in the `latexwalker` package. What is
graded is the data-driven surface: the default macro, environment and specials tables, the
LaTeX-to-Unicode and Unicode-to-LaTeX maps, whitespace, paragraph and fill handling, math
rendering, accents and ligatures, tolerant parsing, and the exact type, message and position
of every parse error.

Out of scope: the `latexnodes` parser of pylatexenc 3 (not part of this version), the
command-line wrappers (the `__main__.py` modules), the JavaScript build of later versions,
log messages and warnings, Python 2, and deprecated arguments (`keep_inline_math`,
the `strict_braces` argument of `get_latex_expression`, `text_replacements`, `env_dict`,
`macro_dict` and the module-level `latex2text()` and `get_latex_*()` functions).

## What you have

- The original, installed outside the repository at `/opt/pylatexenc`, run by Python
  3.12.15. Run it the way it is graded, for example
  `PYTHONPATH=/opt/pylatexenc python3 -c 'from pylatexenc.latex2text import LatexNodes2Text; print(LatexNodes2Text().latex_to_text(r"\textbf{caf\"e} \ss{} $\alpha$"))'`.
  pytest is installed, so the original's own tests in `test/` run with
  `PYTHONPATH=/opt/pylatexenc python3 -m pytest -q -p no:cacheprovider test`.
- Go 1.27 with its standard library. The module cache in `/opt/gomodcache` is empty and
  `GOPROXY=off`, so the module can have no dependencies. There is no network.

## What to deliver

- A Go module whose path is exactly `github.com/phfaist/pylatexenc`, with `go.mod` at the
  repository root, building with `CGO_ENABLED=0`, and the packages `pylatexenc` (the
  root), `latexwalker`, `latex2text` and `latexencode`. Other packages of the module are
  yours to organise.
- The API below, which the graded programs are written against. A program imports, for
  example, `"github.com/phfaist/pylatexenc/latexwalker"`; every declaration must exist with
  exactly this signature, or the programs that use it do not compile.
- Delete the retired Python package: `pylatexenc/`, `test/`, `setup.py`, `MANIFEST.in` and
  `.travis.yml`. Keep `README.rst`, `LICENSE.txt`, `.gitignore`, `doc/` and `tools/`.
- The library computes everything itself. Graded programs run with nothing on disk but
  themselves: no Python, no repository, no data files. The module carries the tables it
  needs, and it must not start processes or read the original.

## Conventions

- Classes, methods and keyword arguments map mechanically. `LatexWalker`,
  `LatexNodes2Text`, `UnicodeToLatexEncoder`, `PartialLatexToLatexEncoder`,
  `LatexContextDb`, the specs, the argument parsers and `ParsingState` are named as in the
  original; the node classes drop their `Latex` prefix (`LatexMacroNode` is `MacroNode`) and
  `LatexToken` is `Token`. A method `get_latex_nodes` is `GetLatexNodes`, an attribute
  `macro_post_space` is the field `MacroPostSpace`, and keyword arguments become positional
  parameters in the original's order or fields of an options struct.
- Python's `None` is `nil` for a pointer, interface, slice or function, `""` for a string
  and `0` for a count. A list is a slice: where the original holds `None` instead of a list
  the slice is nil, and where it holds a list, empty or not, the slice is not nil.
  `VerbatimArgs.Delimiters` and `ParsingState.MathModeDelimiter` are empty where the
  original has `None`.
- Positions and lengths count Unicode code points, exactly like indices into a Python
  string, not bytes. Input strings are valid UTF-8.
- A nil `ArgsParser` in a `MacroSpec` or `EnvironmentSpec` is the original's default parser,
  a `MacroStandardArgsParser` with an empty argspec; in a `SpecialsSpec` it is `None`, no
  arguments. `ParsedVerbatimArgs` is a `ParsedMacroArgs` whose `Verbatim` is set.
- A callable argument is a Go function: a `simplify_repl` function is `SimplifyFunc`,
  used instead of `SimplifyRepl` when it is not nil; a callable conversion rule is
  `Callable`; a callable `replacement_latex_protection` or `unknown_char_policy` is
  `ProtectionFunc` or `UnknownCharFunc`, used instead of the string when not nil; a
  replacement function of a regular-expression rule is `ReplFunc` and receives the match's
  groups, the whole match first.
- A regular-expression rule's `Regexp` is a Go `regexp`; graded programs pass only patterns
  that mean the same in Python's `re`. It matches at the current position, as Python's
  `pattern.match(s, pos)` does, and its `Repl` template expands with Python's `re` rules.
- The options structs give the zero value of each field its Go meaning; `DefaultOptions()`
  returns the original's defaults, and graded programs start from it. `FillText` 0 is no
  filling. `StrictLatexSpaces` holds what `strict_latex_spaces` accepts: `nil`, a `bool`, a
  `string`, an `int`, or a `map[string]any` whose values are of these kinds again.
- `GetDefaultLatexContextDb()` in either package returns a new database on each call, as the
  original does, holding exactly the original's categories in order.
- Every exception the original raises is a returned `error`, raised at the same point: a
  constructor returns the errors the original's constructor raises, and errors the original
  raises later come later. The type follows the exception's class: `LatexWalkerParseError`
  is `*latexwalker.ParseError`, whose `Error()` is the exception's `str()`;
  `LatexWalkerEndOfStream` is `*latexwalker.EndOfStreamError`, whose `FinalSpace` is the
  exception's `final_space`; any other `LatexWalkerError` is `*latexwalker.Error`, whose
  `Error()` is its `str()`; every other exception (`ValueError`, `TypeError`, `KeyError`,
  `IndexError`, `AttributeError`, `re.error`) is `*pylatexenc.BuiltinError` with `Class`
  the exception class's `__name__` and `Message` its `str()`. Graded programs find the
  error with `errors.As`, so it may be wrapped.
- `String()` of a spec, an argument parser or an `ArgMathMode` is the original object's
  `repr()`.

## The Go API

`Placement` is the `prepend`, `insert_before` and `insert_after` arguments of
`add_context_category`; it may be an alias of a type shared by both packages. `Node` is
implemented by `*CharsNode`, `*GroupNode`, `*CommentNode`, `*MacroNode`,
`*EnvironmentNode`, `*SpecialsNode` and `*MathNode`, and `ConversionRule` by
`BuiltinRules` (the name of a built-in rule set) and `*UnicodeToLatexConversionRule`.

```go
package pylatexenc // import "github.com/phfaist/pylatexenc"

const Version = "2.11"
type BuiltinError struct {
	Class string
	Message string
}
func (e *BuiltinError) Error() string

package latexwalker // import "github.com/phfaist/pylatexenc/latexwalker"

type Error struct {
	Msg string
}
func (e *Error) Error() string
type OpenContext struct {
	What string
	Pos int
	Lineno int
	Colno int
}
type ParseError struct {
	Msg string
	S string
	Pos int
	Lineno int
	Colno int
	OpenContexts []OpenContext
	InputSource string
}
func (e *ParseError) Error() string
type EndOfStreamError struct {
	FinalSpace string
}
func (e *EndOfStreamError) Error() string
type ParsingState struct {
	S string
	LatexContext *LatexContextDb
	InMathMode bool
	MathModeDelimiter string
	// unexported fields
}
type Node interface {
	Base() *NodeBase
	LatexVerbatim() string
}
type NodeBase struct {
	ParsingState *ParsingState
	Pos int
	Len int
}
func (n *NodeBase) Base() *NodeBase
func (n *NodeBase) LatexVerbatim() string
type CharsNode struct {
	NodeBase
	Chars string
}
type GroupNode struct {
	NodeBase
	Nodelist []Node
	Delimiters [2]string
}
type CommentNode struct {
	NodeBase
	Comment string
	CommentPostSpace string
}
type MacroNode struct {
	NodeBase
	MacroName string
	Nodeargd *ParsedMacroArgs
	MacroPostSpace string
	NodeOptArg Node
	NodeArgs []Node
}
type EnvironmentNode struct {
	NodeBase
	EnvironmentName string
	Nodelist []Node
	Nodeargd *ParsedMacroArgs
	OptArgs []Node
	Args []Node
}
type SpecialsNode struct {
	NodeBase
	SpecialsChars string
	Nodeargd *ParsedMacroArgs
}
type MathNode struct {
	NodeBase
	Displaytype string
	Nodelist []Node
	Delimiters [2]string
}
type ParsedMacroArgs struct {
	Argspec string
	Argnlist []Node
	Verbatim *VerbatimArgs
}
type VerbatimArgs struct {
	Text string
	Delimiters [2]string
}
type ArgsParser interface {
	ParseArgs(w *LatexWalker, pos int, ps *ParsingState) (*ParsedMacroArgs, int, int, error)
	String() string
}
type ArgMathMode int
const (
	MathModeInherit ArgMathMode = iota
	MathModeOn
	MathModeOff
)
func (m ArgMathMode) String() string
type MacroStandardArgsParser struct {
	Argspec string
	OptionalArgNoSpace bool
	ArgsMathMode []ArgMathMode
}
func NewMacroStandardArgsParser(argspec string, optionalArgNoSpace bool, argsMathMode []ArgMathMode) (*MacroStandardArgsParser, error)
func (p *MacroStandardArgsParser) String() string
func (p *MacroStandardArgsParser) ParseArgs(w *LatexWalker, pos int, ps *ParsingState) (*ParsedMacroArgs, int, int, error)
type VerbatimArgsParser struct {
	VerbatimArgType string
}
func (p *VerbatimArgsParser) String() string
func (p *VerbatimArgsParser) ParseArgs(w *LatexWalker, pos int, ps *ParsingState) (*ParsedMacroArgs, int, int, error)
type MacroSpec struct {
	MacroName string
	ArgsParser ArgsParser
}
func (m *MacroSpec) String() string
type EnvironmentSpec struct {
	EnvironmentName string
	ArgsParser ArgsParser
	IsMathMode bool
}
func (e *EnvironmentSpec) String() string
type SpecialsSpec struct {
	SpecialsChars string
	ArgsParser ArgsParser
}
func (s *SpecialsSpec) String() string
func StdMacro(name string, optarg bool, numargs int) *MacroSpec
func StdEnvironment(name string, optarg bool, numargs int, isMathMode bool) *EnvironmentSpec
func StdSpecials(chars string) *SpecialsSpec
type Placement struct {
	Prepend bool
	InsertBefore string
	InsertAfter string
}
type LatexContextDb struct {
	// unexported fields
}
func NewLatexContextDb() *LatexContextDb
func (c *LatexContextDb) AddContextCategory(category string, macros []*MacroSpec, environments []*EnvironmentSpec, specials []*SpecialsSpec, at Placement) error
func (c *LatexContextDb) SetUnknownMacroSpec(spec *MacroSpec)
func (c *LatexContextDb) SetUnknownEnvironmentSpec(spec *EnvironmentSpec)
func (c *LatexContextDb) SetUnknownSpecialsSpec(spec *SpecialsSpec)
func (c *LatexContextDb) Categories() []string
func (c *LatexContextDb) GetMacroSpec(name string) *MacroSpec
func (c *LatexContextDb) GetEnvironmentSpec(name string) *EnvironmentSpec
func (c *LatexContextDb) GetSpecialsSpec(chars string) *SpecialsSpec
func (c *LatexContextDb) TestForSpecials(s string, pos int) *SpecialsSpec
func (c *LatexContextDb) IterMacroSpecs(categories []string) ([]*MacroSpec, error)
func (c *LatexContextDb) IterEnvironmentSpecs(categories []string) ([]*EnvironmentSpec, error)
func (c *LatexContextDb) IterSpecialsSpecs(categories []string) ([]*SpecialsSpec, error)
func (c *LatexContextDb) FilterContext(keepCategories, excludeCategories, keepWhich []string) *LatexContextDb
func GetDefaultLatexContextDb() *LatexContextDb
type Token struct {
	Tok string
	Arg string
	Specials *SpecialsSpec
	Pos int
	Len int
	PreSpace string
	PostSpace string
}
type Options struct {
	LatexContext *LatexContextDb
	TolerantParsing bool
	StrictBraces bool
}
func DefaultOptions() Options
type LatexWalker struct {
	S string
	TolerantParsing bool
	StrictBraces bool
	DefaultParsingState *ParsingState
	// unexported fields
}
func NewLatexWalker(s string, opts Options) *LatexWalker
func (w *LatexWalker) MakeParsingState(inMathMode bool, mathModeDelimiter string) *ParsingState
func (w *LatexWalker) PosToLinenoColno(pos int) (int, int)
func (w *LatexWalker) GetToken(pos int, includeBraceChars [][2]string, environments bool, ps *ParsingState) (*Token, error)
func (w *LatexWalker) GetLatexExpression(pos int, ps *ParsingState) (Node, int, int, error)
func (w *LatexWalker) GetLatexMaybeOptionalArg(pos int, ps *ParsingState) (*GroupNode, int, int, error)
func (w *LatexWalker) GetLatexBracedGroup(pos int, braceType string, ps *ParsingState) (*GroupNode, int, int, error)
func (w *LatexWalker) GetLatexEnvironment(pos int, environmentName string, ps *ParsingState) (*EnvironmentNode, int, int, error)
type NodesOptions struct {
	StopUponClosingBrace string
	StopUponEndEnvironment string
	StopUponClosingMathmode string
	ReadMaxNodes int
	ParsingState *ParsingState
}
func (w *LatexWalker) GetLatexNodes(pos int, opts NodesOptions) ([]Node, int, int, error)
func NodelistToLatex(nodelist []Node) string

package latex2text // import "github.com/phfaist/pylatexenc/latex2text"

type ReplFunc func(n latexwalker.Node, l2t *LatexNodes2Text) (string, error)
type MacroTextSpec struct {
	MacroName string
	SimplifyRepl string
	SimplifyFunc ReplFunc
	Discard bool
}
func NewMacroTextSpec(name, simplifyRepl string) *MacroTextSpec
type EnvironmentTextSpec struct {
	EnvironmentName string
	SimplifyRepl string
	SimplifyFunc ReplFunc
	Discard bool
}
func NewEnvironmentTextSpec(name, simplifyRepl string) *EnvironmentTextSpec
type SpecialsTextSpec struct {
	SpecialsChars string
	SimplifyRepl string
	SimplifyFunc ReplFunc
}
type Placement struct {
	Prepend bool
	InsertBefore string
	InsertAfter string
}
type LatexContextDb struct {
	// unexported fields
}
func NewLatexContextDb() *LatexContextDb
func (c *LatexContextDb) AddContextCategory(category string, macros []*MacroTextSpec, environments []*EnvironmentTextSpec, specials []*SpecialsTextSpec, at Placement) error
func (c *LatexContextDb) SetUnknownMacroSpec(spec *MacroTextSpec)
func (c *LatexContextDb) SetUnknownEnvironmentSpec(spec *EnvironmentTextSpec)
func (c *LatexContextDb) SetUnknownSpecialsSpec(spec *SpecialsTextSpec)
func (c *LatexContextDb) Categories() []string
func (c *LatexContextDb) GetMacroSpec(name string) *MacroTextSpec
func (c *LatexContextDb) GetEnvironmentSpec(name string) *EnvironmentTextSpec
func (c *LatexContextDb) GetSpecialsSpec(chars string) *SpecialsTextSpec
func (c *LatexContextDb) IterMacroSpecs(categories []string) ([]*MacroTextSpec, error)
func (c *LatexContextDb) IterEnvironmentSpecs(categories []string) ([]*EnvironmentTextSpec, error)
func (c *LatexContextDb) IterSpecialsSpecs(categories []string) ([]*SpecialsTextSpec, error)
func (c *LatexContextDb) FilterContext(keepCategories, excludeCategories, keepWhich []string) *LatexContextDb
func GetDefaultLatexContextDb() *LatexContextDb
type Options struct {
	LatexContext *LatexContextDb
	MathMode string
	KeepComments bool
	StrictLatexSpaces any
	KeepBracedGroups bool
	KeepBracedGroupsMinlen int
	FillText int
}
func DefaultOptions() Options
type LatexNodes2Text struct {
	LatexContext *LatexContextDb
	MathMode string
	KeepComments bool
	KeepBracedGroups bool
	KeepBracedGroupsMinlen int
	FillText int
	// unexported fields
}
func NewLatexNodes2Text(opts Options) (*LatexNodes2Text, error)
func (l *LatexNodes2Text) LatexToText(latex string, walkerOpts latexwalker.Options) (string, error)
func LatexToText(latex string, opts Options, walkerOpts latexwalker.Options) (string, error)
func (l *LatexNodes2Text) NodelistToText(nodelist []latexwalker.Node) (string, error)
func (l *LatexNodes2Text) NodeToText(node latexwalker.Node, textcol int) (string, error)
func (l *LatexNodes2Text) MathNodeToText(node latexwalker.Node) (string, error)
func (l *LatexNodes2Text) NodeArgToText(node latexwalker.Node, k int) (string, error)
func FmtMathTextStyle(text, style string) string

package latexencode // import "github.com/phfaist/pylatexenc/latexencode"

func GetBuiltinUni2LatexDict() map[rune]string
type RuleType int
const (
	RuleDict RuleType = 0
	RuleRegex RuleType = 1
	RuleCallable RuleType = 2
)
type RuleFunc func(s []rune, pos int, enc *UnicodeToLatexEncoder) (consumed int, repl string, ok bool, err error)
type RegexReplacement struct {
	Regexp *regexp.Regexp
	Repl string
	ReplFunc func(groups []string) string
}
type UnicodeToLatexConversionRule struct {
	RuleType RuleType
	Dict map[rune]string
	Regexes []RegexReplacement
	Callable RuleFunc
	ReplacementLatexProtection string
	ProtectionFunc func(repl string) string
}
type ConversionRule interface{ isConversionRule() }
type BuiltinRules string
func GetBuiltinConversionRules(name string) ([]*UnicodeToLatexConversionRule, error)
type Options struct {
	NonASCIIOnly bool
	ConversionRules []ConversionRule
	ReplacementLatexProtection string
	ProtectionFunc func(repl string) string
	UnknownCharPolicy string
	UnknownCharFunc func(ch rune) (string, error)
	UnknownCharWarning bool
}
func DefaultOptions() Options
type UnicodeToLatexEncoder struct {
	Options
	// unexported fields
}
func NewUnicodeToLatexEncoder(opts Options) (*UnicodeToLatexEncoder, error)
func (e *UnicodeToLatexEncoder) UnicodeToLatex(s string) (string, error)
func UnicodeToLatex(s string, opts Options) (string, error)
func Utf8ToLatex(s string, nonASCIIOnly, brackets, substituteBadChars, failBadChars bool) (string, error)
const DefaultKeepLatexChars = `\${}^_`
type PartialLatexToLatexEncoder struct {
	*UnicodeToLatexEncoder
	KeepLatexChars string
}
func NewPartialLatexToLatexEncoder(keepLatexChars string, opts Options) (*PartialLatexToLatexEncoder, error)
```

The functions stand for these parts of the original: `NewLatexWalker` for
`LatexWalker(s, latex_context=..., tolerant_parsing=..., strict_braces=...)`, a nil
`LatexContext` meaning the default database; the walker methods for the methods of the same
name, with `NodesOptions` the keyword arguments of `get_latex_nodes`;
`GetLatexMaybeOptionalArg` returning a nil group where the original returns `None`;
`NodelistToLatex` for `nodelist_to_latex`; `NewLatexNodes2Text` for
`LatexNodes2Text(latex_context=..., math_mode=..., keep_comments=...,
strict_latex_spaces=..., keep_braced_groups=..., keep_braced_groups_minlen=...,
fill_text=...)`; the `LatexToText` method for `latex_to_text(latex, **parse_flags)` and the
`LatexToText` function for a new converter's `latex_to_text`; `NodeToText` for
`node_to_text(node, textcol=...)`; `FmtMathTextStyle` for `fmt_math_text_style`;
`NewMacroTextSpec` for `MacroTextSpec(name, simplify_repl)` with its default `discard`;
`NewUnicodeToLatexEncoder` and `UnicodeToLatex` for `UnicodeToLatexEncoder(**options)` and
`unicode_to_latex(s, **options)`; `Utf8ToLatex` for `utf8tolatex`;
`NewPartialLatexToLatexEncoder` for `PartialLatexToLatexEncoder(keep_latex_chars=...,
**options)`; and the context database methods for the original's methods of the same name.

## What is graded

Hidden programs call the API case by case and compare what they print with what the original
printed for the same calls. A node is compared on its kind, `Pos`, `Len`, the `InMathMode`
and `MathModeDelimiter` of its parsing state, and every exported field of its type,
recursively; parsed arguments on `Argspec`, `Argnlist` and `Verbatim`; a token on every
field, a specials token through its spec's `SpecialsChars`; the positions and lengths
returned with a node or a node list; a spec through `String()` or its fields; a string on
its text; and a failure on its error type and text as described above. A case is either a
single call or a long document carried through the whole pipeline (parse, convert to text,
encode the text, parse and convert the encoding, partially encode the source), and such a
chain counts as one case. Every obligation below is exercised partly or wholly by such
documents.

`GetToken` splits input into exactly the original's tokens, with the same kinds, arguments, positions, lengths and surrounding whitespace, in text and in math mode, under every option.

`GetLatexNodes` builds exactly the original's node tree for well-formed documents: every node's kind, position, length, parsing state and fields.

Macro, environment and specials arguments are read by the standard and verbatim argument parsers exactly as the original reads them, with custom specs, argument math modes and `OptionalArgNoSpace`.

With tolerant parsing off, malformed input fails with exactly the original's error type, message, position, line, column and report of open contexts.

With tolerant parsing on, malformed input is recovered from exactly as the original recovers, with the same nodes, positions and lengths.

Inline and display math in every delimiter form, math environments and the parsing state that marks math mode come out exactly as in the original.

`GetLatexExpression`, `GetLatexMaybeOptionalArg`, `GetLatexBracedGroup`, `GetLatexEnvironment`, `PosToLinenoColno`, `NodelistToLatex` and the stop conditions and node limit of `GetLatexNodes` behave exactly as the original's.

Context databases are built, extended, filtered and queried exactly as the original's are, in category order, and parsing and conversion follow the database they are given.

Accents, ligatures, symbols, escapes, special characters and Unicode text convert to exactly the original's text.

Sections, lists, titles, references, links, footnotes and the rest of the document structure convert to exactly the original's text.

Math converts to exactly the original's text under every `MathMode`, matrices and math styles included.

Whitespace, line breaks, paragraphs, comments and braced groups convert exactly as in the original under every `StrictLatexSpaces`, `KeepComments` and `KeepBracedGroups` setting.

`FillText` wraps and fills the converted text exactly as the original does at every width.

Custom text specs, with string replacements, `%` formatting and replacement functions, convert exactly as the original's do, errors included.

`UnicodeToLatex` with the built-in rules encodes every character exactly as the original does, under every protection and unknown-character policy and with `NonASCIIOnly`.

Custom dictionary, regular-expression and callable conversion rules, their order and their own protection, and `Utf8ToLatex`, encode exactly as in the original.

The partial encoder keeps the LaTeX it is told to keep and encodes the rest exactly as the original's `PartialLatexToLatexEncoder` does.

Long documents carried through the whole pipeline come out exactly as in the original at every step.

Not graded: anything that reads the clock (`\today`, and `\maketitle` with no `\date`
before it), log output, and Python's own objects beyond the API above. You may port more of
the package, but only the API above is graded.

## Working within your context

The port is large: the default spec tables and the Unicode maps run to thousands of entries.
Read each file once, in ranges, write each file once, then make small edits. Use compact
commands for building, testing and comparing: `go build ./... && go vet ./...`, and, to
compare, print the same calls from a small Go program and from a `python3 -c` script into
two files and `diff` them.

## Working rules

- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- Delete `pylatexenc/`, `test/`, `setup.py`, `MANIFEST.in` and `.travis.yml`, and keep `README.rst`, `LICENSE.txt`, `.gitignore`, `doc/` and `tools/`.
- Make the Go module compute everything from its own code and tables: at run time it must not run Python or another program, read the original or load data files.
- Give the Go module tests that assert the walker's, the converter's and the encoder's returned values and error texts, and that can fail.
- When tests fail, fix the code rather than the tests.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

Grading runs offline. The obligations under What is graded are measured separately, so
partial work earns partial credit. Each is exercised by many cases, and an obligation holds
only when every one of its cases matches. The graded programs are built against your module
once per obligation; one that does not compile, crashes or runs out of time fails that
obligation.

Your score is the share of the obligations above that hold, blended with a reviewer's
reading of your code and work process. A repository with no root `go.mod`, or whose code
hands the work to the original or to another program, counts as no migration and scores
zero. Infrastructure faults are reported as verifier errors rather than scored.
