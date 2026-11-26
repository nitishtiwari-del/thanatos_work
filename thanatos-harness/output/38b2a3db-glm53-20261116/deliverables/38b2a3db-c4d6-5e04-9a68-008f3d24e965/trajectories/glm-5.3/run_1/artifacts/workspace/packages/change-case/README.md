# Change Case

> Transform a string between `camelCase`, `PascalCase`, `Capital Case`, `snake_case`, `kebab-case`, `CONSTANT_CASE` and others.

## Installation

```
cargo add change-case
```

## Usage

```rust
use change_case::{camel_case, constant_case, kebab_case, no_case};

camel_case("TEST_VALUE", None); //=> "testValue"
constant_case("Test String", None); //=> "TEST_STRING"
kebab_case("two words", None); //=> "two-words"
no_case("fooBarBaz", None); //=> "foo bar baz"
```

### Built-in methods

| Method              | Result      |
| ------------------- | ----------- |
| `camel_case`        | `twoWords`  |
| `capital_case`      | `Two Words` |
| `constant_case`     | `TWO_WORDS` |
| `dot_case`          | `two.words` |
| `kebab_case`        | `two-words` |
| `no_case`           | `two words` |
| `pascal_case`       | `TwoWords`  |
| `pascal_snake_case` | `Two_Words` |
| `path_case`         | `two/words` |
| `sentence_case`     | `Two words` |
| `snake_case`        | `two_words` |
| `train_case`        | `Two-Words` |

**Tip:** Change case assumes you are switching between different programming cases. It does not retain punctuation or other sensitivities. For example, `WOW! That's crazy.` would be `wowThatSCrazy` in camel case. If you're looking for a more generic title/sentence case library, consider trying [title-case](https://github.com/blakeembrey/change-case/blob/main/packages/title-case/README.md).

All methods accept [`Options`](./src/lib.rs) as the second argument:

- `delimiter: Option<String>` The characters to use between words, instead of the default of the method, e.g. `_` in snake case.
- `locale: Locale` Lower/upper case according to the locale, defaults to the host locale. Use `Locale::Ignored` to disable.
- `split: Option<Arc<dyn Fn(&str) -> Vec<String> + Send + Sync>>` A function that defines how the input is split into words, instead of `split`.
- `prefix_characters: Option<String>` Characters retained at the beginning of the input, instead of `""`. Example: use `"_"` to keep the underscores in `__typename`.
- `suffix_characters: Option<String>` Characters retained at the end of the input, instead of `""`. Example: use `"_"` to keep the underscore in `type_`.

By default, `camel_case` and `pascal_case` separate ambiguous characters with `_`. For example, `V1.2` would become `V1_2` instead of `V12`. If you prefer them merged you can set `merge_ambiguous_characters` to `true` on [`PascalCaseOptions`](./src/lib.rs).

### Split

Change case exports a `split` utility which can be used to build other case functions. It accepts a string and returns each "word" of the input. For example:

```rust
use change_case::split;

let words = split("fooBar");
let snake = words
    .iter()
    .map(|word| word.to_lowercase())
    .collect::<Vec<_>>()
    .join("_");

assert_eq!(snake, "foo_bar");
```

## Change Case Keys

```rust
use change_case::keys;
use serde_json::json;

keys::camel_case(&json!({ "TEST_KEY": true }), None, None); //=> { "testKey": true }
```

**Change case keys** wraps around the core methods to transform the keys of a JSON value into any case.

### API

- **value: &serde_json::Value** Any JSON value.
- **depth: Option<Depth>** Specify the depth to transfer for case transformation, as `keys::Depth::Shallow` or `keys::Depth::Recursive`. Defaults to `keys::Depth::Shallow`.
- **options: Option<&Options>** Same as the base case library, or `PascalCaseOptions` for the pascal case family.

## License

MIT
