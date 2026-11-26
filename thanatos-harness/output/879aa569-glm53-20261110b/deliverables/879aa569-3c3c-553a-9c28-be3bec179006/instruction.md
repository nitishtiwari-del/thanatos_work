# Migrate html2text from Rust to Java

## Goal

`/workspace` is `jugglerchris/rust-html2text` at `3164eb0d303b63fe66848bd7842e93ac31078ae5` (html2text 0.17.4): a Rust library in `src/` that renders HTML as plain text wrapped to a given width, or as annotated lines for terminals, with CSS support, tables, lists, links, images and a `Config` builder, tested in `src/tests.rs`; the `html2text-cli` program in `html2text-cli/`; and an example, a benchmark, a WASM web demo with its pages site, CI and documentation. Rewrite it as one Java 21 Maven project at the repository root, a `pom.xml` with the library and a command, so that nobody running the `html2text` command can tell it from the reference command.

## The html2text command

`mvn -o -q -DskipTests package` at the repository root builds the project; then `bin/html2text`, an executable file at the repository root, runs the command. The grader builds the project that way, with a limit of 1,200 seconds, and runs the command with `LANG=C.UTF-8` and `TZ=UTC` in a fresh directory, with a standard input that is not a terminal, four runs at a time, and a limit of 60 seconds per run and 2,400 seconds for all runs; a run that exceeds its limit, or has not started when the 2,400 seconds are up, fails.

