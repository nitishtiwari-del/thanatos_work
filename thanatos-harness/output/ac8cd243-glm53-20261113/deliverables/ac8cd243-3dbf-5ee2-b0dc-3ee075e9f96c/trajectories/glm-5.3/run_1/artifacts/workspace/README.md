# confy

[![npm](https://img.shields.io/npm/v/confy)](https://www.npmjs.com/package/confy)
[![Discord](https://img.shields.io/badge/chat-Discord-informational)](https://discord.gg/dwq4Zme)

Zero-boilerplate configuration management for Node.js.

Focus on storing the right data, instead of worrying about how or where to store it.

```js
import { load, store, t } from 'confy';

const myConfig = t.struct('MyConfig', {
  version: t.u8(),
  api_key: t.string(),
});

const cfg = load('my-app-name', null, myConfig);
console.log(cfg);

cfg.version = 1;
store('my-app-name', null, cfg, myConfig);
```

## The four entry points

`confy` is one npm package with four entry points, one per configuration format.
The default entry point reads and writes TOML:

* `confy` — TOML, written the way the `toml` crate writes it
* `confy/basic-toml` — TOML, written the way the `basic-toml` crate writes it
* `confy/yaml` — YAML, written the way the `serde_yaml` crate writes it
* `confy/ron` — RON, written the way the `ron` crate writes it

Every entry point provides the same functions: `load`, `loadPath`, `loadOrElse`,
`store`, `storePerms`, `storePath`, `storePathPerms`, `getConfigurationFilePath`
and `changeConfigStrategy`, plus the `ConfyError` class, the `ConfigStrategy`
object and the schema builder `t`. The strategy, the errors and `t` are shared,
so the four entry points see the same state.

```js
import { load, store, t } from 'confy/yaml';

const config = t.struct('Config', { retries: t.u32() });
const cfg = load('my-app-name', null, config);
store('my-app-name', null, { retries: 3 }, config);
```

The files of the four entry points use the extensions `toml`, `toml`, `yml` and
`ron`, and each `load` or `store` uses the matching one.

## Schemas

JavaScript has no serde, so every `load` and `store` call takes a schema built
with `t`, standing in for the Rust type:

* `t.bool()`, `t.string()`, `t.i8()`, `t.i16()`, `t.i32()`, `t.i64()`,
  `t.isize()`, `t.u8()`, `t.u16()`, `t.u32()`, `t.u64()`, `t.usize()`,
  `t.f32()` and `t.f64()` for the scalar types
* `t.option(s)` for an optional value, `null` when it is `None`
* `t.vec(s)` for an array
* `t.map(s)` for a `BTreeMap` from strings, with its keys written in sorted
  UTF-8 byte order
* `t.struct(name, { field: s, ... })` for a struct with the fields in that
  order

The default value used when no file exists is `false`, `''`, `0`, `null`, `[]`
and `{}`, and for a struct each field's default.

## Errors

Every failure raises a `ConfyError`, an `Error` whose `kind` is the name of the
crate's error variant and whose `message` is its display text. Every kind
except `BadConfigDirectory` carries the underlying failure as `source`, an
`Error` you can inspect: file system failures carry the text of the
corresponding `std::io::Error`, for example `Is a directory (os error 21)`,
and decoding failures carry the exact error the format's crate reports, line,
column and span included.

```js
import { loadPath, ConfyError, t } from 'confy';

const config = t.struct('Config', { name: t.string() });
try {
  loadPath('/tmp/config.toml', config);
} catch (error) {
  if (error instanceof ConfyError) {
    console.log(error.kind); // for example 'BadTomlData'
    console.log(error.message); // for example 'Bad TOML data'
    console.log(error.source.message); // the crate's error text
  }
}
```

## Config File Location

The configuration file of an application named `my-app-name` lives under the
`.config` directory on Linux, `$HOME/.config/my-app-name/default-config.toml`
for the default entry point, unless `$XDG_CONFIG_HOME` names an absolute
directory, which is used instead. The path is the same for both strategies on
Linux and macOS:

| Linux | macOS | Windows |
| --- | --- | --- |
| `$XDG_CONFIG_HOME`/`<project_path>` or `$HOME`/.config/`<project_path>` | `$HOME`/.config/`<project_path>` | `{FOLDERID_RoamingAppData}`/`<project_path>`/config |

Where the `<project_path>` will be `my-app-name`, the application name
lower-cased with its spaces turned into hyphens.

### App and Native strategies

The default `ConfigStrategy.App` places the configuration in the XDG
directories. `ConfigStrategy.Native` uses the host system's own paths, which is
more traditional for GUI applications on macOS. Change it with
`changeConfigStrategy`, before any load or store call:

```js
import { changeConfigStrategy, ConfigStrategy } from 'confy';

changeConfigStrategy(ConfigStrategy.Native);
```

## Changing Error Messages

Information about adding context to error messages can be found at
[Providing Context](https://rust-cli.github.io/book/tutorial/errors.html#providing-context)

## Development

The package has no npm dependencies and needs Node.js 22 or newer. The
development commands are:

* `npm test` — run the test suite
* `npm run lint` — check the JavaScript sources
* `npm audit` — audit the package

## Breaking changes

### Version 2.0.0

In version `2.0.0` we moved from the [`ProjectDirs`](https://github.com/dirs-dev/directories-rs?tab=readme-ov-file#projectdirs) crate to [`etcetera`](https://docs.rs/etcetera/latest/etcetera/) allowing for both uses of `XDG` or the OS's Native paths.

* From now on the default will be using `XDG` directories on macOS.

### Version 0.6.0

In this version we bumped several dependencies which have had changes with some of the default (de)serialization process:

* `serde_yaml` v0.8 -> v0.9: [v0.9 release notes](https://github.com/dtolnay/serde-yaml/releases/tag/0.9.0). There were several breaking changes to `v0.9.0` and are listed in this release tag. Especially cases where previously numbers were parsed and now return `String`. See the release notes for more details.
* `toml` v0.5 -> v0.8: [v0.8 CHANGELOG](https://github.com/toml-rs/toml/blob/main/crates/toml/CHANGELOG.md#compatibility-1). Breaking change to how tuple variants work in `toml`, from the notes: "Serialization and deserialization of tuple variants has changed from being an array to being a table with the key being the variant name and the value being the array".

### Version 0.5.0

* The base functions `load` and `store` have been added an optional parameter in the event multiples configurations are needed, or ones with different filename.
* The default configuration file is now named "default-config" instead of using the application's name. Put the second argument of `load` and `store` to be the same of the first one to keep the previous configuration file.
* It is now possible to save the configuration as `toml` or as `YAML`. The configuration's file name's extension depends on the format used.

### Version 0.4.0

Starting with version 0.4.0 the configuration file are stored in the expected place for your system. See the [`directories`] crates for more information.
Before version 0.4.0, the configuration file was written in the current directory.

[`directories`]: https://crates.io/crates/directories

## License

This work is triple-licensed under MIT, MIT/X11, or the Apache 2.0 (or any later version).
You may choose any one of these three licenses if you use this work.

`SPDX-License-Identifier: MIT OR X11 OR Apache-2.0+`
