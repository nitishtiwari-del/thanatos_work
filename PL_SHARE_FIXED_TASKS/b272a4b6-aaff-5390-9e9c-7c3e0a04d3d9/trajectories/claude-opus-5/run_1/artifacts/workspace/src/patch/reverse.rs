// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Reversing patches.

use super::{Hunk, HunkKeyOrder, Member, Patch, PatchKey};
use crate::js::string::JsStr;

fn swap_prefix(file_name: &Member) -> Member {
    let Member::Str(name) = file_name else {
        return file_name.clone();
    };
    if *name == "/dev/null" {
        return file_name.clone();
    }
    if name.starts_with_str("a/") {
        return Member::Str(JsStr::from("b/").concat(&name.from_index(2)));
    }
    if name.starts_with_str("b/") {
        return Member::Str(JsStr::from("a/").concat(&name.from_index(2)));
    }
    file_name.clone()
}

/// Returns a new structured patch which when applied will undo the original `patch`.
///
/// When `patch` is a Git-style patch, `reversePatch` handles extended header information to the
/// extent that doing so is possible, but note one fundamental limitation: the correct inverse of a
/// patch featuring `copy from`/`copy to` headers cannot, in general, be determined from the patch
/// alone, so the output for such a patch is a patch with a `deleted file mode` header and no
/// hunks.
pub fn reverse_patch(patch: &Patch) -> Patch {
    let is_git = patch.truthy(PatchKey::IsGit);
    let mut reversed = patch.clone();

    let old_file_name = patch.get(PatchKey::OldFileName).clone();
    let new_file_name = patch.get(PatchKey::NewFileName).clone();
    reversed.set(
        PatchKey::OldFileName,
        if is_git {
            swap_prefix(&new_file_name)
        } else {
            new_file_name.clone()
        },
    );
    reversed.set(PatchKey::OldHeader, patch.get(PatchKey::NewHeader).clone());
    reversed.set(
        PatchKey::NewFileName,
        if is_git {
            swap_prefix(&old_file_name)
        } else {
            old_file_name.clone()
        },
    );
    reversed.set(PatchKey::NewHeader, patch.get(PatchKey::OldHeader).clone());
    reversed.set(PatchKey::OldMode, patch.get(PatchKey::NewMode).clone());
    reversed.set(PatchKey::NewMode, patch.get(PatchKey::OldMode).clone());
    reversed.set(PatchKey::IsCreate, patch.get(PatchKey::IsDelete).clone());
    reversed.set(PatchKey::IsDelete, patch.get(PatchKey::IsCreate).clone());
    reversed.set_hunks(
        patch
            .hunks()
            .iter()
            .map(|hunk| Hunk {
                old_lines: hunk.new_lines,
                old_start: hunk.new_start,
                new_lines: hunk.old_lines,
                new_start: hunk.old_start,
                lines: hunk
                    .lines
                    .iter()
                    .map(|line| {
                        if line.starts_with_str("-") {
                            JsStr::from("+").concat(&line.from_index(1))
                        } else if line.starts_with_str("+") {
                            JsStr::from("-").concat(&line.from_index(1))
                        } else {
                            line.clone()
                        }
                    })
                    .collect(),
                key_order: HunkKeyOrder::Reversed,
            })
            .collect(),
    );

    if patch.truthy(PatchKey::IsCopy) {
        // Reversing a copy means deleting the file that was created by the copy. The "old" file in
        // the reversed patch is the copy destination (which exists and should be removed), and the
        // "new" file is /dev/null.
        //
        // Note: we clear the hunks because the original copy's hunks describe the diff between the
        // source and destination, not the full content of the destination file, so they can't be
        // meaningfully reversed into a deletion hunk.
        reversed.set_str(PatchKey::NewFileName, "/dev/null");
        reversed.set(PatchKey::NewHeader, Member::Undefined);
        reversed.set_flag(PatchKey::IsDelete, true);
        reversed.delete(PatchKey::IsCreate);
        reversed.delete(PatchKey::IsCopy);
        reversed.delete(PatchKey::IsRename);
        reversed.set_hunks(Vec::new());
    }
    // Reversing a rename is just a rename in the opposite direction; isRename stays set and the
    // filenames are already swapped above.

    reversed
}

/// `reversePatch` on an array of patches: each patch is reversed and their order is reversed too.
pub fn reverse_patches(patches: &[Patch]) -> Vec<Patch> {
    let mut reversed: Vec<Patch> = patches.iter().map(reverse_patch).collect();
    reversed.reverse();
    reversed
}
