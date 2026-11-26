//! Rename the keys of objects, including the ones nested in arrays.
//!
//! Every function walks a JSON value, renames its keys with the matching case
//! function, and leaves every other value untouched.

use serde_json::{Map, Value};

use crate::{Options, PascalCaseOptions};

/// The traversal strategy used when renaming keys.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Default)]
pub enum Depth {
    /// Rename the keys of the current object or array only. This is the default.
    #[default]
    Shallow,
    /// Rename the keys of every nested object and array.
    Recursive,
    /// Rename the keys up to the given number of levels; `0` returns the value
    /// unchanged.
    Limited(usize),
}

impl Depth {
    /// Returns the number of levels still to visit, or `None` to visit them all.
    fn remaining(self) -> Option<usize> {
        match self {
            Depth::Shallow => Some(1),
            Depth::Recursive => None,
            Depth::Limited(depth) => Some(depth),
        }
    }
}

/// Rename object keys using camel case.
pub fn camel_case(value: &Value, depth: Option<Depth>, options: Option<&PascalCaseOptions>) -> Value {
    change_keys(value, depth, |key| crate::camel_case(key, options))
}

/// Rename object keys using capital case.
pub fn capital_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::capital_case(key, options))
}

/// Rename object keys using constant case.
pub fn constant_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::constant_case(key, options))
}

/// Rename object keys using dot case.
pub fn dot_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::dot_case(key, options))
}

/// Rename object keys using kebab case.
pub fn kebab_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::kebab_case(key, options))
}

/// Rename object keys using no case.
pub fn no_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::no_case(key, options))
}

/// Rename object keys using pascal case.
pub fn pascal_case(value: &Value, depth: Option<Depth>, options: Option<&PascalCaseOptions>) -> Value {
    change_keys(value, depth, |key| crate::pascal_case(key, options))
}

/// Rename object keys using path case.
pub fn path_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::path_case(key, options))
}

/// Rename object keys using sentence case.
pub fn sentence_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::sentence_case(key, options))
}

/// Rename object keys using snake case.
pub fn snake_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::snake_case(key, options))
}

/// Rename object keys using header case.
pub fn train_case(value: &Value, depth: Option<Depth>, options: Option<&Options>) -> Value {
    change_keys(value, depth, |key| crate::train_case(key, options))
}

/// Renames the keys of `value` and every nested value up to `depth`.
fn change_keys<F>(value: &Value, depth: Option<Depth>, rename: F) -> Value
where
    F: FnMut(&str) -> String,
{
    let mut rename = rename;
    change_keys_at(value, depth.unwrap_or_default().remaining(), &mut rename)
}

/// Renames the keys of `value`, where `None` recurses into every nested value.
fn change_keys_at(
    value: &Value,
    depth: Option<usize>,
    rename: &mut dyn FnMut(&str) -> String,
) -> Value {
    if depth == Some(0) {
        return value.clone();
    }

    let depth = depth.map(|depth| depth - 1);

    match value {
        Value::Array(items) => Value::Array(
            items
                .iter()
                .map(|item| change_keys_at(item, depth, rename))
                .collect(),
        ),
        Value::Object(entries) => {
            let mut object = Map::with_capacity(entries.len());

            for (key, item) in entries {
                object.insert(rename(key), change_keys_at(item, depth, rename));
            }

            Value::Object(object)
        }
        // Nulls and primitive values are returned as they are.
        _ => value.clone(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn renames_nested_keys_recursively() {
        let value = json!({
            "first_name": "bob",
            "last_name": "the builder",
            "credentials": [{"built_things": true}],
        });

        assert_eq!(
            camel_case(&value, Some(Depth::Recursive), None),
            json!({
                "firstName": "bob",
                "lastName": "the builder",
                "credentials": [{"builtThings": true}],
            })
        );
    }

    #[test]
    fn keeps_primitives_intact() {
        let value = json!({
            "first_name": "bob",
            "price": 8.21,
            "favorite_animals": ["red", "green", 3, null, 7],
        });

        assert_eq!(
            camel_case(&value, Some(Depth::Recursive), None),
            json!({
                "firstName": "bob",
                "price": 8.21,
                "favoriteAnimals": ["red", "green", 3, null, 7],
            })
        );
    }

    #[test]
    fn defaults_to_the_shallow_depth() {
        let value = json!({"TEST_KEY": {"FOO_BAR": true}});

        assert_eq!(
            camel_case(&value, None, None),
            json!({"testKey": {"FOO_BAR": true}})
        );
        assert_eq!(
            camel_case(&value, Some(Depth::Shallow), None),
            json!({"testKey": {"FOO_BAR": true}})
        );
    }

    #[test]
    fn returns_unchanged_values_at_zero_depth() {
        let value = json!({"TEST": true});

        assert_eq!(camel_case(&value, Some(Depth::Limited(0)), None), value);

        let depth = camel_case(&json!({"TEST": true}), Some(Depth::Limited(0)), None);
        assert_eq!(depth, json!({"TEST": true}));
    }

    #[test]
    fn handles_null_and_primitive_values() {
        assert_eq!(camel_case(&Value::Null, Some(Depth::Recursive), None), Value::Null);
        assert_eq!(
            camel_case(&json!("test_string"), Some(Depth::Recursive), None),
            json!("test_string")
        );
        assert_eq!(
            camel_case(&json!([{"foo_bar": 1}]), Some(Depth::Limited(1)), None),
            json!([{"foo_bar": 1}])
        );
    }

    #[test]
    fn merges_ambiguous_characters() {
        let value = json!({
            "outer_property_1_2": "outer",
            "an_array": [{"inner_property_3_4": true}],
        });
        let options = PascalCaseOptions {
            merge_ambiguous_characters: true,
            ..Default::default()
        };

        assert_eq!(
            camel_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({
                "outerProperty12": "outer",
                "anArray": [{"innerProperty34": true}],
            })
        );
    }

    #[test]
    fn renames_with_every_case() {
        let value = json!({"foo_bar": {"baz_qux": true}});
        let options = Options::default();

        assert_eq!(
            capital_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"Foo Bar": {"Baz Qux": true}})
        );
        assert_eq!(
            constant_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"FOO_BAR": {"BAZ_QUX": true}})
        );
        assert_eq!(
            dot_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"foo.bar": {"baz.qux": true}})
        );
        assert_eq!(
            kebab_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"foo-bar": {"baz-qux": true}})
        );
        assert_eq!(
            no_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"foo bar": {"baz qux": true}})
        );
        assert_eq!(
            pascal_case(&value, Some(Depth::Recursive), None),
            json!({"FooBar": {"BazQux": true}})
        );
        assert_eq!(
            path_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"foo/bar": {"baz/qux": true}})
        );
        assert_eq!(
            sentence_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"Foo bar": {"Baz qux": true}})
        );
        assert_eq!(
            snake_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"foo_bar": {"baz_qux": true}})
        );
        assert_eq!(
            train_case(&value, Some(Depth::Recursive), Some(&options)),
            json!({"Foo-Bar": {"Baz-Qux": true}})
        );
    }

    #[test]
    fn depth_stops_at_the_requested_level() {
        let value = json!({"a_b": {"c_d": {"e_f": true}}});

        assert_eq!(
            camel_case(&value, Some(Depth::Limited(2)), None),
            json!({"aB": {"cD": {"e_f": true}}})
        );
        assert_eq!(
            camel_case(&value, Some(Depth::Limited(1)), None),
            json!({"aB": {"c_d": {"e_f": true}}})
        );
    }
}
