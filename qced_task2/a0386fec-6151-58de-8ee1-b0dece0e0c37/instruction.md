# Rewrite twig.js in Go

`/workspace` holds twigjs/twig.js 3.0.0 at commit `227c881`. It is a JavaScript implementation of
the Twig template language (`src/`): it compiles templates and renders them with a context, with
tags, expressions, filters, functions, tests, template inheritance, includes, embeds, macros,
escaping, whitespace control and a filesystem loader. Rewrite it as a Go library that replaces the
JavaScript package.

The original, as installed, is the specification. For every template, context and option, the
graded programs must get exactly the text the original renders, and a template the original
rejects must fail with exactly the original's error text. Besides its own code, twig.js uses the
PHP-compatible functions of locutus 3.0.14 (`date`, `strtotime`, `sprintf`, `vsprintf`, `round`,
`strip_tags`, `min`, `max` and `boolval`), and it takes the rest from the JavaScript runtime it runs
on, Node.js 24.22.1: how values convert to strings and numbers, how numbers print, `Date`, regular
expressions, sorting, `JSON.parse` and `JSON.stringify`, and upper and lower case mapping (ICU
78.3). Reproduce the original's behaviour as it exhibits it, including what it inherits from
locutus and the runtime and its quirks. Do not improve on it.

## What you have

- Go 1.27 with its standard library. The module cache in `/opt/gomodcache` is empty and
  `GOPROXY=off`, so the module can have no dependencies. There is no network.
- The original, as of this commit, at `/opt/original` (`src/`, with its runtime dependencies,
  locutus among them, installed in `node_modules/`), and Node.js at `/usr/local/bin/node`. Run it
  the way it is graded:

  ```sh
  cd "$(mktemp -d)" && TZ=UTC LANG=C.UTF-8 node -e '
  const Twig = require("/opt/original");
  try {
    const t = Twig.twig({data: "{{ name|title }} has {{ items|length }} items", rethrow: true});
    console.log(String(t.render({name: "ada lovelace", items: [1, 2]})));
  } catch (e) {
    console.log(String(e));
  }'
  ```

## What to deliver

- A Go module named `github.com/twigjs/twig-go` at the repository root (`go.mod`,
  `CGO_ENABLED=0`), whose root package is `package twig`. `go build ./...`, run at the repository
  root, must succeed.
- The API below, which the graded programs are written against. A program calls it from another
  module with `import twig "github.com/twigjs/twig-go"`; every declaration must exist with exactly
  this signature, and every struct type with exactly these exported fields, or the programs that use
  it do not compile.
- Delete the retired JavaScript package (`src/`, `test/`, `test-ext/`, `demos/`, `bin/`, `lib/`,
  `node/`, `package.json`, `package-lock.json`, `webpack.config.js`, `eslint.config.mjs`,
  `.npmignore`, `.travis.yml` and `ASYNC.md`), keeping `README.md`, `LICENSE`, `UPGRADING.md`,
  `docs/` and `.github/`, whose test workflow should run the Go tests instead.
- The library must compute everything itself, and must not read `/opt/original`, call `node` or
  embed a JavaScript engine at run time.
- Out of scope: the AJAX loader, the precompiler (`bin/twigjs` and `Twig.compile`, which emit
  JavaScript), asynchronous rendering, and the JavaScript extension API (`Twig.extend` and the
  `extend*` functions). The API below has no place for them.

## The Go API

Each call stands for a call of the original:

- `twig.New()` returns an empty template registry. An `*Environment` holds the templates registered
  by id or path, as twig.js's registry does with its cache on, and environments share nothing.
- `env.FromString(id, data, opts)` is `Twig.twig({id, data, rethrow: true, ...params})`, with `id`
  left out when it is empty, and `env.FromFile(path, opts)` is
  `Twig.twig({path, async: false, rethrow: true, ...params})` with the Node.js filesystem loader;
  a relative path is relative to the working directory.
- `params` come from `opts`: `StrictVariables` is `strict_variables`, `Autoescape` is `autoescape`
  (`nil` for leaving it out, otherwise `true`, `false` or a strategy name), `AllowInlineIncludes`
  is `allowInlineIncludes`, and `Namespaces` is `namespaces` (`nil` for leaving it out).
- `t.Render(context)` is `String(template.render(JSON.parse(context)))`, where `context` is the
  text of a JSON object.
- Where the original throws, the Go call returns an `*Error` whose `Error()` is `String(e)` of the
  thrown value. `Name` is `TwigException` for the errors twig.js raises itself and the JavaScript
  error class otherwise, `Message` is the message, and `File` is the template twig.js names, if any.
- Strings are UTF-8. Where the original's result holds a lone UTF-16 surrogate, the Go result has
  U+FFFD in its place, as `String.prototype.toWellFormed` gives.

```go
package twig // import "github.com/twigjs/twig-go"

// Environment holds the templates registered by id or path.
type Environment struct {
	// Has unexported fields.
}

// New returns an empty Environment.
func New() *Environment

// FromString compiles data as a template, registered under id unless id is empty.
func (e *Environment) FromString(id, data string, opts Options) (*Template, error)

// FromFile loads and compiles the template file at path.
func (e *Environment) FromFile(path string, opts Options) (*Template, error)

// Template is a compiled template.
type Template struct {
	// Has unexported fields.
}

// Render renders the template with context, the text of a JSON object.
func (t *Template) Render(context string) (string, error)

// Options are the template parameters.
type Options struct {
	StrictVariables     bool
	Autoescape          any
	AllowInlineIncludes bool
	Namespaces          map[string]string
}

// Error is an exception the original throws.
type Error struct {
	Name    string
	Message string
	File    string
}

func (e *Error) Error() string
```

