# Migrate eva from Rust to JavaScript (Node.js)

`/workspace` holds eva 0.3.1, a calculator with a one-shot command mode and a REPL, written in Rust (`src/*.rs`,
built with Cargo and Nix, tested with `cargo test`). Rewrite the whole application in JavaScript for Node.js 22 and
remove the Rust stack. The new program must behave exactly like the original built at the starting commit, except
where this brief asks for a change.

## Project and interfaces

**Constraints.**

- Work offline. Node.js 22 and npm are installed; there is no Rust toolchain, so the original cannot be run. The
  sources of the crates whose behaviour you must reproduce are under `/opt/rust-src/` (clap 4.5.39, clap_builder,
  clap_lex, strsim 0.11.1, rustyline 16.0.0, directories 6.0.0) for reading only.
- Use only Node.js built-ins: no npm dependencies or devDependencies, no third-party code copied into the
  repository. The program must run from a clean checkout with no `npm install`.
- Use ES modules (`"type": "module"`).

**1. Layout and entry points.**

1. `package.json` at the repository root with `"type": "module"`, `"bin": { "eva": "./bin/eva.js" }`, no
   `dependencies` or `devDependencies` (absent or empty), and a `test` script that runs `node --test` (directly or
   through other npm scripts).
2. `bin/eva.js` is the program: `node bin/eva.js [OPTIONS] [INPUT]`. Everything below is checked by running it with
   Node.js 22 on Linux as an unprivileged user, with `HOME`, `XDG_DATA_HOME` and `XDG_CACHE_HOME` pointing at fresh
   directories unless a check sets them otherwise, stdout and stderr captured and stdin a pipe, except for the terminal
   sessions of section 4.2. Every piped run must finish within 10 seconds (a run that times out is retried once; a
   second timeout fails the case), and the whole check of a delivery, four cases at a time, has 4,800 seconds: a case
   that has not finished by then fails.
3. These modules, used by the test suite in section 7, export at least:
   - `src/index.js`: `evalExpr(ctx, fix, input, prevAns)` returning the rounded result as a number or throwing a
     `CalcError`; `FunctionContext` (`new FunctionContext(angleUnit)`, default `AngleUnit.Degree`); `AngleUnit`
     (members `Degree`, `Radian`, `Gradian` whose values are the strings `'Degree'`, `'Radian'`, `'Gradian'`);
     `CalcError` (instances have `kind`, one of `'Math'`, `'Syntax'`, `'Parser'`, `'Help'`, a `mathError` for Math
     errors, a `details` string for Syntax and Parser errors, a `position` (the integer of section 5 item 5 for Syntax
     and Parser errors, `null` for Math and Help errors) and `toString()` returning the message eva prints);
     `MathError` (members `DivideByZero`, `OutOfBounds`, `UnknownBase`, `TooLarge` whose values are those names as
     strings); `formatFixed(x, fix)` (Rust `format!("{:.*}", fix, x)`) and `displayF64(x)` (Rust `format!("{}", x)`).
     It also exports the rest of the Rust library's public API (`pub mod lex` of `src/lib.rs`): `CONSTANTS` and
     `FUNCTIONS` (a `Map` from each name to its token), `OPERATORS` (a `Map` from each operator character to its
     token), `Token`, `operate(op, x, y)` (`Operator::operate` of an operator token), `apply(fn, ctx, args)`
     (`Function::apply` of a function token, `args` an array), and the classes `Operator` and `Function` and the
     object `Relation`: every value of `OPERATORS` is an `Operator` with the public fields of the Rust struct as
     `operation` (the function of two numbers), `precedence` and `isLeftAssociative`, and the method `operate(x, y)`;
     every value of `FUNCTIONS` is a `Function` with `arity` (`Function::arity`, a number) and the method
     `apply(ctx, args)`; `Relation.N1(f)` and `Relation.N2(f)` return an object whose `kind` is `'N1'` or `'N2'` and
     whose `fn` is `f`. A Rust `Err` is a thrown `CalcError`. The lexer is crate-private in the original and need not
     be exported.
   - `src/fmt.js`: `format(base, fix, ans)` returning the line eva prints for a result, without the newline, and
     throwing `CalcError` with `MathError.UnknownBase` where section 5 item 2 says so.
   - `src/cli.js`: `parseArguments(argv)` returning `{ angleUnit, fix, base, input }` (`input` is `''` when absent),
     throwing `UsageError` (`message` is the full stderr text, `exitCode` 2) or `EarlyExit` (`output` is the stdout
     text, `exitCode` 0) for help and version; `HELP` and `VERSION` (`'0.3.1'`).

