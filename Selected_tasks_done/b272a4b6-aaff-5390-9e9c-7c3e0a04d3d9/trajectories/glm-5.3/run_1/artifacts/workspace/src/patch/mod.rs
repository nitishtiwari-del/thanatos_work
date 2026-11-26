// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Creating, parsing, applying and reversing unified diff patches, and the structured
//! patch they are built from.

pub mod apply;
pub mod create;
pub mod line_endings;
pub mod parse;
pub mod reverse;

use crate::js::{JsString, JsValue};

/// The members a structured patch has, in the order they were defined. The order is
/// what `JSON.stringify` writes them in, so the patches keep it.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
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
    pub fn from_name(name: &JsString) -> Option<Self> {
        for (text, key) in [
            ("oldFileName", PatchKey::OldFileName),
            ("newFileName", PatchKey::NewFileName),
            ("oldHeader", PatchKey::OldHeader),
            ("newHeader", PatchKey::NewHeader),
            ("hunks", PatchKey::Hunks),
            ("index", PatchKey::Index),
            ("isGit", PatchKey::IsGit),
            ("isRename", PatchKey::IsRename),
            ("isCopy", PatchKey::IsCopy),
            ("isCreate", PatchKey::IsCreate),
            ("isDelete", PatchKey::IsDelete),
            ("oldMode", PatchKey::OldMode),
            ("newMode", PatchKey::NewMode),
            ("isBinary", PatchKey::IsBinary),
        ] {
            if name == text {
                return Some(key);
            }
        }
        None
    }

    pub fn name(&self) -> &'static str {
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

/// The members a hunk has, in the order they were defined.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum HunkKey {
    OldStart,
    OldLines,
    NewStart,
    NewLines,
    Lines,
}

impl HunkKey {
    pub fn name(&self) -> &'static str {
        match self {
            HunkKey::OldStart => "oldStart",
            HunkKey::OldLines => "oldLines",
            HunkKey::NewStart => "newStart",
            HunkKey::NewLines => "newLines",
            HunkKey::Lines => "lines",
        }
    }

    pub fn from_name(name: &JsString) -> Option<Self> {
        for (text, key) in [
            ("oldStart", HunkKey::OldStart),
            ("oldLines", HunkKey::OldLines),
            ("newStart", HunkKey::NewStart),
            ("newLines", HunkKey::NewLines),
            ("lines", HunkKey::Lines),
        ] {
            if name == text {
                return Some(key);
            }
        }
        None
    }
}

/// One hunk of a patch: the line numbers it applies at, and the lines themselves,
/// each starting with ' ', '-', '+' or '\\'.
#[derive(Clone, Debug, PartialEq)]
pub struct Hunk {
    pub old_start: f64,
    pub old_lines: f64,
    pub new_start: f64,
    pub new_lines: f64,
    pub lines: Vec<JsString>,
    /// The members the hunk has, in the order they were defined.
    pub order: Vec<HunkKey>,
}

impl Hunk {
    /// A hunk with the members in the order `parseHunk` and the patch creation code
    /// define them.
    pub fn new(
        old_start: f64,
        old_lines: f64,
        new_start: f64,
        new_lines: f64,
        lines: Vec<JsString>,
    ) -> Self {
        Hunk {
            old_start,
            old_lines,
            new_start,
            new_lines,
            lines,
            order: vec![
                HunkKey::OldStart,
                HunkKey::OldLines,
                HunkKey::NewStart,
                HunkKey::NewLines,
                HunkKey::Lines,
            ],
        }
    }

    /// A hunk with the member order `reversePatch` defines them in.
    pub fn reversed(
        old_start: f64,
        old_lines: f64,
        new_start: f64,
        new_lines: f64,
        lines: Vec<JsString>,
    ) -> Self {
        Hunk {
            old_start,
            old_lines,
            new_start,
            new_lines,
            lines,
            order: vec![
                HunkKey::OldLines,
                HunkKey::OldStart,
                HunkKey::NewLines,
                HunkKey::NewStart,
                HunkKey::Lines,
            ],
        }
    }
}

