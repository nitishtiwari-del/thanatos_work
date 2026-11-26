// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/options.noextglob.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_disable_extglob_support_when_options_noextglob_is_true() {
    assert!(is_match_with("a+z", "a+(z)", r#"{"noextglob":true}"#));
    assert!(!is_match_with("az", "a+(z)", r#"{"noextglob":true}"#));
    assert!(!is_match_with("azz", "a+(z)", r#"{"noextglob":true}"#));
    assert!(!is_match_with("azzz", "a+(z)", r#"{"noextglob":true}"#));
}

#[test]
fn should_work_with_noext_alias_to_support_minimatch() {
    assert!(is_match_with("a+z", "a+(z)", r#"{"noext":true}"#));
    assert!(!is_match_with("az", "a+(z)", r#"{"noext":true}"#));
    assert!(!is_match_with("azz", "a+(z)", r#"{"noext":true}"#));
    assert!(!is_match_with("azzz", "a+(z)", r#"{"noext":true}"#));
}