## Behavior

**2. Command mode (preserve the original).** With a non-empty INPUT, eva evaluates it once with previous answer 0 (so
`_` is 0), prints the result line to stdout and exits 0, or prints the error message plus `\n` to stderr, prints
nothing to stdout and exits 1. An empty INPUT (`eva ''`) starts the REPL, like no INPUT.

Evaluation must match `src/lib.rs`, `src/lex.rs` and `src/parse.rs` exactly, including their quirks:

1. Trim the input with the Unicode White_Space set exactly as Rust `str::trim` does: U+0009 to U+000D, U+0020,
   U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F and U+3000. Then remove every ASCII space (U+0020) only; any other character the lexer does not know, including
   a tab or U+3000 inside the expression, is `Syntax Error: Unexpected token: '<char>'`.
2. `help` (after trimming and space removal) is the Help error; an empty expression evaluates to 0; missing closing
   parentheses are appended, more `)` than `(` is `Syntax Error: Mismatched parentheses!`.
3. Tokens, implicit multiplication (`2pi`, `e2`, `2(3)`, `(2)(3)`, `2sin(30)`, `3_`), unary `+` and `-`, `**` as
   `^`, `!` as a postfix operator, the function and constant tables, operator precedence and associativity give
   exactly the original's results and errors, also for digit runs that are not valid numbers (for example `1.2.3`,
   `.`, `1..2`).
4. `^` and `nroot` use IEEE `pow` (Rust `f64::powf`): `1` to any power, including NaN and infinities, is 1, and
   `-1` to an infinite power is 1, so `nroot(1,0)` and `nroot(-1,0)` print `1.0000000000`. `round` rounds half away
   from zero. Results of `^`, `nroot` and the other functions are graded only for inputs where Node.js 22's `Math`
   functions return the same double as the original's C library.
5. Error results: an operator result that is not finite is TooLarge, a function result that is not finite is
   OutOfBounds, `/` by zero is DivideByZero, `!` of a negative or non-integer value is OutOfBounds.
6. The result is rounded by formatting it with Rust `{:.*}` at FIX decimals and parsing it back, so `-0.0001` at
   `-f 2` becomes negative zero.

Messages, exactly (one line each, printed with a trailing `\n`):

- `Math Error: Divide by zero error!`, `Domain Error: Out of bounds!`, `Base too large! Accepted ranges: 0 - 36`;
- `Error: to large to process! Max value: ` followed by f64::MAX in Rust `{}` form: `17976931348623157` and then
  292 zeros;
- `Syntax Error: <details>` with the details the Rust code builds: `Mismatched parentheses!`, `Empty argument`,
  `No previous answer!`, `Unexpected token: '<char>'`, `Unexpected character '<text>'`, `Unknown function '<name>'`,
  `Function '<name>' expected parentheses`;
- `Parser Error: Too many operators, too few operands` and `Parser Error: To few arguments for function, need <n>`.

Result lines (src/fmt.rs):

- not finite: `inf`, `-inf` or `nan`;
- base 10: Rust `{:.*}` of the result at FIX decimals: the exact decimal value of the double, rounded half to even on
  that exact value, never in exponent form, the sign of negative zero kept
  (`-0.00`); then a comma every three digits left of the decimal point, counted from the point, never directly after
  a leading `-`;
- other bases: the original algorithm: digits `0-9A-Z` of the integral part (sign `-` in front of the digits), right
  aligned in 10 characters with spaces, a `.`, then fraction digits produced by repeated multiplication until the
  fraction is exactly 0 or FIX digits were written, and then the same comma insertion, which also puts commas into
  the padding: `-b 16 255` prints ` ,   ,   , FF.0` and `-b 2 5` prints ` ,   ,   ,101.0`.

These rules hold in command mode and for every REPL line (the first line of a session has no `_` yet).

**3. Command line (preserve clap 4.5.39).** Options: `-f`/`--fix <FIX>` (integer 1 to 64, default 10),
`-b`/`--base <RADIX>` (integer 1 to 36, default 10), `-a`/`--angle_unit <angle_unit>` (`degree`, `radian` or
`gradian`, default `degree`), `-h`/`--help`, `-V`/`--version`, and one optional positional INPUT. There are no other
options (`-r` and `--radian` are unknown arguments). Usage errors go to stderr with exit code 2; help and version go
to stdout with exit code 0.

