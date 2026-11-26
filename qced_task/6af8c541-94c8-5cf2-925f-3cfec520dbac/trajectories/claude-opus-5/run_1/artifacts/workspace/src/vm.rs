//! The virtual machine, a port of `vm/vm.go`.

use std::rc::Rc;

use crate::builtin::Imp;
use crate::file::{Error as FileError, Location};
use crate::govalue::{AnyMap, StringMap, Value};
use crate::methods;
use crate::runtime::{self, RunResult};
use crate::{Error, Program, DEFAULT_MEMORY_BUDGET};

/// A constant of a compiled program.
pub enum Constant {
    Value(Value),
    /// The name of an environment variable or a member.
    Name(String),
    Regex(regex::Regex),
    /// A pre-built runtime error, thrown by `OpThrow`.
    Failure(String),
}

/// One instruction. The payload replaces the separate argument table of the
/// Go implementation.
#[derive(Clone, Debug)]
pub enum Instruction {
    Push(usize),
    Int(i64),
    Pop,
    Store(usize),
    LoadVar(usize),
    LoadConst(usize),
    LoadFast(usize),
    LoadEnv,
    Fetch,
    Method(usize),
    True,
    False,
    Nil,
    Negate,
    Not,
    Equal,
    EqualInt,
    EqualString,
    Jump(usize),
    JumpIfTrue(usize),
    JumpIfFalse(usize),
    JumpIfNil(usize),
    JumpIfNotNil(usize),
    JumpIfEnd(usize),
    JumpBackward(usize),
    In,
    Less,
    More,
    LessOrEqual,
    MoreOrEqual,
    Add,
    Subtract,
    Multiply,
    Divide,
    Modulo,
    Exponent,
    Range,
    Matches,
    MatchesConst(usize),
    Contains,
    StartsWith,
    EndsWith,
    Slice,
    Call(usize),
    CallBuiltin { index: usize, argc: usize },
    Array,
    Map,
    Len,
    Cast(u8),
    Deref,
    IncrementIndex,
    DecrementIndex,
    IncrementCount,
    GetIndex,
    GetCount,
    GetLen,
    GetAcc,
    SetAcc,
    SetIndex,
    Pointer,
    Throw(usize),
    CreateGroupBy,
    CreateSortBy,
    GroupBy,
    GetGroups,
    SortBy,
    Sort,
    Begin,
    And,
    Or,
    End,
}

impl Instruction {
    /// The jump offset of a conditional jump, used by the jump threading pass.
    pub fn conditional_jump_offset(&self) -> Option<usize> {
        match self {
            Instruction::JumpIfTrue(offset)
            | Instruction::JumpIfFalse(offset)
            | Instruction::JumpIfNil(offset)
            | Instruction::JumpIfNotNil(offset) => Some(*offset),
            _ => None,
        }
    }

    pub fn same_jump_kind(&self, other: &Instruction) -> bool {
        std::mem::discriminant(self) == std::mem::discriminant(other)
    }

    pub fn set_jump_offset(&mut self, offset: usize) {
        match self {
            Instruction::Jump(target)
            | Instruction::JumpIfTrue(target)
            | Instruction::JumpIfFalse(target)
            | Instruction::JumpIfNil(target)
            | Instruction::JumpIfNotNil(target)
            | Instruction::JumpIfEnd(target)
            | Instruction::JumpBackward(target) => *target = offset,
            _ => {}
        }
    }
}

/// The iteration state of a predicate builtin.
struct Scope {
    items: Vec<Value>,
    /// The length `reflect.Value.Len` reports, which a map also has even
    /// though its elements cannot be indexed.
    len: usize,
    /// The kind name to report when an element cannot be indexed.
    not_indexable: Option<&'static str>,
    index: i64,
    count: i64,
    acc: Value,
    /// `groupBy` and `sortBy` keep their state next to the accumulator.
    groups: Option<AnyMap>,
    sort: Option<SortState>,
}

struct SortState {
    desc: bool,
    array: Vec<Value>,
    values: Vec<Value>,
}