/// A header member: absent (which reads as `undefined`), explicitly null, or text.
#[derive(Clone, Debug, Default, PartialEq)]
pub enum Header {
    #[default]
    Absent,
    Null,
    Text(JsString),
}

impl Header {
    /// The JavaScript value of the member.
    pub fn value(&self) -> JsValue {
        match self {
            Header::Absent => JsValue::Undefined,
            Header::Null => JsValue::Null,
            Header::Text(text) => JsValue::Str(text.clone()),
        }
    }

    /// Its truthiness, as `patch.oldHeader ? ...` applies it.
    pub fn is_truthy(&self) -> bool {
        match self {
            Header::Absent | Header::Null => false,
            Header::Text(text) => !text.is_empty(),
        }
    }
}

/// A structured patch: the files it applies to, and its hunks.
#[derive(Clone, Debug, PartialEq)]
pub struct Patch {
    pub old_file_name: Option<JsString>,
    pub new_file_name: Option<JsString>,
    pub old_header: Header,
    pub new_header: Header,
    pub hunks: Vec<Hunk>,
    pub index: Option<JsString>,
    /// Set to true when the patch was parsed from a Git-style diff (one with a
    /// `diff --git` header). Controls whether `formatPatch` emits a `diff --git`
    /// header (instead of `Index:` / underline headers) when formatting the patch.
    /// `None` is a member the patch does not have, which reads as `undefined`.
    pub is_git: Option<bool>,
    /// Set to true when parsing a Git diff that includes `rename from`/`rename to`
    /// extended headers, indicating the file was renamed (and the old file no longer
    /// exists). Consumers applying the patch should delete the old file.
    pub is_rename: Option<bool>,
    /// Set to true when parsing a Git diff that includes `copy from`/`copy to`
    /// extended headers, indicating the file was copied (and the old file still
    /// exists). Consumers applying the patch should NOT delete the old file.
    pub is_copy: Option<bool>,
    /// Set to true when parsing a Git diff that includes a `new file mode` extended
    /// header, indicating the file was newly created.
    pub is_create: Option<bool>,
    /// Set to true when parsing a Git diff that includes a `deleted file mode`
    /// extended header, indicating the file was deleted.
    pub is_delete: Option<bool>,
    /// The file mode (e.g. '100644', '100755') of the old file, parsed from Git
    /// extended headers (`old mode` or `deleted file mode`).
    pub old_mode: Option<JsString>,
    /// The file mode of the new file, parsed from Git extended headers (`new mode` or
    /// `new file mode`).
    pub new_mode: Option<JsString>,
    /// Set to true when parsing a Git diff that includes a `Binary files ... differ`
    /// line, indicating a binary file change.
    pub is_binary: Option<bool>,
    /// The members the patch has, in the order they were defined. A member that is
    /// present with the value `undefined` (which `JSON.stringify` skips) is recorded
    /// here too.
    pub order: Vec<PatchKey>,
}

/// The JavaScript value of an optional boolean member: `undefined` when the patch does
/// not have it, which `JSON.stringify` skips.
fn option_bool(value: Option<bool>) -> JsValue {
    match value {
        Some(value) => JsValue::Bool(value),
        None => JsValue::Undefined,
    }
}

impl Default for Patch {
    fn default() -> Self {
        Self::new()
    }
}

impl Patch {
    pub fn new() -> Self {
        Patch {
            old_file_name: None,
            new_file_name: None,
            old_header: Header::Absent,
            new_header: Header::Absent,
            hunks: Vec::new(),
            index: None,
            is_git: None,
            is_rename: None,
            is_copy: None,
            is_create: None,
            is_delete: None,
            old_mode: None,
            new_mode: None,
            is_binary: None,
            order: Vec::new(),
        }
    }