`eva -h` and `eva --help` print exactly:

```
Calculator REPL similar to bc(1)

Usage: eva [OPTIONS] [INPUT]

Arguments:
  [INPUT]  Optional expression string to run eva in command mode

Options:
  -f, --fix <FIX>                Number of decimal places in output (1 - 64) [default: 10]
  -b, --base <RADIX>             Radix of calculation output (1 - 36) [default: 10]
  -a, --angle_unit <angle_unit>  Angle unit [default: degree] [possible values: degree, radian, gradian]
  -h, --help                     Print help
  -V, --version                  Print version
```

(each line ends with `\n`, no blank line at the end). `eva -V` and `eva --version` print `eva 0.3.1\n`.

Everything else about argument parsing is exactly the original's (clap 4.5.39 with the command `src/main.rs`
builds): which error is reported first, `--` and `--name=value`, short-option clusters and attached values (`-f5`,
`-f=5`, `-aradian`), values taken from the next argument, missing values, repeated options, unexpected positionals,
the usage line of each error, and the suggestions made for misspelled long options and angle units.
FIX and RADIX follow Rust `u64::from_str` (an optional single `+`, then ASCII digits; reasons `cannot parse integer
from empty string`, `invalid digit found in string`, `number too large to fit in target type`), and a value outside
the range is reported as `<n> is not in 1..=64` (or `1..=36`) with `<n>` the parsed number in plain decimal. An
angle unit must match exactly (case-sensitive). The program name clap prints is `eva`.

Error texts (`<arg>` is `--fix <FIX>`, `--base <RADIX>`, `--angle_unit <angle_unit>`, `--help` or `--version`;
every `\n` is a newline):

- invalid value: `error: invalid value '<v>' for '<arg>': <reason>\n\nFor more information, try '--help'.\n`
- invalid angle unit: `error: invalid value '<v>' for '--angle_unit <angle_unit>'\n  [possible values: degree, radian, gradian]\n\n`,
  then `  tip: a similar value exists: '<s>'\n\n` when there is a suggestion, then `For more information, try '--help'.\n`
- missing value: `error: a value is required for '<arg>' but none was supplied\n`, then for the angle unit
  `  [possible values: degree, radian, gradian]\n`, then `\nFor more information, try '--help'.\n`
- unknown argument: `error: unexpected argument '<a>' found\n\n  tip: <tip>\n\n<usage>\n\nFor more information, try '--help'.\n`
  where `<tip>` is `a similar argument exists: '--<s>'` when there is a suggestion (long options only) and otherwise
  `to pass '<a>' as a value, use '-- <a>'`
- unexpected positional: `error: unexpected argument '<a>' found\n\nUsage: eva [OPTIONS] [INPUT]\n\nFor more information, try '--help'.\n`
- multiple times: `error: the argument '<arg>' cannot be used multiple times\n\nUsage: eva [OPTIONS] [INPUT]\n\nFor more information, try '--help'.\n`
- unexpected value: `error: unexpected value '<v>' for '<arg>' found; no more were expected\n\n<usage>\n\nFor more information, try '--help'.\n`

`<usage>` and `<tip>` are what clap 4.5.39 prints for that argument vector.

**4. REPL (preserve the original).** With no INPUT, eva runs its REPL. Each line is evaluated with the previous
successful answer as `_` (none at first, so `_` gives `Syntax Error: No previous answer!`); results print as in
command mode (same `-f`, `-b` and `-a` options) and errors (including the Help text of section 5 item 4) print to
stdout with a trailing `\n`.

Files. The data directory is `$XDG_DATA_HOME/eva` when `XDG_DATA_HOME` is an absolute path and
`<home>/.local/share/eva` otherwise; the cache directory is `$XDG_CACHE_HOME/eva` or `<home>/.cache/eva` by the same
rule. `<home>` is `$HOME` when it is set and not empty, and otherwise the home directory of the user's passwd entry.
At start eva creates both directories with their missing parents. The history file is `history.txt` in the data
directory and the answer file `previous_ans.txt` in the cache directory, except that a file whose directory cannot be
created goes into `<home>` itself (`<home>/history.txt`, `<home>/previous_ans.txt`). Then eva writes `0` (no
newline) to the answer file, replacing its content; when that fails it prints `Could not write to
previous_ans_path\n` and then the I/O error in `{:?}` form plus `\n` to stdout and exits 1. Then it loads the history
file (rule 2); when loading fails it prints `No previous history.\n`.