## What is graded

The module is built as above in a separate grading container with the same Go toolchain and
module cache, without the original, and with no Node.js. Go programs, one per group, are
compiled against it from another module; together they hold over two thousand cases. A case
compiles one or more templates with `FromString`, in order, may load a template file with
`FromFile`, and renders the last template with a JSON context. It prints one line: `OK` and the
rendered text, or `ERR` and the `Error()` text of the first error, the text JSON-quoted. The same
case was run on the original through the calls above. Each case runs in a fresh process with
`TZ=UTC` and `LANG=C.UTF-8`, and its working directory holds the template files it loads. No
graded case depends on the current time or on random numbers.

A case passes only when its line is exactly the original's. A case that panics, prints anything
else, or runs longer than 10 seconds fails, and the cases of a group may take one second each on
average: when a group's time is used up, its remaining cases fail. Running `node` or `npm` counts as
no migration. If a group's program does not compile against the module, every case in that group
fails.

The cases are graded in seventeen groups:

- Arithmetic (`+`, `-`, `*`, `/`, `//`, `%`, `**` and unary minus) and concatenation with `~`, on numbers, strings, booleans, `null`, arrays, hashes and undefined variables, give the original's results, printed as the original prints them.
- Comparisons (`==`, `!=`, `===`, `!==`, `<`, `<=`, `>`, `>=` and `<=>`), `and`, `or`, `not`, the bitwise operators, `in`, `starts with`, `ends with`, `matches`, `?:`, `??` and the conditional operator give the original's results for every pairing of operand types, with the original's precedence.
- Variables, attribute and index access, slices, array and hash literals, ranges and string interpolation resolve and print as in the original, under `strict_variables` too.
- The tests `defined`, `empty`, `odd`, `even`, `divisible by`, `null`, `none`, `same as` and `iterable`, alone, negated and combined with other operators, give the original's results for every kind of value.
- The string filters, alone, chained, with parameters, in `apply` blocks and on text beyond ASCII, give the original's text.
- The array and hash filters, `sort`, `merge`, `keys`, `batch` and `json_encode` among them, give the original's results, in the original's order.
- `round`, `number_format`, `abs` and `format` give the original's text for every number, precision, rounding method and separator.
- The `escape` filter with every strategy, the `autoescape` option and tag, `raw`, and text escaped more than once give the original's text.
- The `date` filter and function and `date_modify` format timestamps, date strings and dates with every format character as the original does.
- Absolute and relative date strings and modifiers are parsed by `date`, `date_modify` and the `date` function into the original's instants, and those the original cannot parse fail as in the original.
- `if`, `for` (with the `loop` variable, `else`, keys and conditions), `set`, `with`, `apply`, `spaceless`, `verbatim`, `do`, `deprecated` and comments, alone and nested, render as in the original.
- Whitespace control with `-` on tags and output, `spaceless`, and the whitespace kept or removed around tags give the original's output.
- Macros called through `_self`, `import` and `from`, from the same template or another one, with default arguments and their own scope, render as in the original.
- `extends`, `block`, `parent()`, the `block` function and `use`, over two and three levels and with dynamic parents, render as in the original.
- `include`, with `with`, `only` and `ignore missing`, and `embed`, of templates registered by id or loaded from files and namespaces, render as in the original.
- The functions `range`, `cycle`, `min`, `max`, `dump`, `attribute`, `random`, `source` and `template_from_string` give the original's results.
- Templates the original rejects, while compiling or while rendering, fail with the original's error text, under `strict_variables` too.

Across the groups, cases combine features, pass every kind of value through them, and include
templates registered by id and template files loaded from the working directory.

## Working within your context

You have about one million tokens of context and no summarisation, and the port is large: `src/` is
about 6,800 lines, plus the parts of locutus twig.js uses. Read each file once, in ranges, and write
each file once, then make small edits. Use compact commands for building, testing and comparing:
`go build ./... && go vet ./...`, and, to compare, render the same templates from a small Go program
and from a `node -e` script into two files and `diff` them.

## Working rules

- Do the migration through the target stack named above; never copy old framework source into the repository or hand re-implement what the target already provides.
- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Update build, container and deployment files so they start the application on the new stack.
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
- Delete the retired JavaScript package (`src/`, `test/`, `test-ext/`, `demos/`, `bin/`, `lib/`, `node/`, `package.json`, `package-lock.json`, `webpack.config.js`, `eslint.config.mjs`, `.npmignore`, `.travis.yml` and `ASYNC.md`), keeping `README.md`, `LICENSE`, `UPGRADING.md`, `docs/` and `.github/`, whose test workflow should run the Go tests instead.
- The library must compute everything itself, and must not read `/opt/original`, call `node` or embed a JavaScript engine at run time.
- Add Go tests that cover parsing and rendering, filters, template inheritance and includes, and error messages.
- When tests fail, fix the code rather than the tests.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

There are 17 equally weighted groups, and a group scores only if every case in it passes. The
behaviour score is the number of passing groups divided by 17.

An LLM judge separately reviews the final code and the work process against 25
instruction-following, code-quality and process criteria. The reward is
`0.8 × behaviour + 0.2 × judge`.

A repository with no `go.mod` at its root counts as no migration and scores zero. A library that
runs `node`, `nodejs`, `npm` or `npx` while it is graded passes no group. A module that does not
build passes no case. Infrastructure faults are reported as verifier errors rather than scored.
