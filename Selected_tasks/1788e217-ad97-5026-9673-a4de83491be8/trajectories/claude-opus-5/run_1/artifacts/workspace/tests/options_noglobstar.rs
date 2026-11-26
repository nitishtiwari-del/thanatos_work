// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/options.noglobstar.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_disable_extglob_support_when_options_noglobstar_is_true() {
    assert!(is_match_with("a/b/c", "**", r#"{"noglobstar":false}"#));
    assert!(!is_match_with("a/b/c", "**", r#"{"noglobstar":true}"#));
    assert!(is_match_with("a/b/c", "a/**", r#"{"noglobstar":false}"#));
    assert!(!is_match_with("a/b/c", "a/**", r#"{"noglobstar":true}"#));
}
