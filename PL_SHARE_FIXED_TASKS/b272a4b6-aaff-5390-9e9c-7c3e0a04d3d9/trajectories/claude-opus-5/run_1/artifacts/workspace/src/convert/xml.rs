// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Conversion to the XML format.

use crate::diff::base::Change;
use crate::js::string::JsStr;

/// Converts a list of change objects to a serialized XML format.
pub fn convert_changes_to_xml(changes: &[Change<JsStr>]) -> JsStr {
    let mut out = JsStr::new();
    for change in changes {
        if change.added {
            out.push_str("<ins>");
        } else if change.removed {
            out.push_str("<del>");
        }

        out.push(&escape_html(&change.value));

        if change.added {
            out.push_str("</ins>");
        } else if change.removed {
            out.push_str("</del>");
        }
    }
    out
}

fn escape_html(text: &JsStr) -> JsStr {
    let mut out = JsStr::new();
    for &unit in text.units() {
        match unit {
            0x26 => out.push_str("&amp;"),
            0x3c => out.push_str("&lt;"),
            0x3e => out.push_str("&gt;"),
            0x22 => out.push_str("&quot;"),
            unit => out.push_unit(unit),
        }
    }
    out
}
