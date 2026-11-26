# confy

[![npm](https://img.shields.io/npm/v/confy)](https://www.npmjs.com/package/confy)
[![Discord](https://img.shields.io/badge/chat-Discord-informational)](https://discord.gg/dwq4Zme)

Zero-boilerplate configuration management for Node.js.

Focus on storing the right data, instead of worrying about how or where to store it.

```js
import { load, t } from 'confy';

const myConfig = t.struct('MyConfig', {
  version: t.u8(),
  api_key: t.string(),
});

const cfg = load('my-app-name', null, myConfig);
console.log(cfg); // { version: 0, api_key: '' }
```

`confy` takes care of figuring out operating system specific and environment
paths before reading and writing a configuration, and it creates the file with
the default value of your schema when there is none yet.

## Schemas

JavaScript has no types to mirror a configuration into, so every load and store
call takes a schema built with `t`, which describes the shape of the data the
way the Rust type of the original crate did:

| builder | value |
| --- | --- |
| `t.bool()`, `t.string()` | a boolean, a string |
| `t.i8()` … `t.i64()`, `t.isize()`, `t.u8()` … `t.u64()`, `t.usize()` | an integer, a Number when it fits safely and a BigInt otherwise |
| `t.f32()`, `t.f64()` | a Number; `t.f32()` rounds to the nearest 32 bit float |
| `t.option(inner)` | the value, or `null` when it is missing |
| `t.vec(inner)` | an array |
| `t.map(inner)` | an object whose keys are written in sorted order |
| `t.struct(name, fields)` | an object with the given fields, in that order |

```js
import { storePath, t } from 'confy';

const schema = t.struct('ServerConfig', {
  host: t.string(),
  port: t.u16(),
  tags: t.vec(t.string()),
  limits: t.map(t.u32()),
  motd: t.option(t.string()),
});

storePath('/tmp/server.toml', {
  host: 'localhost',
  port: 8080,
  tags: ['fast', 'small'],
  limits: { connections: 128 },
  motd: null,
}, schema);
```

## The API

| function | what it does |
| --- | --- |
| `load(appName, configName, schema)` | read the configuration of an application, creating it if needed |
| `loadPath(path, schema)` | the same, from a path of your choice |
| `loadOrElse(path, schema, op)` | the same, but `op()` provides the value when the file is missing or cannot be read |
| `store(appName, configName, value, schema)` | write the configuration of an application |
| `storePerms(appName, configName, value, schema, mode)` | the same, giving the file a mode such as `0o600` |
| `storePath(path, value, schema)` | write a configuration to a path of your choice |
| `storePathPerms(path, value, schema, mode)` | the same, with a file mode |
| `getConfigurationFilePath(appName, configName)` | the path `load` and `store` use |
| `changeConfigStrategy(strategy)` | pick `ConfigStrategy.App` or `ConfigStrategy.Native` |

`configName` may be `null`, in which case the file is called `default-config`.

### Errors

Every failure is a `ConfyError`. Its `kind` names what went wrong
(`BadTomlData`, `BadYamlData`, `BadRonData`, `SerializeTomlError`,
`SerializeYamlError`, `SerializeRonError`, `DirectoryCreationFailed`,
`GeneralLoadError`, `BadConfigDirectory`, `WriteConfigurationFileError`,
`ReadConfigurationFileError`, `OpenConfigurationFileError` or
`SetPermissionsFileError`) and its `source` holds the underlying error, except
for `BadConfigDirectory`, which carries all of its detail in the message.

```js
import { ConfyError, loadPath, t } from 'confy';

try {
  loadPath('/etc/my-app/config.toml', t.struct('MyConfig', { version: t.u8() }));
} catch (error) {
  if (error instanceof ConfyError) {
    console.error(error.kind, error.message, error.source?.message);
  }
}
```

## Confy's entry points

`confy` can be used with either `TOML`, `YAML` or `RON` files. `TOML` is the
default language used with `confy`, but any of the other languages can be used
by importing the matching entry point.

Note: you can only use __one__ of these entry points for a given configuration
file, because the file name extension depends on the format.

| entry point | file format | description |
| --- | --- | --- |
| `confy` | [toml] | considered a reasonable default, the standard-compliant TOML dialect; extension `toml` |
| `confy/yaml` | [yaml] | extension `yml` |
| `confy/ron` | [ron] | Rusty Object Notation; extension `ron` |
| `confy/basic-toml` | [toml] | an alternative to the default, the simpler TOML dialect of the `basic-toml` crate. **_DISCLAIMER_**: this dialect is **not** standard compliant, otherwise it should work fine in most situations |

[toml]: https://toml.io
[yaml]: https://yaml.org
[ron]: https://github.com/ron-rs/ron

### Using YAML

```js
import { load, t } from 'confy/yaml';
```

### Using RON

```js
import { load, t } from 'confy/ron';
```

### Using basic TOML

```js
import { load, t } from 'confy/basic-toml';
```

`ConfyError`, `ConfigStrategy` and `t` are the same objects in all four entry
points, and so is the strategy they use.

## Config File Location

`confy` stores your configuration files in the common location of your
operating system; which one that is depends on the strategy in use, either
`ConfigStrategy.App` or `ConfigStrategy.Native`. You can change the strategy
with the built-in `changeConfigStrategy` function.

```js
import { ConfigStrategy, changeConfigStrategy } from 'confy';

changeConfigStrategy(ConfigStrategy.Native);
```

### App Strategy

This is the default strategy in version `2.0.0`+. It uses the `XDG` format on
both Linux and macOS systems.

| Linux | macOS | Windows |
| --- | --- | --- |
| `$XDG_CONFIG_HOME`/`<project_path>` or `$HOME`/`.config/<project_path>` | `$HOME`/`.config/<project_path>` | `{FOLDERID_RoamingAppData}`/`<project_path>`/config |

Where the `<project_path>` will be `$MY_APP_NAME`, lower-cased and with spaces
turned into hyphens.

### Native Strategy

You can change to this strategy which is provided for both backwards capability
and for GUI applications on macOS which is more traditional and expects this
format.

| Linux | macOS | Windows |
| --- | --- | --- |
| `$XDG_CONFIG_HOME`/`<project_path>` or `$HOME`/`.config/<project_path>` | `$HOME`/Library/Application Support/`<project_path>` | `{FOLDERID_RoamingAppData}`/`<project_path>`/config |

Where the `<project_path>` will be `rs.$MY_APP_NAME` on macOS and just
`$MY_APP_NAME` elsewhere.

## Development

| command | what it does |
| --- | --- |
| `npm test` | run the test suite |
| `npm run lint` | check the sources for syntax errors, unused declarations and unknown names |
| `npm audit` | check the dependencies for known vulnerabilities |

## Breaking changes

### Version 2.0.0

In version `2.0.0` this package became a JavaScript package for Node.js 22, with
the same behaviour as the Rust crate it comes from: the same file locations, the
same file contents and the same errors. Because JavaScript has no types to
mirror a configuration into, every load and store call now takes a schema built
with `t`.

The `App` strategy, which places the configuration file in the `XDG`
directories, is now the default on every system, including macOS.

### Version 0.6.0

In this version we bumped several dependencies which have had changes with some of the default (de)serialization process:

* `serde_yaml` v0.8 -> v0.9: [v0.9 release notes](https://github.com/dtolnay/serde-yaml/releases/tag/0.9.0). There were several breaking changes to `v0.9.0` and are listed in this release tag. Especially cases where previously numbers were parsed and now return `String`. See the release notes for more details.
* `toml` v0.5 -> v0.8: [v0.8 CHANGELOG](https://github.com/toml-rs/toml/blob/main/crates/toml/CHANGELOG.md#compatibility-1). Breaking change to how tuple variants work in `toml`, from the notes: "Serialization and deserialization of tuple variants has changed from being an array to being a table with the key being the variant name and the value being the array".

### Version 0.5.0

* The base functions `load` and `store` have been added an optional parameter in the event multiples configurations are needed, or ones with different filename.
* The default configuration file is now named "default-config" instead of using the application's name. Put the second argument of `load` and `store` to be the same of the first one to keep the previous configuration file.
* It is now possible to save the configuration as `toml` or as `YAML`. The configuration's file name's extension depends on the format used.

### Version 0.4.0

Starting with version 0.4.0 the configuration file are stored in the expected place for your system.
Before version 0.4.0, the configuration file was written in the current directory.

## License

This work is triple-licensed under MIT, MIT/X11, or the Apache 2.0 (or any later version).
You may choose any one of these three licenses if you use this work.

`SPDX-License-Identifier: MIT OR X11 OR Apache-2.0+`
