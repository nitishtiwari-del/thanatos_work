# Repository notes

`confy` is a configuration management package for Node.js 22 (ES modules, no
dependencies). It is a port of the Rust crate of the same name and keeps its
behaviour: the same file locations, the same bytes in the configuration files
and the same error texts.

## Layout

- `src/api.js` holds the load and store logic, shared by the four entry points
  (`src/index.js`, `src/basic-toml.js`, `src/yaml.js`, `src/ron.js`), which only
  differ in the format they hand in.
- `src/schema.js` defines `t`, the schema builders that stand in for Rust types;
  `src/errors.js` defines `ConfyError`; `src/paths.js` the strategies and
  directories; `src/fsops.js` and `src/ioerror.js` the file system calls and the
  `std::io::Error` texts they report.
- `src/formats/` holds one module per format plus the shared TOML parser
  (`toml-parse.js`), its schema check (`toml-decode.js`), the TOML string rules
  (`toml-strings.js`), the YAML writer and reader and the float formats
  (`numbers.js`, matching Rust's `Display`, `Debug` and ryu).

## Conventions

- The formats must write exactly what their Rust crates write and report the
  same error texts, including line, column and span. When in doubt, follow the
  crate sources rather than the specifications.
- `npm test` runs the suite (`node --test`), `npm run lint` runs
  `scripts/lint.js`, which checks syntax, unused declarations and unknown names
  without any dependency.
