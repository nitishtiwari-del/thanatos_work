// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! What the diffs over strings share: the base class's equality, `removeEmpty` and `join`.

use crate::js::string::JsStr;
use crate::options::Options;

/// `left === right || (!!options.ignoreCase && left.toLowerCase() === right.toLowerCase())`.
pub fn equals_with_ignore_case(left: &JsStr, right: &JsStr, options: &Options) -> bool {
    left == right || (options.truthy("ignoreCase") && left.to_lower_case() == right.to_lower_case())
}

/// `removeEmpty`: the empty string is the only falsy string token.
pub fn remove_empty_strings(tokens: Vec<JsStr>) -> Vec<JsStr> {
    tokens
        .into_iter()
        .filter(|token| !token.is_empty())
        .collect()
}

/// `chars.join('')`.
pub fn join_strings(tokens: &[JsStr]) -> JsStr {
    let mut out = JsStr::new();
    for token in tokens {
        out.push(token);
    }
    out
}
