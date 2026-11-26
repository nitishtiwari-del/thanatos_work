//! The compiler, a port of `compiler/compiler.go`.

use std::rc::Rc;

use crate::ast::{Node, NodeKind, Tree};
use crate::builtin::{self, Imp};
use crate::file::Location;
use crate::govalue::Value;
use crate::types::{Kind, Type};
use crate::vm::{Constant, Instruction};
use crate::{Config, Error, Program};

struct Compiler<'a> {
    config: &'a Config,
    bytecode: Vec<Instruction>,
    locations: Vec<Location>,
    constants: Vec<Constant>,
    variables: usize,
    scopes: Vec<(String, usize)>,
    /// The pending optional-access jumps of the enclosing chains.
    chains: Vec<Vec<usize>>,
    /// The stack of nodes being compiled: their locations, and whether each
    /// one is a `??` operator, which `ChainNode` needs to know.
    nodes: Vec<(Location, bool)>,
    error: Option<String>,
}

/// Compiles a checked tree into a program.
pub fn compile(tree: Tree, node_type: Type, config: &Config) -> Result<Program, Error> {
    let mut compiler = Compiler {
        config,
        bytecode: Vec::new(),
        locations: Vec::new(),
        constants: Vec::new(),
        variables: 0,
        scopes: Vec::new(),
        chains: Vec::new(),
        nodes: Vec::new(),
        error: None,
    };
    compiler.compile(&tree.node);

    match config.expect {
        Kind::Int => compiler.emit(Instruction::Cast(0)),
        Kind::Int64 => compiler.emit(Instruction::Cast(1)),
        Kind::Float64 => compiler.emit(Instruction::Cast(2)),
        Kind::Bool => compiler.emit(Instruction::Cast(3)),
        _ => 0,
    };
    if config.optimize {
        compiler.thread_jumps();
    }
    if let Some(message) = compiler.error {
        return Err(Error::Plain(message));
    }
    Ok(Program {
        source: tree.source,
        node_type,
        bytecode: compiler.bytecode,
        constants: compiler.constants,
        locations: compiler.locations,
        variables: compiler.variables,
    })
}

const PLACEHOLDER: usize = 12345;

impl<'a> Compiler<'a> {
    fn emit(&mut self, instruction: Instruction) -> usize {
        let location = self.nodes.last().map(|(l, _)| *l).unwrap_or_default();
        self.emit_at(location, instruction)
    }

    /// True when the node enclosing the current one is a `??` operator.
    fn parent_is_coalesce(&self) -> bool {
        self.nodes.len() > 1 && self.nodes[self.nodes.len() - 2].1
    }

    fn emit_at(&mut self, location: Location, instruction: Instruction) -> usize {
        self.bytecode.push(instruction);
        self.locations.push(location);
        self.bytecode.len()
    }

    fn emit_push(&mut self, value: Value) -> usize {
        let index = self.add_constant(Constant::Value(value));
        self.emit(Instruction::Push(index))
    }

    fn add_constant(&mut self, constant: Constant) -> usize {
        // Deduplicate the constants that the Go compiler indexes.
        if let Constant::Name(name) = &constant {
            if let Some(index) = self.constants.iter().position(
                |existing| matches!(existing, Constant::Name(existing) if existing == name),
            ) {
                return index;
            }
        }
        self.constants.push(constant);
        self.constants.len() - 1
    }

    fn patch_jump(&mut self, placeholder: usize) {
        let offset = self.bytecode.len() - placeholder;
        if let Some(instruction) = self.bytecode.get_mut(placeholder - 1) {
            instruction.set_jump_offset(offset);
        }
    }

    fn backward_jump(&self, to: usize) -> usize {
        self.bytecode.len() + 1 - to
    }

    fn add_variable(&mut self) -> usize {
        self.variables += 1;
        self.variables - 1
    }

    fn lookup_variable(&self, name: &str) -> Option<usize> {
        self.scopes
            .iter()
            .rev()
            .find(|(scope, _)| scope == name)
            .map(|(_, index)| *index)
    }