struct Vm<'a> {
    program: &'a Program,
    env: Option<&'a Rc<StringMap>>,
    stack: Vec<Value>,
    scopes: Vec<Scope>,
    variables: Vec<Value>,
    memory: u64,
    ip: usize,
}

/// Runs a compiled program.
pub fn run(program: &Program, env: Option<&Rc<StringMap>>) -> Result<Value, Error> {
    let mut vm = Vm {
        program,
        env,
        stack: Vec::new(),
        scopes: Vec::new(),
        variables: vec![Value::Nil; program.variables],
        memory: 0,
        ip: 0,
    };
    match vm.run() {
        Ok(value) => Ok(value),
        Err(message) => {
            let location = vm
                .program
                .locations
                .get(vm.ip.saturating_sub(1))
                .copied()
                .unwrap_or(Location::default());
            Err(Error::Located(
                FileError::new(location, message).bind(&program.source),
            ))
        }
    }
}

impl<'a> Vm<'a> {
    fn push(&mut self, value: Value) {
        self.stack.push(value);
    }

    fn pop(&mut self) -> RunResult<Value> {
        self.stack
            .pop()
            .ok_or_else(|| "stack underflow".to_string())
    }

    fn current(&self) -> RunResult<&Value> {
        self.stack
            .last()
            .ok_or_else(|| "stack underflow".to_string())
    }

    fn mem_grow(&mut self, size: u64) -> RunResult<()> {
        self.memory += size;
        if self.memory >= DEFAULT_MEMORY_BUDGET {
            return Err("memory budget exceeded".to_string());
        }
        Ok(())
    }

    fn constant(&self, index: usize) -> RunResult<&Constant> {
        self.program
            .constants
            .get(index)
            .ok_or_else(|| "invalid constant index".to_string())
    }

    fn constant_value(&self, index: usize) -> RunResult<Value> {
        match self.constant(index)? {
            Constant::Value(value) => Ok(value.clone()),
            Constant::Name(name) => Ok(Value::string(name.clone())),
            _ => Err("invalid constant".to_string()),
        }
    }

    fn constant_name(&self, index: usize) -> RunResult<&str> {
        match self.constant(index)? {
            Constant::Name(name) => Ok(name),
            _ => Err("invalid constant".to_string()),
        }
    }

    fn scope(&mut self) -> RunResult<&mut Scope> {
        self.scopes
            .last_mut()
            .ok_or_else(|| "no active predicate scope".to_string())
    }

    fn scope_ref(&self) -> RunResult<&Scope> {
        self.scopes
            .last()
            .ok_or_else(|| "no active predicate scope".to_string())
    }

    fn item(&self) -> RunResult<Value> {
        let scope = self.scope_ref()?;
        if let Some(kind) = scope.not_indexable {
            return Err(format!(
                "reflect: call of reflect.Value.Index on {kind} Value"
            ));
        }
        scope
            .items
            .get(scope.index.max(0) as usize)
            .cloned()
            .ok_or_else(|| {
                format!(
                    "runtime error: index out of range [{}] with length {}",
                    scope.index,
                    scope.items.len()
                )
            })
    }

    fn env_value(&self) -> Value {
        match self.env {
            Some(env) => Value::Map(env.clone()),
            None => Value::Nil,
        }
    }

    fn pop_two(&mut self) -> RunResult<(Value, Value)> {
        let b = self.pop()?;
        let a = self.pop()?;
        Ok((a, b))
    }

    fn run(&mut self) -> RunResult<Value> {
        while self.ip < self.program.bytecode.len() {
            let instruction = self.program.bytecode[self.ip].clone();
            self.ip += 1;
            self.step(instruction)?;
        }
        if self.stack.is_empty() {
            return Ok(Value::Nil);
        }
        self.pop()
    }