    /// Records a member as present, at its existing position when it already was.
    pub fn mark(&mut self, key: PatchKey) {
        if !self.order.contains(&key) {
            self.order.push(key);
        }
    }

    /// Records a member as absent, as `delete` does.
    pub fn unmark(&mut self, key: PatchKey) {
        self.order.retain(|&existing| existing != key);
    }

    /// Defines the member with the given name, at its existing position when it
    /// already was present. Returns false when the name is not a member of a patch.
    pub fn define(&mut self, name: &JsString, value: JsValue) -> bool {
        let key = match PatchKey::from_name(name) {
            Some(key) => key,
            None => return false,
        };
        self.mark(key);
        match (key, value) {
            (PatchKey::OldFileName, JsValue::Str(s)) => self.old_file_name = Some(s),
            (PatchKey::OldFileName, JsValue::Undefined) => self.old_file_name = None,
            (PatchKey::NewFileName, JsValue::Str(s)) => self.new_file_name = Some(s),
            (PatchKey::NewFileName, JsValue::Undefined) => self.new_file_name = None,
            (PatchKey::OldHeader, JsValue::Str(s)) => self.old_header = Header::Text(s),
            (PatchKey::OldHeader, JsValue::Undefined) => self.old_header = Header::Absent,
            (PatchKey::OldHeader, JsValue::Null) => self.old_header = Header::Null,
            (PatchKey::NewHeader, JsValue::Str(s)) => self.new_header = Header::Text(s),
            (PatchKey::NewHeader, JsValue::Undefined) => self.new_header = Header::Absent,
            (PatchKey::NewHeader, JsValue::Null) => self.new_header = Header::Null,
            (PatchKey::Index, JsValue::Str(s)) => self.index = Some(s),
            (PatchKey::Index, JsValue::Undefined) => self.index = None,
            (PatchKey::IsGit, JsValue::Bool(b)) => self.is_git = Some(b),
            (PatchKey::IsGit, JsValue::Undefined) => self.is_git = None,
            (PatchKey::IsRename, JsValue::Bool(b)) => self.is_rename = Some(b),
            (PatchKey::IsRename, JsValue::Undefined) => self.is_rename = None,
            (PatchKey::IsCopy, JsValue::Bool(b)) => self.is_copy = Some(b),
            (PatchKey::IsCopy, JsValue::Undefined) => self.is_copy = None,
            (PatchKey::IsCreate, JsValue::Bool(b)) => self.is_create = Some(b),
            (PatchKey::IsCreate, JsValue::Undefined) => self.is_create = None,
            (PatchKey::IsDelete, JsValue::Bool(b)) => self.is_delete = Some(b),
            (PatchKey::IsDelete, JsValue::Undefined) => self.is_delete = None,
            (PatchKey::IsBinary, JsValue::Bool(b)) => self.is_binary = Some(b),
            (PatchKey::IsBinary, JsValue::Undefined) => self.is_binary = None,
            (PatchKey::OldMode, JsValue::Str(s)) => self.old_mode = Some(s),
            (PatchKey::OldMode, JsValue::Undefined) => self.old_mode = None,
            (PatchKey::NewMode, JsValue::Str(s)) => self.new_mode = Some(s),
            (PatchKey::NewMode, JsValue::Undefined) => self.new_mode = None,
            (PatchKey::Hunks, _) => {}
            _ => {}
        }
        true
    }

