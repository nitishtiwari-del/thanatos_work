/*
Copyright 2016 Google Inc. All rights reserved.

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

use std::collections::HashSet;
use std::rc::Rc;

use crate::ast::*;
use crate::errors::StaticError;
use crate::parser::lexer::{Token, TokenKind, Tokens};
use crate::parser::string_util::string_unescape;

// ---------------------------------------------------------------------------

fn make_unexpected_error(t: &Token, while_doing: &str) -> StaticError {
    StaticError::new(format!("Unexpected: {}", t), t.loc.clone()).with_context(while_doing)
}

fn loc_from_tokens(begin: &LocationRange, end: &LocationRange) -> LocationRange {
    location_range_between(begin, end)
}

fn loc_from_token_ast(begin: &LocationRange, end: &Expr) -> LocationRange {
    location_range_between(begin, end.loc())
}

// ---------------------------------------------------------------------------

struct Parser {
    t: Tokens,
    curr: usize,
}

/// The result of parsing an argument: fodder, identifier, fodder, expression.
type Argument = (Fodder, Option<Identifier>, Fodder, ExprRef);

impl Parser {
    fn new(t: Tokens) -> Parser {
        Parser { t, curr: 0 }
    }

    fn pop(&mut self) -> Token {
        let t = self.t[self.curr].clone();
        self.curr += 1;
        t
    }

    fn peek(&self) -> &Token {
        &self.t[self.curr]
    }

    fn double_peek(&self) -> &Token {
        &self.t[self.curr + 1]
    }

    fn unexpected_token_error(&self, tk: TokenKind, t: &Token) -> StaticError {
        assert!(tk != t.kind, "unexpectedly expected token kind");
        StaticError::new(
            format!("Expected token {} but got {}", tk, t),
            t.loc.clone(),
        )
    }

    fn pop_expect(&mut self, tk: TokenKind) -> Result<Token, StaticError> {
        let t = self.pop();
        if t.kind != tk {
            return Err(self.unexpected_token_error(tk, &t));
        }
        Ok(t)
    }

    fn pop_expect_op(&mut self, op: &str) -> Result<Token, StaticError> {
        let t = self.pop();
        if t.kind != TokenKind::Operator || t.data != op {
            return Err(StaticError::new(
                format!("Expected operator {} but got {}", op, t),
                t.loc.clone(),
            ));
        }
        Ok(t)
    }

    /// Parses either `<f1> id <f2> = expr` or just `expr`.
    fn parse_argument(&mut self) -> Result<Argument, StaticError> {
        let mut id_fodder = Fodder::new();
        let mut id = None;
        let mut eq_fodder = Fodder::new();
        if self.peek().kind == TokenKind::Identifier
            && self.double_peek().kind == TokenKind::Operator
            && self.double_peek().data == "="
        {
            let ident = self.pop();
            id = Some(Rc::from(ident.data.as_str()));
            id_fodder = ident.fodder;
            let eq = self.pop();
            eq_fodder = eq.fodder;
        }
        let expr = self.parse(MAX_PRECEDENCE)?;
        Ok((id_fodder, id, eq_fodder, expr))
    }

    fn parse_arguments(
        &mut self,
        element_kind: &str,
    ) -> Result<(Token, Arguments, bool), StaticError> {
        let mut args = Arguments::default();
        let mut got_comma = false;
        let mut named_argument_added = false;
        let mut first = true;
        loop {
            let mut comma_fodder = Fodder::new();
            let next = self.peek();

            if next.kind == TokenKind::ParenR {
                // got_comma can be true or false here.
                return Ok((self.pop(), args, got_comma));
            }

            if !first && !got_comma {
                return Err(StaticError::new(
                    format!(
                        "Expected a comma before next {}, got {}",
                        element_kind, next
                    ),
                    next.loc.clone(),
                ));
            }

            let next_loc = next.loc.clone();
            let (id_fodder, id, eq_fodder, expr) = self.parse_argument()?;

            if self.peek().kind == TokenKind::Comma {
                let comma = self.pop();
                got_comma = true;
                comma_fodder = comma.fodder;
            } else {
                got_comma = false;
            }

            match id {
                None => {
                    if named_argument_added {
                        return Err(StaticError::new(
                            "Positional argument after a named argument is not allowed",
                            next_loc,
                        ));
                    }
                    args.positional.push(CommaSeparatedExpr {
                        expr,
                        comma_fodder: if got_comma {
                            comma_fodder
                        } else {
                            Fodder::new()
                        },
                    });
                }
                Some(name) => {
                    named_argument_added = true;
                    args.named.push(NamedArgument {
                        name_fodder: id_fodder,
                        name,
                        eq_fodder,
                        arg: expr,
                        comma_fodder,
                    });
                }
            }

            first = false;
        }
    }

    /// Parses either `<f1> id <f2> = expr` or just `<f1> id`.
    fn parse_parameter(&mut self) -> Result<Parameter, StaticError> {
        let ident = self
            .pop_expect(TokenKind::Identifier)
            .map_err(|err| err.with_context("parsing parameter"))?;
        let mut ret = Parameter {
            name_fodder: ident.fodder.clone(),
            name: Rc::from(ident.data.as_str()),
            comma_fodder: Fodder::new(),
            eq_fodder: Fodder::new(),
            default_arg: None,
            loc: ident.loc.clone(),
        };
        if self.peek().kind == TokenKind::Operator && self.peek().data == "=" {
            let eq = self.pop();
            ret.eq_fodder = eq.fodder;
            let default_arg = self.parse(MAX_PRECEDENCE)?;
            ret.loc = loc_from_token_ast(&ident.loc, &default_arg);
            ret.default_arg = Some(default_arg);
        }
        Ok(ret)
    }

    fn parse_parameters(
        &mut self,
        element_kind: &str,
    ) -> Result<(Token, Vec<Parameter>, bool), StaticError> {
        let mut params = Vec::new();
        let mut got_comma = false;
        let mut first = true;
        let paren_r;
        loop {
            let next = self.peek();

            if next.kind == TokenKind::ParenR {
                // got_comma can be true or false here.
                paren_r = self.pop();
                break;
            }

            if !first && !got_comma {
                return Err(StaticError::new(
                    format!(
                        "Expected a comma before next {}, got {}",
                        element_kind, next
                    ),
                    next.loc.clone(),
                ));
            }

            let mut param = self.parse_parameter()?;

            if self.peek().kind == TokenKind::Comma {
                let comma = self.pop();
                param.comma_fodder = comma.fodder;
                got_comma = true;
            } else {
                got_comma = false;
            }
            params.push(param);

            first = false;
        }

        Ok((paren_r, params, got_comma))
    }

    fn parse_bind(&mut self, binds: &mut Vec<LocalBind>) -> Result<Token, StaticError> {
        let var_id = self.pop_expect(TokenKind::Identifier)?;
        for b in binds.iter() {
            if *b.variable == *var_id.data {
                return Err(StaticError::new(
                    format!("Duplicate local var: {}", var_id.data),
                    var_id.loc.clone(),
                ));
            }
        }

        let mut fun = None;
        if self.peek().kind == TokenKind::ParenL {
            let paren_l = self.pop();
            let (paren_r, params, got_comma) = self.parse_parameters("function parameter")?;
            fun = Some(FunctionSugar {
                paren_left_fodder: paren_l.fodder,
                parameters: params,
                trailing_comma: got_comma,
                paren_right_fodder: paren_r.fodder,
                loc: LocationRange::default(),
                ctx: None,
            });
        }

        let eq_token = self.pop_expect_op("=")?;
        let body = self.parse(MAX_PRECEDENCE)?;

        let delim = self.pop();
        if delim.kind != TokenKind::Semicolon && delim.kind != TokenKind::Comma {
            return Err(StaticError::new(
                format!("Expected , or ; but got {}", delim),
                delim.loc.clone(),
            ));
        }

        let loc = loc_from_token_ast(&var_id.loc, &body);
        if let Some(fun) = &mut fun {
            fun.loc = loc.clone();
        }
        binds.push(LocalBind {
            var_fodder: var_id.fodder,
            variable: Rc::from(var_id.data.as_str()),
            eq_fodder: eq_token.fodder,
            body,
            fun,
            close_fodder: delim.fodder.clone(),
            loc,
        });

        Ok(delim)
    }

    fn parse_object_assignment_op(
        &mut self,
    ) -> Result<(Fodder, bool, ObjectFieldHide), StaticError> {
        let op = self.pop_expect(TokenKind::Operator)?;
        let op_fodder = op.fodder;
        let mut op_str = op.data.as_str();
        let mut plus_sugar = false;
        if op_str.starts_with('+') {
            plus_sugar = true;
            op_str = &op_str[1..];
        }

        let bad_op = || {
            StaticError::new(
                format!(
                    "Expected one of :, ::, :::, +:, +::, +:::, got: {}",
                    op.data
                ),
                op.loc.clone(),
            )
        };

        let mut num_colons = 0;
        while !op_str.is_empty() {
            if !op_str.starts_with(':') {
                return Err(bad_op());
            }
            op_str = &op_str[1..];
            num_colons += 1;
        }

        let hide = match num_colons {
            1 => ObjectFieldHide::Inherit,
            2 => ObjectFieldHide::Hidden,
            3 => ObjectFieldHide::Visible,
            _ => return Err(bad_op()),
        };

        Ok((op_fodder, plus_sugar, hide))
    }

    fn parse_object_remainder_comp(
        &mut self,
        fields: Vec<ObjectField>,
        got_comma: bool,
        tok: &Token,
        next: &Token,
    ) -> Result<(ExprRef, Token), StaticError> {
        let mut num_fields = 0;
        let mut num_asserts = 0;
        let mut field: Option<&ObjectField> = None;
        for f in fields.iter() {
            if f.kind == ObjectFieldKind::Local {
                continue;
            }
            if f.kind == ObjectFieldKind::Assert {
                num_asserts += 1;
                continue;
            }
            num_fields += 1;
            field = Some(f);
        }

        if num_asserts > 0 {
            return Err(StaticError::new(
                "Object comprehension cannot have asserts",
                next.loc.clone(),
            ));
        }
        if num_fields != 1 {
            return Err(StaticError::new(
                "Object comprehension can only have one field",
                next.loc.clone(),
            ));
        }
        let field = field.unwrap();
        if field.hide != ObjectFieldHide::Inherit {
            return Err(StaticError::new(
                "Object comprehensions cannot have hidden fields",
                next.loc.clone(),
            ));
        }
        if field.kind != ObjectFieldKind::FieldExpr {
            return Err(StaticError::new(
                "Object comprehensions can only have [e] fields",
                next.loc.clone(),
            ));
        }
        let (spec, last) = self.parse_comprehension_specs(next.clone(), TokenKind::BraceR)?;
        let node = Expr::ObjectComp(ObjectComp {
            base: NodeBase::new(loc_from_tokens(&tok.loc, &last.loc), tok.fodder.clone()),
            fields,
            trailing_comma: got_comma,
            trailing_comma_fodder: Fodder::new(),
            spec,
            close_fodder: last.fodder.clone(),
        });
        Ok((Rc::new(node), last))
    }

    fn parse_object_remainder_field(
        &mut self,
        literal_fields: &mut HashSet<String>,
        next: &Token,
    ) -> Result<ObjectField, StaticError> {
        let kind;
        let mut fodder1 = Fodder::new();
        let mut expr1 = None;
        let mut id = None;
        let mut fodder2 = Fodder::new();

        match next.kind {
            TokenKind::Identifier => {
                kind = ObjectFieldKind::FieldId;
                id = Some(Rc::from(next.data.as_str()));
                fodder1 = next.fodder.clone();
            }
            TokenKind::StringDouble
            | TokenKind::StringSingle
            | TokenKind::StringBlock
            | TokenKind::VerbatimStringDouble
            | TokenKind::VerbatimStringSingle => {
                kind = ObjectFieldKind::FieldStr;
                expr1 = Some(Rc::new(Expr::LiteralString(token_string_to_ast(next)?)));
            }
            _ => {
                fodder1 = next.fodder.clone();
                kind = ObjectFieldKind::FieldExpr;
                expr1 = Some(self.parse(MAX_PRECEDENCE)?);
                let bracket_r = self.pop_expect(TokenKind::BracketR)?;
                fodder2 = bracket_r.fodder;
            }
        }

        let mut method = None;
        if self.peek().kind == TokenKind::ParenL {
            let paren_l = self.pop();
            let (paren_r, params, meth_comma) = self.parse_parameters("method parameter")?;
            method = Some(FunctionSugar {
                paren_left_fodder: paren_l.fodder,
                parameters: params,
                trailing_comma: meth_comma,
                paren_right_fodder: paren_r.fodder,
                loc: LocationRange::default(),
                ctx: None,
            });
        }

        let (op_fodder, plus_sugar, hide) = self.parse_object_assignment_op()?;

        if plus_sugar && method.is_some() {
            return Err(StaticError::new(
                format!("Cannot use +: syntax sugar in a method: {}", next.data),
                next.loc.clone(),
            ));
        }

        if kind != ObjectFieldKind::FieldExpr && !literal_fields.insert(next.data.clone()) {
            return Err(StaticError::new(
                format!("Duplicate field: {}", next.data),
                next.loc.clone(),
            ));
        }

        let body = self.parse(MAX_PRECEDENCE)?;
        let loc = loc_from_token_ast(&next.loc, &body);

        let mut comma_fodder = Fodder::new();
        if self.peek().kind == TokenKind::Comma {
            comma_fodder = self.peek().fodder.clone();
        }

        Ok(ObjectField {
            kind,
            hide,
            super_sugar: plus_sugar,
            method,
            fodder1,
            expr1,
            id,
            fodder2,
            op_fodder,
            expr2: Some(body),
            expr3: None,
            comma_fodder,
            loc,
        })
    }

    fn parse_object_remainder_local(
        &mut self,
        binds: &mut HashSet<Identifier>,
        next: &Token,
    ) -> Result<ObjectField, StaticError> {
        let var_id = self.pop_expect(TokenKind::Identifier)?;

        let id: Identifier = Rc::from(var_id.data.as_str());

        if binds.contains(&id) {
            return Err(StaticError::new(
                format!("Duplicate local var: {}", id),
                var_id.loc.clone(),
            ));
        }

        let mut method = None;
        if self.peek().kind == TokenKind::ParenL {
            let paren_l = self.pop();
            let (paren_r, params, func_comma) = self.parse_parameters("function parameter")?;
            method = Some(FunctionSugar {
                paren_left_fodder: paren_l.fodder,
                parameters: params,
                trailing_comma: func_comma,
                paren_right_fodder: paren_r.fodder,
                loc: LocationRange::default(),
                ctx: None,
            });
        }
        let op_token = self.pop_expect_op("=")?;

        let body = self.parse(MAX_PRECEDENCE)?;
        let loc = loc_from_token_ast(&var_id.loc, &body);

        binds.insert(id.clone());

        let mut comma_fodder = Fodder::new();
        if self.peek().kind == TokenKind::Comma {
            comma_fodder = self.peek().fodder.clone();
        }

        Ok(ObjectField {
            kind: ObjectFieldKind::Local,
            hide: ObjectFieldHide::Visible,
            super_sugar: false,
            method,
            fodder1: next.fodder.clone(),
            fodder2: var_id.fodder,
            id: Some(id),
            expr1: None,
            op_fodder: op_token.fodder,
            expr2: Some(body),
            expr3: None,
            comma_fodder,
            loc,
        })
    }

    fn parse_object_remainder_assert(&mut self, next: &Token) -> Result<ObjectField, StaticError> {
        let cond = self.parse(MAX_PRECEDENCE)?;
        // For determining the location.
        let mut last_ast = cond.clone();
        let mut msg = None;
        let mut colon_fodder = Fodder::new();
        if self.peek().kind == TokenKind::Operator && self.peek().data == ":" {
            let colon_token = self.pop();
            colon_fodder = colon_token.fodder;
            let message = self.parse(MAX_PRECEDENCE)?;
            last_ast = message.clone();
            msg = Some(message);
        }

        let mut comma_fodder = Fodder::new();
        if self.peek().kind == TokenKind::Comma {
            comma_fodder = self.peek().fodder.clone();
        }

        Ok(ObjectField {
            kind: ObjectFieldKind::Assert,
            hide: ObjectFieldHide::Visible,
            super_sugar: false,
            method: None,
            fodder1: next.fodder.clone(),
            fodder2: Fodder::new(),
            id: None,
            expr1: None,
            op_fodder: colon_fodder,
            expr2: Some(cond),
            expr3: msg,
            comma_fodder,
            loc: loc_from_token_ast(&next.loc, &last_ast),
        })
    }

    /// Parses an object or object comprehension without the leading brace.
    fn parse_object_remainder(&mut self, tok: &Token) -> Result<(ExprRef, Token), StaticError> {
        let mut fields: Vec<ObjectField> = Vec::new();
        let mut literal_fields = HashSet::new();
        let mut binds = HashSet::new();

        let mut got_comma = false;
        let mut first = true;

        let mut next = self.pop();

        loop {
            if next.kind == TokenKind::BraceR {
                let node = Expr::Object(Object {
                    base: NodeBase::new(loc_from_tokens(&tok.loc, &next.loc), tok.fodder.clone()),
                    fields,
                    trailing_comma: got_comma,
                    close_fodder: next.fodder.clone(),
                });
                return Ok((Rc::new(node), next));
            }

            if next.kind == TokenKind::For {
                // It's a comprehension.
                return self.parse_object_remainder_comp(fields, got_comma, tok, &next);
            }

            if !got_comma && !first {
                return Err(StaticError::new(
                    "Expected a comma before next field",
                    next.loc.clone(),
                ));
            }

            let field = match next.kind {
                TokenKind::BracketL
                | TokenKind::Identifier
                | TokenKind::StringDouble
                | TokenKind::StringSingle
                | TokenKind::StringBlock
                | TokenKind::VerbatimStringDouble
                | TokenKind::VerbatimStringSingle => {
                    self.parse_object_remainder_field(&mut literal_fields, &next)?
                }

                TokenKind::Local => self.parse_object_remainder_local(&mut binds, &next)?,

                TokenKind::Assert => self.parse_object_remainder_assert(&next)?,

                _ => return Err(make_unexpected_error(&next, "parsing field definition")),
            };
            fields.push(field);

            next = self.pop();
            if next.kind == TokenKind::Comma {
                got_comma = true;
                next = self.pop();
            } else {
                got_comma = false;
            }

            first = false;
        }
    }

    /// Parses `for x in expr for y in expr if expr for z in expr ...`.
    fn parse_comprehension_specs(
        &mut self,
        for_token: Token,
        end: TokenKind,
    ) -> Result<(ForSpec, Token), StaticError> {
        let mut for_token = for_token;
        let mut outer: Option<Box<ForSpec>> = None;
        loop {
            let mut if_specs = Vec::new();

            let var_id = self.pop_expect(TokenKind::Identifier)?;
            let id: Identifier = Rc::from(var_id.data.as_str());
            let in_token = self.pop_expect(TokenKind::In)?;
            let arr = self.parse(MAX_PRECEDENCE)?;
            let mut for_spec = ForSpec {
                for_fodder: for_token.fodder,
                var_fodder: var_id.fodder,
                var_name: id,
                in_fodder: in_token.fodder,
                expr: arr,
                outer,
                conditions: Vec::new(),
            };

            let mut maybe_if = self.pop();
            while maybe_if.kind == TokenKind::If {
                let cond = self.parse(MAX_PRECEDENCE)?;
                if_specs.push(IfSpec {
                    if_fodder: maybe_if.fodder,
                    expr: cond,
                });
                maybe_if = self.pop();
            }
            for_spec.conditions = if_specs;
            if maybe_if.kind == end {
                return Ok((for_spec, maybe_if));
            }

            if maybe_if.kind != TokenKind::For {
                return Err(StaticError::new(
                    format!(
                        "Expected for, if or {} after for clause, got: {}",
                        end, maybe_if
                    ),
                    maybe_if.loc.clone(),
                ));
            }

            outer = Some(Box::new(for_spec));
            for_token = maybe_if;
        }
    }

    /// Assumes that the leading `[` has already been consumed and passed as
    /// `tok`.  Reads up to and consumes the trailing `]`.
    fn parse_array(&mut self, tok: &Token) -> Result<ExprRef, StaticError> {
        if self.peek().kind == TokenKind::BracketR {
            let bracket_r = self.pop();
            return Ok(Rc::new(Expr::Array(Array {
                base: NodeBase::new(
                    loc_from_tokens(&tok.loc, &bracket_r.loc),
                    tok.fodder.clone(),
                ),
                elements: Vec::new(),
                close_fodder: bracket_r.fodder,
                trailing_comma: false,
            })));
        }

        let first = self.parse(MAX_PRECEDENCE)?;
        let mut got_comma = false;
        let mut comma_fodder = Fodder::new();
        if self.peek().kind == TokenKind::Comma {
            let comma = self.pop();
            got_comma = true;
            comma_fodder = comma.fodder;
        }

        if self.peek().kind == TokenKind::For {
            // It's a comprehension.
            let for_token = self.pop();
            let (spec, last) = self.parse_comprehension_specs(for_token, TokenKind::BracketR)?;
            return Ok(Rc::new(Expr::ArrayComp(ArrayComp {
                base: NodeBase::new(loc_from_tokens(&tok.loc, &last.loc), tok.fodder.clone()),
                body: first,
                trailing_comma: got_comma,
                trailing_comma_fodder: comma_fodder,
                spec,
                close_fodder: last.fodder,
            })));
        }

        // Not a comprehension: it can have more elements.
        let mut elements = vec![CommaSeparatedExpr {
            expr: first,
            comma_fodder,
        }];

        let bracket_r;
        loop {
            let next = self.peek();

            if next.kind == TokenKind::BracketR {
                bracket_r = self.pop();
                break;
            }
            if !got_comma {
                return Err(StaticError::new(
                    "Expected a comma before next array element",
                    next.loc.clone(),
                ));
            }
            let next_elem = self.parse(MAX_PRECEDENCE)?;

            let mut element = CommaSeparatedExpr {
                expr: next_elem,
                comma_fodder: Fodder::new(),
            };
            if self.peek().kind == TokenKind::Comma {
                let comma = self.pop();
                got_comma = true;
                element.comma_fodder = comma.fodder;
            } else {
                got_comma = false;
            }
            elements.push(element);
        }

        Ok(Rc::new(Expr::Array(Array {
            base: NodeBase::new(
                loc_from_tokens(&tok.loc, &bracket_r.loc),
                tok.fodder.clone(),
            ),
            elements,
            trailing_comma: got_comma,
            close_fodder: bracket_r.fodder,
        })))
    }

    fn parse_terminal(&mut self) -> Result<ExprRef, StaticError> {
        let tok = self.pop();
        match tok.kind {
            TokenKind::Assert
            | TokenKind::BraceR
            | TokenKind::BracketR
            | TokenKind::Comma
            | TokenKind::Dot
            | TokenKind::Else
            | TokenKind::Error
            | TokenKind::For
            | TokenKind::Function
            | TokenKind::If
            | TokenKind::In
            | TokenKind::Import
            | TokenKind::ImportStr
            | TokenKind::ImportBin
            | TokenKind::Local
            | TokenKind::Operator
            | TokenKind::ParenR
            | TokenKind::Semicolon
            | TokenKind::TailStrict
            | TokenKind::Then => Err(make_unexpected_error(&tok, "parsing terminal")),

            TokenKind::EndOfFile => Err(StaticError::new("Unexpected end of file", tok.loc)),

            TokenKind::BraceL => {
                let (obj, _) = self.parse_object_remainder(&tok)?;
                Ok(obj)
            }

            TokenKind::BracketL => self.parse_array(&tok),

            TokenKind::ParenL => {
                let inner = self.parse(MAX_PRECEDENCE)?;
                let tok_right = self.pop_expect(TokenKind::ParenR)?;
                Ok(Rc::new(Expr::Parens(Parens {
                    base: NodeBase::new(loc_from_tokens(&tok.loc, &tok_right.loc), tok.fodder),
                    inner,
                    close_fodder: tok_right.fodder,
                })))
            }

            // Literals
            TokenKind::Number => Ok(Rc::new(Expr::LiteralNumber(LiteralNumber {
                base: NodeBase::new(tok.loc, tok.fodder),
                original_string: tok.data,
            }))),
            TokenKind::StringDouble
            | TokenKind::StringSingle
            | TokenKind::StringBlock
            | TokenKind::VerbatimStringDouble
            | TokenKind::VerbatimStringSingle => {
                Ok(Rc::new(Expr::LiteralString(token_string_to_ast(&tok)?)))
            }
            TokenKind::False => Ok(Rc::new(Expr::LiteralBoolean(LiteralBoolean {
                base: NodeBase::new(tok.loc, tok.fodder),
                value: false,
            }))),
            TokenKind::True => Ok(Rc::new(Expr::LiteralBoolean(LiteralBoolean {
                base: NodeBase::new(tok.loc, tok.fodder),
                value: true,
            }))),
            TokenKind::NullLit => Ok(Rc::new(Expr::LiteralNull(LiteralNull {
                base: NodeBase::new(tok.loc, tok.fodder),
            }))),

            // Variables
            TokenKind::Dollar => Ok(Rc::new(Expr::Dollar(Dollar {
                base: NodeBase::new(tok.loc, tok.fodder),
            }))),
            TokenKind::Identifier => Ok(Rc::new(Expr::Var(Var {
                base: NodeBase::new(tok.loc, tok.fodder),
                id: Rc::from(tok.data.as_str()),
            }))),
            TokenKind::SelfTok => Ok(Rc::new(Expr::SelfExpr(SelfExpr {
                base: NodeBase::new(tok.loc, tok.fodder),
            }))),
            TokenKind::Super => {
                let next = self.pop();
                let mut index = None;
                let mut id = None;
                let id_fodder;
                match next.kind {
                    TokenKind::Dot => {
                        let field_id = self.pop_expect(TokenKind::Identifier)?;
                        id_fodder = field_id.fodder;
                        id = Some(Rc::from(field_id.data.as_str()));
                    }
                    TokenKind::BracketL => {
                        index = Some(self.parse(MAX_PRECEDENCE)?);
                        let bracket_r = self.pop_expect(TokenKind::BracketR)?;
                        id_fodder = bracket_r.fodder;
                    }
                    _ => {
                        return Err(StaticError::new("Expected . or [ after super", tok.loc));
                    }
                }
                Ok(Rc::new(Expr::SuperIndex(SuperIndex {
                    base: NodeBase::new(tok.loc, tok.fodder),
                    dot_fodder: next.fodder,
                    index,
                    id_fodder,
                    id,
                })))
            }
        }
    }

    fn parse(&mut self, prec: Precedence) -> Result<ExprRef, StaticError> {
        let begin_kind = self.peek().kind;
        let begin_loc = self.peek().loc.clone();
        let begin_fodder = self.peek().fodder.clone();

        match begin_kind {
            // These cases have effectively MAX_PRECEDENCE as the first call to
            // parse will parse them.
            TokenKind::Assert => {
                self.pop();
                let cond = self.parse(MAX_PRECEDENCE)?;
                let mut msg = None;
                let mut colon_fodder = Fodder::new();
                if self.peek().kind == TokenKind::Operator && self.peek().data == ":" {
                    let colon = self.pop();
                    colon_fodder = colon.fodder;
                    msg = Some(self.parse(MAX_PRECEDENCE)?);
                }
                let semicolon = self.pop_expect(TokenKind::Semicolon)?;
                let rest = self.parse(MAX_PRECEDENCE)?;
                Ok(Rc::new(Expr::Assert(Assert {
                    base: NodeBase::new(loc_from_token_ast(&begin_loc, &rest), begin_fodder),
                    cond,
                    colon_fodder,
                    message: msg,
                    semicolon_fodder: semicolon.fodder,
                    rest,
                })))
            }

            TokenKind::Error => {
                self.pop();
                let expr = self.parse(MAX_PRECEDENCE)?;
                Ok(Rc::new(Expr::Error(ErrorExpr {
                    base: NodeBase::new(loc_from_token_ast(&begin_loc, &expr), begin_fodder),
                    expr,
                })))
            }

            TokenKind::If => {
                self.pop();
                let cond = self.parse(MAX_PRECEDENCE)?;
                let then_token = self.pop_expect(TokenKind::Then)?;
                let branch_true = self.parse(MAX_PRECEDENCE)?;
                let mut branch_false = None;
                let mut else_fodder = Fodder::new();
                let mut lr = loc_from_token_ast(&begin_loc, &branch_true);
                if self.peek().kind == TokenKind::Else {
                    let else_token = self.pop();
                    else_fodder = else_token.fodder;
                    let branch = self.parse(MAX_PRECEDENCE)?;
                    lr = loc_from_token_ast(&begin_loc, &branch);
                    branch_false = Some(branch);
                }
                Ok(Rc::new(Expr::Conditional(Conditional {
                    base: NodeBase::new(lr, begin_fodder),
                    cond,
                    then_fodder: then_token.fodder,
                    branch_true,
                    else_fodder,
                    branch_false,
                })))
            }

            TokenKind::Function => {
                self.pop();
                let next = self.pop();
                if next.kind != TokenKind::ParenL {
                    return Err(StaticError::new(
                        format!("Expected ( but got {}", next),
                        next.loc.clone(),
                    ));
                }
                let (paren_r, params, got_comma) = self.parse_parameters("function parameter")?;
                let body = self.parse(MAX_PRECEDENCE)?;
                Ok(Rc::new(Expr::Function(Function {
                    base: NodeBase::new(loc_from_token_ast(&begin_loc, &body), begin_fodder),
                    paren_left_fodder: next.fodder,
                    parameters: params,
                    trailing_comma: got_comma,
                    paren_right_fodder: paren_r.fodder,
                    body,
                })))
            }

            TokenKind::Import | TokenKind::ImportStr | TokenKind::ImportBin => {
                self.pop();
                let body = self.parse(MAX_PRECEDENCE)?;
                let lit = match &*body {
                    Expr::LiteralString(lit) => lit,
                    _ => {
                        return Err(StaticError::new(
                            "Computed imports are not allowed",
                            body.loc().clone(),
                        ))
                    }
                };
                if lit.kind == LiteralStringKind::Block {
                    return Err(StaticError::new(
                        "Block string literals not allowed in imports",
                        body.loc().clone(),
                    ));
                }
                let base = NodeBase::new(loc_from_token_ast(&begin_loc, &body), begin_fodder);
                let file = Box::new(lit.clone());
                Ok(Rc::new(match begin_kind {
                    TokenKind::Import => Expr::Import(Import { base, file }),
                    TokenKind::ImportStr => Expr::ImportStr(ImportStr { base, file }),
                    _ => Expr::ImportBin(ImportBin { base, file }),
                }))
            }

            TokenKind::Local => {
                self.pop();
                let mut binds = Vec::new();
                loop {
                    let delim = self.parse_bind(&mut binds)?;
                    if delim.kind == TokenKind::Semicolon {
                        break;
                    }
                }
                let body = self.parse(MAX_PRECEDENCE)?;
                Ok(Rc::new(Expr::Local(Local {
                    base: NodeBase::new(loc_from_token_ast(&begin_loc, &body), begin_fodder),
                    binds,
                    body,
                })))
            }

            _ => {
                // Unary operator.
                if begin_kind == TokenKind::Operator {
                    let data = self.peek().data.clone();
                    let uop = match UnaryOp::parse(&data) {
                        Some(uop) => uop,
                        None => {
                            return Err(StaticError::new(
                                format!("Not a unary operator: {}", data),
                                begin_loc,
                            ))
                        }
                    };
                    if prec == UNARY_PRECEDENCE {
                        let op = self.pop();
                        let expr = self.parse(prec)?;
                        return Ok(Rc::new(Expr::Unary(Unary {
                            base: NodeBase::new(loc_from_token_ast(&op.loc, &expr), begin_fodder),
                            op: uop,
                            expr,
                        })));
                    }
                }

                // Base case
                if prec == 0 {
                    return self.parse_terminal();
                }

                let mut lhs = self.parse(prec - 1)?;

                loop {
                    // The next token must be a binary operator.
                    let mut bop = BinaryOp::Plus;

                    // Check precedence is correct for this level.  If we're
                    // parsing operators with higher precedence, then return lhs
                    // and let lower levels deal with the operator.
                    match self.peek().kind {
                        TokenKind::In => {
                            bop = BinaryOp::In;
                            if binary_op_precedence(bop) != prec {
                                return Ok(lhs);
                            }
                        }
                        TokenKind::Operator => {
                            if self.peek().data == ":" {
                                // Special case for the colons in assert.  Since
                                // COLON is no-longer a special token, we have to
                                // make sure it does not trip the op_is_binary
                                // test below.  It should terminate parsing of the
                                // expression here, returning control to the
                                // parsing of the actual assert AST.
                                return Ok(lhs);
                            }
                            if self.peek().data == "::" {
                                // Special case for [e::]
                                // We need to stop parsing e when we see the ::
                                // and avoid tripping the op_is_binary test below.
                                return Ok(lhs);
                            }
                            match BinaryOp::parse(&self.peek().data) {
                                Some(op) => bop = op,
                                None => {
                                    return Err(StaticError::new(
                                        format!("Not a binary operator: {}", self.peek().data),
                                        self.peek().loc.clone(),
                                    ))
                                }
                            }
                            if binary_op_precedence(bop) != prec {
                                return Ok(lhs);
                            }
                        }

                        TokenKind::Dot
                        | TokenKind::BracketL
                        | TokenKind::ParenL
                        | TokenKind::BraceL => {
                            if APPLY_PRECEDENCE != prec {
                                return Ok(lhs);
                            }
                        }
                        _ => return Ok(lhs),
                    }

                    let op = self.pop();
                    match op.kind {
                        TokenKind::BracketL => {
                            // Handle slice.
                            let mut indexes: [Option<ExprRef>; 3] = [None, None, None];
                            let mut fodders: [Fodder; 3] =
                                [Fodder::new(), Fodder::new(), Fodder::new()];
                            let mut colons_consumed = 0;

                            let mut end = op.clone();
                            let mut ready_for_next_index = true;
                            let mut right_bracket_fodder = Fodder::new();
                            while colons_consumed < 3 {
                                if self.peek().kind == TokenKind::BracketR {
                                    end = self.pop();
                                    right_bracket_fodder = end.fodder.clone();
                                    break;
                                } else if self.peek().data == ":" {
                                    end = self.pop();
                                    fodders[colons_consumed] = end.fodder.clone();
                                    colons_consumed += 1;
                                    ready_for_next_index = true;
                                } else if self.peek().data == "::" {
                                    end = self.pop();
                                    fodders[colons_consumed] = end.fodder.clone();
                                    colons_consumed += 2;
                                    ready_for_next_index = true;
                                } else if ready_for_next_index {
                                    indexes[colons_consumed] = Some(self.parse(MAX_PRECEDENCE)?);
                                    ready_for_next_index = false;
                                } else {
                                    return Err(self
                                        .unexpected_token_error(TokenKind::BracketR, self.peek()));
                                }
                            }
                            if colons_consumed > 2 {
                                // example: target[42:42:42:42]
                                return Err(StaticError::new(
                                    "Invalid slice: too many colons",
                                    end.loc,
                                ));
                            }
                            if colons_consumed == 0 && ready_for_next_index {
                                // example: target[]
                                return Err(StaticError::new(
                                    "ast.Index requires an expression",
                                    end.loc,
                                ));
                            }
                            let is_slice = colons_consumed > 0;

                            let [index0, index1, index2] = indexes;
                            let [fodder0, fodder1, _] = fodders;
                            if is_slice {
                                lhs = Rc::new(Expr::Slice(Slice {
                                    base: NodeBase::with_loc(loc_from_tokens(&begin_loc, &end.loc)),
                                    target: lhs,
                                    left_bracket_fodder: op.fodder,
                                    begin_index: index0,
                                    end_colon_fodder: fodder0,
                                    end_index: index1,
                                    step_colon_fodder: fodder1,
                                    step: index2,
                                    right_bracket_fodder,
                                }));
                            } else {
                                lhs = Rc::new(Expr::Index(Index {
                                    base: NodeBase::with_loc(loc_from_tokens(&begin_loc, &end.loc)),
                                    target: lhs,
                                    left_bracket_fodder: op.fodder,
                                    index: index0,
                                    right_bracket_fodder,
                                    id: None,
                                }));
                            }
                        }
                        TokenKind::Dot => {
                            let field_id = self.pop_expect(TokenKind::Identifier)?;
                            let id: Identifier = Rc::from(field_id.data.as_str());
                            lhs = Rc::new(Expr::Index(Index {
                                base: NodeBase::with_loc(loc_from_tokens(
                                    &begin_loc,
                                    &field_id.loc,
                                )),
                                target: lhs,
                                left_bracket_fodder: op.fodder,
                                id: Some(id),
                                right_bracket_fodder: field_id.fodder,
                                index: None,
                            }));
                        }
                        TokenKind::ParenL => {
                            let (end, args, got_comma) =
                                self.parse_arguments("function argument")?;
                            let mut tail_strict = false;
                            let mut tail_strict_fodder = Fodder::new();
                            if self.peek().kind == TokenKind::TailStrict {
                                let tail_strict_tok = self.pop();
                                tail_strict_fodder = tail_strict_tok.fodder;
                                tail_strict = true;
                            }
                            lhs = Rc::new(Expr::Apply(Apply {
                                base: NodeBase::with_loc(loc_from_tokens(&begin_loc, &end.loc)),
                                target: lhs,
                                fodder_left: op.fodder,
                                arguments: args,
                                trailing_comma: got_comma,
                                fodder_right: end.fodder,
                                tail_strict,
                                tail_strict_fodder,
                            }));
                        }
                        TokenKind::BraceL => {
                            let (obj, end) = self.parse_object_remainder(&op)?;
                            lhs = Rc::new(Expr::ApplyBrace(ApplyBrace {
                                base: NodeBase::with_loc(loc_from_tokens(&begin_loc, &end.loc)),
                                left: lhs,
                                right: obj,
                            }));
                        }
                        _ => {
                            if op.kind == TokenKind::In && self.peek().kind == TokenKind::Super {
                                let super_tok = self.pop();
                                lhs = Rc::new(Expr::InSuper(InSuper {
                                    base: NodeBase::with_loc(loc_from_tokens(
                                        &begin_loc,
                                        &super_tok.loc,
                                    )),
                                    index: lhs,
                                    in_fodder: op.fodder,
                                    super_fodder: super_tok.fodder,
                                }));
                            } else {
                                let rhs = self.parse(prec - 1)?;
                                lhs = Rc::new(Expr::Binary(Binary {
                                    base: NodeBase::with_loc(loc_from_token_ast(&begin_loc, &rhs)),
                                    left: lhs,
                                    op_fodder: op.fodder,
                                    op: bop,
                                    right: rhs,
                                }));
                            }
                        }
                    }
                }
            }
        }
    }
}

fn token_string_to_ast(tok: &Token) -> Result<LiteralString, StaticError> {
    let base = NodeBase::new(tok.loc.clone(), tok.fodder.clone());
    let (node, validate) = match tok.kind {
        TokenKind::StringSingle => (
            LiteralString {
                base,
                value: tok.data.clone(),
                kind: LiteralStringKind::Single,
                block_indent: String::new(),
                block_term_indent: String::new(),
            },
            true,
        ),
        TokenKind::StringDouble => (
            LiteralString {
                base,
                value: tok.data.clone(),
                kind: LiteralStringKind::Double,
                block_indent: String::new(),
                block_term_indent: String::new(),
            },
            true,
        ),
        TokenKind::StringBlock => (
            LiteralString {
                base,
                value: tok.data.clone(),
                kind: LiteralStringKind::Block,
                block_indent: tok.string_block_indent.clone(),
                block_term_indent: tok.string_block_term_indent.clone(),
            },
            false,
        ),
        TokenKind::VerbatimStringDouble => (
            LiteralString {
                base,
                value: tok.data.clone(),
                kind: LiteralStringKind::VerbatimDouble,
                block_indent: String::new(),
                block_term_indent: String::new(),
            },
            false,
        ),
        TokenKind::VerbatimStringSingle => (
            LiteralString {
                base,
                value: tok.data.clone(),
                kind: LiteralStringKind::VerbatimSingle,
                block_indent: String::new(),
                block_term_indent: String::new(),
            },
            false,
        ),
        _ => unreachable!("not a string token"),
    };

    if validate {
        if let Err(err) = string_unescape(&node.base.loc, &node.value) {
            return Err(StaticError::new(err.to_string(), tok.loc.clone()));
        }
    }

    Ok(node)
}

/// Parses a sequence of tokens into a parse tree.  Any fodder after the final
/// token is returned as well.
pub fn parse(t: Tokens) -> Result<(ExprRef, Fodder), StaticError> {
    let mut p = Parser::new(t);
    let mut expr = p.parse(MAX_PRECEDENCE)?;
    let eof = p.peek();

    if eof.kind != TokenKind::EndOfFile {
        return Err(StaticError::new(
            format!("Did not expect: {}", eof),
            eof.loc.clone(),
        ));
    }
    let eof_fodder = eof.fodder.clone();

    super::context::add_context(&mut expr, &Rc::from("$"), super::context::ANONYMOUS);

    Ok((expr, eof_fodder))
}