    /// `compiler.derefInNeeded`
    fn deref_in_needed(&mut self, node: &Node) {
        if node.nature.nil {
            return;
        }
        if matches!(node.typ().kind(), Kind::Ptr | Kind::Interface) {
            self.emit(Instruction::Deref);
        }
    }

    /// `compiler.derefParam`
    fn deref_param(&mut self, want: &Type, param: &Node) {
        if param.nature.nil {
            return;
        }
        let got = param.typ();
        if got.assignable_to(want) {
            return;
        }
        if want.kind() != Kind::Ptr && got.kind() == Kind::Ptr {
            self.emit(Instruction::Deref);
        }
    }

    fn fail(&mut self, message: String) {
        if self.error.is_none() {
            self.error = Some(message);
        }
    }

    fn compile(&mut self, node: &Node) {
        let is_coalesce =
            matches!(&node.kind, NodeKind::Binary { operator, .. } if operator == "??");
        self.nodes.push((node.location, is_coalesce));
        self.compile_kind(node);
        self.nodes.pop();
    }

    fn compile_kind(&mut self, node: &Node) {
        match &node.kind {
            NodeKind::Nil => {
                self.emit(Instruction::Nil);
            }
            NodeKind::Identifier(name) => self.identifier(name),
            NodeKind::Integer(value) => {
                let value = *value;
                match node.opt_type() {
                    Some(Type::Float32) | Some(Type::Float64) => {
                        self.emit_push(Value::Float(value as f64))
                    }
                    Some(Type::Int64) => self.emit_push(Value::Int64(value)),
                    _ => self.emit_push(Value::Int(value)),
                };
            }
            NodeKind::Float(value) => {
                self.emit_push(Value::Float(*value));
            }
            NodeKind::Bool(value) => {
                if *value {
                    self.emit(Instruction::True)
                } else {
                    self.emit(Instruction::False)
                };
            }
            NodeKind::Str(value) => {
                self.emit_push(Value::string(value.clone()));
            }
            NodeKind::Bytes(value) => {
                self.emit_push(Value::Bytes(Rc::new(value.clone())));
            }
            NodeKind::Constant(value) => {
                if value.is_nil() {
                    self.emit(Instruction::Nil);
                } else {
                    self.emit_push(value.clone());
                }
            }
            NodeKind::Unary {
                operator,
                node: inner,
            } => {
                self.compile(inner);
                self.deref_in_needed(inner);
                match operator.as_str() {
                    "!" | "not" => {
                        self.emit(Instruction::Not);
                    }
                    "+" => {}
                    "-" => {
                        self.emit(Instruction::Negate);
                    }
                    other => self.fail(format!("unknown operator ({other})")),
                }
            }
            NodeKind::Binary { .. } => self.binary(node),
            NodeKind::Chain(inner) => {
                self.chains.push(Vec::new());
                self.compile(inner);
                let pending = self.chains.pop().unwrap_or_default();
                for placeholder in pending {
                    self.patch_jump(placeholder);
                }
                if !self.parent_is_coalesce() {
                    // Push an untyped nil so the chain yields nil.
                    let end = self.emit(Instruction::JumpIfNotNil(PLACEHOLDER));
                    self.emit(Instruction::Pop);
                    self.emit(Instruction::Nil);
                    self.patch_jump(end);
                }
            }
            NodeKind::Member { .. } => self.member(node),
            NodeKind::Slice {
                node: base,
                from,
                to,
            } => {
                self.compile(base);
                match to {
                    Some(to) => {
                        self.compile(to);
                        self.deref_in_needed(to);
                    }
                    None => {
                        self.emit(Instruction::Len);
                    }
                }
                match from {
                    Some(from) => {
                        self.compile(from);
                        self.deref_in_needed(from);
                    }
                    None => {
                        self.emit_push(Value::Int(0));
                    }
                }
                self.emit(Instruction::Slice);
            }
            NodeKind::Call { callee, arguments } => self.call(callee, arguments),
            NodeKind::Builtin { .. } => self.builtin(node),
            NodeKind::Predicate(inner) => self.compile(inner),
            NodeKind::Pointer(name) => {
                match name.as_str() {
                    "index" => self.emit(Instruction::GetIndex),
                    "acc" => self.emit(Instruction::GetAcc),
                    "" => self.emit(Instruction::Pointer),
                    other => {
                        self.fail(format!("unknown pointer {other}"));
                        0
                    }
                };
            }
            NodeKind::VariableDeclarator { name, value, expr } => {
                self.compile(value);
                let index = self.add_variable();
                self.emit(Instruction::Store(index));
                self.scopes.push((name.clone(), index));
                self.compile(expr);
                self.scopes.pop();
            }
            NodeKind::Sequence(nodes) => {
                for (i, inner) in nodes.iter().enumerate() {
                    self.compile(inner);
                    if i < nodes.len() - 1 {
                        self.emit(Instruction::Pop);
                    }
                }
            }
            NodeKind::Conditional {
                cond, exp1, exp2, ..
            } => {
                self.compile(cond);
                self.deref_in_needed(cond);
                let otherwise = self.emit(Instruction::JumpIfFalse(PLACEHOLDER));
                self.emit(Instruction::Pop);
                self.compile(exp1);
                let end = self.emit(Instruction::Jump(PLACEHOLDER));
                self.patch_jump(otherwise);
                self.emit(Instruction::Pop);
                self.compile(exp2);
                self.patch_jump(end);
            }
            NodeKind::Array(nodes) => {
                for inner in nodes {
                    self.compile(inner);
                }
                self.emit_push(Value::Int(nodes.len() as i64));
                self.emit(Instruction::Array);
            }
            NodeKind::Map(pairs) => {
                for pair in pairs {
                    self.compile(pair);
                }
                self.emit_push(Value::Int(pairs.len() as i64));
                self.emit(Instruction::Map);
            }
            NodeKind::Pair { key, value } => {
                self.compile(key);
                self.compile(value);
            }
        }
    }

