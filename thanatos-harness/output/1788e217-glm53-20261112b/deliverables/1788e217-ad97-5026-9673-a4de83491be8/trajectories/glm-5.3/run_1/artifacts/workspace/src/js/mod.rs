// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! JavaScript semantics needed by the port: UTF-16 strings, ECMAScript values,
//! `Number::toString` formatting, `JSON.parse` (with the exact `SyntaxError`
//! messages of the JavaScript runtime) and `JSON.stringify`.

pub mod json;
pub mod number;
pub mod string;
pub mod value;

pub use json::{json_parse, json_stringify};
pub use number::js_number_to_json;
pub use string::{JString, Js};
pub use value::Value;
