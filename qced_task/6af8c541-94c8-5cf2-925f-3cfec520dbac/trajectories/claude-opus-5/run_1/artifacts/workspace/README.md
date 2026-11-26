<h1><a href="https://expr-lang.org"><img src="https://expr-lang.org/img/logo.png" alt="Expr logo" height="48" align="right"></a> Expr</h1>

[![test](https://github.com/expr-lang/expr/actions/workflows/test.yml/badge.svg)](https://github.com/expr-lang/expr/actions/workflows/test.yml)
[![check](https://github.com/expr-lang/expr/actions/workflows/check.yml/badge.svg)](https://github.com/expr-lang/expr/actions/workflows/check.yml)

**Expr** is an expression language for dynamic configuration, with a simple
[syntax](https://expr-lang.org/docs/language-definition) and a focus on
accuracy, safety and speed. This is the Rust implementation: a library crate
and the `expr` command.

```js
// Allow only admins and moderators to moderate comments.
user.Group in ["admin", "moderator"] || user.Id == comment.UserId
```

```js
// Determine whether the request is in the permitted time window.
request.Time - resource.Age < duration("24h")
```

```js
// Ensure all tweets are less than 240 characters.
all(tweets, len(.Content) <= 240)
```

## Features

* **Memory-safe**: expressions cannot reach unrelated memory.
* **Side-effect-free**: an expression only computes outputs from its inputs.
* **Always terminating**: there are no loops, so every expression finishes.
* **Statically typed**: a type checker rejects mismatched operations before an
  expression runs, and reports where the mistake is.

  ```
  $ expr -env '{"name": "x", "age": 1}' 'name + age'
  invalid operation: + (mismatched types string and int) (1:6)
   | name + age
   | .....^
  ```
* **Rich operators** and **builtin functions** such as `all`, `none`, `any`,
  `one`, `filter` and `map`.
* **Optimizing compiler** and a bytecode virtual machine.

## Install

```
cargo install --path .
```

## The `expr` command

The command compiles and runs one expression against a JSON environment and
prints the result, the type of the checked expression, or the error.

```
$ expr -env '{"names": ["world", "you"]}' 'names[0]'
world

$ expr -output typed '1 + 2.5'
float64 3.5

$ expr -output json '{a: 1, b: [1, 2]}'
{"a":1,"b":[1,2]}

$ expr -check 'filter([1, 2, 3], # > 1)'
[]interface {}
```

The environment is one JSON object. A number written without a fraction or an
exponent becomes an integer, every other number a float; objects become maps,
arrays become arrays and `null` becomes nil.

Run `expr` without arguments for the full list of flags.

## Library

```rust
use std::rc::Rc;

use expr::{gojson, Config};

fn main() {
    let env = Rc::new(gojson::decode_env(r#"{"greeting": "Hello", "names": ["world"]}"#).unwrap());

    let mut config = Config::new();
    config.with_env(env.clone());

    let program = expr::compile(r#"greeting + ", " + names[0] + "!""#, &config).unwrap();
    let output = expr::run(&program, Some(&env)).unwrap();

    println!("{}", output.format());
}
```

## Documentation

* See the [Getting Started](https://expr-lang.org/docs/Getting-Started) page
  for an introduction.
* See the [Language Definition](https://expr-lang.org/docs/language-definition)
  page to learn the syntax.
* The `docs/` directory of this repository holds the same pages.

## Development

```
cargo build --release    # builds target/release/expr
cargo test               # runs the unit and integration tests
cargo fmt --all          # formats the sources
cargo clippy --all-targets
```

## License

[MIT](LICENSE)
