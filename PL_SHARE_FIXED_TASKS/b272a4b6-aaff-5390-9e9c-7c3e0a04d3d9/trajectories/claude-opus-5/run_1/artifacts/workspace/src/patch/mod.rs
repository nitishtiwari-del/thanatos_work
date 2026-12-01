// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Structured patches: creating, formatting, parsing, applying and reversing them.

pub mod apply;
pub mod create;
pub mod line_endings;
pub mod parse;
pub mod reverse;

use crate::js::string::JsStr;

/// A member of a structured patch.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PatchKey {
    OldFileName,
    NewFileName,
    OldHeader,
    NewHeader,
    Hunks,
    Index,
    IsGit,
    IsRename,
    IsCopy,
    IsCreate,
    IsDelete,
    OldMode,
    NewMode,
    IsBinary,
}

impl PatchKey {
    pub fn name(self) -> &'static str {
        match self {
            PatchKey::OldFileName => "oldFileName",
            PatchKey::NewFileName => "newFileName",
            PatchKey::OldHeader => "oldHeader",
            PatchKey::NewHeader => "newHeader",
            PatchKey::Hunks => "hunks",
            PatchKey::Index => "index",
            PatchKey::IsGit => "isGit",
            PatchKey::IsRename => "isRename",
            PatchKey::IsCopy => "isCopy",
            PatchKey::IsCreate => "isCreate",
            PatchKey::IsDelete => "isDelete",
            PatchKey::OldMode => "oldMode",
            PatchKey::NewMode => "newMode",
            PatchKey::IsBinary => "isBinary",
        }
    }
}

/// The value of a patch member. `Undefined` is a member that is there but has no value, as
/// assigning `undefined` in JavaScript leaves it: it keeps its place among the keys but is left
/// out of the JSON.
#[derive(Debug, Clone, Default)]
pub enum Member {
    #[default]
    Undefined,
    /// The headers of a patch may be `null`, which the command accepts for them.
    Null,
    Str(JsStr),
    Flag(bool),
    Hunks(Vec<Hunk>),
}

/// A structured patch.
///
/// The members are kept in insertion order, like the properties of the JavaScript object this is
/// a translation of, because the order is visible in the command's JSON output.
#[derive(Debug, Clone, Default)]
pub struct Patch {
    members: Vec<(PatchKey, Member)>,
}

impl Patch {
    pub fn new() -> Self {
        Patch {
            members: Vec::new(),
        }
    }

    /// `patch[key] = value`.
    pub fn set(&mut self, key: PatchKey, value: Member) {
        match self.members.iter_mut().find(|(name, _)| *name == key) {
            Some(entry) => entry.1 = value,
            None => self.members.push((key, value)),
        }
    }

    pub fn set_str(&mut self, key: PatchKey, value: impl Into<JsStr>) {
        self.set(key, Member::Str(value.into()));
    }

    pub fn set_flag(&mut self, key: PatchKey, value: bool) {
        self.set(key, Member::Flag(value));
    }

    pub fn set_hunks(&mut self, hunks: Vec<Hunk>) {
        self.set(PatchKey::Hunks, Member::Hunks(hunks));
    }

    /// `delete patch[key]`.
    pub fn delete(&mut self, key: PatchKey) {
        self.members.retain(|(name, _)| *name != key);
    }

    pub fn get(&self, key: PatchKey) -> &Member {
        self.members
            .iter()
            .find(|(name, _)| *name == key)
            .map(|(_, value)| value)
            .unwrap_or(&Member::Undefined)
    }

    /// The member as a string, or `None` where it is `undefined`.
    pub fn str(&self, key: PatchKey) -> Option<&JsStr> {
        match self.get(key) {
            Member::Str(text) => Some(text),
            _ => None,
        }
    }

    /// Whether the member is truthy. An empty string is falsy, as in JavaScript.
    pub fn truthy(&self, key: PatchKey) -> bool {
        match self.get(key) {
            Member::Undefined | Member::Null => false,
            Member::Str(text) => !text.is_empty(),
            Member::Flag(flag) => *flag,
            Member::Hunks(_) => true,
        }
    }

    pub fn hunks(&self) -> &[Hunk] {
        match self.get(PatchKey::Hunks) {
            Member::Hunks(hunks) => hunks,
            _ => &[],
        }
    }

    pub fn members(&self) -> &[(PatchKey, Member)] {
        &self.members
    }
}

/// The order a hunk's members were assigned in, which the JSON output follows.
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub enum HunkKeyOrder {
    /// `oldStart`, `oldLines`, `newStart`, `newLines`, `lines`.
    #[default]
    Standard,
    /// `oldLines`, `oldStart`, `newLines`, `newStart`, `lines`, as `reversePatch` builds them.
    Reversed,
}

/// One hunk of a structured patch. The line numbers are JavaScript numbers, which need be neither
/// whole nor finite.
#[derive(Debug, Clone)]
pub struct Hunk {
    pub old_start: f64,
    pub old_lines: f64,
    pub new_start: f64,
    pub new_lines: f64,
    pub lines: Vec<JsStr>,
    pub key_order: HunkKeyOrder,
}

impl Hunk {
    pub fn new(
        old_start: f64,
        old_lines: f64,
        new_start: f64,
        new_lines: f64,
        lines: Vec<JsStr>,
    ) -> Self {
        Hunk {
            old_start,
            old_lines,
            new_start,
            new_lines,
            lines,
            key_order: HunkKeyOrder::Standard,
        }
    }
}
