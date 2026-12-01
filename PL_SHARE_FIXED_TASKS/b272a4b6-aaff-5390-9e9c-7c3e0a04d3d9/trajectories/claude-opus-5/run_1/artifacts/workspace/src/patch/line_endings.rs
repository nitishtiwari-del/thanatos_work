// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Converting the line endings of a patch, so that a patch written with one kind of line ending
//! can be applied to a file that uses the other.

use super::Patch;
use crate::js::string::JsStr;

pub fn unix_to_win(patch: &Patch) -> Patch {
    let mut converted = patch.clone();
    let mut hunks = patch.hunks().to_vec();
    for hunk in &mut hunks {
        let original = hunk.lines.clone();
        hunk.lines = original
            .iter()
            .enumerate()
            .map(|(index, line)| {
                if line.starts_with_str("\\")
                    || line.ends_with_str("\r")
                    || original
                        .get(index + 1)
                        .is_some_and(|next| next.starts_with_str("\\"))
                {
                    line.clone()
                } else {
                    line.concat(&JsStr::from("\r"))
                }
            })
            .collect();
    }
    converted.set_hunks(hunks);
    converted
}

pub fn win_to_unix(patch: &Patch) -> Patch {
    let mut converted = patch.clone();
    let mut hunks = patch.hunks().to_vec();
    for hunk in &mut hunks {
        hunk.lines = hunk
            .lines
            .iter()
            .map(|line| {
                if line.ends_with_str("\r") {
                    line.without_last(1)
                } else {
                    line.clone()
                }
            })
            .collect();
    }
    converted.set_hunks(hunks);
    converted
}

/// Returns true if the patch consistently uses Unix line endings (or only involves one line and
/// has no line endings).
pub fn is_unix(patches: &[&Patch]) -> bool {
    !patches.iter().any(|patch| {
        patch.hunks().iter().any(|hunk| {
            hunk.lines
                .iter()
                .any(|line| !line.starts_with_str("\\") && line.ends_with_str("\r"))
        })
    })
}

/// Returns true if the patch uses Windows line endings and only Windows line endings.
pub fn is_win(patches: &[&Patch]) -> bool {
    patches.iter().any(|patch| {
        patch
            .hunks()
            .iter()
            .any(|hunk| hunk.lines.iter().any(|line| line.ends_with_str("\r")))
    }) && patches.iter().all(|patch| {
        patch.hunks().iter().all(|hunk| {
            hunk.lines.iter().enumerate().all(|(index, line)| {
                line.starts_with_str("\\")
                    || line.ends_with_str("\r")
                    || hunk
                        .lines
                        .get(index + 1)
                        .is_some_and(|next| next.starts_with_str("\\"))
            })
        })
    })
}