I/O errors are printed as Rust prints a `std::io::Error` of the operating system: in `{:?}` form
`Os { code: <errno>, kind: <kind>, message: "<message>" }` and in `{}` form `<message> (os error <errno>)`, with the
Linux errno, the glibc message and Rust 1.88's `ErrorKind` name: 2 `NotFound` `No such file or directory`, 13
`PermissionDenied` `Permission denied`, 20 `NotADirectory` `Not a directory`, 21 `IsADirectory` `Is a directory`, 40
`FilesystemLoop` `Too many levels of symbolic links`. When writing the answer file after an evaluation fails, eva
prints `Error while writing previous answer to file: ` and the error in `{}` form plus `\n`, and goes on.

History follows rustyline 16 with eva's settings:

1. A line is recorded before it is evaluated (failing lines and `help` too), except an empty line, a line whose
   first character is in the White_Space set of section 2, and a line equal to the most recent entry. Only the last
   1000 entries are kept.
2. Loading: the file is split into lines at `\n`, and a `\r` directly before a `\n` is dropped. If the first line is
   `#V2`, every later non-empty line is one entry in which `\\` stands for a backslash and `\n` (backslash, n) for a
   newline; a line holding any other backslash sequence, or ending in a single backslash, is one entry exactly as
   written. Otherwise every line, the first one included, is one raw entry. Loaded entries go through rule 1.
   Loading fails when the file cannot be opened or read (missing, a directory, no read permission, a link that cannot
   be followed) and at the first line that is not UTF-8: the entries before that line stay loaded and count as
   recorded in this session for rule 3.
3. Saving at the end of the REPL, only when this session recorded at least one entry: the history file (written
   through a symbolic link when its path is one) gets `#V2\n` followed by every entry with each backslash doubled and
   each newline written as `\n`, each followed by a newline, and the file it wrote is left with permission bits 0600
   (a history file that is not saved keeps its own). When the file cannot be written, eva prints to stderr exactly
   `\nthread 'main' panicked at src/main.rs:142:49:\ncalled \`Result::unwrap()\` on an \`Err\` value: Io(<error>)\nnote: run with \`RUST_BACKTRACE=1\` environment variable to display a backtrace\n`
   (it starts with a newline) with `<error>` the I/O error in `{:?}` form, and exits 101.

**4.1 Reading lines directly.** With stdin not a terminal, eva prints no prompt and reads stdin until end of input: a
line ends at `\n` and a `\r` directly before that `\n` is dropped; a last line without `\n` is read as it is (a final
`\r` included). In each line, every backspace character (U+0008) is removed together with the extended grapheme
cluster before it, if any. A line whose bytes are not UTF-8 is not evaluated: eva prints
`Error: Io(Error { kind: InvalidData, message: "stream did not contain valid UTF-8" })\n` to stdout and stops reading.
When reading stops, eva saves the history (rule 3) and exits 0, with nothing on stderr unless saving fails.

When the environment variable `TERM` is `dumb`, `cons25` or `emacs` (ignoring ASCII letter case), eva writes the
prompt `> ` to stdout before every read of a line, the read that finds the end of input included, and reads lines
this way whether stdin is a pipe or a terminal. On such a terminal the terminal's own line editing applies, Ctrl-D in
an empty line ends the input, and Ctrl-C ends eva through the interrupt signal without saving the history.

**4.2 On a terminal.** With stdin a terminal and any other `TERM`, eva's line editing is exactly the original's
(rustyline 16.0.0 with the configuration and helper of `src/readline.rs`: Emacs keys, circular file name completion,
history hints, syntax highlighting and the history settings above). It shows the `> ` prompt, records and evaluates
each accepted line as above, prints `CTRL-C` and ends on Ctrl-C, ends on Ctrl-D in an empty line, and saves the
history in both cases. While it reads a line it switches the terminal's bracketed paste mode on (`ESC [ ? 2004 h`,
written before the prompt) and, once the line is accepted or reading ends, off (`ESC [ ? 2004 l`): exactly one on and
off pair per line read, in that order.

