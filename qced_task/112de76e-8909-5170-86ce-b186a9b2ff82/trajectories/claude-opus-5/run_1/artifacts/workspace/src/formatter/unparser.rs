/*
Copyright 2019 Google Inc. All rights reserved.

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

use crate::ast::*;
use crate::formatter::Options;

pub struct Unparser {
    buf: String,
    options: Options,
}

impl Unparser {
    pub fn new(options: Options) -> Unparser {
        Unparser {
            buf: String::new(),
            options,
        }
    }

    pub fn write(&mut self, s: &str) {
        self.buf.push_str(s);
    }

    pub fn into_string(self) -> String {
        self.buf
    }

    /// Pretty-prints fodder.
    ///
    /// The crowded and separate_token params control whether single whitespace
    /// characters are added to keep tokens from joining together in the
    /// output.  The intuition of crowded is that the caller passes true for
    /// crowded if the last thing printed would crowd whatever we're printing
    /// here.  For example, if we just printed a ',' then crowded would be
    /// true.  If we just printed a '(' then crowded would be false because we
    /// don't want the space after the '('.
    ///
    /// If crowded is true, a space is printed after any fodder, unless
    /// separate_token is false or the fodder ended with a newline.
    /// If crowded is true and separate_token is false and the fodder begins
    /// with an interstitial, then the interstitial is prefixed with a single
    /// space, but there is no space after the interstitial.
    /// If crowded is false and separate_token is true then a space character
    /// is only printed when the fodder ended with an interstitial comment
    /// (which creates a crowded situation where there was not one before).
    /// If crowded is false and separate_token is false then no space is
    /// printed after or before the fodder, even if the last fodder was an
    /// interstitial.
    fn fodder_fill(
        &mut self,
        fodder: &Fodder,
        crowded: bool,
        separate_token: bool,
        final_fodder: bool,
    ) {
        let mut crowded = crowded;
        let mut last_indent = 0;
        for (i, fod) in fodder.iter().enumerate() {
            let skip_trailing = final_fodder && i == fodder.len() - 1;
            match fod.kind {
                FodderKind::Paragraph => {
                    for (i, l) in fod.comment.iter().enumerate() {
                        // Do not indent empty lines (note: the first line is
                        // never empty).
                        if !l.is_empty() {
                            // The first line is already indented by the
                            // previous fodder.
                            if i > 0 {
                                for _ in 0..last_indent {
                                    self.write(" ");
                                }
                            }
                            let l = l.clone();
                            self.write(&l);
                        }
                        self.write("\n");
                    }
                    if !skip_trailing {
                        for _ in 0..fod.blanks {
                            self.write("\n");
                        }
                        for _ in 0..fod.indent {
                            self.write(" ");
                        }
                    }
                    last_indent = fod.indent;
                    crowded = false;
                }

                FodderKind::LineEnd => {
                    if !fod.comment.is_empty() {
                        self.write("  ");
                        let comment = fod.comment[0].clone();
                        self.write(&comment);
                    }
                    self.write("\n");
                    if !skip_trailing {
                        for _ in 0..fod.blanks {
                            self.write("\n");
                        }
                        for _ in 0..fod.indent {
                            self.write(" ");
                        }
                    }
                    last_indent = fod.indent;
                    crowded = false;
                }

                FodderKind::Interstitial => {
                    if crowded {
                        self.write(" ");
                    }
                    let comment = fod.comment[0].clone();
                    self.write(&comment);
                    crowded = true;
                }
            }
        }
        if separate_token && crowded {
            self.write(" ");
        }
    }

    fn fill(&mut self, fodder: &Fodder, crowded: bool, separate_token: bool) {
        self.fodder_fill(fodder, crowded, separate_token, false);
    }

    pub fn fill_final(&mut self, fodder: &Fodder, crowded: bool, separate_token: bool) {
        self.fodder_fill(fodder, crowded, separate_token, true);
    }

    fn unparse_specs(&mut self, spec: &ForSpec) {
        if let Some(outer) = &spec.outer {
            self.unparse_specs(outer);
        }
        self.fill(&spec.for_fodder, true, true);
        self.write("for");
        self.fill(&spec.var_fodder, true, true);
        let var_name = spec.var_name.to_string();
        self.write(&var_name);
        self.fill(&spec.in_fodder, true, true);
        self.write("in");
        self.unparse(&spec.expr, true);
        for cond in spec.conditions.iter() {
            self.fill(&cond.if_fodder, true, true);
            self.write("if");
            self.unparse(&cond.expr, true);
        }
    }

    fn unparse_params(
        &mut self,
        fodder_l: &Fodder,
        params: &[Parameter],
        trailing_comma: bool,
        fodder_r: &Fodder,
    ) {
        self.fill(fodder_l, false, false);
        self.write("(");
        let mut first = true;
        for param in params.iter() {
            if !first {
                self.write(",");
            }
            self.fill(&param.name_fodder, !first, true);
            self.unparse_id(&param.name);
            if let Some(default_arg) = &param.default_arg {
                self.fill(&param.eq_fodder, false, false);
                self.write("=");
                self.unparse(default_arg, false);
            }
            self.fill(&param.comma_fodder, false, false);
            first = false;
        }
        if trailing_comma {
            self.write(",");
        }
        self.fill(fodder_r, false, false);
        self.write(")");
    }

    fn unparse_field_params(&mut self, field: &ObjectField) {
        if let Some(m) = &field.method {
            self.unparse_params(
                &m.paren_left_fodder,
                &m.parameters,
                m.trailing_comma,
                &m.paren_right_fodder,
            );
        }
    }

    fn unparse_fields(&mut self, fields: &[ObjectField], crowded: bool) {
        let mut first = true;
        for field in fields.iter() {
            if !first {
                self.write(",");
            }

            match field.kind {
                ObjectFieldKind::Local => {
                    self.fill(&field.fodder1, !first || crowded, true);
                    self.write("local");
                    self.fill(&field.fodder2, true, true);
                    self.unparse_id(field.id.as_ref().expect("local field has an id"));
                    self.unparse_field_params(field);
                    self.fill(&field.op_fodder, true, true);
                    self.write("=");
                    self.unparse(field.expr2.as_ref().expect("local field has a body"), true);
                }

                ObjectFieldKind::FieldId => {
                    self.fill(&field.fodder1, !first || crowded, true);
                    self.unparse_id(field.id.as_ref().expect("field has an id"));
                    self.unparse_field_remainder(field);
                }

                ObjectFieldKind::FieldStr => {
                    self.unparse(
                        field.expr1.as_ref().expect("field has a name"),
                        !first || crowded,
                    );
                    self.unparse_field_remainder(field);
                }

                ObjectFieldKind::FieldExpr => {
                    self.fill(&field.fodder1, !first || crowded, true);
                    self.write("[");
                    self.unparse(field.expr1.as_ref().expect("field has a name"), false);
                    self.fill(&field.fodder2, false, false);
                    self.write("]");
                    self.unparse_field_remainder(field);
                }

                ObjectFieldKind::Assert => {
                    self.fill(&field.fodder1, !first || crowded, true);
                    self.write("assert");
                    self.unparse(field.expr2.as_ref().expect("assert has a condition"), true);
                    if let Some(expr3) = &field.expr3 {
                        self.fill(&field.op_fodder, true, true);
                        self.write(":");
                        self.unparse(expr3, true);
                    }
                }
            }

            first = false;
            self.fill(&field.comma_fodder, false, false);
        }
    }

    /// The part of a field after its name, factored out so we don't repeat
    /// ourselves for the 3 kinds of basic field.
    fn unparse_field_remainder(&mut self, field: &ObjectField) {
        self.unparse_field_params(field);
        self.fill(&field.op_fodder, false, false);
        if field.super_sugar {
            self.write("+");
        }
        match field.hide {
            ObjectFieldHide::Inherit => self.write(":"),
            ObjectFieldHide::Hidden => self.write("::"),
            ObjectFieldHide::Visible => self.write(":::"),
        }
        self.unparse(field.expr2.as_ref().expect("field has a body"), true);
    }

    fn unparse_id(&mut self, id: &Identifier) {
        let id = id.to_string();
        self.write(&id);
    }

    pub fn unparse(&mut self, expr: &ExprRef, crowded: bool) {
        if expr.left_recursive().is_none() {
            let fodder = expr.open_fodder().clone();
            self.fill(&fodder, crowded, true);
        }

        match &**expr {
            Expr::Apply(node) => {
                self.unparse(&node.target, crowded);
                self.fill(&node.fodder_left, false, false);
                self.write("(");
                let mut first = true;
                for arg in node.arguments.positional.iter() {
                    if !first {
                        self.write(",");
                    }
                    let space = !first;
                    self.unparse(&arg.expr, space);
                    self.fill(&arg.comma_fodder, false, false);
                    first = false;
                }
                for arg in node.arguments.named.iter() {
                    if !first {
                        self.write(",");
                    }
                    let space = !first;
                    self.fill(&arg.name_fodder, space, true);
                    self.unparse_id(&arg.name);
                    self.write("=");
                    self.unparse(&arg.arg, false);
                    self.fill(&arg.comma_fodder, false, false);
                    first = false;
                }
                if node.trailing_comma {
                    self.write(",");
                }
                self.fill(&node.fodder_right, false, false);
                self.write(")");
                if node.tail_strict {
                    self.fill(&node.tail_strict_fodder, true, true);
                    self.write("tailstrict");
                }
            }

            Expr::ApplyBrace(node) => {
                self.unparse(&node.left, crowded);
                self.unparse(&node.right, true);
            }

            Expr::Array(node) => {
                self.write("[");
                let mut first = true;
                for element in node.elements.iter() {
                    if !first {
                        self.write(",");
                    }
                    self.unparse(&element.expr, !first || self.options.pad_arrays);
                    self.fill(&element.comma_fodder, false, false);
                    first = false;
                }
                if node.trailing_comma {
                    self.write(",");
                }
                let crowded = !node.elements.is_empty();
                let pad_arrays = self.options.pad_arrays;
                self.fill(&node.close_fodder, crowded, pad_arrays);
                self.write("]");
            }

            Expr::ArrayComp(node) => {
                self.write("[");
                let pad_arrays = self.options.pad_arrays;
                self.unparse(&node.body, pad_arrays);
                self.fill(&node.trailing_comma_fodder, false, false);
                if node.trailing_comma {
                    self.write(",");
                }
                self.unparse_specs(&node.spec);
                self.fill(&node.close_fodder, true, pad_arrays);
                self.write("]");
            }

            Expr::Assert(node) => {
                self.write("assert");
                self.unparse(&node.cond, true);
                if let Some(message) = &node.message {
                    self.fill(&node.colon_fodder, true, true);
                    self.write(":");
                    self.unparse(message, true);
                }
                self.fill(&node.semicolon_fodder, false, false);
                self.write(";");
                self.unparse(&node.rest, true);
            }

            Expr::Binary(node) => {
                self.unparse(&node.left, crowded);
                self.fill(&node.op_fodder, true, true);
                self.write(node.op.as_str());
                self.unparse(&node.right, true);
            }

            Expr::Conditional(node) => {
                self.write("if");
                self.unparse(&node.cond, true);
                self.fill(&node.then_fodder, true, true);
                self.write("then");
                self.unparse(&node.branch_true, true);
                if let Some(branch_false) = &node.branch_false {
                    self.fill(&node.else_fodder, true, true);
                    self.write("else");
                    self.unparse(branch_false, true);
                }
            }

            Expr::Dollar(_) => self.write("$"),

            Expr::Error(node) => {
                self.write("error");
                self.unparse(&node.expr, true);
            }

            Expr::Function(node) => {
                self.write("function");
                self.unparse_params(
                    &node.paren_left_fodder,
                    &node.parameters,
                    node.trailing_comma,
                    &node.paren_right_fodder,
                );
                self.unparse(&node.body, true);
            }

            Expr::Import(node) => {
                self.write("import");
                self.unparse_literal_string(&node.file, true);
            }

            Expr::ImportStr(node) => {
                self.write("importstr");
                self.unparse_literal_string(&node.file, true);
            }

            Expr::ImportBin(node) => {
                self.write("importbin");
                self.unparse_literal_string(&node.file, true);
            }

            Expr::Index(node) => {
                self.unparse(&node.target, crowded);
                // Can also be the fodder before a '.'.
                self.fill(&node.left_bracket_fodder, false, false);
                match &node.id {
                    Some(id) => {
                        self.write(".");
                        // The fodder before the id.
                        self.fill(&node.right_bracket_fodder, false, false);
                        self.unparse_id(id);
                    }
                    None => {
                        self.write("[");
                        self.unparse(node.index.as_ref().expect("index has an index"), false);
                        self.fill(&node.right_bracket_fodder, false, false);
                        self.write("]");
                    }
                }
            }

            Expr::Slice(node) => {
                self.unparse(&node.target, crowded);
                self.fill(&node.left_bracket_fodder, false, false);
                self.write("[");
                if let Some(begin_index) = &node.begin_index {
                    self.unparse(begin_index, false);
                }
                self.fill(&node.end_colon_fodder, false, false);
                self.write(":");
                if let Some(end_index) = &node.end_index {
                    self.unparse(end_index, false);
                }
                if node.step.is_some() || !node.step_colon_fodder.is_empty() {
                    self.fill(&node.step_colon_fodder, false, false);
                    self.write(":");
                    if let Some(step) = &node.step {
                        self.unparse(step, false);
                    }
                }
                self.fill(&node.right_bracket_fodder, false, false);
                self.write("]");
            }

            Expr::InSuper(node) => {
                self.unparse(&node.index, true);
                self.fill(&node.in_fodder, true, true);
                self.write("in");
                self.fill(&node.super_fodder, true, true);
                self.write("super");
            }

            Expr::Local(node) => {
                self.write("local");
                assert!(!node.binds.is_empty(), "local with no binds");
                let mut first = true;
                for bind in node.binds.iter() {
                    if !first {
                        self.write(",");
                    }
                    first = false;
                    self.fill(&bind.var_fodder, true, true);
                    self.unparse_id(&bind.variable);
                    if let Some(fun) = &bind.fun {
                        self.unparse_params(
                            &fun.paren_left_fodder,
                            &fun.parameters,
                            fun.trailing_comma,
                            &fun.paren_right_fodder,
                        );
                    }
                    self.fill(&bind.eq_fodder, true, true);
                    self.write("=");
                    self.unparse(&bind.body, true);
                    self.fill(&bind.close_fodder, false, false);
                }
                self.write(";");
                self.unparse(&node.body, true);
            }

            Expr::LiteralBoolean(node) => {
                if node.value {
                    self.write("true");
                } else {
                    self.write("false");
                }
            }

            Expr::LiteralNumber(node) => {
                let original_string = node.original_string.clone();
                self.write(&original_string);
            }

            Expr::LiteralString(node) => self.unparse_string_contents(node),

            Expr::LiteralNull(_) => self.write("null"),

            Expr::Object(node) => {
                self.write("{");
                let pad_objects = self.options.pad_objects;
                self.unparse_fields(&node.fields, pad_objects);
                if node.trailing_comma {
                    self.write(",");
                }
                let crowded = !node.fields.is_empty();
                self.fill(&node.close_fodder, crowded, pad_objects);
                self.write("}");
            }

            Expr::ObjectComp(node) => {
                self.write("{");
                let pad_objects = self.options.pad_objects;
                self.unparse_fields(&node.fields, pad_objects);
                if node.trailing_comma {
                    self.write(",");
                }
                self.unparse_specs(&node.spec);
                self.fill(&node.close_fodder, true, pad_objects);
                self.write("}");
            }

            Expr::Parens(node) => {
                self.write("(");
                self.unparse(&node.inner, false);
                self.fill(&node.close_fodder, false, false);
                self.write(")");
            }

            Expr::SelfExpr(_) => self.write("self"),

            Expr::SuperIndex(node) => {
                self.write("super");
                self.fill(&node.dot_fodder, false, false);
                match &node.id {
                    Some(id) => {
                        self.write(".");
                        self.fill(&node.id_fodder, false, false);
                        self.unparse_id(id);
                    }
                    None => {
                        self.write("[");
                        self.unparse(
                            node.index.as_ref().expect("super index has an index"),
                            false,
                        );
                        self.fill(&node.id_fodder, false, false);
                        self.write("]");
                    }
                }
            }

            Expr::Var(node) => self.unparse_id(&node.id),

            Expr::Unary(node) => {
                self.write(node.op.as_str());
                self.unparse(&node.expr, false);
            }

            // These nodes only exist after desugaring, which the formatter
            // never does.
            Expr::DesugaredObject(_) | Expr::MakeArrayElement(_) => {
                unreachable!("unparsing a desugared node")
            }
        }
    }

    fn unparse_literal_string(&mut self, lit: &LiteralString, crowded: bool) {
        let fodder = lit.base.fodder.clone();
        self.fill(&fodder, crowded, true);
        self.unparse_string_contents(lit);
    }

    fn unparse_string_contents(&mut self, node: &LiteralString) {
        match node.kind {
            LiteralStringKind::Double => {
                self.write("\"");
                // The original escape codes are still in the string.
                let value = node.value.clone();
                self.write(&value);
                self.write("\"");
            }
            LiteralStringKind::Single => {
                self.write("'");
                // The original escape codes are still in the string.
                let value = node.value.clone();
                self.write(&value);
                self.write("'");
            }
            LiteralStringKind::Block => {
                let value: Vec<char> = node.value.chars().collect();
                self.write("|||");
                if value.last() != Some(&'\n') {
                    self.write("-");
                }
                self.write("\n");
                if value.first() != Some(&'\n') {
                    let block_indent = node.block_indent.clone();
                    self.write(&block_indent);
                }
                for (i, r) in value.iter().enumerate() {
                    // The formatter always outputs in unix mode.
                    if *r == '\r' {
                        continue;
                    }
                    self.buf.push(*r);
                    if *r == '\n' && i + 1 < value.len() && value[i + 1] != '\n' {
                        let block_indent = node.block_indent.clone();
                        self.write(&block_indent);
                    }
                }
                if value.last() != Some(&'\n') {
                    self.write("\n");
                }
                let block_term_indent = node.block_term_indent.clone();
                self.write(&block_term_indent);
                self.write("|||");
            }
            LiteralStringKind::VerbatimDouble => {
                self.write("@\"");
                // Escapes were processed by the parser, so put them back in.
                let value = node.value.clone();
                for r in value.chars() {
                    if r == '"' {
                        self.write("\"\"");
                    } else {
                        self.buf.push(r);
                    }
                }
                self.write("\"");
            }
            LiteralStringKind::VerbatimSingle => {
                self.write("@'");
                // Escapes were processed by the parser, so put them back in.
                let value = node.value.clone();
                for r in value.chars() {
                    if r == '\'' {
                        self.write("''");
                    } else {
                        self.buf.push(r);
                    }
                }
                self.write("'");
            }
        }
    }
}