    fn identifier(&mut self, name: &str) {
        if let Some(index) = self.lookup_variable(name) {
            self.emit(Instruction::LoadVar(index));
            return;
        }
        if name == "$env" {
            self.emit(Instruction::LoadEnv);
            return;
        }
        let index = self.add_constant(Constant::Name(name.to_string()));
        if self.config.env_nature.is_fast_map() {
            self.emit(Instruction::LoadFast(index));
        } else {
            self.emit(Instruction::LoadConst(index));
        }
    }

    fn binary(&mut self, node: &Node) {
        let NodeKind::Binary {
            operator,
            left,
            right,
        } = &node.kind
        else {
            unreachable!("binary node");
        };
        let operand = |compiler: &mut Self, instruction: Instruction| {
            compiler.compile(left);
            compiler.deref_in_needed(left);
            compiler.compile(right);
            compiler.deref_in_needed(right);
            compiler.emit(instruction);
        };
        match operator.as_str() {
            "==" => self.equal(node),
            "!=" => {
                self.equal(node);
                self.emit(Instruction::Not);
            }
            "or" | "||" => {
                if !self.config.short_circuit {
                    operand(self, Instruction::Or);
                    return;
                }
                self.compile(left);
                self.deref_in_needed(left);
                let end = self.emit(Instruction::JumpIfTrue(PLACEHOLDER));
                self.emit(Instruction::Pop);
                self.compile(right);
                self.deref_in_needed(right);
                self.patch_jump(end);
            }
            "and" | "&&" => {
                if !self.config.short_circuit {
                    operand(self, Instruction::And);
                    return;
                }
                self.compile(left);
                self.deref_in_needed(left);
                let end = self.emit(Instruction::JumpIfFalse(PLACEHOLDER));
                self.emit(Instruction::Pop);
                self.compile(right);
                self.deref_in_needed(right);
                self.patch_jump(end);
            }
            "<" => operand(self, Instruction::Less),
            ">" => operand(self, Instruction::More),
            "<=" => operand(self, Instruction::LessOrEqual),
            ">=" => operand(self, Instruction::MoreOrEqual),
            "+" => operand(self, Instruction::Add),
            "-" => operand(self, Instruction::Subtract),
            "*" => operand(self, Instruction::Multiply),
            "/" => operand(self, Instruction::Divide),
            "%" => operand(self, Instruction::Modulo),
            "**" | "^" => operand(self, Instruction::Exponent),
            "in" => operand(self, Instruction::In),
            "matches" => match right.as_string() {
                Some(pattern) => match crate::goregexp::compile(pattern) {
                    Ok(regex) => {
                        self.compile(left);
                        self.deref_in_needed(left);
                        let index = self.add_constant(Constant::Regex(regex));
                        self.emit(Instruction::MatchesConst(index));
                    }
                    Err(message) => self.fail(message),
                },
                None => operand(self, Instruction::Matches),
            },
            "contains" => operand(self, Instruction::Contains),
            "startsWith" => operand(self, Instruction::StartsWith),
            "endsWith" => operand(self, Instruction::EndsWith),
            ".." => operand(self, Instruction::Range),
            "??" => {
                self.compile(left);
                self.deref_in_needed(left);
                let end = self.emit(Instruction::JumpIfNotNil(PLACEHOLDER));
                self.emit(Instruction::Pop);
                self.compile(right);
                self.deref_in_needed(right);
                self.patch_jump(end);
            }
            other => self.fail(format!("unknown operator ({other})")),
        }
    }