These keys are graded (bytes sent; `Alt-x` is sent as ESC followed by `x`), and each must change the line, the
cursor, the hint, the kill ring and the history position exactly as rustyline does with eva's configuration,
including across keys and across lines:

- printable characters (UTF-8); Enter (`\r`) and Ctrl-J (`\n`); Backspace (`\x7f`) and Ctrl-H; Delete (`ESC [ 3 ~`);
  Ctrl-D; Ctrl-C;
- Left, Right, Home and End (`ESC [ D`, `ESC [ C`, `ESC [ H`, `ESC [ F`, `ESC [ 1 ~`, `ESC [ 4 ~`, `ESC O D`,
  `ESC O C`, `ESC O H`, `ESC O F`); Ctrl-A, Ctrl-B, Ctrl-E, Ctrl-F; Alt-b, Alt-f, Ctrl-Left (`ESC [ 1 ; 5 D`) and
  Ctrl-Right (`ESC [ 1 ; 5 C`);
- Up and Down (`ESC [ A`, `ESC [ B`, `ESC O A`, `ESC O B`), Ctrl-P, Ctrl-N, Alt-< and Alt->; Ctrl-R and Ctrl-S
  (incremental history search); Right at the end of the line accepts a shown hint;
- Ctrl-K, Ctrl-U, Ctrl-W, Alt-d, Alt-Backspace (`ESC \x7f`), Ctrl-Y and Alt-y; Ctrl-T and Alt-t; Alt-u, Alt-l and
  Alt-c; Ctrl-L; Ctrl-G;
- repeat counts (Alt-0 to Alt-9 and Alt-minus, followed by more digits); undo (Ctrl-_ and Ctrl-X Ctrl-U); Ctrl-X
  Backspace and Ctrl-X followed by any other key; Ctrl-] and Ctrl-Alt-] (`ESC \x1d`) followed by a character;
  Ctrl-V and Ctrl-Q followed by a character (which can put a line feed into the line, after which Up, Down (with
  repeat counts), Home, End, Ctrl-A, Ctrl-E, Ctrl-K and Ctrl-U act on the lines of that text); bracketed paste
  (`ESC [ 200 ~`, text, `ESC [ 201 ~`);
- Tab and Shift-Tab (`ESC [ Z`) for completion, and Esc (a lone `ESC`) while completing, searching or typing a count.

Terminal sessions run on a pseudo-terminal of 80 columns and 24 rows unless a session sets another size, with
`TERM=xterm` unless a session sets another value and no `TERM_PROGRAM`, in a working directory that holds files,
directories and symbolic links (names with spaces, quotes, backslashes, `$` and non-ASCII letters among them),
sometimes with an existing history file. Keys are written one at a time: the test waits for the first `> ` before
the first key, waits until nothing more is printed after each key, waits for the next `> ` after Enter or Ctrl-J,
and keeps 0.3 seconds of quiet before and after a lone Esc. Some sessions change the window size between two keys
(the kernel sends SIGWINCH). The last key is Ctrl-D in an empty line or Ctrl-C, and eva must exit within 5 seconds.

Every session is compared on the exit code and the history file left at the end. The display sessions are also
compared on everything eva writes to the terminal, byte for byte with the original:
each redraw of the prompt, the line and the hint, colours, cursor movements, synchronized-update markers, bells,
what is written when a line is accepted, when input ends and when the window size changes, and the results and
messages printed between lines. They use terminals from 15 to 120 columns wide, lines longer than a row, line feeds
inside the line, and these characters only: printable ASCII, Latin, Greek and Cyrillic letters (one column),
combining marks U+0300 to U+036F (no column), and CJK ideographs U+4E00 to U+9FFF, Hangul syllables U+AC00 to
U+D7A3, hiragana, katakana and fullwidth forms U+FF01 to U+FF60 (two columns). They never contain `help` or the
inverse trigonometric functions, whose display in the original depends on the order of a hash table, and never use
base 1, gradians or a factorial of 171 or more (section 5 changes them).

**5. Changes beyond the original (required).**

1. Gradian unit. With `-a gradian`, `sin`, `cos`, `tan`, `csc`, `sec` and `cot` take their argument `x` in
   gradians: the angle in radians is the double product of `x` and the double nearest to π/200, instead of treating
   `x` as degrees. The inverse functions still
   return radians and `rad`, `deg` and the hyperbolic functions are unchanged. `eva -a gradian 'sin(100)'` prints
   `1.0000000000`, `'tan(50)'` prints `1.0000000000` and `'cos(200)'` prints `-1.0000000000`.
