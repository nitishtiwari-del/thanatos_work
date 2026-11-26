//! Transform the keys of JSON values with any case function.

use serde_json::Value;

use crate::{Options, PascalCaseOptions};

/// How deep to transform the keys of a value.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Depth {
    /// Transform this many levels of nesting. `Levels(0)` returns the value
    /// unchanged.
    Levels(u32),
    /// Transform every level of nesting.
    Unlimited,
}

/// Convert the keys of a value to camel case, e.g. `fooBar`.
pub fn camel_case(
    value: &Value,
    depth: Option<Depth>,
    options: Option<&PascalCaseOptions>,
) -> Value {
    change_keys(value, depth, options, crate::camel_case)
}

/// Convert the keys of a value to capital case, e.g. `Foo Bar`.
pub fn capital_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::capital_case)
}

/// Convert the keys of a value to constant case, e.g. `FOO_BAR`.
pub fn constant_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::constant_case)
}

/// Convert the keys of a value to dot case, e.g. `foo.bar`.
pub fn dot_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::dot_case)
}

/// Convert the keys of a value to kebab case, e.g. `foo-bar`.
pub fn kebab_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::kebab_case)
}

/// Convert the keys of a value to space separated lower case, e.g. `foo bar`.
pub fn no_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::no_case)
}

/// Convert the keys of a value to pascal case, e.g. `FooBar`.
pub fn pascal_case(
    value: &Value,
    depth: Option<Depth>,
    options: Option<&PascalCaseOptions>,
) -> Value {
    change_keys(value, depth, options, crate::pascal_case)
}

/// Convert the keys of a value to path case, e.g. `foo/bar`.
pub fn path_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::path_case)
}

/// Convert the keys of a value to sentence case, e.g. `Foo bar`.
pub fn sentence_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::sentence_case)
}

/// Convert the keys of a value to snake case, e.g. `foo_bar`.
pub fn snake_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::snake_case)
}

/// Convert the keys of a value to train case, e.g. `Foo-Bar`.
pub fn train_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, options, crate::train_case)
}

/// Rename every key of an object or array with `rename`, up to `depth` levels of
/// nesting. Any other value, and any value past the depth, is returned
/// unchanged. The depth defaults to a single level.
fn change_keys<O>(
    value: &Value,
    depth: Option<Depth>,
    options: Option<&O>,
    rename: fn(&str, Option<&O>) -> String,
) -> Value {
    match depth.unwrap_or(Depth::Levels(1)) {
        Depth::Levels(levels) => change_keys_at(value, levels, options, rename),
        Depth::Unlimited => change_keys_every(value, options, rename),
    }
}

/// Rename the keys of `value` while `levels` are left to transform.
fn change_keys_at<O>(
    value: &Value,
    levels: u32,
    options: Option<&O>,
    rename: fn(&str, Option<&O>) -> String,
) -> Value {
    if levels == 0 {
        return value.clone();
    }

    match value {
        Value::Object(object) => Value::Object(
            object
                .iter()
                .map(|(key, value)| {
                    (
                        rename(key, options),
                        change_keys_at(value, levels - 1, options, rename),
                    )
                })
                .collect(),
        ),
        Value::Array(items) => Value::Array(
            items
                .iter()
                .map(|item| change_keys_at(item, levels - 1, options, rename))
                .collect(),
        ),
        _ => value.clone(),
    }
}