    fn step(&mut self, instruction: Instruction) -> RunResult<()> {
        match instruction {
            Instruction::Push(index) => {
                let value = self.constant_value(index)?;
                self.push(value);
            }
            Instruction::Int(value) => self.push(Value::Int(value)),
            Instruction::Pop => {
                self.pop()?;
            }
            Instruction::Store(index) => {
                let value = self.pop()?;
                if index < self.variables.len() {
                    self.variables[index] = value;
                }
            }
            Instruction::LoadVar(index) => {
                let value = self.variables.get(index).cloned().unwrap_or(Value::Nil);
                self.push(value);
            }
            Instruction::LoadConst(index) => {
                let name = Value::string(self.constant_name(index)?.to_string());
                let env = self.env_value();
                let value = runtime::fetch(&env, &name)?;
                self.push(value);
            }
            Instruction::LoadFast(index) => {
                let name = self.constant_name(index)?.to_string();
                let value = match self.env {
                    Some(env) => env.get(&name).cloned().unwrap_or(Value::Nil),
                    None => Value::Nil,
                };
                self.push(value);
            }
            Instruction::LoadEnv => {
                let env = self.env_value();
                self.push(env);
            }
            Instruction::Fetch => {
                let (a, b) = self.pop_two()?;
                let value = runtime::fetch(&a, &b)?;
                self.push(value);
            }
            Instruction::Method(index) => {
                let name = self.constant_name(index)?.to_string();
                let receiver = self.pop()?;
                let value = methods::bind(&receiver, &name)
                    .ok_or_else(|| format!("cannot fetch {name} from {}", receiver.type_name()))?;
                self.push(value);
            }
            Instruction::True => self.push(Value::Bool(true)),
            Instruction::False => self.push(Value::Bool(false)),
            Instruction::Nil => self.push(Value::Nil),
            Instruction::Negate => {
                let value = self.pop()?;
                self.push(runtime::negate(&value)?);
            }
            Instruction::Not => {
                let value = self.pop()?;
                let value = value.as_bool().ok_or_else(|| bool_conversion(&value))?;
                self.push(Value::Bool(!value));
            }
            Instruction::Equal => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Bool(runtime::equal(&a, &b)));
            }
            Instruction::EqualInt => {
                let (a, b) = self.pop_two()?;
                let a = as_int_exact(&a)?;
                let b = as_int_exact(&b)?;
                self.push(Value::Bool(a == b));
            }
            Instruction::EqualString => {
                let (a, b) = self.pop_two()?;
                let a = a.as_str().ok_or_else(|| string_conversion(&a))?.to_string();
                let b = b.as_str().ok_or_else(|| string_conversion(&b))?;
                self.push(Value::Bool(a == b));
            }
            Instruction::Jump(offset) => self.ip += offset,
            Instruction::JumpIfTrue(offset) => {
                let value = self.current()?.clone();
                if value.as_bool().ok_or_else(|| bool_conversion(&value))? {
                    self.ip += offset;
                }
            }
            Instruction::JumpIfFalse(offset) => {
                let value = self.current()?.clone();
                if !value.as_bool().ok_or_else(|| bool_conversion(&value))? {
                    self.ip += offset;
                }
            }
            Instruction::JumpIfNil(offset) => {
                if self.current()?.is_nil() {
                    self.ip += offset;
                }
            }
            Instruction::JumpIfNotNil(offset) => {
                if !self.current()?.is_nil() {
                    self.ip += offset;
                }
            }
            Instruction::JumpIfEnd(offset) => {
                let scope = self.scope_ref()?;
                if scope.index >= scope.len as i64 {
                    self.ip += offset;
                }
            }
            Instruction::JumpBackward(offset) => self.ip -= offset,
            Instruction::In => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Bool(runtime::contains_key(&a, &b)?));
            }
            Instruction::Less => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Bool(runtime::less(&a, &b)?));
            }
            Instruction::More => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Bool(runtime::more(&a, &b)?));
            }
            Instruction::LessOrEqual => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Bool(runtime::less_or_equal(&a, &b)?));
            }
            Instruction::MoreOrEqual => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Bool(runtime::more_or_equal(&a, &b)?));
            }
            Instruction::Add => {
                let (a, b) = self.pop_two()?;
                self.push(runtime::add(&a, &b)?);
            }
            Instruction::Subtract => {
                let (a, b) = self.pop_two()?;
                self.push(runtime::subtract(&a, &b)?);
            }
            Instruction::Multiply => {
                let (a, b) = self.pop_two()?;
                self.push(runtime::multiply(&a, &b)?);
            }
            Instruction::Divide => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Float(runtime::divide(&a, &b)?));
            }
            Instruction::Modulo => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Int(runtime::modulo(&a, &b)?));
            }
            Instruction::Exponent => {
                let (a, b) = self.pop_two()?;
                self.push(Value::Float(runtime::exponent(&a, &b)?));
            }
            Instruction::Range => {
                let (a, b) = self.pop_two()?;
                let min = runtime::to_int(&a)?;
                let max = runtime::to_int(&b)?;
                let size = (max - min + 1).max(0);
                self.mem_grow(size as u64)?;
                self.push(Value::IntArray(Rc::new(runtime::make_range(min, max))));
            }
            Instruction::Matches => {
                let (a, b) = self.pop_two()?;
                if a.is_nil() || b.is_nil() {
                    self.push(Value::Bool(false));
                    return Ok(());
                }
                let pattern = b.as_str().ok_or_else(|| string_conversion(&b))?;
                let regex = crate::goregexp::compile(pattern)?;
                self.push(Value::Bool(matches_value(&regex, &a)?));
            }
            Instruction::MatchesConst(index) => {
                let a = self.pop()?;
                if a.is_nil() {
                    self.push(Value::Bool(false));
                    return Ok(());
                }
                let Constant::Regex(regex) = self.constant(index)? else {
                    return Err("invalid constant".to_string());
                };
                let result = matches_value(regex, &a)?;
                self.push(Value::Bool(result));
            }
            Instruction::Contains => {
                let (a, b) = self.pop_two()?;
                self.push(string_predicate(&a, &b, |a, b| a.contains(b))?);
            }
            Instruction::StartsWith => {
                let (a, b) = self.pop_two()?;
                self.push(string_predicate(&a, &b, |a, b| a.starts_with(b))?);
            }
            Instruction::EndsWith => {
                let (a, b) = self.pop_two()?;
                self.push(string_predicate(&a, &b, |a, b| a.ends_with(b))?);
            }
            Instruction::Slice => {
                let from = self.pop()?;
                let to = self.pop()?;
                let node = self.pop()?;
                self.push(runtime::slice(&node, &from, &to)?);
            }
            Instruction::Call(argc) => {
                let callee = self.pop()?;
                let mut args = Vec::with_capacity(argc);
                for _ in 0..argc {
                    args.push(self.pop()?);
                }
                args.reverse();
                self.push(self.call_value(&callee, &args)?);
            }
            Instruction::CallBuiltin { index, argc } => {
                let function = &crate::builtin::all()[index];
                let mut args = Vec::with_capacity(argc);
                for _ in 0..argc {
                    args.push(self.pop()?);
                }
                args.reverse();
                match &function.imp {
                    Imp::Fast(fast) => {
                        let arg = args.first().cloned().unwrap_or(Value::Nil);
                        self.push(fast(&arg)?);
                    }
                    Imp::Func(func) => self.push(func(&args)?),
                    Imp::Safe(safe) => {
                        let (value, used) = safe(&args)?;
                        self.mem_grow(used)?;
                        self.push(value);
                    }
                    Imp::Predicate => return Err(format!("unknown builtin {}", function.name)),
                }
            }
            Instruction::Array => {
                let size = self.pop()?;
                let size = as_int_exact(&size)?.max(0) as usize;
                self.mem_grow(size as u64)?;
                let at = self.stack.len().saturating_sub(size);
                let items: Vec<Value> = self.stack.split_off(at);
                self.push(Value::array(items));
            }
            Instruction::Map => {
                let size = self.pop()?;
                let size = as_int_exact(&size)?.max(0) as usize;
                self.mem_grow(size as u64)?;
                let mut map = StringMap::new();
                let at = self.stack.len().saturating_sub(size * 2);
                let pairs: Vec<Value> = self.stack.split_off(at);
                // The opcode pops the pairs, so a repeated key keeps the
                // value of its first occurrence.
                for pair in pairs.chunks(2).rev() {
                    let key = pair[0]
                        .as_str()
                        .ok_or_else(|| string_conversion(&pair[0]))?
                        .to_string();
                    map.insert(key, pair[1].clone());
                }
                self.push(Value::map(map));
            }
            Instruction::Len => {
                let length = runtime::len_of(self.current()?)?;
                self.push(Value::Int(length));
            }
            Instruction::Cast(kind) => {
                let value = self.pop()?;
                let value = match kind {
                    0 => Value::Int(runtime::to_int(&value)?),
                    1 => Value::Int64(runtime::to_int64(&value)?),
                    2 => Value::Float(runtime::to_float64(&value)?),
                    _ => Value::Bool(runtime::to_bool(&value)?),
                };
                self.push(value);
            }
            Instruction::Deref => {
                // `deref.Interface` follows pointers and interfaces.
                let value = self.pop()?;
                self.push(match value {
                    Value::Location(location) => Value::DerefLocation(location),
                    other => other,
                });
            }
            Instruction::IncrementIndex => self.scope()?.index += 1,
            Instruction::DecrementIndex => self.scope()?.index -= 1,
            Instruction::IncrementCount => self.scope()?.count += 1,
            Instruction::GetIndex => {
                let index = self.scope_ref()?.index;
                self.push(Value::Int(index));
            }
            Instruction::GetCount => {
                let count = self.scope_ref()?.count;
                self.push(Value::Int(count));
            }
            Instruction::GetLen => {
                let len = self.scope_ref()?.len as i64;
                self.push(Value::Int(len));
            }
            Instruction::GetAcc => {
                let acc = self.scope_ref()?.acc.clone();
                self.push(acc);
            }
            Instruction::SetAcc => {
                let value = self.pop()?;
                self.scope()?.acc = value;
            }
            Instruction::SetIndex => {
                let value = self.pop()?;
                let index = as_int_exact(&value)?;
                self.scope()?.index = index;
            }
            Instruction::Pointer => {
                let item = self.item()?;
                self.push(item);
            }
            Instruction::Throw(index) => {
                let Constant::Failure(message) = self.constant(index)? else {
                    return Err("invalid constant".to_string());
                };
                return Err(message.clone());
            }
            Instruction::CreateGroupBy => self.scope()?.groups = Some(AnyMap::new()),
            Instruction::CreateSortBy => {
                let order = self.pop()?;
                let order = order
                    .as_str()
                    .ok_or_else(|| "sortBy order argument must be a string".to_string())?;
                let desc = match order {
                    "asc" => false,
                    "desc" => true,
                    _ => return Err("unknown order, use asc or desc".to_string()),
                };
                self.scope()?.sort = Some(SortState {
                    desc,
                    array: Vec::new(),
                    values: Vec::new(),
                });
            }
            Instruction::GroupBy => {
                let key = self.pop()?;
                let item = self.item()?;
                let scope = self.scope()?;
                let mut groups = scope.groups.take().unwrap_or_default();
                runtime::group_by(&mut groups, key, item);
                scope.groups = Some(groups);
            }
            Instruction::GetGroups => {
                let groups = self.scope()?.groups.take().unwrap_or_default();
                self.push(Value::Groups(Rc::new(groups)));
            }
            Instruction::SortBy => {
                let value = self.pop()?;
                let item = self.item()?;
                let scope = self.scope()?;
                if let Some(sort) = &mut scope.sort {
                    sort.array.push(item);
                    sort.values.push(value);
                }
            }
            Instruction::Sort => {
                let (mut array, mut values, desc) = {
                    let scope = self.scope()?;
                    match scope.sort.take() {
                        Some(sort) => (sort.array, sort.values, sort.desc),
                        None => (Vec::new(), Vec::new(), false),
                    }
                };
                runtime::sort_by(&mut array, &mut values, desc)?;
                self.mem_grow(array.len() as u64)?;
                self.push(Value::array(array));
            }
            Instruction::Begin => {
                let value = self.pop()?;
                // `reflect.Value.Len` also accepts a map, whose elements
                // cannot be indexed afterwards.
                let (items, len, not_indexable) = match value.as_slice() {
                    Some(items) => {
                        let len = items.len();
                        (items, len, None)
                    }
                    None => match &value {
                        // `reflect.Value.Index` on a string yields its bytes.
                        Value::Str(s) => {
                            let items: Vec<Value> = s.bytes().map(Value::Uint8).collect();
                            let len = items.len();
                            (items, len, None)
                        }
                        Value::Map(m) => (Vec::new(), m.len(), Some("map")),
                        Value::AnyKeyMap(m) | Value::Groups(m) => {
                            (Vec::new(), m.len(), Some("map"))
                        }
                        Value::IntSet(k) => (Vec::new(), k.len(), Some("map")),
                        Value::StrSet(k) => (Vec::new(), k.len(), Some("map")),
                        other => return Err(reflect_len_error(other)),
                    },
                };
                self.scopes.push(Scope {
                    items,
                    len,
                    not_indexable,
                    index: 0,
                    count: 0,
                    acc: Value::Nil,
                    groups: None,
                    sort: None,
                });
            }
            Instruction::And => {
                let a = self.pop()?;
                let b = self.pop()?;
                let a = a.as_bool().ok_or_else(|| bool_conversion(&a))?;
                let b = b.as_bool().ok_or_else(|| bool_conversion(&b))?;
                self.push(Value::Bool(a && b));
            }
            Instruction::Or => {
                let a = self.pop()?;
                let b = self.pop()?;
                let a = a.as_bool().ok_or_else(|| bool_conversion(&a))?;
                let b = b.as_bool().ok_or_else(|| bool_conversion(&b))?;
                self.push(Value::Bool(a || b));
            }
            Instruction::End => {
                self.scopes.pop();
            }
        }
        Ok(())
    }

    fn call_value(&self, callee: &Value, args: &[Value]) -> RunResult<Value> {
        match callee {
            Value::Nil => Err("invalid operation: cannot call nil".to_string()),
            Value::Method(method) => methods::call(method, args),
            other => Err(format!(
                "invalid operation: cannot call non-function of type {}",
                other.type_name()
            )),
        }
    }
}