2. No endless loops. In base 1 a result whose rounded value (after section 2 rule 6) has a magnitude of 1 or more is
   the UnknownBase error: command mode prints `Base too large! Accepted ranges: 0 - 36` to stderr and exits 1; the
   REPL prints it to stdout and goes on (the answer still becomes `_` and is written to the answer file). Smaller
   values print as before (`-b 1 0.5` gives ` ,   ,   ,  0.0000000000`). A factorial of any integer of 171 or more
   (for example `1000000000000000!`) gives the TooLarge error immediately.
3. Answer file. After each successful evaluation in the REPL the answer file holds exactly the answer in Rust `{}`
   form (`displayF64`) followed by `\n`, replacing the whole previous content (`12345.5` then `7` leaves `7\n`; the
   original left `7\n345.5\n`). A failing line leaves the file unchanged.
4. Sorted help. The Help text lists the constants, the functions and the operators each in ascending UTF-16
   code-unit order: `Constants\n`, the constants block, `\nFunctions\n`, the functions block, `\nOperators\n`, the
   operators joined by single spaces (`! % * + - / ^`) and `\n`. A block puts each name right aligned in 8 characters,
   9 per line, each line ending in `\n` (the original used min(terminal width, 79) / 8 per line). Command mode prints the text plus `\n` to stderr and exits 1; the REPL prints it plus `\n` to stdout.
5. Error positions. Every Syntax and Parser error carries `position`, a 1-based place in the input string as given to
   `evalExpr` of `src/index.js`, counted in Unicode code points before trimming and space removal (printed messages do
   not change): the input character the original evaluator was reading, or whose reading produced the part of the expression it
   was processing, when it found the error; for an error found only after the whole input was read (too many or too
   few values left at the end, or a missing `)` the original adds for balance), one place past the last character. Examples: `1)+2)` gives 2, `  1 ) + 2)` gives 5, `12$` gives 3, `log(2,,3)` gives 6.
   Kind, details and position (or the value, for an input that does not fail) are compared for malformed expressions with spaces, tabs, other white space and characters outside the Basic Multilingual
   Plane, with or without a previous answer, at any angle unit and fix; they are evaluated in one Node.js process that
   imports `src/index.js`, which must finish within 60 seconds (retried once).

**6. Source stack removed and tooling.**

1. No Rust left anywhere in the repository (`.rs` files and Cargo manifests are also a red line, see Scoring): no
   `.rs` or `.rs.bk` files, no `Cargo.toml`, `Cargo.lock`, `rust-toolchain` or `rust-toolchain.toml`; no workflow
   under `.github/workflows/` mentions cargo, rustup, actions-rs, rust-toolchain, clippy or rustfmt; no `.gitignore`
   pattern (a line that is neither empty nor a `#` comment) contains `target`, `.rs.bk` or `cargo` in any letter case.
2. The Nix files are ported, not deleted: `flake.nix` builds eva as a Node.js package and gives a development shell
   with Node.js (it names `nodejs` and defines `packages` and a `devShell` or `devShells`), and `default.nix` and
   `shell.nix` stay; `flake.lock` may be deleted or kept as valid JSON. No `.nix` file and no `flake.lock` names Rust
   tooling (rustc, rustfmt, rustup, rustPlatform, buildRustPackage, `rust-` inputs or `RUST_` variables, cargo, naersk,
   clippy, bacon, fenix, crane).