/// Rename the keys of `value` and of every value nested inside it.
fn change_keys_every<O>(
    value: &Value,
    options: Option<&O>,
    rename: fn(&str, Option<&O>) -> String,
) -> Value {
    match value {
        Value::Object(object) => Value::Object(
            object
                .iter()
                .map(|(key, value)| {
                    (rename(key, options), change_keys_every(value, options, rename))
                })
                .collect(),
        ),
        Value::Array(items) => Value::Array(
            items
                .iter()
                .map(|item| change_keys_every(item, options, rename))
                .collect(),
        ),
        _ => value.clone(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn transforms_nested_keys() {
        let input = json!({
            "first_name": "bob",
            "last_name": "the builder",
            "credentials": [{ "built_things": true }],
        });
        let expected = json!({
            "firstName": "bob",
            "lastName": "the builder",
            "credentials": [{ "builtThings": true }],
        });

        assert_eq!(camel_case(&input, Some(Depth::Unlimited), None), expected);
    }

    #[test]
    fn leaves_primitive_values_untouched() {
        let input = json!({
            "first_name": "bob",
            "price": 8.21,
            "favoriteAnimals": ["red", "green", 3, null, 7],
        });
        let expected = json!({
            "firstName": "bob",
            "price": 8.21,
            "favoriteAnimals": ["red", "green", 3, null, 7],
        });

        assert_eq!(camel_case(&input, Some(Depth::Unlimited), None), expected);
    }

    #[test]
    fn defaults_to_a_single_level() {
        let input = json!({
            "TEST_KEY": { "FOO_BAR": true },
        });
        let expected = json!({
            "testKey": { "FOO_BAR": true },
        });

        assert_eq!(camel_case(&input, None, None), expected);
        assert_eq!(camel_case(&input, Some(Depth::Levels(1)), None), expected);
    }

    #[test]
    fn returns_the_value_unchanged_at_level_zero() {
        let input = json!({ "TEST": true });

        assert_eq!(camel_case(&input, Some(Depth::Levels(0)), None), input);
    }

    #[test]
    fn returns_null_unchanged() {
        assert_eq!(camel_case(&Value::Null, None, None), Value::Null);
        assert_eq!(
            camel_case(&Value::Null, Some(Depth::Unlimited), None),
            Value::Null
        );
    }

    #[test]
    fn passes_options_to_the_case_function() {
        let input = json!({
            "outer_property_1_2": "outer",
            "an_array": [{ "inner_property_3_4": true }],
        });
        let expected = json!({
            "outerProperty12": "outer",
            "anArray": [{ "innerProperty34": true }],
        });
        let options = PascalCaseOptions {
            merge_ambiguous_characters: true,
            ..PascalCaseOptions::default()
        };

        assert_eq!(
            camel_case(&input, Some(Depth::Unlimited), Some(&options)),
            expected
        );
    }

    #[test]
    fn renames_keys_with_every_case_function() {
        let input = json!({ "TEST_STRING": [{ "ANOTHER_KEY": 1 }] });
        let depth = Some(Depth::Unlimited);

        assert_eq!(
            capital_case(&input, depth, None),
            json!({ "Test String": [{ "Another Key": 1 }] })
        );
        assert_eq!(
            constant_case(&input, depth, None),
            json!({ "TEST_STRING": [{ "ANOTHER_KEY": 1 }] })
        );
        assert_eq!(
            dot_case(&input, depth, None),
            json!({ "test.string": [{ "another.key": 1 }] })
        );
        assert_eq!(
            kebab_case(&input, depth, None),
            json!({ "test-string": [{ "another-key": 1 }] })
        );
        assert_eq!(
            no_case(&input, depth, None),
            json!({ "test string": [{ "another key": 1 }] })
        );
        assert_eq!(
            pascal_case(&input, depth, None),
            json!({ "TestString": [{ "AnotherKey": 1 }] })
        );
        assert_eq!(
            path_case(&input, depth, None),
            json!({ "test/string": [{ "another/key": 1 }] })
        );
        assert_eq!(
            sentence_case(&input, depth, None),
            json!({ "Test string": [{ "Another key": 1 }] })
        );
        assert_eq!(
            snake_case(&input, depth, None),
            json!({ "test_string": [{ "another_key": 1 }] })
        );
        assert_eq!(
            train_case(&input, depth, None),
            json!({ "Test-String": [{ "Another-Key": 1 }] })
        );
    }

    #[test]
    fn later_keys_overwrite_earlier_ones() {
        let input = json!({ "TEST_KEY": 1, "testKey": 2 });

        assert_eq!(camel_case(&input, None, None), json!({ "testKey": 2 }));
    }
}
