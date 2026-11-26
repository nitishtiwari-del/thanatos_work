# sqlfmt

[![Test](https://github.com/tconbeer/sqlfmt/actions/workflows/test.yml/badge.svg?branch=main&event=push)](https://github.com/tconbeer/sqlfmt/actions/workflows/test.yml)
![Runs on Linux | MacOS | Windows](https://img.shields.io/badge/runs%20on-Linux%20%7C%20MacOS%20%7C%20Windows-blue)

sqlfmt formats your dbt SQL files so you don't have to. It is similar in nature to black, gofmt,
and rustfmt (but for SQL).

1. **sqlfmt promotes collaboration.** An auto-formatter makes it easier to collaborate with your team and solicit contributions from new people. You will never have to mention (or argue about) code style in code reviews again.
2. **sqlfmt is fast.** Forget about formatting your code, and spend your time on business logic instead. sqlfmt processes hundreds of files per second and only operates on files that have changed since the last run.
3. **sqlfmt works with Jinja.** It formats the code that users look at, and therefore doesn't need to know anything about what happens after the templates are rendered.
4. **sqlfmt integrates with your workflow.** As a single static binary, it's easy to install locally on any OS and run in CI. Plays well with dbt, pre-commit, SQLFluff, VSCode, and GitHub Actions.

sqlfmt is not configurable, except for line length. It enforces a single style. sqlfmt maintains comments and some extra newlines, but largely ignores all indentation and line breaks in the input file.

sqlfmt is not a linter. It does not parse your code into an AST; it just lexes it and tracks a small subset of tokens that impact formatting. This lets us "do one thing and do it well:" sqlfmt is very fast, and easier to maintain and extend than linters that need a full SQL grammar.

For now, sqlfmt only works on `select`, `delete`, `grant`, `revoke`, and `create function` statements (which is all you need if you use sqlfmt with a dbt project). It is being extended to additional DDL and DML. Visit [this tracking issue](https://github.com/tconbeer/sqlfmt/issues/262) for more information.

## Documentation

Please visit [docs.sqlfmt.com](https://docs.sqlfmt.com) for more information on Getting Started, Integrations, the sqlfmt Style, and an API Reference. Or keep reading for an excerpt from the full docs.

### Installation

#### Try it first

Want to test out sqlfmt on a query before you install it? Go to [sqlfmt.com](https://sqlfmt.com) to use the interactive, web-based version.

#### Recommended installation: use cargo

sqlfmt is a command-line tool that is built in Rust and runs on MacOS, Linux, and Windows.
Install it with [cargo](https://doc.rust-lang.org/cargo/getting-started/installation.html):

```bash
cargo install shandy-sqlfmt
```

This builds the `sqlfmt` executable and puts it on your `PATH` (in `~/.cargo/bin`).

Test the installation; run sqlfmt with no arguments:

```bash
sqlfmt
```

You should see some ASCII art and help text.

#### Other installation options

1. **Build from source**

    After [installing Rust](https://www.rust-lang.org/tools/install) 1.98 or above:

    ```bash
    git clone https://github.com/tconbeer/sqlfmt.git
    cd sqlfmt
    cargo install --path .
    ```

2. **Use Docker**

    You can skip installation altogether and pull the official Docker image instead. See [the docs](https://docs.sqlfmt.com/getting-started/using-container) on running sqlfmt in a container.

### Using sqlfmt

> [!WARNING]
> **sqlfmt may not always produce the formatted output you want.** It might even break your SQL syntax. It is **highly recommended** to only run sqlfmt on files in a version control system (like git), so that it is easy for you to revert any changes made by sqlfmt. On your first run, be sure to make a commit before running sqlfmt.
>
> For more on sqlfmt's maturity see [Maturity and Stability](https://sqlfmt.com/docs/versioning/).

sqlfmt is a command-line tool. It works on any posix terminal and on Windows Powershell.

To list commands and options:

```bash
sqlfmt --help
```

If you want to format all `.sql` and `.sql.jinja` files in your current working directory (and all nested directories), simply type (note the trailing `.`, denoting the current directory):

```bash
sqlfmt .
```

If you don't want to format the files you have on disk, you can use the `--check` or `--diff` options. sqlfmt will exit with code 1 if the files on disk are not properly formatted:

```bash
sqlfmt --check .
sqlfmt --diff .
```

sqlfmt can also format code passed through standard input (`stdin`) by passing `-` as the files argument. The formatted code will be output to `stdout` (all other output from sqlfmt is routed to `stderr`):

```bash
echo "select 1" | sqlfmt -
```

Every option can also be set with an environment variable named after it, like `SQLFMT_LINE_LENGTH` for `--line-length`.

#### Configuring sqlfmt using pyproject.toml

Any command-line option for sqlfmt can also be set in a `pyproject.toml` file, under a `[tool.sqlfmt]` section header. Options passed at the command line will override the settings in the config file. [See the docs](https://docs.sqlfmt.com/getting-started/configuring-sqlfmt) for more information.

#### Formatting jinja

sqlfmt normalizes the whitespace around the markers of every jinja tag, so that
`{{foo}}` becomes `{{ foo }}`. Reformatting the python code between the curlies
requires black, which this distribution does not bundle; the `--no-jinjafmt`
option is accepted and has no effect.

### Using sqlfmt with different SQL dialects

sqlfmt's rules are simple, which means it does not have to parse every single token in your query. This allows nearly all SQL dialects to be formatted using sqlfmt's default "polyglot" dialect, which requires no configuration.

The exception to this is [ClickHouse](https://docs.sqlfmt.com/dialects/#clickhouse), which is case-sensitive where other dialects are not. To prevent the lowercasing of function names, database identifiers, and aliases, use the `--dialect clickhouse` option when running sqlfmt. For example,

```bash
$ sqlfmt . --dialect clickhouse
```

This can also be configured using the `pyproject.toml` file:

```toml
[tool.sqlfmt]
dialect = "clickhouse"
```

Note that with this option, sqlfmt will not lowercase **most** non-reserved keywords, even common ones like `sum` or `count`. See (and please join) [this discussion](https://github.com/tconbeer/sqlfmt/discussions/229) for more on this topic.

### Integrations

sqlfmt plays nicely with other analytics engineering tools. For more information, [see the docs](https://docs.sqlfmt.com/category/integrations).

#### dbt

sqlfmt was built for dbt, so only [minimal configuration](https://docs.sqlfmt.com/integrations/dbt) is required. We recommend excluding your `target` and `dbt_packages` directories from formatting. You can do this with the command-line `--exclude` option, or by setting `exclude` in your `pyproject.toml` file:

```toml
[tool.sqlfmt]
exclude=["target/**/*", "dbt_packages/**/*"]
```

#### Other Integrations

Config for other integrations is detailed in the docs linked below:

- [pre-commit](https://docs.sqlfmt.com/integrations/pre-commit)
- [SQLFluff](https://docs.sqlfmt.com/integrations/sqlfluff)
- [VSCode](https://docs.sqlfmt.com/integrations/vs-code)

## The sqlfmt style

The only thing you can configure with sqlfmt is the desired line length of the formatted file. You can do this with the `--line-length` or `-l` options. The default is 88.

sqlfmt borrows elements from well-accepted styles from other programming languages. It places opening brackets on the same line as preceding function names (like *black* for python and *1TBS* for C). It indents closing brackets to the same depth as the opening bracket (this is extended to statements that must be closed, like `case` and `end`).

The sqlfmt style is as simple as possible, with little-to-no special-casing of formatting concerns. While at first blush, this may not create a format that is as "nice" or "expressive" as hand-crafted indentation, over time, as you grow accustomed to the style, formatting becomes transparent and the consistency will allow you to jump between files, projects, and even companies much faster.

[Read More](https://docs.sqlfmt.com/style/)

### Why lowercase?

Because SQL is code! But there are [other good reasons too](https://docs.sqlfmt.com/style/#why-lowercase).

### Why trailing commas?

Using trailing commas follows the convention of every other written language and programming language. [But wait, there's more.](https://docs.sqlfmt.com/style/#why-trailing-commas)

## Contributing

### Providing Feedback

We'd love to hear from you! [Open an Issue](https://github.com/tconbeer/sqlfmt/issues/new/choose) to request new features, report bad formatting, or say hello.

### Setting up your dev environment and running tests

1. [Install Rust](https://www.rust-lang.org/tools/install) 1.98 or above. You may also want make.
1. Clone this repo into a directory (let's call it `sqlfmt`), then `cd sqlfmt`.
1. Type `make` to run all tests and linters, or run `cargo test`, `cargo fmt`, and `cargo clippy` individually.

### How the code is organized

The library mirrors the structure of the formatter:

- `rules/` defines the lex rules of each rule set, and `actions.rs` what each
  rule does when it matches.
- `analyzer.rs` runs those rules over the source string, creating the `node`s,
  `line`s and `comment`s of a `query`.
- `query_formatter.rs` then splits those lines (`splitter.rs`), formats the
  jinja tags on them (`jinjafmt.rs`), and merges them back together
  (`merger.rs`, `segment.rs`, `operator_precedence.rs`).
- `api.rs` wraps the formatter in file discovery, the cache (`cache.rs`) and
  reports (`report.rs`, `diff.rs`); `cli.rs` is the command-line interface.
