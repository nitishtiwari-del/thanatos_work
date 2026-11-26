// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Converting change objects to other formats: the diff-match-patch array format and
//! a serialized XML format.

use crate::diff::Change;
use crate::js::{JsError, JsString, JsValue};

/// Converts a list of change objects to the format returned by Google's
/// [diff-match-patch](https://github.com/google/diff-match-patch) library.
pub fn convert_changes_to_dmp<V: Clone>(changes: &[Change<V>]) -> Vec<(f64, V)> {
    changes
        .iter()
        .map(|change| {
            let operation = if change.added {
                1.0
            } else if change.removed {
                -1.0
            } else {
                0.0
            };
            (operation, change.value.clone())
        })
        .collect()
}

/// Converts a list of change objects to a serialized XML format. The value of a
/// change object must be a string, as `escapeHTML` calls `n.replace` on it.
pub fn convert_changes_to_xml<V>(
    changes: &[Change<V>],
    value_of: &impl Fn(&V) -> JsValue,
) -> Result<JsString, JsError> {
    let mut out = JsString::new();
    for change in changes {
        if change.added {
            out.push(&JsString::from("<ins>"));
        } else if change.removed {
            out.push(&JsString::from("<del>"));
        }
        out.push(&escape_html(&value_of(&change.value))?);
        if change.added {
            out.push(&JsString::from("</ins>"));
        } else if change.removed {
            out.push(&JsString::from("</del>"));
        }
    }
    Ok(out)
}

/// `escapeHTML`: the four characters HTML escapes. Its argument is `n`, whose
/// `replace` only strings have.
fn escape_html(value: &JsValue) -> Result<JsString, JsError> {
    let s = match value {
        JsValue::Str(s) => s.clone(),
        _ => return Err(JsError::not_a_function("n.replace")),
    };
    let units = s.as_units();
    let mut out = JsString::new();
    for &unit in units {
        match unit {
            0x26 => out.push(&JsString::from("&amp;")),
            0x3C => out.push(&JsString::from("&lt;")),
            0x3E => out.push(&JsString::from("&gt;")),
            0x22 => out.push(&JsString::from("&quot;")),
            _ => out.push_unit(unit),
        }
    }
    Ok(out)
}

/// The JavaScript value of the diff-match-patch form of change objects: an array of
/// `[operation, value]` pairs.
pub fn dmp_value<V: Clone>(changes: &[Change<V>], value_of: impl Fn(&V) -> JsValue) -> JsValue {
    JsValue::array(
        convert_changes_to_dmp(changes)
            .into_iter()
            .map(|(operation, value)| {
                JsValue::array(vec![JsValue::Number(operation), value_of(&value)])
            })
            .collect(),
    )
}
