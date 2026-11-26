# Title Case

> Transform a string into [title case](https://en.wikipedia.org/wiki/Letter_case#Title_case) following English rules.

## Installation

Add the crate to your `Cargo.toml`:

```toml
title-case = "4.3.2"
```

## Usage

```rust
use title_case::title_case;

assert_eq!(title_case("string", None), "String");
assert_eq!(
    title_case("follow step-by-step instructions", None),
    "Follow Step-by-Step Instructions"
);
```

### Options

- `locale: Locale` Locale used when upper casing during case transformation, e.g. `Locale::from("tr")` (default: `Locale::Ignore`)
- `sentence_case: bool` Only capitalize the first word of each sentence (default: `false`)
- `sentence_terminators: Option<HashSet<char>>` Set of characters to consider a new sentence under sentence case behavior, e.g. `.` (default: `SENTENCE_TERMINATORS`)
- `small_words: Option<HashSet<String>>` Set of words to keep lower-case when `sentence_case == false` (default: `SMALL_WORDS`)
- `title_terminators: Option<HashSet<char>>` Set of characters to consider a new sentence under title case behavior, e.g. `:` (default: `TITLE_TERMINATORS`)
- `word_separators: Option<HashSet<char>>` Set of characters to consider a new word for capitalization, such as hyphenation (default: `WORD_SEPARATORS`)

Every option can also be built from a locale tag with `Options::from("tr")`.

## License

MIT
