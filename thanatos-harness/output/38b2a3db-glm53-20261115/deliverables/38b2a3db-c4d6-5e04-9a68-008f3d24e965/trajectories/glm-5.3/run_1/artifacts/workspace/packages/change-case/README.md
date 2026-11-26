# Change Case

> Transform a string between `camelCase`, `PascalCase`, `Capital Case`, `snake_case`, `kebab-case`, `CONSTANT_CASE` and others.

## Installation

Add the crate to your `Cargo.toml`:

```toml
change-case = "5.4.4"
```

## Usage

```rust
use change_case::camel_case;

assert_eq!(camel_case("TEST_VALUE", None), "testValue");
```

### Built-in methods

| Method             | Result      |
| ------------------ | ----------- |
| `camel_case`       | `twoWords`  |
| `capital_case`     | `Two Words` |
| `constant_case`    | `TWO_WORDS` |
| `dot_case`         | `two.words` |
| `kebab_case`       | `two-words` |
| `no_case`          | `two words` |
| `pascal_case`      | `TwoWords`  |
| `pascal_snake_case`| `Two_Words` |
| `path_case`        | `two/words` |
| `sentence_case`    | `Two words` |
| `snake_case`       | `two_words` |
| `train_case`       | `Two-Words` |

**Tip:** Change case assumes you are switching between different programming cases. It does not retain punctuation or other sensitivities. For example, `WOW! That's crazy.` would be `wowThatSCrazy` in camel case. If you're looking for a more generic title/sentence case library, consider trying [title-case](https://github.com/blakeembrey/change-case/blob/main/packages/title-case/README.md).

All methods accept an `Option<&Options>` as the second argument:

- `delimiter: Option<String>` The characters to use between words. Default depends on method, e.g. `_` in snake case.
- `locale: Locale` Lower/upper according to the specified locale, e.g. `Locale::from("tr")`. Defaults to `Locale::Ignore`, which applies the Unicode default case conversion.
- `split: Option<Arc<dyn Fn(&str) -> Vec<String> + Send + Sync>>` A function to define how the input is split into words. Defaults to [`split`].
- `separate_numbers: bool` Separate numbers from adjacent letters, the same as passing `split: Some(Arc::new(split_separate_numbers))`.
- `prefix_characters: String` Retain at the beginning of the string. Defaults to `""`. Example: use `"_"` to keep the underscores in `__typename`.
- `suffix_characters: String` Retain at the end of the string. Defaults to `""`. Example: use `"_"` to keep the underscore in `type_`.

By default, `pascal_case` and `camel_case` separate ambiguous characters with `_`. For example, `V1.2` would become `V1_2` instead of `V12`. If you prefer them merged you can set `merge_ambiguous_characters` to `true` on `PascalCaseOptions`.

### Split

**Change case** exports a `split` utility which can be used to build other case functions. It accepts a string and returns each "word" as a vector. For example:

```rust
use change_case::split;

assert_eq!(
    split("fooBar")
        .iter()
        .map(|word| word.to_lowercase())
        .collect::<Vec<_>>()
        .join("_"),
    "foo_bar"
);
```

## Change Case Keys

```rust
use change_case::keys;
use serde_json::json;

assert_eq!(
    keys::camel_case(&json!({ "TEST_KEY": true }), None, None),
    json!({ "testKey": true })
);
```

**Change case keys** wraps around the core methods to transform object keys to any case.

### API

- **value: `&serde_json::Value`** Any JSON value.
- **depth: `Option<Depth>`** Specify the depth to transform for case transformation. Defaults to a single level. Use `Depth::Unlimited` to transform every level.
- **options: `Option<&Options>`** Same as base case library.

## License

MIT
