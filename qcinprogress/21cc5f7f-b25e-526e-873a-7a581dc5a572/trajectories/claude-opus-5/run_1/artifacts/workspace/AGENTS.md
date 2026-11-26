# pastel — repository notes

`pastel` is a command-line tool to generate, analyse, convert and manipulate
colours. It used to be written in Rust and was ported to JavaScript; the port
has to be byte-for-byte compatible with the Rust command, including its help,
its errors and its rounding.

## Layout

| path                 | contents                                                     |
| -------------------- | ------------------------------------------------------------ |
| `bin/pastel.js`      | the executable, the `bin` entry of `package.json`            |
| `src/`               | the colour library                                           |
| `src/number.js`      | number formatting and parsing that follows Rust's rules      |
| `src/parser.js`      | the colour string grammar, ported from a `nom` parser        |
| `src/cli/`           | the command-line interface                                   |
| `src/cli/clap/`      | an emulation of the Rust command-line library (`clap` 4.5)   |
| `src/cli/commands/`  | one module per subcommand                                    |
| `tests/`             | `node --test` tests, run with `npm test`                      |

There are no dependencies and nothing to build: `node bin/pastel.js` works from
a clean checkout.

## Behaviour that is easy to get wrong

These are the details that the Rust implementation (and the libraries it used)
gave for free and that the port has to reproduce by hand.

### Numbers

- `{}` on an `f64` prints the shortest round-tripping decimal and never uses an
  exponent; `inf`, `-inf` and `NaN` for non-finite values. See `displayFloat`.
- `{:.N}` expands the exact binary value and rounds **halves to even**, which
  differs from `Number.prototype.toFixed`. See `fixedFloat`.
- `f64::round` rounds halves **away from zero**, unlike `Math.round`.
- `f64::min`/`max` return the other operand when one is `NaN`, so `clamp` turns
  `NaN` into the upper bound. That is why `rgb(nan,nan,nan)` is white.
- `as u8`/`as i32` saturate and map `NaN` to zero.
- `powi` is expanded into the same sequence of multiplications LLVM uses.
- `str::parse::<f64>()` and `::<usize>()` have their own grammars (`.5`, `5.`,
  `inf`, `+7` are accepted; `1e`, `0x10`, `-1` for a count are not).

### Colour parsing

- `nom`'s `double` also accepts `nan`, `inf` and `infinity`, but `inf` is tried
  before `infinity`, so `infinity` only ever consumes three characters and
  `rgb(infinity,…)` fails to parse.
- A sign is only recognised in front of an ordinary number: `-inf` is rejected.
- The exponent is parsed with `cut`, so `1e` aborts the whole alternation
  instead of falling through to the next notation.
- The parsers are tried in a fixed order and each one must consume the whole
  (trimmed) input.

### Command line

- Options and subcommands are sorted for help: the root command disables the
  display order, subcommands number their options in declaration order and the
  generated `--help`/`--version` always sort last.
- Help wraps at `COLUMNS`, capped at 100. Help text that is printed on its own
  line is indented by ten spaces. Wrapping keeps the indentation of the logical
  line on every continuation.
- `-h` shows the short help, `--help` the long one, but only when the command
  actually has long help; otherwise both are identical.
- Values are collected lazily: a value attached with `=` is checked right away,
  a detached one only when the next argument starts. An unknown argument
  discards the error of the argument before it.
- Usage strings in errors list the arguments the user supplied, in order, and
  render supplied positionals as if they were required.
- Suggestions rank candidates by the Jaro similarity of `strsim`, keep the ones
  above `0.7` and order them from least to most similar.
- Help and errors are only coloured when `CLICOLOR_FORCE` is set and non-empty,
  `NO_COLOR` is not, or the stream is a terminal that is not `TERM=dumb`.

## Working on the port

The reference binary is not part of the repository. When it is available, the
most effective way to check a change is to run the same arguments, environment
and standard input through both commands and diff the three observable results:
standard output, standard error and the exit status.

`random`, `distinct` and `pick` draw from the operating system's entropy, so
only their argument handling is reproducible.
