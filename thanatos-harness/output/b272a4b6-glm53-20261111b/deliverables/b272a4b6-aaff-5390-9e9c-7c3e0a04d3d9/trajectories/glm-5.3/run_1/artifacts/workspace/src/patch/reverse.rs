// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Reversing a structured patch, so that applying the result undoes the original.

use super::{Hunk, Patch, PatchKey};
use crate::js::JsString;

fn swap_prefix(file_name: Option<&JsString>) -> Option<JsString> {
    let file_name = file_name?;
    if file_name == &JsString::from("/dev/null") {
        return Some(file_name.clone());
    }
    if file_name.starts_with(&JsString::from("a/")) {
        let mut out = JsString::from("b/");
        out.push(&file_name.slice(2, file_name.len()));
        return Some(out);
    }
    if file_name.starts_with(&JsString::from("b/")) {
        let mut out = JsString::from("a/");
        out.push(&file_name.slice(2, file_name.len()));
        return Some(out);
    }
    Some(file_name.clone())
}

/// Returns a new structured patch which when applied will undo the original `patch`.
///
/// When `patch` is a Git-style patch, `reversePatch` handles extended header
/// information (relating to renames, file modes, etc.) to the extent that doing so is
/// possible, but note one fundamental limitation: the correct inverse of a patch
/// featuring `copy from`/`copy to` headers cannot, in general, be determined based on
/// the information contained in the patch alone, and so `reversePatch`'s output when
/// passed such a patch will usually be rejected by `git apply`. (The correct inverse
/// would be a patch that deletes the newly-created file, but for Git to apply such a
/// patch, the patch must explicitly delete every line of content in the file too, and
/// that content cannot be determined from the original patch on its own.
/// `reversePatch` therefore does the only vaguely reasonable thing it can do in this
/// scenario: it outputs a patch with a `deleted file mode` header - indicating that
/// the file should be deleted - but no hunks.)
pub fn reverse_patch(patch: &Patch) -> Patch {
    let mut reversed = patch.clone();

    // The spread copies every member, and the members listed here are redefined at
    // the position the spread gave them; a member the original does not have is added
    // at the end.
    reversed.old_file_name = if patch.is_git.unwrap_or(false) {
        swap_prefix(patch.new_file_name.as_ref())
    } else {
        patch.new_file_name.clone()
    };
    reversed.mark(PatchKey::OldFileName);
    reversed.old_header = patch.new_header.clone();
    reversed.mark(PatchKey::OldHeader);
    reversed.new_file_name = if patch.is_git.unwrap_or(false) {
        swap_prefix(patch.old_file_name.as_ref())
    } else {
        patch.old_file_name.clone()
    };
    reversed.mark(PatchKey::NewFileName);
    reversed.new_header = patch.old_header.clone();
    reversed.mark(PatchKey::NewHeader);
    reversed.old_mode = patch.new_mode.clone();
    reversed.mark(PatchKey::OldMode);
    reversed.new_mode = patch.old_mode.clone();
    reversed.mark(PatchKey::NewMode);
    reversed.is_create = patch.is_delete;
    reversed.mark(PatchKey::IsCreate);
    reversed.is_delete = patch.is_create;
    reversed.mark(PatchKey::IsDelete);
    reversed.hunks = patch
        .hunks
        .iter()
        .map(|hunk| {
            Hunk::reversed(
                hunk.new_start,
                hunk.new_lines,
                hunk.old_start,
                hunk.old_lines,
                hunk.lines
                    .iter()
                    .map(|line| {
                        if line.starts_with(&JsString::from("-")) {
                            let mut out = JsString::from("+");
                            out.push(&line.slice(1, line.len()));
                            out
                        } else if line.starts_with(&JsString::from("+")) {
                            let mut out = JsString::from("-");
                            out.push(&line.slice(1, line.len()));
                            out
                        } else {
                            line.clone()
                        }
                    })
                    .collect(),
            )
        })
        .collect();

    if patch.is_copy.unwrap_or(false) {
        // Reversing a copy means deleting the file that was created by the copy.
        // The "old" file in the reversed patch is the copy destination (which
        // exists and should be removed), and the "new" file is /dev/null.
        //
        // Note: we clear the hunks because the original copy's hunks describe
        // the diff between the source and destination, not the full content of
        // the destination file, so they can't be meaningfully reversed into a
        // deletion hunk. This means the resulting patch is not something
        // `git apply` will accept (it requires deletion patches to include a
        // hunk removing every line). Producing a correct deletion hunk would
        // require knowing the full content of the copy destination, which we
        // don't have. Consumers that need a `git apply`-compatible patch will
        // need to resolve the full file content themselves.
        reversed.new_file_name = Some(JsString::from("/dev/null"));
        reversed.new_header = crate::patch::Header::Absent;
        reversed.is_delete = Some(true);
        reversed.unmark(PatchKey::IsCreate);
        reversed.unmark(PatchKey::IsCopy);
        reversed.unmark(PatchKey::IsRename);
        reversed.is_copy = None;
        reversed.is_rename = None;
        reversed.hunks = Vec::new();
    }
    // Reversing a rename is just a rename in the opposite direction;
    // isRename stays set and the filenames are already swapped above.

    reversed
}

/// Reverses each patch of an array, in reverse order (as the original does with
/// `.map().reverse()`).
pub fn reverse_patches(patches: &[Patch]) -> Vec<Patch> {
    let mut reversed: Vec<Patch> = patches.iter().map(reverse_patch).collect();
    reversed.reverse();
    reversed
}