    fn equal(&mut self, node: &Node) {
        let NodeKind::Binary { left, right, .. } = &node.kind else {
            unreachable!("binary node");
        };
        let l = left.opt_type().map(|t| t.kind());
        let r = right.opt_type().map(|t| t.kind());
        let simple = is_simple_type(left) && is_simple_type(right);

        self.compile(left);
        self.deref_in_needed(left);
        self.compile(right);
        self.deref_in_needed(right);

        if simple && l == r && l == Some(Kind::Int) {
            self.emit(Instruction::EqualInt);
        } else if simple && l == r && l == Some(Kind::String) {
            self.emit(Instruction::EqualString);
        } else {
            self.emit(Instruction::Equal);
        }
    }

    fn member(&mut self, node: &Node) {
        let NodeKind::Member {
            node: base,
            property,
            optional,
            ..
        } = &node.kind
        else {
            unreachable!("member node");
        };

        // A method on the receiver's own type is fetched by name.
        if let Some(name) = property.as_string() {
            if let Some(typ) = base.opt_type() {
                if typ.kind() != Kind::Interface && typ.method_by_name(name).is_some() {
                    self.compile(base);
                    let index = self.add_constant(Constant::Name(name.to_string()));
                    self.emit(Instruction::Method(index));
                    return;
                }
            }
        }

        self.compile(base);
        if *optional && !self.chains.is_empty() {
            let placeholder = self.emit(Instruction::JumpIfNil(PLACEHOLDER));
            if let Some(chain) = self.chains.last_mut() {
                chain.push(placeholder);
            }
        }
        self.compile(property);
        self.emit(Instruction::Fetch);
    }

    /// Compiles the collection argument of a predicate builtin.
    fn compile_collection(&mut self, node: &Node) {
        self.compile(node);
        self.deref_in_needed(node);
    }

    /// `compiler.CallNode`
    fn call(&mut self, callee: &Node, arguments: &[Node]) {
        let signature = callee.typ();
        match signature.func_type() {
            Some(func) => {
                // A method call passes the receiver as its first input.
                let receiver = is_method_callee(callee) as usize;
                let num_in = func.ins.len() - receiver;
                for (i, argument) in arguments.iter().enumerate() {
                    self.compile(argument);
                    let want = if func.variadic && i + 1 >= num_in {
                        func.ins.last().and_then(|t| t.elem()).unwrap_or(Type::Any)
                    } else {
                        func.ins.get(i + receiver).cloned().unwrap_or(Type::Any)
                    };
                    self.deref_param(&want, argument);
                }
            }
            None => {
                for argument in arguments {
                    self.compile(argument);
                }
            }
        }
        self.compile(callee);
        self.emit(Instruction::Call(arguments.len()));
    }