    /// The value of a member.
    pub fn value(&self, key: PatchKey) -> JsValue {
        match key {
            PatchKey::OldFileName => match &self.old_file_name {
                Some(name) => JsValue::Str(name.clone()),
                None => JsValue::Undefined,
            },
            PatchKey::NewFileName => match &self.new_file_name {
                Some(name) => JsValue::Str(name.clone()),
                None => JsValue::Undefined,
            },
            PatchKey::OldHeader => self.old_header.value(),
            PatchKey::NewHeader => self.new_header.value(),
            PatchKey::Index => match &self.index {
                Some(index) => JsValue::Str(index.clone()),
                None => JsValue::Undefined,
            },
            PatchKey::IsGit => option_bool(self.is_git),
            PatchKey::IsRename => option_bool(self.is_rename),
            PatchKey::IsCopy => option_bool(self.is_copy),
            PatchKey::IsCreate => option_bool(self.is_create),
            PatchKey::IsDelete => option_bool(self.is_delete),
            PatchKey::IsBinary => option_bool(self.is_binary),
            PatchKey::OldMode => match &self.old_mode {
                Some(mode) => JsValue::Str(mode.clone()),
                None => JsValue::Undefined,
            },
            PatchKey::NewMode => match &self.new_mode {
                Some(mode) => JsValue::Str(mode.clone()),
                None => JsValue::Undefined,
            },
            PatchKey::Hunks => JsValue::Undefined,
        }
    }

    /// The value of a hunk's member.
    pub fn hunk_value(hunk: &Hunk, key: HunkKey) -> JsValue {
        match key {
            HunkKey::OldStart => JsValue::Number(hunk.old_start),
            HunkKey::OldLines => JsValue::Number(hunk.old_lines),
            HunkKey::NewStart => JsValue::Number(hunk.new_start),
            HunkKey::NewLines => JsValue::Number(hunk.new_lines),
            HunkKey::Lines => JsValue::array(
                hunk.lines
                    .iter()
                    .map(|line| JsValue::Str(line.clone()))
                    .collect(),
            ),
        }
    }

    /// The patch as the JavaScript value the command serializes, with its members in
    /// the order they were defined.
    pub fn to_value(&self) -> JsValue {
        let mut object = crate::js::JsObject::new();
        for key in &self.order {
            if *key == PatchKey::Hunks {
                object.define(
                    "hunks",
                    JsValue::array(
                        self.hunks
                            .iter()
                            .map(|hunk| {
                                let mut hunk_object = crate::js::JsObject::new();
                                for hunk_key in &hunk.order {
                                    hunk_object
                                        .define(hunk_key.name(), Self::hunk_value(hunk, *hunk_key));
                                }
                                JsValue::object(hunk_object)
                            })
                            .collect(),
                    ),
                );
            } else {
                object.define(key.name(), self.value(*key));
            }
        }
        JsValue::object(object)
    }

    /// Builds a patch from the JSON value the command received, whose members are
    /// validated already. The order of the members is the order of the JSON.
    pub fn from_value(value: &JsValue) -> Option<Patch> {
        let object = value.as_object()?;
        let mut patch = Patch::new();
        for (key, member) in object.entries() {
            if key == &JsString::from("hunks") {
                let hunks = member.as_array()?;
                for hunk_value in hunks.iter() {
                    let hunk_object = hunk_value.as_object()?;
                    let mut hunk = Hunk::new(0.0, 0.0, 0.0, 0.0, Vec::new());
                    hunk.order.clear();
                    for (hunk_key_name, hunk_member) in hunk_object.entries() {
                        let hunk_key = HunkKey::from_name(hunk_key_name)?;
                        hunk.order.push(hunk_key);
                        match (hunk_key, hunk_member) {
                            (HunkKey::OldStart, JsValue::Number(n)) => hunk.old_start = *n,
                            (HunkKey::OldLines, JsValue::Number(n)) => hunk.old_lines = *n,
                            (HunkKey::NewStart, JsValue::Number(n)) => hunk.new_start = *n,
                            (HunkKey::NewLines, JsValue::Number(n)) => hunk.new_lines = *n,
                            (HunkKey::Lines, JsValue::Array(lines)) => {
                                hunk.lines = lines
                                    .iter()
                                    .map(|line| line.as_str().cloned().expect("a string"))
                                    .collect();
                            }
                            _ => {}
                        }
                    }
                    patch.hunks.push(hunk);
                }
                patch.mark(PatchKey::Hunks);
            } else if !patch.define(key, member.clone()) {
                return None;
            }
        }
        Some(patch)
    }
}
