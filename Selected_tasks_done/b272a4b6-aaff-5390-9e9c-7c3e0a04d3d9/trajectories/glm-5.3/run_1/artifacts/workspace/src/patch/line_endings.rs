// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Converting a patch between Unix and Windows line endings, and telling which a patch
//! uses.

use super::Patch;
use crate::js::JsString;

/// Converts a patch's line endings to Windows ones: every hunk line that does not
/// start with `\` and does not already end with `\r` gets one appended, except a line
/// that the next line's `\ No newline at end of file` marks as having no newline at
/// all.
pub fn unix_to_win(mut patch: Patch) -> Patch {
    for hunk in &mut patch.hunks {
        let mut lines: Vec<JsString> = Vec::with_capacity(hunk.lines.len());
        for (i, line) in hunk.lines.iter().enumerate() {
            let next_starts_backslash = hunk
                .lines
                .get(i + 1)
                .is_some_and(|next| next.starts_with(&JsString::from("\\")));
            if line.starts_with(&JsString::from("\\"))
                || line.ends_with(&JsString::from("\r"))
                || next_starts_backslash
            {
                lines.push(line.clone());
            } else {
                let mut with_cr = line.clone();
                with_cr.push(&JsString::from("\r"));
                lines.push(with_cr);
            }
        }
        hunk.lines = lines;
    }
    patch
}

/// Converts a patch's line endings to Unix ones: the `\r` is dropped from the end of
/// every hunk line that has one.
pub fn win_to_unix(mut patch: Patch) -> Patch {
    for hunk in &mut patch.hunks {
        hunk.lines = hunk
            .lines
            .iter()
            .map(|line| {
                if line.ends_with(&JsString::from("\r")) {
                    line.slice(0, line.len() - 1)
                } else {
                    line.clone()
                }
            })
            .collect();
    }
    patch
}

/// Returns true if the patch consistently uses Unix line endings (or only involves one
/// line and has no line endings).
pub fn is_unix(patches: &[Patch]) -> bool {
    !patches.iter().any(|index| {
        index.hunks.iter().any(|hunk| {
            hunk.lines.iter().any(|line| {
                !line.starts_with(&JsString::from("\\")) && line.ends_with(&JsString::from("\r"))
            })
        })
    })
}

/// Returns true if the patch uses Windows line endings and only Windows line endings.
pub fn is_win(patches: &[Patch]) -> bool {
    patches.iter().any(|index| {
        index.hunks.iter().any(|hunk| {
            hunk.lines
                .iter()
                .any(|line| line.ends_with(&JsString::from("\r")))
        })
    }) && patches.iter().all(|index| {
        index.hunks.iter().all(|hunk| {
            hunk.lines.iter().enumerate().all(|(i, line)| {
                line.starts_with(&JsString::from("\\"))
                    || line.ends_with(&JsString::from("\r"))
                    || hunk
                        .lines
                        .get(i + 1)
                        .is_some_and(|next| next.starts_with(&JsString::from("\\")))
            })
        })
    })
}