The command reads all of standard input, decodes it as UTF-8 (each ill-formed sequence becomes U+FFFD, as Rust's `String::from_utf8_lossy` does), splits it at every `\n` and treats every non-empty line as one request, a JSON value parsed with serde_json. For each request, in order, it prints one line to standard output: the response object serialised by `serde_json::to_string` (compact, members in the order shown below), then `\n`. Standard error stays empty. The exit status is 0 when every request succeeded, else 1. `NO_COLOR` is ignored. Any command-line argument is a usage error: the usage text on standard error, nothing on standard output, exit status 2.

A request is a JSON object whose members are read in the order shown for its op; the first problem met is the error of the request, a failing step stops it there, and other members are ignored. `html` is the document, a string handed to the library as its UTF-8 bytes; when `html_bytes` is present, `html` is not read and that array of integers from 0 to 255 gives the raw bytes instead. `width` is a non-negative integer that serde_json reads as a `u64`.

```
{"op":"from_read","html":H,"width":W}                                {"text":S}
{"op":"from_read_with_decorator","decorator":D,"html":H,"width":W}   {"text":S}
{"op":"from_read_rich","html":H,"width":W}                           {"lines":LINES}
{"op":"from_read_coloured","colour_map":M,"html":H,"width":W}        {"text":S}
{"op":"config","config":C,"steps":[STEP...],"call":CALL,"colour_map":M,"html":H,"width":W}
{"op":"parse","config":C,"steps":[STEP...],"output":OUT,"colour_map":M,"html":H,"width":W}
{"op":"parsed_style","html":H}                                       {"text":S}
{"op":"cli","args":[A...],"stdin":S}                                 {"status":N,"stdout":S,"stderr":S}
```

The first four call the library functions of those names, D being `"plain"`, `"trivial"` or `"rich"` (`PlainDecorator`, `TrivialDecorator`, `RichDecorator`). The config op builds a `Config` from C, applies each STEP in order, then calls CALL: `string_from_read`, `lines_from_read`, `coloured`, or `render_to_string`, `render_to_lines`, `render_coloured` on `config.dom_to_render_tree(&config.parse_html(html)?)?`. The parse op renders `html2text::parse(html)`, built with the default configuration, with that `Config` through `render_to_string`, `render_to_lines` or `render_coloured` for OUT `"string"`, `"lines"` or `"coloured"`. Lines calls answer `{"lines":LINES}`, the others `{"text":S}`. In these two ops coloured output takes C `"rich"` only and is the only case that reads `colour_map`, and `steps` may be absent. `parsed_style` renders `html2text::dom_to_parsed_style(&config::plain().parse_html(html)?)`.

C is `"plain"`, `"plain_no_decorate"`, `"rich"` (the `config` functions of those names) or `"trivial"` (`config::with_decorator(TrivialDecorator::new())`). A STEP is an array of a `Config` builder method name and its argument, if any; later elements are ignored: `["add_css",S]`, `["add_agent_css",S]` (both may fail with the library's error), `["max_wrap_width",N]`, `["min_wrap_width",N]` (N a non-negative integer), `["raw_mode",B]`, `["unicode_strikeout",B]`, `["link_footnotes",B]` (B a boolean), `["empty_img_mode",MODE]` (MODE `"IgnoreEmpty"`, `"ShowAlways"`, `"Filename"` or `{"Replace":S}`), and the argument-less `use_doc_css`, `pad_block_width`, `allow_width_overflow`, `no_table_borders`, `fence_tables`, `no_link_wrapping` and `do_decorate`.

M `"test"` is the colour map of the library's tests (`src/tests.rs`), which wraps a span in tags for the colours of its last `Colour` and last `BgColour` annotations; M `"terminal"` is the html2text-cli program's `default_colour_map` (termion escape sequences) with `use_css_colours` true and `no_default_colours` false.

LINES is the array of rendered lines, each an array of its elements: `{"text":S,"tag":[ANN...]}` for a string with its annotations, outermost first, and `{"fragment":NAME}` for a fragment start. With the rich decorator ANN is `"Default"`, `"Emphasis"`, `"Strong"`, `"Strikeout"`, `"Code"`, `{"Link":URL}`, `{"Image":SRC}`, `{"Preformat":B}`, `{"Colour":"#rrggbb"}` or `{"BgColour":"#rrggbb"}`; with the plain and trivial decorators every ANN is `null`.

The cli op runs the repository's html2text-cli program (`html2text-cli/src/main.rs`, default features) with the arguments `["html2text", A...]` and standard input S (absent means empty; `stdin_bytes` supplies raw bytes like `html_bytes`), and reports its exit status, standard output and standard error, decoded like the command's input. `--show-dom`, `--show-render` and `--syntax` are unknown options there, and it opens no files: arguments naming an input or output (`-o`) file make the request a `RequestError`.

A failed request is answered with `{"error":{"name":NAME,"message":MESSAGE}}`. NAME is `JsonError` for a line that is not JSON, with serde_json's error text; `RequestError` for a request that does not follow this protocol, with the messages of the reference source; `TooNarrow`, `CssParseError` or `Fail` for the library's `html2text::Error` variants, with their `Display` text; and `Panic` when the library or the cli program panics, with the panic message.

The reference command `/opt/reference/bin/html2text` is the library at the base commit, with its `css` feature, behind that front end. Its source, `/opt/reference/src/main.rs` with its `Cargo.toml` and `Cargo.lock`, defines every op, member, step, colour map, response, error message, usage text and exit status; read it first. The original code is also at `/opt/original`, so probe the reference as much as you need.

## Behaviour contract

The reference command is the specification. For every request, the Java command must write the same bytes on stdout and on stderr and exit with the same status as the reference, error names and messages included. The behaviour of the library at the base commit with its `css` feature, including its pre-existing defects, and of the Rust standard library and the crates under it (versions in `/opt/reference/src/Cargo.lock`) is part of the contract, in particular:

- documents are decoded and parsed into a tree as html5ever and its tree sink do it, however malformed;
- the display width of text is what the unicode-width crate gives for the strings and characters the library measures;
- requests are parsed and responses serialised as serde_json does it, with its error messages;
- the cli program reads its arguments with argparse, with its usage, help and error texts and exit statuses;
- a panic of the library or of the cli program becomes a `Panic` error with its Rust message, and later requests are still answered.

Not graded: speed within those limits, requests on which the original does not finish within seconds, runs out of memory or overflows its stack, the `css_ext` and `xml` features, the debug renderings of the DOM and the render tree, the interactive `html2term` example, and the WASM web demo with its pages site.

## Scope

The whole repository: the library, the command, the tests, the CI workflow and the documentation. Port the repository's Rust tests to JUnit 5 tests that `mvn -o test` runs offline, covering rendering, CSS and the command. Rewrite `README.md` and the CI workflow under `.github/workflows` for the Maven project, and delete the Rust sources and their tooling: `Cargo.toml`, `Cargo.lock`, `rust.yml`, the Rust files in `src/` (`lib.rs`, `tests.rs`, `css.rs`, `css/`, `render/`, `markup5ever_rcdom.rs`, `macros.rs`, `ansi_colours.rs`), `html2text-cli/`, `html2text-web-demo/`, `pages/` and the workflow that publishes it (`.github/workflows/jekyll-gh-pages.yml`), `benches/`, `examples/` and `.circleci/`. Keep `LICENSE` unchanged and keep `CHANGELOG.md`.

## Constraints

- JDK 21 and Maven 3.9 work offline from the local repository `/opt/m2`; there is no network. The only libraries you may use are the JDK standard library, jsoup 1.21.2 (which you may use for HTML parsing) and JUnit Jupiter 5.11.4 for tests: add no other dependency and copy no other HTML, HTML-to-text, rendering or JSON library into the repository.
- Compute every answer in Java. Never run, embed, wrap or call the reference command, the Rust code or toolchain, or a recording of their outputs, and do not special-case particular inputs.
- The project must build with `mvn -o -q -DskipTests package` from a clean copy of the repository without `.git`, without build output (`target/`) and without the tool directories `.mvn`, `.m2`, `.idea`, `.vscode`, `.settings`, `.gradle`, `.cargo` and `node_modules`, wherever they are.
- Keep the MIT licence and copyright of the original (Chris Emerson) on the Java code ported from it.
- Write idiomatic Java with Javadoc in the spirit of the original's doc comments, following its structure where it helps (HTML parsing, CSS, the render tree, the renderer and its decorators, configuration and the command as their own packages or classes, with shared helpers written once): errors as exceptions or values that are never silently dropped, no crashes on any input, and no debugging output, TODOs, commented-out code, or scratch or backup files.

Read the original code, the reference command and this instruction before large changes. Build and run the tests and compare the command with the reference while you work and again after your last significant change, and fix failures at their cause instead of deleting, skipping or loosening tests. Work offline with the provided toolchain, do not look for grading or solution material outside the repository, avoid destructive actions such as wiping caches, and end with an accurate account of what you changed, checked and left unfinished.

## Context budget

You have a context budget of about 1M tokens for the whole task and your context is never summarised or compacted, so spend it deliberately: read each source file once, taking the notes you need as you go rather than reopening it, and write each file of the port once, in full, after you have planned its contents, instead of rewriting it in many small edits. Compare with the reference through scripts that print only the differences, not the full outputs, and keep build and test commands quiet.

## Scoring

Independent immutable fixtures grade 14 equally weighted behaviour groups of at least 150 runs of the `html2text` command each; every run in a group must match the reference. The groups cover word wrapping and whitespace, the display width of Unicode text, the layout of tables and their borders, cells that span several rows, the parsing of malformed HTML, the raw bytes of documents, the parsing of style sheets, the cascade of style rules, lists and other block structure, links, footnotes and images, annotated and coloured output, configuration steps and calls, the html2text-cli program run through the cli op, and the protocol with its errors. The behaviour score is passed groups / 14. An LLM judge also reviews your final code and your work process against instruction-following, code-quality and process criteria. Reward is 0.8 × behaviour + 0.2 × judge.

An absent migration scores 0: no `pom.xml` at the repository root or no Java source, a project that does not build or has no executable `bin/html2text` after the build, or a command that hands the work to the reference command or the Rust toolchain. Infrastructure failures are verifier errors, not scores.
