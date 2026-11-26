/*
Copyright 2017 Google Inc. All rights reserved.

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

//! Concrete Jsonnet values of a specific type.
//!
//! Various operations on values are allowed, depending on their type.  All
//! values are of course immutable.

use std::cell::RefCell;
use std::collections::HashMap;
use std::rc::Rc;

use crate::ast::{ExprRef, Identifier, LocationRange, ObjectFieldHide};
use crate::errors::Error;
use crate::interpreter::{unparse_string, Interpreter};

/// The result of an operation that can fail at runtime.
pub type EvalResult<T> = Result<T, Error>;

/// The name of the type of a value, as used in error messages.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ValueType {
    String,
    Number,
    Function,
    Object,
    Boolean,
    Null,
    Array,
}

impl ValueType {
    pub fn name(self) -> &'static str {
        match self {
            ValueType::String => "string",
            ValueType::Number => "number",
            ValueType::Function => "function",
            ValueType::Object => "object",
            ValueType::Boolean => "boolean",
            ValueType::Null => "null",
            ValueType::Array => "array",
        }
    }
}

/// A concrete Jsonnet value.
#[derive(Clone, Debug)]
pub enum Value {
    Null,
    Boolean(bool),
    Number(f64),
    Str(StrRef),
    Array(ArrayRef),
    Object(ObjectRef),
    Func(FuncRef),
}

impl Value {
    pub fn value_type(&self) -> ValueType {
        match self {
            Value::Null => ValueType::Null,
            Value::Boolean(_) => ValueType::Boolean,
            Value::Number(_) => ValueType::Number,
            Value::Str(_) => ValueType::String,
            Value::Array(_) => ValueType::Array,
            Value::Object(_) => ValueType::Object,
            Value::Func(_) => ValueType::Function,
        }
    }

    pub fn type_name(&self) -> &'static str {
        self.value_type().name()
    }

    pub fn str(s: &str) -> Value {
        Value::Str(JStr::from_str(s))
    }

    pub fn from_runes(runes: Vec<char>) -> Value {
        Value::Str(JStr::from_runes(runes))
    }

    pub fn number_from_int(i: i64) -> Value {
        Value::Number(i as f64)
    }
}

// Strings
// -------------------------------------

/// A shared string value.
pub type StrRef = Rc<JStr>;

/// A string value.
///
/// Long strings are represented indirectly as a tree of two parts, left and
/// right, the concatenation of which is the whole string.  Rune slices are
/// used instead of Rust strings for quick indexing.
#[derive(Debug)]
pub struct JStr {
    len: usize,
    repr: RefCell<StrRepr>,
}

#[derive(Debug)]
enum StrRepr {
    Flat(Rc<Vec<char>>),
    Tree(StrRef, StrRef),
}

/// Strings shorter than this are stored flat.
const EXTENDED_STRING_MIN_LENGTH: usize = 30;

impl JStr {
    pub fn from_str(s: &str) -> StrRef {
        JStr::from_runes(s.chars().collect())
    }

    pub fn from_runes(runes: Vec<char>) -> StrRef {
        Rc::new(JStr {
            len: runes.len(),
            repr: RefCell::new(StrRepr::Flat(Rc::new(runes))),
        })
    }

    pub fn empty() -> StrRef {
        JStr::from_runes(Vec::new())
    }

    pub fn len(&self) -> usize {
        self.len
    }

    pub fn is_empty(&self) -> bool {
        self.len == 0
    }

    fn build_full_string(&self, buf: &mut Vec<char>) {
        match &*self.repr.borrow() {
            StrRepr::Flat(runes) => buf.extend_from_slice(runes),
            StrRepr::Tree(left, right) => {
                left.build_full_string(buf);
                right.build_full_string(buf);
            }
        }
    }

    fn flatten(&self) {
        let is_tree = matches!(&*self.repr.borrow(), StrRepr::Tree(..));
        if is_tree {
            let mut result = Vec::with_capacity(self.len);
            self.build_full_string(&mut result);
            *self.repr.borrow_mut() = StrRepr::Flat(Rc::new(result));
        }
    }

    /// The runes of the string.
    pub fn runes(&self) -> Rc<Vec<char>> {
        self.flatten();
        match &*self.repr.borrow() {
            StrRepr::Flat(runes) => runes.clone(),
            StrRepr::Tree(..) => unreachable!("string was just flattened"),
        }
    }

    /// The string as a Rust string.
    pub fn to_string_value(&self) -> String {
        self.runes().iter().collect()
    }

    pub fn index(&self, i: &Interpreter, index: i64) -> EvalResult<Value> {
        if index >= 0 && (index as usize) < self.len {
            let runes = self.runes();
            return Ok(Value::from_runes(vec![runes[index as usize]]));
        }
        Err(i.error(format!(
            "Index {} out of bounds, not within [0, {})",
            index, self.len
        )))
    }

    pub fn concat(a: &StrRef, b: &StrRef) -> StrRef {
        let a_len = a.len();
        let b_len = b.len();
        if a_len == 0 {
            b.clone()
        } else if b_len == 0 {
            a.clone()
        } else if a_len + b_len < EXTENDED_STRING_MIN_LENGTH {
            let runes_a = a.runes();
            let runes_b = b.runes();
            let mut result = Vec::with_capacity(a_len + b_len);
            result.extend_from_slice(&runes_a);
            result.extend_from_slice(&runes_b);
            JStr::from_runes(result)
        } else {
            Rc::new(JStr {
                len: a_len + b_len,
                repr: RefCell::new(StrRepr::Tree(a.clone(), b.clone())),
            })
        }
    }

    pub fn cmp(a: &JStr, b: &JStr) -> std::cmp::Ordering {
        a.runes().cmp(&b.runes())
    }

    pub fn equals(a: &JStr, b: &JStr) -> bool {
        a.len == b.len && a.runes() == b.runes()
    }
}

// Arrays
// -------------------------------------

pub type ArrayRef = Rc<ArrayValue>;

#[derive(Debug)]
pub struct ArrayValue {
    pub elements: Vec<ThunkRef>,
}

impl ArrayValue {
    pub fn new(elements: Vec<ThunkRef>) -> ArrayRef {
        Rc::new(ArrayValue { elements })
    }

    pub fn len(&self) -> usize {
        self.elements.len()
    }

    pub fn is_empty(&self) -> bool {
        self.elements.is_empty()
    }

    pub fn index(&self, i: &mut Interpreter, index: i64) -> EvalResult<Value> {
        if index >= 0 && (index as usize) < self.len() {
            return self.elements[index as usize].get_value(i);
        }
        Err(i.error(format!(
            "Index {} out of bounds, not within [0, {})",
            index,
            self.len()
        )))
    }

    pub fn concat(a: &ArrayValue, b: &ArrayValue) -> ArrayRef {
        let mut result = Vec::with_capacity(a.elements.len() + b.elements.len());
        result.extend(a.elements.iter().cloned());
        result.extend(b.elements.iter().cloned());
        ArrayValue::new(result)
    }
}

// Functions
// -------------------------------------

pub type FuncRef = Rc<FuncValue>;

/// A function value: either a closure, a builtin or a native function.
#[derive(Debug)]
pub enum FuncValue {
    Closure(Closure),
    Builtin(Rc<crate::builtins::Builtin>),
    Native(Rc<NativeFunction>),
}

/// A closure: the base environment of a function, to which the arguments are
/// added before executing its body.
#[derive(Debug)]
pub struct Closure {
    pub env: Environment,
    pub body: ExprRef,
    pub params: Vec<NamedParameter>,
}

/// A function implemented in Rust, registered with the VM.
pub struct NativeFunction {
    pub name: String,
    pub params: Vec<Identifier>,
    #[allow(clippy::type_complexity)]
    pub func: Box<dyn Fn(&[serde_json::Value]) -> Result<serde_json::Value, String>>,
}

impl std::fmt::Debug for NativeFunction {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("NativeFunction")
            .field("name", &self.name)
            .field("params", &self.params)
            .finish_non_exhaustive()
    }
}

/// A parameter of a function value.
#[derive(Clone, Debug)]
pub struct NamedParameter {
    pub name: Identifier,
    pub default_arg: Option<ExprRef>,
}

/// The arguments of a function call.
#[derive(Default)]
pub struct CallArguments {
    pub positional: Vec<ThunkRef>,
    pub named: Vec<NamedCallArgument>,
    pub tailstrict: bool,
}

pub struct NamedCallArgument {
    pub name: Identifier,
    pub thunk: ThunkRef,
}

impl CallArguments {
    pub fn positional(args: Vec<ThunkRef>) -> CallArguments {
        CallArguments {
            positional: args,
            named: Vec::new(),
            tailstrict: false,
        }
    }
}

impl FuncValue {
    pub fn parameters(&self) -> Vec<NamedParameter> {
        match self {
            FuncValue::Closure(closure) => closure.params.clone(),
            FuncValue::Builtin(builtin) => builtin.parameters(),
            FuncValue::Native(native) => native
                .params
                .iter()
                .map(|name| NamedParameter {
                    name: name.clone(),
                    default_arg: None,
                })
                .collect(),
        }
    }
}

// Thunks
// -------------------------------------

/// A shared thunk.
pub type ThunkRef = Rc<CachedThunk>;

/// Something that may be evaluated to a concrete value.
///
/// The result of the evaluation may *not* depend on the current state of the
/// interpreter.  The evaluation may fail.
///
/// It is used to represent lazy values (e.g. variable values in Jsonnet are
/// not calculated before they are used).  It may or may not require arbitrary
/// computation when its value is requested the first time, but any subsequent
/// requests will immediately return.
#[derive(Debug)]
pub struct CachedThunk {
    /// The environment is shared because it may be a cyclic structure.  A
    /// thunk may refer to itself, so inside the environment there will be a
    /// variable bound back to us.
    env: RefCell<Option<EnvRef>>,
    body: Option<ExprRef>,
    content: RefCell<Option<Value>>,
    err: Option<Error>,
}

impl CachedThunk {
    pub fn new(env: EnvRef, body: ExprRef) -> ThunkRef {
        Rc::new(CachedThunk {
            env: RefCell::new(Some(env)),
            body: Some(body),
            content: RefCell::new(None),
            err: None,
        })
    }

    /// A thunk that is already evaluated.
    pub fn ready(content: Value) -> ThunkRef {
        Rc::new(CachedThunk {
            env: RefCell::new(None),
            body: None,
            content: RefCell::new(Some(content)),
            err: None,
        })
    }

    /// A thunk that fails with the given error when evaluated.
    pub fn failed(err: Error) -> ThunkRef {
        Rc::new(CachedThunk {
            env: RefCell::new(None),
            body: None,
            content: RefCell::new(None),
            err: Some(err),
        })
    }

    /// An empty thunk, to be filled before it is evaluated.
    pub fn empty() -> ThunkRef {
        Rc::new(CachedThunk {
            env: RefCell::new(None),
            body: None,
            content: RefCell::new(None),
            err: None,
        })
    }

    pub fn fill(&self, content: Value) {
        *self.content.borrow_mut() = Some(content);
    }

    pub fn set_env(&self, env: EnvRef) {
        *self.env.borrow_mut() = Some(env);
    }

    pub fn get_value(&self, i: &mut Interpreter) -> EvalResult<Value> {
        if let Some(content) = self.content.borrow().as_ref() {
            return Ok(content.clone());
        }
        if let Some(err) = &self.err {
            return Err(err.clone());
        }
        let env = self
            .env
            .borrow()
            .clone()
            .expect("thunk without an environment");
        let body = self.body.clone().expect("thunk without a body");
        let env = env.borrow().clone();
        let value = i.eval_in_clean_env(&env, &body, false)?;
        *self.content.borrow_mut() = Some(value.clone());
        // No need to keep the environment around anymore.
        *self.env.borrow_mut() = None;
        Ok(value)
    }
}

// Environments
// -------------------------------------

/// A set of variables with associated thunks.
pub type BindingFrame = HashMap<Identifier, ThunkRef>;

/// A shared, mutable environment, as captured by thunks.
pub type EnvRef = Rc<RefCell<Environment>>;

/// Bindings introduced in a frame, together with the object `self` refers to.
#[derive(Clone, Debug, Default)]
pub struct Environment {
    pub up_values: Rc<BindingFrame>,
    pub self_binding: SelfBinding,
}

impl Environment {
    pub fn new(up_values: Rc<BindingFrame>, self_binding: SelfBinding) -> Environment {
        Environment {
            up_values,
            self_binding,
        }
    }

    pub fn shared(self) -> EnvRef {
        Rc::new(RefCell::new(self))
    }
}

/// Union of two binding frames, where `b` takes precedence when keys collide.
pub fn add_bindings(a: &BindingFrame, b: &BindingFrame) -> BindingFrame {
    let mut result = a.clone();
    for (k, v) in b.iter() {
        result.insert(k.clone(), v.clone());
    }
    result
}

// Objects
// -------------------------------------

/// A shared object value.
pub type ObjectRef = Rc<ObjectValue>;

/// A value that allows indexing (taking a value of a field) and combining
/// through mixin inheritance (operator `+`).
#[derive(Debug)]
pub struct ObjectValue {
    /// `None` means the assertions have not been checked yet, `Some(None)`
    /// that they passed.
    assertion_error: RefCell<Option<Option<Error>>>,
    cache: RefCell<HashMap<ObjectCacheKey, Value>>,
    pub uncached: Rc<UncachedObject>,
}

#[derive(Clone, Debug, PartialEq, Eq, Hash)]
struct ObjectCacheKey {
    field: String,
    depth: usize,
}

/// The lexically nearest object we are in, and the "super" level of it.
///
/// Sometimes, we look upwards in the inheritance tree, e.g. via an explicit
/// use of super, or because a given field has been inherited.  When evaluating
/// a field from one of these super objects, we need to bind self to the
/// concrete object (so self must point there) but uses of super should be
/// resolved relative to the object whose field we are evaluating.  Thus, we
/// keep a second field for that.  This is usually 0, unless we are evaluating
/// a super object's field.
#[derive(Clone, Debug, Default)]
pub struct SelfBinding {
    pub self_obj: Option<ObjectRef>,
    pub super_depth: usize,
}

impl SelfBinding {
    /// A self binding that cannot be used; the super depth is a poison value.
    pub fn unbound() -> SelfBinding {
        SelfBinding {
            self_obj: None,
            super_depth: 123456789,
        }
    }

    pub fn for_object(obj: &ObjectRef) -> SelfBinding {
        SelfBinding {
            self_obj: Some(obj.clone()),
            super_depth: 0,
        }
    }

    pub fn super_binding(&self) -> SelfBinding {
        SelfBinding {
            self_obj: self.self_obj.clone(),
            super_depth: self.super_depth + 1,
        }
    }

    pub fn object(&self) -> &ObjectRef {
        self.self_obj.as_ref().expect("self is not bound")
    }
}

/// Whether to include hidden fields in a lookup.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Hidden {
    With,
    Without,
}

impl Hidden {
    pub fn from_bool(with: bool) -> Hidden {
        if with {
            Hidden::With
        } else {
            Hidden::Without
        }
    }
}

/// A local of an object.  Locals may depend on self and super so they are
/// unbound fields and not simply thunks.
#[derive(Clone, Debug)]
pub struct ObjectLocal {
    pub name: Identifier,
    pub node: ExprRef,
}

/// A field of an object that doesn't know yet in which object it is.
#[derive(Debug)]
pub enum UnboundField {
    /// A concrete value where normally some evaluation would be expected.
    Ready(Value),
    /// The code of the field.
    Code(ExprRef),
    /// Additional bindings for a field.  They shadow bindings from the object.
    WithBindings {
        inner: Rc<UnboundField>,
        bindings: Rc<BindingFrame>,
    },
    /// A `field+: ...` that hasn't been bound to an object.
    PlusSuper(Rc<UnboundField>),
}

impl UnboundField {
    pub fn loc(&self) -> LocationRange {
        match self {
            UnboundField::Ready(_) => LocationRange::default(),
            UnboundField::Code(body) => body.loc().clone(),
            UnboundField::WithBindings { inner, .. } => inner.loc(),
            UnboundField::PlusSuper(inner) => inner.loc(),
        }
    }

    pub fn evaluate(
        self_ref: &Rc<UnboundField>,
        i: &mut Interpreter,
        sb: &SelfBinding,
        orig_bindings: &Rc<BindingFrame>,
        field_name: &str,
    ) -> EvalResult<Value> {
        match &**self_ref {
            UnboundField::Ready(content) => Ok(content.clone()),
            UnboundField::Code(body) => {
                let env = Environment::new(orig_bindings.clone(), sb.clone());
                i.eval_in_clean_env(&env, body, false)
            }
            UnboundField::WithBindings { inner, bindings } => {
                let up_values = Rc::new(add_bindings(orig_bindings, bindings));
                UnboundField::evaluate(inner, i, sb, &up_values, field_name)
            }
            UnboundField::PlusSuper(inner) => {
                i.plus_super_field(self_ref, inner, sb, orig_bindings, field_name)
            }
        }
    }
}

#[derive(Debug)]
pub struct SimpleObjectField {
    pub field: Rc<UnboundField>,
    pub hide: ObjectFieldHide,
}

/// The parts of an object that are not affected by the object they are part
/// of.
#[derive(Debug)]
pub enum UncachedObject {
    /// A flat object (no inheritance).
    ///
    /// Note that it can be used as part of extended objects in inheritance
    /// using operator `+`.
    ///
    /// Fields are late bound (to the object), so they are not values or
    /// thunks.  This is important for inheritance, for example: let
    /// `a = {x: 42}` and `b = {y: self.x}`.  Evaluating `b.y` is an error, but
    /// `(a+b).y` evaluates to 42.
    Simple(SimpleObject),
    /// An object created through inheritance (left + right).
    ///
    /// We represent it as the pair of objects.  This results in a tree-like
    /// structure.  Note that because `+` is associative the only thing that
    /// matters is the order of leaves.
    ///
    /// This representation allows us to implement `+` in O(1), but requires
    /// going through the tree and trying subsequent leaves for field access.
    Extended {
        left: Rc<UncachedObject>,
        right: Rc<UncachedObject>,
        total_inheritance_size: usize,
    },
    /// An object created by `std.objectRemoveKey`.
    ///
    /// It passes through field accesses, restricted to the fields it already
    /// knows about.
    Restricted {
        obj: Rc<UncachedObject>,
        retained_fields: FieldHideMap,
    },
}

#[derive(Debug, Default)]
pub struct SimpleObject {
    pub up_values: Rc<BindingFrame>,
    pub fields: HashMap<String, SimpleObjectField>,
    pub asserts: Vec<Rc<UnboundField>>,
    pub locals: Vec<ObjectLocal>,
}

pub type FieldHideMap = HashMap<String, ObjectFieldHide>;

impl UncachedObject {
    pub fn inheritance_size(&self) -> usize {
        match self {
            UncachedObject::Simple(_) => 1,
            UncachedObject::Extended {
                total_inheritance_size,
                ..
            } => *total_inheritance_size,
            UncachedObject::Restricted { obj, .. } => 1 + obj.inheritance_size(),
        }
    }
}

impl ObjectValue {
    fn new(uncached: Rc<UncachedObject>) -> ObjectRef {
        Rc::new(ObjectValue {
            assertion_error: RefCell::new(None),
            cache: RefCell::new(HashMap::new()),
            uncached,
        })
    }

    pub fn simple(
        up_values: Rc<BindingFrame>,
        fields: HashMap<String, SimpleObjectField>,
        asserts: Vec<Rc<UnboundField>>,
        locals: Vec<ObjectLocal>,
    ) -> ObjectRef {
        ObjectValue::new(Rc::new(UncachedObject::Simple(SimpleObject {
            up_values,
            fields,
            asserts,
            locals,
        })))
    }

    /// A copy of a simple object with additional fields, which is how the
    /// natively implemented parts of the standard library are added to it.
    pub fn with_added_fields(
        obj: &ObjectRef,
        extra_fields: HashMap<String, SimpleObjectField>,
    ) -> ObjectRef {
        let simple = match &*obj.uncached {
            UncachedObject::Simple(simple) => simple,
            _ => unreachable!("not a simple object"),
        };
        let mut fields = HashMap::with_capacity(simple.fields.len() + extra_fields.len());
        for (name, field) in simple.fields.iter() {
            fields.insert(
                name.clone(),
                SimpleObjectField {
                    field: field.field.clone(),
                    hide: field.hide,
                },
            );
        }
        fields.extend(extra_fields);
        ObjectValue::simple(
            simple.up_values.clone(),
            fields,
            simple.asserts.clone(),
            simple.locals.clone(),
        )
    }

    pub fn extended(left: &ObjectRef, right: &ObjectRef) -> ObjectRef {
        let total_inheritance_size =
            left.uncached.inheritance_size() + right.uncached.inheritance_size();
        ObjectValue::new(Rc::new(UncachedObject::Extended {
            left: left.uncached.clone(),
            right: right.uncached.clone(),
            total_inheritance_size,
        }))
    }

    /// An object with the given key removed.
    pub fn restricted(obj: &ObjectRef, removed_key: &str) -> ObjectRef {
        let mut retained_fields = object_fields_visibility(obj);
        retained_fields.remove(removed_key);
        ObjectValue::new(Rc::new(UncachedObject::Restricted {
            obj: obj.uncached.clone(),
            retained_fields,
        }))
    }

    fn assertions_checked(&self) -> bool {
        self.assertion_error.borrow().is_some()
    }

    fn set_assertions_check_result(&self, err: Option<Error>) {
        *self.assertion_error.borrow_mut() = Some(err);
    }

    fn get_assertions_check_result(&self) -> Option<Error> {
        self.assertion_error
            .borrow()
            .clone()
            .expect("assertions not checked yet")
    }
}

fn check_assertions_helper(
    i: &mut Interpreter,
    obj: &ObjectRef,
    curr: &Rc<UncachedObject>,
    super_depth: usize,
) -> EvalResult<()> {
    match &**curr {
        UncachedObject::Extended { left, right, .. } => {
            check_assertions_helper(i, obj, right, super_depth)?;
            check_assertions_helper(i, obj, left, super_depth + right.inheritance_size())?;
            Ok(())
        }
        UncachedObject::Restricted { obj: inner, .. } => {
            check_assertions_helper(i, obj, inner, super_depth + 1)
        }
        UncachedObject::Simple(simple) => {
            for assert in simple.asserts.iter() {
                let sb = SelfBinding {
                    self_obj: Some(obj.clone()),
                    super_depth,
                };
                let field_up_values =
                    prepare_field_upvalues(&sb, &simple.up_values, &simple.locals);
                UnboundField::evaluate(assert, i, &sb, &field_up_values, "")?;
            }
            Ok(())
        }
    }
}

pub fn check_assertions(i: &mut Interpreter, obj: &ObjectRef) -> EvalResult<()> {
    if !obj.assertions_checked() {
        // Assertions may refer to the object that will normally trigger
        // checking of assertions, resulting in an endless recursion.  To avoid
        // that, while we check them, we treat them as already passed.
        obj.set_assertions_check_result(None);
        let uncached = obj.uncached.clone();
        let result = check_assertions_helper(i, obj, &uncached, 0);
        obj.set_assertions_check_result(result.err());
    }
    match obj.get_assertions_check_result() {
        Some(err) => Err(err),
        None => Ok(()),
    }
}

/// The result of looking up a field in an object.
struct FoundField {
    field: Rc<UnboundField>,
    up_values: Rc<BindingFrame>,
    locals: Vec<ObjectLocal>,
    found_at: usize,
}

/// Returns a field in object `curr`, with a super depth of at least
/// `min_super_depth`.  It also returns the associated binding frame and the
/// actual super depth that the field was found at.
fn find_field(curr: &Rc<UncachedObject>, min_super_depth: i64, f: &str) -> Option<Box<FoundField>> {
    match &**curr {
        UncachedObject::Extended { left, right, .. } => {
            if right.inheritance_size() as i64 > min_super_depth {
                if let Some(found) = find_field(right, min_super_depth, f) {
                    return Some(found);
                }
            }
            let mut found = find_field(left, min_super_depth - right.inheritance_size() as i64, f)?;
            found.found_at += right.inheritance_size();
            Some(found)
        }

        UncachedObject::Restricted {
            obj,
            retained_fields,
        } => {
            if min_super_depth == 0 && !retained_fields.contains_key(f) {
                return None;
            }
            let mut found = find_field(obj, min_super_depth - 1, f)?;
            found.found_at += 1;
            Some(found)
        }

        UncachedObject::Simple(simple) => {
            if min_super_depth <= 0 {
                if let Some(field) = simple.fields.get(f) {
                    return Some(Box::new(FoundField {
                        field: field.field.clone(),
                        up_values: simple.up_values.clone(),
                        locals: simple.locals.clone(),
                        found_at: 0,
                    }));
                }
            }
            None
        }
    }
}

pub fn prepare_field_upvalues(
    sb: &SelfBinding,
    up_values: &Rc<BindingFrame>,
    locals: &[ObjectLocal],
) -> Rc<BindingFrame> {
    if locals.is_empty() {
        return up_values.clone();
    }
    let mut new_up_values = (**up_values).clone();
    let mut local_thunks = Vec::with_capacity(locals.len());
    for local in locals.iter() {
        // The environment is filled in below, once all the locals are known.
        let thunk = CachedThunk::new(Environment::default().shared(), local.node.clone());
        new_up_values.insert(local.name.clone(), thunk.clone());
        local_thunks.push(thunk);
    }
    let new_up_values = Rc::new(new_up_values);
    for thunk in local_thunks {
        thunk.set_env(Environment::new(new_up_values.clone(), sb.clone()).shared());
    }
    new_up_values
}

pub fn object_index(i: &mut Interpreter, sb: &SelfBinding, field_name: &str) -> EvalResult<Value> {
    let obj = sb.object().clone();
    check_assertions(i, &obj)?;
    if sb.super_depth >= obj.uncached.inheritance_size() {
        return Err(i.error("Attempt to use super when there is no super class."));
    }

    let found = match find_field(&obj.uncached, sb.super_depth as i64, field_name) {
        Some(found) => found,
        None => return Err(i.error(format!("Field does not exist: {}", field_name))),
    };

    let key = ObjectCacheKey {
        field: field_name.to_string(),
        depth: found.found_at,
    };
    if let Some(val) = obj.cache.borrow().get(&key) {
        return Ok(val.clone());
    }

    let field_self_binding = SelfBinding {
        self_obj: Some(obj.clone()),
        super_depth: found.found_at,
    };
    let field_up_values =
        prepare_field_upvalues(&field_self_binding, &found.up_values, &found.locals);

    let val = UnboundField::evaluate(
        &found.field,
        i,
        &field_self_binding,
        &field_up_values,
        field_name,
    );

    if let Ok(val) = &val {
        obj.cache.borrow_mut().insert(key, val.clone());
    }

    val
}

pub fn object_has_field(sb: &SelfBinding, field_name: &str) -> bool {
    find_field(&sb.object().uncached, sb.super_depth as i64, field_name).is_some()
}

fn uncached_object_fields_visibility(obj: &UncachedObject) -> FieldHideMap {
    match obj {
        UncachedObject::Extended { left, right, .. } => {
            let mut r = uncached_object_fields_visibility(left);
            let right_map = uncached_object_fields_visibility(right);
            for (k, v) in right_map {
                if v == ObjectFieldHide::Inherit {
                    r.entry(k).or_insert(v);
                } else {
                    r.insert(k, v);
                }
            }
            r
        }

        UncachedObject::Restricted {
            retained_fields, ..
        } => retained_fields.clone(),

        UncachedObject::Simple(simple) => simple
            .fields
            .iter()
            .map(|(name, field)| (name.clone(), field.hide))
            .collect(),
    }
}

pub fn object_fields_visibility(obj: &ObjectRef) -> FieldHideMap {
    uncached_object_fields_visibility(&obj.uncached)
}

/// Returns the field names of an object.  The order is unpredictable.
pub fn object_fields(obj: &ObjectRef, h: Hidden) -> Vec<String> {
    object_fields_visibility(obj)
        .into_iter()
        .filter(|(_, hide)| h == Hidden::With || *hide != ObjectFieldHide::Hidden)
        .map(|(name, _)| name)
        .collect()
}

/// Returns the sorted field names of an object.
pub fn object_fields_sorted(obj: &ObjectRef, h: Hidden) -> Vec<String> {
    let mut fields = object_fields(obj, h);
    fields.sort();
    fields
}

/// Describes a value the way the original implementation's `reflect.TypeOf`
/// would, which is observable in a few error messages.
pub fn go_type_of(v: &Value) -> &'static str {
    match v {
        Value::Null => "*jsonnet.valueNull",
        Value::Boolean(_) => "*jsonnet.valueBoolean",
        Value::Number(_) => "*jsonnet.valueNumber",
        Value::Str(_) => "*jsonnet.valueFlatString",
        Value::Array(_) => "*jsonnet.valueArray",
        Value::Object(_) => "*jsonnet.valueObject",
        Value::Func(_) => "*jsonnet.valueFunction",
    }
}

pub fn duplicate_field_name_err_msg(field_name: &str) -> String {
    format!("Duplicate field name: {}", unparse_string(field_name))
}