    fn emit_cond(&mut self, body: impl FnOnce(&mut Self)) {
        let noop = self.emit(Instruction::JumpIfFalse(PLACEHOLDER));
        self.emit(Instruction::Pop);
        body(self);
        let jump = self.emit(Instruction::Jump(PLACEHOLDER));
        self.patch_jump(noop);
        self.emit(Instruction::Pop);
        self.patch_jump(jump);
    }

    fn emit_loop(&mut self, body: impl FnOnce(&mut Self)) {
        let begin = self.bytecode.len();
        let end = self.emit(Instruction::JumpIfEnd(PLACEHOLDER));
        body(self);
        self.emit(Instruction::IncrementIndex);
        let offset = self.backward_jump(begin);
        self.emit(Instruction::JumpBackward(offset));
        self.patch_jump(end);
    }

    fn emit_loop_backwards(&mut self, body: impl FnOnce(&mut Self)) {
        self.emit(Instruction::GetLen);
        self.emit(Instruction::Int(1));
        self.emit(Instruction::Subtract);
        self.emit(Instruction::SetIndex);
        let begin = self.bytecode.len();
        self.emit(Instruction::GetIndex);
        self.emit(Instruction::Int(0));
        self.emit(Instruction::MoreOrEqual);
        let end = self.emit(Instruction::JumpIfFalse(PLACEHOLDER));
        body(self);
        self.emit(Instruction::DecrementIndex);
        let offset = self.backward_jump(begin);
        self.emit(Instruction::JumpBackward(offset));
        self.patch_jump(end);
    }

