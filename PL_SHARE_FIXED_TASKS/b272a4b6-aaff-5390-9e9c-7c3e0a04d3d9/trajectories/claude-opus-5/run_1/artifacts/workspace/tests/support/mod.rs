// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Helpers shared by the tests.

#![allow(dead_code)]

use jsdiff::convert::xml::convert_changes_to_xml;
use jsdiff::diff::base::Change;
use jsdiff::js::string::JsStr;
use jsdiff::js::value::{JsObject, Value};
use jsdiff::options::Options;

/// What the diffs over strings return.
pub type Changes = Vec<Change<JsStr>>;

/// A JavaScript string from Rust text.
pub fn s(text: &str) -> JsStr {
    JsStr::from(text)
}

/// An options object.
pub fn options(entries: &[(&str, Value)]) -> Options {
    let mut object = JsObject::new();
    for (name, value) in entries {
        object.define(JsStr::from(*name), value.clone());
    }
    Options::from_object(object)
}

/// An options object with every named option set to `true`.
pub fn flags(names: &[&str]) -> Options {
    let entries: Vec<(&str, Value)> = names
        .iter()
        .map(|name| (*name, Value::Bool(true)))
        .collect();
    options(&entries)
}

pub fn no_options() -> Options {
    Options::new()
}

/// The changes as XML, which is how the original's tests state most of their expectations.
pub fn xml(changes: &[Change<JsStr>]) -> String {
    convert_changes_to_xml(changes).to_rust_string()
}

/// The changes as (count, added, removed, value) tuples.
pub fn tuples(changes: &[Change<JsStr>]) -> Vec<(usize, bool, bool, String)> {
    changes
        .iter()
        .map(|change| {
            (
                change.count as usize,
                change.added,
                change.removed,
                change.value.to_rust_string(),
            )
        })
        .collect()
}

/// The values of the changes, as text.
pub fn values(changes: &[Change<JsStr>]) -> Vec<String> {
    changes
        .iter()
        .map(|change| change.value.to_rust_string())
        .collect()
}
