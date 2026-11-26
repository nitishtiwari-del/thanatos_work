/*
Copyright 2026 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

use super::{BinaryOp, Expr};

/// The precedence level of an operation.
pub type Precedence = i32;

/// Var, Self, Parens, literals.
pub const MIN_PRECEDENCE: Precedence = 1;
/// Function calls and indexing.
pub const APPLY_PRECEDENCE: Precedence = 2;
/// Logical and bitwise negation, unary + -.
pub const UNARY_PRECEDENCE: Precedence = 4;
/// Local, If, Import, Function, Error.
pub const MAX_PRECEDENCE: Precedence = 16;

/// The precedence level of a binary operator.
pub fn binary_op_precedence(op: BinaryOp) -> Precedence {
    match op {
        BinaryOp::Mult | BinaryOp::Div | BinaryOp::Percent => 5,
        BinaryOp::Plus | BinaryOp::Minus => 6,
        BinaryOp::ShiftL | BinaryOp::ShiftR => 7,
        BinaryOp::Greater
        | BinaryOp::GreaterEq
        | BinaryOp::Less
        | BinaryOp::LessEq
        | BinaryOp::In => 8,
        BinaryOp::ManifestEqual | BinaryOp::ManifestUnequal => 9,
        BinaryOp::BitwiseAnd => 10,
        BinaryOp::BitwiseXor => 11,
        BinaryOp::BitwiseOr => 12,
        BinaryOp::And => 13,
        BinaryOp::Or => 14,
    }
}

/// The precedence level of an operation, so that it can be correctly parsed
/// and unparsed/formatted.
pub fn expr_precedence(node: &Expr) -> Precedence {
    match node {
        Expr::Apply(_)
        | Expr::ApplyBrace(_)
        | Expr::Index(_)
        | Expr::SuperIndex(_)
        | Expr::Slice(_) => APPLY_PRECEDENCE,
        Expr::Unary(_) => UNARY_PRECEDENCE,
        Expr::Binary(node) => binary_op_precedence(node.op),
        Expr::InSuper(_) => binary_op_precedence(BinaryOp::In),
        Expr::Local(_)
        | Expr::Assert(_)
        | Expr::Error(_)
        | Expr::Import(_)
        | Expr::ImportStr(_)
        | Expr::ImportBin(_)
        | Expr::Conditional(_) => MAX_PRECEDENCE,
        _ => MIN_PRECEDENCE,
    }
}