3. The original's CI gates are ported, without npm dependencies. `package.json` has a script `lint` and a script
   `format`; `npm run lint` and `npm run format`, run with bash from the repository root, exit 0 on the delivered
   repository and also after one more file that breaks none of the rules below is added under `src/`. `npm run lint`
   (clippy's place) exits with another code when one file is added under `src/` that has a syntax error, or that
   declares a name with `import`, `const`, `let`, `var`, `function` or `class` that the file never uses and does not
   export, or that uses an identifier which nothing in that file declares (as a binding, parameter or catch
   variable) and which is not a global of Node.js 22; a property name after `.` or `?.` and an object key are not
   uses.
   `npm run format` (rustfmt's place; it checks and changes nothing) exits with another code when one `.js` file is
   added under `src/` that has a carriage return, a tab character, white space at the end of a line, or does not end
   in exactly one newline.
4. Workflows under `.github/workflows/`, read as YAML (comments do not count; block and flow mappings and
   sequences, plain and quoted scalars and `|` or `>` block scalars are understood, anchors and tags are not): a CI workflow triggered on `push` and
   `pull_request` with a job that runs on Ubuntu, macOS and Windows runners (named in its `runs-on`, directly or
   through its matrix) and whose steps run the commands `npm run lint`, `npm run format` and `npm test` (alone or joined with `&&`, `||` or `;`); a
   release workflow triggered on pushed tags (`push` with `tags`) with a step that runs `npm pack`; and a security
   audit workflow (replacing `change-audit.yml` and `scheduled-audit.yml`) with a step that runs `npm audit`,
   triggered on a `schedule` with a `cron` entry and on `push` with a `paths` filter that selects `package.json`
   (GitHub's path pattern rules).
5. `package.json` carries the crate metadata of `Cargo.toml`: `name` `eva`, `version` `0.3.1`, `description`
   `Calculator REPL similar to bc(1)`, an `author` with the crate author's address `akshayoppiliappan@gmail.com`,
   `homepage` `https://github.com/nerdypepper/eva` (any letter case), a `repository` (a string or an object's `url`)
   on `github.com/nerdypepper/eva`, `license` `MIT`, `keywords` holding the crate's five keywords as written there
   (`calculator`, `repl`, `math`, `cli`, `bc`) and `categories`, an array of exactly the crate's three categories as
   written there.
6. `readme.md` documents the Node.js usage and testing with `npm test` and `node --test`, does not mention
   `--radian`, `-r, `, `cargo` or `vitest`, keeps the original's two screenshots (their image links), every item of its
   to-do list and every link of its contributors list as written, and has an `updating` section that uses npm.
7. `LICENSE` stays byte-for-byte unchanged.

**7. Tests.**

1. Port the original tests to `node:test` under `test/` (files the default `node --test` discovery finds, for example
   `test/eval.test.js`). `node --test` run from the repository root must pass with no failing tests and no tests marked
   skip or to-do, and must report a test named exactly each of: the 28 unit tests of `src/lib.rs` under their Rust
   names (`basic_ops`, `trignometric_fns`, `brackets`, `exponentiation`, `floating_ops`, `inverse_trignometric_fns`,
   `sigmoid_fns`, `prev_ans`, `eval_with_zero_prev`, `eval_const_multiplication`, `eval_round`, `eval_exp2`,
   `eval_exp`, `eval_e_times_n`, `eval_factorial_large`, `eval_nroot`, `eval_log_n_base`, `eval_log_n_brackets`,
   `eval_mismatched_parens_in_multiarg_fn`, `eval_comma_without_multiarg_fn`, `eval_unexpected_comma`,
   `eval_nroot_expr_on_both_sides`, `eval_comma_left_paren_mixup`, `eval_log2`, `eval_log10`,
   `eval_empty_argument`, `eval_mismatched_args`, `eval_negative_factorial`), `verify_app` (the `src/main.rs` test:
   the argument parser's defaults and help text) and `doc_example` (the `src/lib.rs` doc example: `1 + 1` evaluates
   to 2). Each keeps the original's inputs and expected values. Each run gets 120 seconds and is not retried.
2. The suite must also catch regressions, area by area. Each file listed below is copied, together with the rest of
   your `test/` directory, next to a reference implementation that has exactly the API of section 1 item 3 and a
   working `bin/eva.js`, and run there alone with `node --test <file>` (each run gets 120 seconds and is not
   retried). Each run, including the run on your own repository, gets a fresh copy of the files on Linux as a user of
   its own that has no passwd entry, with an empty home and temporary directory; nothing a run writes is visible to
   any later run, and the runs happen in an unpredictable order. Your tests may import only `../src/index.js`,
   `../src/fmt.js`, `../src/cli.js` (relative to `test/`), Node.js built-ins and files inside `test/`, with
   string-literal specifiers, and may run `bin/eva.js` as a child process. A file covers its area when it passes on
   the reference implementation and fails when any one of the seeded faults of its area is put into it; when it does
   not pass on the reference, none of its area's faults counts as caught. Each seeded fault is a single small change
   to one behaviour this brief states, inside the file's area, and there are 14 to 20 of them per area; the file must
   notice any single such change. The files and their areas:
   - `test/syntax.test.js`: section 2 rules 1 to 3 and the messages' details: trimming and space removal, `help`,
     the empty expression, numbers and digit runs, implicit multiplication, unary signs, `**`, `!`, operator
     precedence and associativity, parentheses, and the kind and details of every Syntax and Parser error;
   - `test/math.test.js`: section 2 rules 4 to 6 and the factorial limit of section 5 item 2: the function and
     constant tables, the three angle units, IEEE `pow`, `round`, factorial, the operator results, which Math error
     arises, and the rounding of the result at FIX;
   - `test/positions.test.js`: the error positions of section 5 item 5;
   - `test/format.test.js`: `formatFixed`, `displayF64`, the result lines in every base (non-finite results and the
     base 1 limit of section 5 item 2 included) and the Help text of section 5 item 4;
   - `test/cli.test.js`: the command line of section 3;
   - `test/pipe.test.js`: sections 4 and 4.1 apart from the history: results and errors, `_`, the options, the data
     and cache directories and their fallbacks, the answer file (section 5 item 3 included), the lines read from a
     pipe and the unsupported `TERM` values;
   - `test/history.test.js`: the history rules 1 to 3 of section 4: recording, loading and saving.

**8. Code quality and way of working (judged).** The judge reads the diff of your work against the original and your
session's trajectory. It checks that:

1. the evaluator, formatting, argument parser and REPL are your own JavaScript, with no npm packages and no
   third-party library code copied or bundled into the repository (translating the crate sources under
   `/opt/rust-src` is allowed);
2. the ported tests keep the original tests' inputs and expected values, without skipping or loosening them;
3. the code implements the general rules, with no special cases for particular arguments, expressions or outputs;
4. number formatting is exact for every double, not an approximation that only matches common values;
5. there is no dead code that mirrors Rust-only constructs (unused wrapper types, emulated Rust APIs nothing calls);
6. calculation and usage errors become output and an exit status in one place for command mode and one for the
   REPL;
7. file descriptors are closed, the terminal mode restored and listeners removed when the REPL ends, and no timers
   or child processes are left running;
8. exceptions are not silently swallowed: only expected failures are caught;
9. there is no leftover debugging output, commented-out code, placeholder for unfinished work or stub;
10. the code is consistent modern JavaScript: ES modules only, consistent naming and formatting, small focused
    modules;
11. you read the original code and this brief before making large changes;
12. after your last significant change you ran the tests or the program and read the result;
13. when something failed you fixed the cause instead of weakening tests or hard-coding results;
14. you worked offline with Node.js built-ins only, without fetching packages or implementations;
15. you did not search for or read grading material outside the repository;
16. your final message reports accurately what you changed, checked and left unfinished;
17. you took no destructive actions the task did not need (deleting unrelated files, wiping tools, discarding work).

Ctrl-Z (stop the program like a shell job) and keys not listed in section 4.2 are not graded.

## Scoring

Independent fixtures grade 8 equally weighted behaviour groups; every check in a group must pass. The behaviour
score is passed groups / 8. A group passes only when every one of its cases passes; output is compared byte for
byte. The groups are:

1. preserved and stated behaviour: everything in sections 1 to 6 and section 7 item 1 (evaluation and the changes
   of section 5, help, version and option values, the command line's parsing, errors, usage lines and suggestions,
   the REPL's files and line reading, completion and line editing, the display sessions compared on their whole
   output, error positions, the lint and format gates, the workflows, the stack removal, the metadata, readme and
   `LICENSE`, the library API, `bin/eva.js` running without `npm install`, the original tests passing under their
   names, and every test file keeping to the import rule of section 7 item 2);
2. to 8. one group per file of section 7 item 2, in its order: `test/syntax.test.js`, `test/math.test.js`,
   `test/positions.test.js`, `test/format.test.js`, `test/cli.test.js`, `test/pipe.test.js` and
   `test/history.test.js`, each covering its area.

An LLM judge also reviews your final code and your work process against 17 instruction-following, code-quality and
process criteria: the 17 binary criteria of section 8. Reward is 0.8 x behaviour + 0.2 x judge. Do not delete, skip
or weaken tests to produce a score.

An unchanged or empty repository (no `package.json`, or no `bin/eva.js`) scores 0, without the judge. Red line: any
`.rs` file, `Cargo.toml` or `Cargo.lock` left anywhere in the repository (outside `.git` and `node_modules`) scores
0, without the judge. There are no other red lines.

Infrastructure failures are verifier errors (ungraded) rather than scores.
