// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! The JavaScript semantics the library is written against: strings of UTF-16 code units,
//! double-precision numbers with JavaScript's conversions and printing, JavaScript values,
//! `JSON.parse` and `JSON.stringify`, and thrown errors.

pub mod error;
pub mod json;
pub mod number;
pub mod string;
pub mod value;