    fn builtin(&mut self, node: &Node) {
        let NodeKind::Builtin {
            name,
            arguments,
            throws,
            map,
            threshold,
        } = &node.kind
        else {
            unreachable!("builtin node");
        };

        match name.as_str() {
            "all" | "none" | "any" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                let mut loop_break = 0usize;
                let negate = name == "none";
                let jump_on_true = name == "any";
                self.emit_loop(|compiler| {
                    compiler.compile(&arguments[1]);
                    if negate {
                        compiler.emit(Instruction::Not);
                    }
                    loop_break = if jump_on_true {
                        compiler.emit(Instruction::JumpIfTrue(PLACEHOLDER))
                    } else {
                        compiler.emit(Instruction::JumpIfFalse(PLACEHOLDER))
                    };
                    compiler.emit(Instruction::Pop);
                });
                if jump_on_true {
                    self.emit(Instruction::False);
                } else {
                    self.emit(Instruction::True);
                }
                self.patch_jump(loop_break);
                self.emit(Instruction::End);
            }
            "one" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                self.emit_loop(|compiler| {
                    compiler.compile(&arguments[1]);
                    compiler.emit_cond(|compiler| {
                        compiler.emit(Instruction::IncrementCount);
                    });
                });
                self.emit(Instruction::GetCount);
                self.emit_push(Value::Int(1));
                self.emit(Instruction::Equal);
                self.emit(Instruction::End);
            }
            "filter" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                self.emit_loop(|compiler| {
                    compiler.compile(&arguments[1]);
                    compiler.emit_cond(|compiler| {
                        compiler.emit(Instruction::IncrementCount);
                        match map {
                            Some(map) => compiler.compile(map),
                            None => {
                                compiler.emit(Instruction::Pointer);
                            }
                        }
                    });
                });
                self.emit(Instruction::GetCount);
                self.emit(Instruction::End);
                self.emit(Instruction::Array);
            }
            "map" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                self.emit_loop(|compiler| {
                    compiler.compile(&arguments[1]);
                });
                self.emit(Instruction::GetLen);
                self.emit(Instruction::End);
                self.emit(Instruction::Array);
            }
            "count" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                let mut loop_break = 0usize;
                self.emit_loop(|compiler| {
                    if arguments.len() == 2 {
                        compiler.compile(&arguments[1]);
                    } else {
                        compiler.emit(Instruction::Pointer);
                    }
                    compiler.emit_cond(|compiler| {
                        compiler.emit(Instruction::IncrementCount);
                        if let Some(threshold) = threshold {
                            compiler.emit(Instruction::GetCount);
                            compiler.emit(Instruction::Int(*threshold));
                            compiler.emit(Instruction::MoreOrEqual);
                            loop_break = compiler.emit(Instruction::JumpIfTrue(PLACEHOLDER));
                            compiler.emit(Instruction::Pop);
                        }
                    });
                });
                self.emit(Instruction::GetCount);
                if threshold.is_some() {
                    let end = self.emit(Instruction::Jump(PLACEHOLDER));
                    self.patch_jump(loop_break);
                    // The early exit pops the comparison and pushes the count.
                    self.emit(Instruction::Pop);
                    self.emit(Instruction::GetCount);
                    self.patch_jump(end);
                }
                self.emit(Instruction::End);
            }
            "sum" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                self.emit(Instruction::Int(0));
                self.emit(Instruction::SetAcc);
                self.emit_loop(|compiler| {
                    if arguments.len() == 2 {
                        compiler.compile(&arguments[1]);
                    } else {
                        compiler.emit(Instruction::Pointer);
                    }
                    compiler.emit(Instruction::GetAcc);
                    compiler.emit(Instruction::Add);
                    compiler.emit(Instruction::SetAcc);
                });
                self.emit(Instruction::GetAcc);
                self.emit(Instruction::End);
            }
            "find" | "findLast" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                let mut loop_break = 0usize;
                let body = |compiler: &mut Self| {
                    compiler.compile(&arguments[1]);
                    let noop = compiler.emit(Instruction::JumpIfFalse(PLACEHOLDER));
                    compiler.emit(Instruction::Pop);
                    match map {
                        Some(map) => compiler.compile(map),
                        None => {
                            compiler.emit(Instruction::Pointer);
                        }
                    }
                    loop_break = compiler.emit(Instruction::Jump(PLACEHOLDER));
                    compiler.patch_jump(noop);
                    compiler.emit(Instruction::Pop);
                };
                if name == "find" {
                    self.emit_loop(body);
                } else {
                    self.emit_loop_backwards(body);
                }
                if *throws {
                    let index = self.add_constant(Constant::Failure(
                        "reflect: slice index out of range".to_string(),
                    ));
                    self.emit(Instruction::Throw(index));
                } else {
                    self.emit(Instruction::Nil);
                }
                self.patch_jump(loop_break);
                self.emit(Instruction::End);
            }
            "findIndex" | "findLastIndex" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                let mut loop_break = 0usize;
                let body = |compiler: &mut Self| {
                    compiler.compile(&arguments[1]);
                    let noop = compiler.emit(Instruction::JumpIfFalse(PLACEHOLDER));
                    compiler.emit(Instruction::Pop);
                    compiler.emit(Instruction::GetIndex);
                    loop_break = compiler.emit(Instruction::Jump(PLACEHOLDER));
                    compiler.patch_jump(noop);
                    compiler.emit(Instruction::Pop);
                };
                if name == "findIndex" {
                    self.emit_loop(body);
                } else {
                    self.emit_loop_backwards(body);
                }
                self.emit(Instruction::Nil);
                self.patch_jump(loop_break);
                self.emit(Instruction::End);
            }
            "groupBy" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                self.emit(Instruction::CreateGroupBy);
                self.emit_loop(|compiler| {
                    compiler.compile(&arguments[1]);
                    compiler.emit(Instruction::GroupBy);
                });
                self.emit(Instruction::GetGroups);
                self.emit(Instruction::End);
            }
            "sortBy" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                if arguments.len() == 3 {
                    self.compile(&arguments[2]);
                } else {
                    self.emit_push(Value::string("asc"));
                }
                self.emit(Instruction::CreateSortBy);
                self.emit_loop(|compiler| {
                    compiler.compile(&arguments[1]);
                    compiler.emit(Instruction::SortBy);
                });
                self.emit(Instruction::Sort);
                self.emit(Instruction::End);
            }
            "reduce" => {
                self.compile_collection(&arguments[0]);
                self.emit(Instruction::Begin);
                if arguments.len() == 3 {
                    self.compile(&arguments[2]);
                    self.deref_in_needed(&arguments[2]);
                    self.emit(Instruction::SetAcc);
                } else {
                    // Without an initial value the first element is used, so
                    // the array must not be empty.
                    let empty = self.emit(Instruction::JumpIfEnd(PLACEHOLDER));
                    self.emit(Instruction::Pointer);
                    self.emit(Instruction::IncrementIndex);
                    self.emit(Instruction::SetAcc);
                    let past_error = self.emit(Instruction::Jump(PLACEHOLDER));
                    self.patch_jump(empty);
                    let index = self.add_constant(Constant::Failure(
                        "reduce of empty array with no initial value".to_string(),
                    ));
                    self.emit(Instruction::Throw(index));
                    self.patch_jump(past_error);
                }
                self.emit_loop(|compiler| {
                    compiler.compile(&arguments[1]);
                    compiler.emit(Instruction::SetAcc);
                });
                self.emit(Instruction::GetAcc);
                self.emit(Instruction::End);
            }
            name => {
                let Some(index) = builtin::all().iter().position(|f| f.name == name) else {
                    self.fail(format!("unknown builtin {name}"));
                    return;
                };
                let function = &builtin::all()[index];
                for (i, argument) in arguments.iter().enumerate() {
                    self.compile(argument);
                    let argument_type = argument.opt_type();
                    if argument_type.as_ref().map(|t| t.kind()) == Some(Kind::Ptr)
                        || argument.nature.is_unknown()
                    {
                        let deref = match function.deref {
                            // Builtins dereference their arguments by default.
                            None => true,
                            Some(deref) => deref(i, &Some(argument.typ())),
                        };
                        if deref {
                            self.emit(Instruction::Deref);
                        }
                    }
                }
                match function.imp {
                    Imp::Fast(_) | Imp::Func(_) | Imp::Safe(_) => {
                        self.emit(Instruction::CallBuiltin {
                            index,
                            argc: arguments.len(),
                        });
                    }
                    Imp::Predicate => self.fail(format!("unknown builtin {name}")),
                }
            }
        }
    }

    /// `compiler.optimize`: makes a conditional jump skip a chain of identical
    /// conditional jumps.
    fn thread_jumps(&mut self) {
        for i in 0..self.bytecode.len() {
            let Some(offset) = self.bytecode[i].conditional_jump_offset() else {
                continue;
            };
            let mut target = i + offset + 1;
            while target < self.bytecode.len()
                && self.bytecode[target].same_jump_kind(&self.bytecode[i])
            {
                let Some(next) = self.bytecode[target].conditional_jump_offset() else {
                    break;
                };
                target += next + 1;
            }
            self.bytecode[i].set_jump_offset(target - i - 1);
        }
    }
}

/// True when the callee is a method whose receiver is its first input.
fn is_method_callee(callee: &Node) -> bool {
    let NodeKind::Member { node, property, .. } = &callee.kind else {
        return false;
    };
    let Some(name) = property.as_string() else {
        return false;
    };
    match node.opt_type() {
        Some(typ) => typ.kind() != Kind::Interface && typ.method_by_name(name).is_some(),
        None => false,
    }
}

/// `compiler.isSimpleType`: a type declared outside a package.
fn is_simple_type(node: &Node) -> bool {
    match node.opt_type() {
        None => false,
        Some(typ) => !matches!(
            typ,
            Type::Time | Type::Duration | Type::Month | Type::Weekday | Type::Location
        ),
    }
}