fn as_int_exact(value: &Value) -> RunResult<i64> {
    match value {
        Value::Int(i) => Ok(*i),
        other => Err(format!(
            "interface conversion: interface {{}} is {}, not int",
            match other {
                Value::Nil => "nil".to_string(),
                other => other.type_name(),
            }
        )),
    }
}

fn bool_conversion(value: &Value) -> String {
    format!(
        "interface conversion: interface {{}} is {}, not bool",
        match value {
            Value::Nil => "nil".to_string(),
            other => other.type_name(),
        }
    )
}

fn string_conversion(value: &Value) -> String {
    format!(
        "interface conversion: interface {{}} is {}, not string",
        match value {
            Value::Nil => "nil".to_string(),
            other => other.type_name(),
        }
    )
}

/// `reflect.Value.Len` on something that is not indexable.
fn reflect_len_error(value: &Value) -> String {
    match value {
        Value::Nil => "reflect: call of reflect.Value.Len on zero Value".to_string(),
        other => format!(
            "reflect: call of reflect.Value.Len on {} Value",
            other.go_type().kind().name()
        ),
    }
}

fn matches_value(regex: &regex::Regex, value: &Value) -> RunResult<bool> {
    match value {
        Value::Str(s) => Ok(regex.is_match(s)),
        Value::Bytes(b) => Ok(regex.is_match(&String::from_utf8_lossy(b))),
        other => Err(string_conversion(other)),
    }
}

fn string_predicate(a: &Value, b: &Value, test: fn(&str, &str) -> bool) -> RunResult<Value> {
    if a.is_nil() || b.is_nil() {
        return Ok(Value::Bool(false));
    }
    let a = a.as_str().ok_or_else(|| string_conversion(a))?;
    let b = b.as_str().ok_or_else(|| string_conversion(b))?;
    Ok(Value::Bool(test(a, b)))
}
