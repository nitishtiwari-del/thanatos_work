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

//! Keeps the current execution context and evaluates things.

use std::cell::RefCell;
use std::collections::{BTreeMap, HashMap, HashSet};
use std::rc::Rc;

use crate::ast::{self, Expr, ExprRef, Identifier, LocationRange, ObjectFieldHide};
use crate::builtins;
use crate::errors::{Error, RuntimeError, TraceFrame};
use crate::gofmt;
use crate::gomath;
use crate::imports::ImportCache;
use crate::value::*;
use crate::vm::{ExtKind, ExtMap};

/// The output stream of the `std.trace()` builtin, shared with the VM.
pub type TraceOut = Rc<RefCell<Box<dyn std::io::Write>>>;

/// Tracing information, including a location range and a surrounding context.
#[derive(Clone, Debug, Default)]
pub struct TraceElement {
    pub loc: Option<LocationRange>,
    pub context: ast::Context,
}

impl TraceElement {
    fn is_empty(&self) -> bool {
        self.loc.is_none() && self.context.is_none()
    }

    fn to_trace_frame(&self) -> TraceFrame {
        TraceFrame {
            loc: self.loc.clone().unwrap_or_default(),
            name: match &self.context {
                Some(context) => context.to_string(),
                None => String::new(),
            },
        }
    }
}

struct CallFrame {
    /// Tracing information about the place where it was called from.
    trace: TraceElement,

    env: Environment,

    /// True if it switches to a clean environment (function call or array
    /// element), false otherwise, e.g. for local.
    clean_env: bool,

    /// Whether this frame can be removed from the stack when it doesn't affect
    /// the evaluation result, but in case of an error, it won't appear on the
    /// stack trace.  It's used for tail call optimization.
    trimmable: bool,
}

struct CallStack {
    current_trace: TraceElement,
    stack: Vec<CallFrame>,
    calls: usize,
    limit: usize,
}

/// Whether a call is in tail position.
#[derive(Clone, Copy, PartialEq, Eq)]
pub enum TailCallStatus {
    NonTailCall,
    TailCall,
}

use TailCallStatus::{NonTailCall, TailCall};

impl CallStack {
    fn new(limit: usize) -> CallStack {
        CallStack {
            current_trace: TraceElement::default(),
            stack: Vec::new(),
            calls: 0,
            limit,
        }
    }

    /// It might've been popped already by tail call optimization.  We check if
    /// it was trimmed by comparing the current stack size to the position of
    /// the frame we want to pop.
    fn pop_if_exists(&mut self, which_frame: usize) {
        if self.stack.len() == which_frame {
            if self.stack.last().expect("non-empty stack").clean_env {
                self.calls -= 1;
            }
            let trace = self.stack.last().expect("non-empty stack").trace.clone();
            self.set_current_trace(trace);
            self.stack.pop();
        }
    }

    /// If there is a trimmable frame followed by some locals, pop them all.
    fn tail_call_trim_stack(&mut self) {
        for i in (0..self.stack.len()).rev() {
            if self.stack[i].clean_env {
                if !self.stack[i].trimmable {
                    return;
                }
                // Remove this stack frame and everything above it.
                self.stack.truncate(i);
                self.calls -= 1;
                return;
            }
        }
    }

    fn set_current_trace(&mut self, trace: TraceElement) {
        assert!(
            self.current_trace.is_empty(),
            "tried to change the trace element while the old one was still there"
        );
        self.current_trace = trace;
    }

    fn clear_current_trace(&mut self) {
        self.current_trace = TraceElement::default();
    }

    fn new_call(&mut self, env: Environment, trimmable: bool) {
        assert!(
            !self.current_trace.is_empty(),
            "saving empty trace element on stack"
        );
        let trace = std::mem::take(&mut self.current_trace);
        self.stack.push(CallFrame {
            clean_env: true,
            trace,
            env,
            trimmable,
        });
        self.calls += 1;
    }

    fn new_local(&mut self, vars: Rc<BindingFrame>) {
        let trace = std::mem::take(&mut self.current_trace);
        self.stack.push(CallFrame {
            clean_env: false,
            trace,
            env: Environment::new(vars, SelfBinding::default()),
            trimmable: false,
        });
    }

    /// Resolves the `self` construct.
    fn get_self_binding(&self) -> SelfBinding {
        for frame in self.stack.iter().rev() {
            if frame.clean_env {
                return frame.env.self_binding.clone();
            }
        }
        panic!("malformed stack: no clean environment frame");
    }

    /// Finds the closest variable in scope that matches the given name.
    fn look_up_var(&self, id: &Identifier) -> Option<ThunkRef> {
        for frame in self.stack.iter().rev() {
            if let Some(bind) = frame.env.up_values.get(id) {
                return Some(bind.clone());
            }
            if frame.clean_env {
                // Nothing beyond the captured environment of the thunk /
                // closure.
                break;
            }
        }
        None
    }

    fn look_up_var_or_panic(&self, id: &Identifier) -> ThunkRef {
        match self.look_up_var(id) {
            Some(thunk) => thunk,
            None => panic!(
                "RUNTIME: Unknown variable: {} (we should have caught this statically)",
                id
            ),
        }
    }

    fn get_current_env(&self, node: &Expr) -> Environment {
        Environment::new(self.capture(node.free_variables()), self.get_self_binding())
    }

    /// Builds a binding frame containing the specified variables.
    fn capture(&self, free_vars: &[Identifier]) -> Rc<BindingFrame> {
        let mut env = BindingFrame::with_capacity(free_vars.len());
        for fv in free_vars {
            env.insert(fv.clone(), self.look_up_var_or_panic(fv));
        }
        Rc::new(env)
    }
}

/// Keeps the current execution context and evaluates things.
pub struct Interpreter {
    /// Output for the `std.trace()` builtin.
    trace_out: TraceOut,

    /// External variables.
    pub ext_vars: HashMap<String, ThunkRef>,

    /// Native functions.
    pub native_funcs: HashMap<String, Rc<NativeFunction>>,

    /// The builtin functions of the standard library.
    pub builtins: builtins::Builtins,

    /// A part of the std object common to all files.
    base_std: Option<ObjectRef>,

    /// Keeps imports.
    pub import_cache: Rc<ImportCache>,

    /// Current stack.  It is used for keeping the environment (object we're in,
    /// variables) and for diagnostic information in case of failure.
    stack: CallStack,
}

/// The source of the Jsonnet standard library.
const STD_SOURCE: &str = include_str!("std.jsonnet");

thread_local! {
    /// The analyzed AST of the standard library, which is immutable and can
    /// therefore be shared by every interpreter of the thread.
    static STD_AST: RefCell<Option<ExprRef>> = const { RefCell::new(None) };
}

/// The AST of the standard library, parsed on first use.
fn std_ast() -> Result<ExprRef, crate::errors::StaticError> {
    STD_AST.with(|cache| {
        if let Some(node) = cache.borrow().as_ref() {
            return Ok(node.clone());
        }
        let node = crate::program::snippet_to_ast("<std>", "", STD_SOURCE)?;
        *cache.borrow_mut() = Some(node.clone());
        Ok(node)
    })
}

impl Interpreter {
    pub fn new(
        ext: &ExtMap,
        native_funcs: HashMap<String, Rc<NativeFunction>>,
        max_stack: usize,
        import_cache: Rc<ImportCache>,
        trace_out: TraceOut,
    ) -> Result<Interpreter, Error> {
        let mut i = Interpreter {
            stack: CallStack::new(max_stack),
            import_cache,
            trace_out,
            native_funcs,
            builtins: builtins::Builtins::new(),
            ext_vars: HashMap::new(),
            base_std: None,
        };

        let std_obj = i.build_std_object()?;
        i.base_std = Some(std_obj);
        i.ext_vars = i.prepare_ext_vars(ext, "extvar");

        Ok(i)
    }

    /// Writes a message to the trace output.
    pub fn write_trace(&self, message: &str) {
        let _ = self.trace_out.borrow_mut().write_all(message.as_bytes());
    }

    pub fn base_std(&self) -> &ObjectRef {
        self.base_std.as_ref().expect("std is not built yet")
    }

    pub fn max_stack(&self) -> usize {
        self.stack.limit
    }

    pub fn current_trace(&self) -> &TraceElement {
        &self.stack.current_trace
    }

    pub fn get_current_stack_trace(&self) -> Vec<TraceFrame> {
        let mut result = Vec::new();
        for frame in self.stack.stack.iter() {
            if frame.clean_env {
                result.push(frame.trace.to_trace_frame());
            }
        }
        if self.stack.current_trace.loc.is_some() {
            result.push(self.stack.current_trace.to_trace_frame());
        }
        result
    }

    pub fn error(&self, msg: impl Into<String>) -> Error {
        Error::Runtime(RuntimeError::new(msg, self.get_current_stack_trace()))
    }

    fn new_call(&mut self, env: Environment, trimmable: bool) -> EvalResult<()> {
        if self.stack.calls >= self.stack.limit {
            return Err(self.error("max stack frames exceeded."));
        }
        self.stack.new_call(env, trimmable);
        Ok(())
    }

    pub fn set_current_trace(&mut self, trace: TraceElement) {
        self.stack.set_current_trace(trace);
    }

    pub fn clear_current_trace(&mut self) {
        self.stack.clear_current_trace();
    }

    /// Sets a trace element with a message instead of a location.
    pub fn set_message_trace(&mut self, msg: &str) {
        self.stack.set_current_trace(TraceElement {
            loc: Some(LocationRange::message(msg)),
            context: None,
        });
    }

    pub fn eval_in_clean_env(
        &mut self,
        env: &Environment,
        node: &ExprRef,
        trimmable: bool,
    ) -> EvalResult<Value> {
        self.new_call(env.clone(), trimmable)?;
        let stack_size = self.stack.stack.len();

        let val = self.evaluate(node, TailCall)?;

        self.stack.pop_if_exists(stack_size);

        Ok(val)
    }

    fn evaluate(&mut self, node: &ExprRef, tc: TailCallStatus) -> EvalResult<Value> {
        let trace = TraceElement {
            loc: Some(node.loc().clone()),
            context: node.context().clone(),
        };
        let old_trace = std::mem::take(&mut self.stack.current_trace);
        self.stack.set_current_trace(trace);
        let result = self.raw_evaluate(node, tc);
        self.stack.clear_current_trace();
        self.stack.set_current_trace(old_trace);
        result
    }

    fn raw_evaluate(&mut self, node: &ExprRef, tc: TailCallStatus) -> EvalResult<Value> {
        match &**node {
            Expr::Array(array) => {
                let sb = self.stack.get_self_binding();
                let mut elements = Vec::with_capacity(array.elements.len());
                for el in array.elements.iter() {
                    let env =
                        Environment::new(self.stack.capture(el.expr.free_variables()), sb.clone());
                    elements.push(CachedThunk::new(env.shared(), el.expr.clone()));
                }
                Ok(Value::Array(ArrayValue::new(elements)))
            }

            Expr::Binary(binary) => match binary.op {
                ast::BinaryOp::And => {
                    // Special case for shortcut semantics.
                    let xv = self.evaluate(&binary.left, NonTailCall)?;
                    let x = self.get_boolean(&xv)?;
                    if !x {
                        return Ok(xv);
                    }
                    let yv = self.evaluate(&binary.right, tc)?;
                    self.get_boolean(&yv)?;
                    Ok(yv)
                }
                ast::BinaryOp::Or => {
                    // Special case for shortcut semantics.
                    let xv = self.evaluate(&binary.left, NonTailCall)?;
                    let x = self.get_boolean(&xv)?;
                    if x {
                        return Ok(xv);
                    }
                    let yv = self.evaluate(&binary.right, tc)?;
                    self.get_boolean(&yv)?;
                    Ok(yv)
                }
                op => {
                    let left = self.evaluate(&binary.left, NonTailCall)?;
                    let right = self.evaluate(&binary.right, tc)?;
                    builtins::binary_op(self, op, left, right)
                }
            },

            Expr::Unary(unary) => {
                let value = self.evaluate(&unary.expr, tc)?;
                builtins::unary_op(self, unary.op, value)
            }

            Expr::Conditional(conditional) => {
                let cond = self.evaluate(&conditional.cond, NonTailCall)?;
                let cond_bool = self.get_boolean(&cond)?;
                if cond_bool {
                    return self.evaluate(&conditional.branch_true, tc);
                }
                let branch_false = conditional
                    .branch_false
                    .as_ref()
                    .expect("conditional without a false branch after desugaring");
                self.evaluate(branch_false, tc)
            }

            Expr::DesugaredObject(obj) => {
                // Evaluate all the field names.  Check for null, dups, etc.
                let mut fields = HashMap::with_capacity(obj.fields.len());
                for field in obj.fields.iter() {
                    let field_name_value = self.evaluate(&field.name, NonTailCall)?;
                    let field_name = match &field_name_value {
                        Value::Str(s) => s.to_string_value(),
                        // Omitted field.
                        Value::Null => continue,
                        other => {
                            return Err(self.error(format!(
                                "Field name must be string, got {}",
                                other.type_name()
                            )))
                        }
                    };

                    if fields.contains_key(&field_name) {
                        return Err(self.error(duplicate_field_name_err_msg(&field_name)));
                    }
                    let mut f = Rc::new(UnboundField::Code(field.body.clone()));
                    if field.plus_super {
                        f = Rc::new(UnboundField::PlusSuper(f));
                    }
                    fields.insert(
                        field_name,
                        SimpleObjectField {
                            field: f,
                            hide: field.hide,
                        },
                    );
                }
                let asserts = obj
                    .asserts
                    .iter()
                    .map(|assert| Rc::new(UnboundField::Code(assert.clone())))
                    .collect();
                let locals = obj
                    .locals
                    .iter()
                    .map(|local| ObjectLocal {
                        name: local.variable.clone(),
                        node: local.body.clone(),
                    })
                    .collect();
                let up_values = self.stack.capture(node.free_variables());
                Ok(Value::Object(ObjectValue::simple(
                    up_values, fields, asserts, locals,
                )))
            }

            Expr::Error(error) => {
                let mut msg_val = self.evaluate(&error.expr, NonTailCall)?;
                if msg_val.value_type() != ValueType::String {
                    msg_val = builtins::builtin_to_string(self, msg_val)?;
                }
                let msg = self.get_string(&msg_val)?;
                Err(self.error(msg.to_string_value()))
            }

            Expr::Index(index) => {
                let target_value = self.evaluate(&index.target, NonTailCall)?;
                let index_node = index
                    .index
                    .as_ref()
                    .expect("index without an index after desugaring");
                let index_value = self.evaluate(index_node, NonTailCall)?;
                match &target_value {
                    Value::Object(obj) => {
                        let index_string = self.get_string(&index_value)?;
                        let field = index_string.to_string_value();
                        object_index(self, &SelfBinding::for_object(obj), &field)
                    }
                    Value::Array(array) => {
                        let index_int = self.get_number(&index_value)?;
                        // Non-integer indexes should be an error, see
                        // https://github.com/google/jsonnet/issues/377
                        let array = array.clone();
                        array.index(self, gomath::float_to_i64(index_int))
                    }
                    Value::Str(s) => {
                        let index_int = self.get_number(&index_value)?;
                        s.index(self, gomath::float_to_i64(index_int))
                    }
                    _ => Err(self.error(format!(
                        "Value non indexable: {}",
                        go_type_of(&target_value)
                    ))),
                }
            }

            Expr::Import(import) => {
                let code_path = node.loc().file_name.clone();
                let cache = self.import_cache.clone();
                cache.import_code(&code_path, &import.file.value, self)
            }

            Expr::ImportStr(import) => {
                let code_path = node.loc().file_name.clone();
                let cache = self.import_cache.clone();
                cache.import_string(&code_path, &import.file.value, self)
            }

            Expr::ImportBin(import) => {
                let code_path = node.loc().file_name.clone();
                let cache = self.import_cache.clone();
                cache.import_binary(&code_path, &import.file.value, self)
            }

            Expr::LiteralBoolean(literal) => Ok(Value::Boolean(literal.value)),

            Expr::LiteralNull(_) => Ok(Value::Null),

            Expr::LiteralNumber(literal) => {
                // Since the lexer ensures that the original string is of the
                // right form, this will only fail if the number is too large
                // to fit in a double.
                match literal.original_string.parse::<f64>() {
                    Ok(num) if num.is_finite() => Ok(Value::Number(num)),
                    _ => Err(self.error("overflow")),
                }
            }

            Expr::LiteralString(literal) => Ok(Value::str(&literal.value)),

            Expr::Local(local) => {
                let bind_env = self.stack.get_current_env(node);
                let bind_env_ref = bind_env.shared();
                let mut vars = BindingFrame::with_capacity(local.binds.len());
                let mut new_up_values = (*bind_env_ref.borrow().up_values).clone();
                for bind in local.binds.iter() {
                    let thunk = CachedThunk::new(bind_env_ref.clone(), bind.body.clone());

                    // Recursive locals.
                    vars.insert(bind.variable.clone(), thunk.clone());
                    new_up_values.insert(bind.variable.clone(), thunk);
                }
                {
                    let mut env = bind_env_ref.borrow_mut();
                    env.up_values = Rc::new(new_up_values);
                }
                self.stack.new_local(Rc::new(vars));
                let sz = self.stack.stack.len();
                // Add new stack frame, with new thunks for the variables, then
                // execute the body with respect to the stack frame.
                let result = self.evaluate(&local.body, tc);
                self.stack.pop_if_exists(sz);

                result
            }

            Expr::SelfExpr(_) => {
                let sb = self.stack.get_self_binding();
                Ok(Value::Object(sb.object().clone()))
            }

            Expr::Var(var) => {
                let thunk = self.stack.look_up_var_or_panic(&var.id);
                thunk.get_value(self)
            }

            Expr::SuperIndex(super_index) => {
                let index_node = super_index
                    .index
                    .as_ref()
                    .expect("super index without an index after desugaring");
                let index = self.evaluate(index_node, NonTailCall)?;
                let index_str = self.get_string(&index)?;
                let sb = self.stack.get_self_binding().super_binding();
                object_index(self, &sb, &index_str.to_string_value())
            }

            Expr::InSuper(in_super) => {
                let index = self.evaluate(&in_super.index, NonTailCall)?;
                let index_str = self.get_string(&index)?;
                let sb = self.stack.get_self_binding().super_binding();
                let has_field = object_has_field(&sb, &index_str.to_string_value());
                Ok(Value::Boolean(has_field))
            }

            Expr::Function(function) => {
                let env = self.stack.get_current_env(node);
                Ok(Value::Func(Rc::new(FuncValue::Closure(Closure {
                    env,
                    body: function.body.clone(),
                    params: function
                        .parameters
                        .iter()
                        .map(|param| NamedParameter {
                            name: param.name.clone(),
                            default_arg: param.default_arg.clone(),
                        })
                        .collect(),
                }))))
            }

            Expr::Apply(apply) => {
                // Evaluate the target.
                let target = self.evaluate(&apply.target, NonTailCall)?;
                let function = self.get_function(&target)?;

                // Environment in which we can evaluate arguments.
                let arg_env = self.stack.get_current_env(node).shared();
                let mut arguments = CallArguments {
                    positional: Vec::with_capacity(apply.arguments.positional.len()),
                    named: Vec::with_capacity(apply.arguments.named.len()),
                    tailstrict: apply.tail_strict,
                };
                for arg in apply.arguments.positional.iter() {
                    arguments
                        .positional
                        .push(CachedThunk::new(arg_env.clone(), arg.expr.clone()));
                }
                for arg in apply.arguments.named.iter() {
                    arguments.named.push(NamedCallArgument {
                        name: arg.name.clone(),
                        thunk: CachedThunk::new(arg_env.clone(), arg.arg.clone()),
                    });
                }
                self.evaluate_tail_call(&function, arguments, tc)
            }

            Expr::MakeArrayElement(element) => {
                let arguments = CallArguments::positional(vec![CachedThunk::ready(
                    Value::number_from_int(element.index as i64),
                )]);
                let function = element.function.clone();
                self.evaluate_tail_call(&function, arguments, tc)
            }

            other => unreachable!("executing this AST type not implemented: {:?}", other),
        }
    }

    /// Calls a function value, checking the arguments first.
    pub fn call_function(&mut self, function: &FuncRef, args: CallArguments) -> EvalResult<Value> {
        let params = function.parameters();
        self.check_arguments(&args, &params)?;
        match &**function {
            FuncValue::Closure(closure) => self.call_closure(closure, args, &params),
            FuncValue::Builtin(builtin) => {
                let builtin = builtin.clone();
                builtins::eval_builtin_call(self, &builtin, args)
            }
            FuncValue::Native(native) => {
                let native = native.clone();
                self.call_native(&native, args)
            }
        }
    }

    fn call_closure(
        &mut self,
        closure: &Closure,
        arguments: CallArguments,
        params: &[NamedParameter],
    ) -> EvalResult<Value> {
        let mut arg_thunks =
            BindingFrame::with_capacity(arguments.named.len() + arguments.positional.len());
        for (i, arg) in arguments.positional.into_iter().enumerate() {
            arg_thunks.insert(params[i].name.clone(), arg);
        }
        for arg in arguments.named {
            arg_thunks.insert(arg.name, arg.thunk);
        }

        // Default arguments are evaluated in the same environment as the
        // function body, which is only known once all the thunks are created.
        let called_environment = Environment::default().shared();
        let mut default_thunks = Vec::new();
        for param in params.iter() {
            if !arg_thunks.contains_key(&param.name) {
                let default_arg = param
                    .default_arg
                    .clone()
                    .expect("missing argument should have been caught by check_arguments");
                let thunk = CachedThunk::new(called_environment.clone(), default_arg);
                arg_thunks.insert(param.name.clone(), thunk.clone());
                default_thunks.push(thunk);
            }
        }

        let env = Environment::new(
            Rc::new(add_bindings(&closure.env.up_values, &arg_thunks)),
            closure.env.self_binding.clone(),
        );
        *called_environment.borrow_mut() = env.clone();

        if arguments.tailstrict {
            for (_, thunk) in arg_thunks.iter() {
                thunk.get_value(self)?;
            }
        }

        self.eval_in_clean_env(&env, &closure.body, arguments.tailstrict)
    }

    fn call_native(
        &mut self,
        native: &Rc<NativeFunction>,
        arguments: CallArguments,
    ) -> EvalResult<Value> {
        let params: Vec<NamedParameter> = native
            .params
            .iter()
            .map(|name| NamedParameter {
                name: name.clone(),
                default_arg: None,
            })
            .collect();
        let flat_args = builtins::flatten_args(arguments, &params, &[]);
        let mut native_args = Vec::with_capacity(flat_args.len());
        for arg in flat_args.into_iter() {
            let thunk = arg.expect("native function called with a missing argument");
            let value = thunk.get_value(self)?;
            let json = self.manifest_json(&value)?;
            native_args.push(json_to_serde(&json));
        }
        match call_native_function(native, &native_args) {
            Ok(result) => {
                let json = serde_to_json(&result);
                self.json_to_value(&json)
            }
            Err(err) => Err(self.error(err)),
        }
    }

    fn check_arguments(&self, args: &CallArguments, params: &[NamedParameter]) -> EvalResult<()> {
        let num_positional = args.positional.len();
        let max_expected = params.len();

        if num_positional > max_expected {
            return Err(self.error(format!(
                "function expected {} positional argument(s), but got {}",
                max_expected, num_positional
            )));
        }

        // Parameter names the call will bind.
        let mut received: HashSet<&Identifier> =
            HashSet::with_capacity(num_positional + args.named.len());
        for param in params.iter().take(num_positional) {
            received.insert(&param.name);
        }
        for arg in args.named.iter() {
            if received.contains(&arg.name) {
                return Err(self.error(format!("Argument {} already provided", arg.name)));
            }
            if !params.iter().any(|param| param.name == arg.name) {
                return Err(self.error(format!("function has no parameter {}", arg.name)));
            }
            received.insert(&arg.name);
        }

        for param in params.iter() {
            if !received.contains(&param.name) && param.default_arg.is_none() {
                return Err(self.error(format!("Missing argument: {}", param.name)));
            }
        }

        Ok(())
    }

    fn evaluate_tail_call(
        &mut self,
        function: &FuncRef,
        args: CallArguments,
        tc: TailCallStatus,
    ) -> EvalResult<Value> {
        if tc == TailCall {
            self.stack.tail_call_trim_stack();
        }
        self.call_function(function, args)
    }

    /// Evaluates a `field+: ...` field, which needs a fresh stack frame for
    /// better stack traces.
    pub fn plus_super_field(
        &mut self,
        outer: &Rc<UnboundField>,
        inner: &Rc<UnboundField>,
        sb: &SelfBinding,
        orig_binding: &Rc<BindingFrame>,
        field_name: &str,
    ) -> EvalResult<Value> {
        self.new_call(Environment::default(), false)?;
        let stack_size = self.stack.stack.len();

        self.stack.set_current_trace(TraceElement {
            loc: Some(outer.loc()),
            context: Some(Rc::from("+:")),
        });

        let result = self.plus_super_value(inner, sb, orig_binding, field_name);

        self.stack.clear_current_trace();
        self.stack.pop_if_exists(stack_size);
        result
    }

    fn plus_super_value(
        &mut self,
        inner: &Rc<UnboundField>,
        sb: &SelfBinding,
        orig_binding: &Rc<BindingFrame>,
        field_name: &str,
    ) -> EvalResult<Value> {
        let right = UnboundField::evaluate(inner, self, sb, orig_binding, field_name)?;

        let super_sb = sb.super_binding();
        if !object_has_field(&super_sb, field_name) {
            return Ok(right);
        }

        let left = object_index(self, &super_sb, field_name)?;

        builtins::builtin_plus(self, left, right)
    }

    // Type checks and conversions
    // -------------------------------------

    pub fn type_error_specific(&self, bad: &Value, good: ValueType) -> Error {
        self.error(format!(
            "Unexpected type {}, expected {}",
            bad.type_name(),
            good.name()
        ))
    }

    pub fn type_error_general(&self, bad: &Value) -> Error {
        self.error(format!("Unexpected type {}", bad.type_name()))
    }

    pub fn get_number(&self, val: &Value) -> EvalResult<f64> {
        match val {
            Value::Number(n) => Ok(*n),
            _ => Err(self.type_error_specific(val, ValueType::Number)),
        }
    }

    pub fn get_int(&self, val: &Value) -> EvalResult<i32> {
        let num = self.get_number(val)?;
        // We conservatively convert to int32, so that it can be a
        // machine-sized int on any machine.  And it's used only for indexing
        // anyway.
        let int_num = gomath::float_to_i32(num);
        if int_num as f64 != num {
            return Err(self.error(format!(
                "Expected an integer, but got {}",
                gofmt::format_float(num)
            )));
        }
        Ok(int_num)
    }

    pub fn get_string(&self, val: &Value) -> EvalResult<StrRef> {
        match val {
            Value::Str(s) => Ok(s.clone()),
            _ => Err(self.type_error_specific(val, ValueType::String)),
        }
    }

    pub fn get_boolean(&self, val: &Value) -> EvalResult<bool> {
        match val {
            Value::Boolean(b) => Ok(*b),
            _ => Err(self.type_error_specific(val, ValueType::Boolean)),
        }
    }

    pub fn get_array(&self, val: &Value) -> EvalResult<ArrayRef> {
        match val {
            Value::Array(array) => Ok(array.clone()),
            _ => Err(self.type_error_specific(val, ValueType::Array)),
        }
    }

    pub fn get_function(&self, val: &Value) -> EvalResult<FuncRef> {
        match val {
            Value::Func(function) => Ok(function.clone()),
            _ => Err(self.type_error_specific(val, ValueType::Function)),
        }
    }

    pub fn get_object(&self, val: &Value) -> EvalResult<ObjectRef> {
        match val {
            Value::Object(obj) => Ok(obj.clone()),
            _ => Err(self.type_error_specific(val, ValueType::Object)),
        }
    }

    // Manifestation
    // -------------------------------------

    /// Converts a value to the standard JSON representation.
    pub fn manifest_json(&mut self, v: &Value) -> EvalResult<Json> {
        assert!(
            !self.stack.current_trace.is_empty(),
            "manifesting JSON with empty trace element"
        );

        // Fresh frame for better stack traces.
        self.new_call(Environment::default(), false)?;
        let stack_size = self.stack.stack.len();
        let result = self.manifest_json_value(v);
        self.stack.pop_if_exists(stack_size);
        result
    }

    fn manifest_json_value(&mut self, v: &Value) -> EvalResult<Json> {
        match v {
            Value::Boolean(b) => Ok(Json::Bool(*b)),

            Value::Func(_) => Err(Error::Runtime(RuntimeError::new(
                "couldn't manifest function as JSON",
                self.get_current_stack_trace(),
            ))),

            Value::Number(n) => Ok(Json::Number(*n)),

            Value::Str(s) => Ok(Json::String(s.to_string_value())),

            Value::Null => Ok(Json::Null),

            Value::Array(array) => {
                let mut result = Vec::with_capacity(array.elements.len());
                for (index, thunk) in array.elements.iter().enumerate() {
                    self.set_message_trace(&format!("Array element {}", index));
                    let elem = thunk
                        .get_value(self)
                        .and_then(|el_val| self.manifest_json(&el_val));
                    self.stack.clear_current_trace();
                    result.push(elem?);
                }
                Ok(Json::Array(result))
            }

            Value::Object(obj) => {
                let field_names = object_fields_sorted(obj, Hidden::Without);

                self.set_message_trace("Checking object assertions");
                let check = check_assertions(self, obj);
                self.stack.clear_current_trace();
                check?;

                let mut result = BTreeMap::new();

                for field_name in field_names {
                    self.set_message_trace(&format!("Field {}", gofmt::quote(&field_name)));
                    let field = object_index(self, &SelfBinding::for_object(obj), &field_name)
                        .and_then(|field_val| self.manifest_json(&field_val));
                    self.stack.clear_current_trace();
                    result.insert(field_name, field?);
                }

                Ok(Json::Object(result))
            }
        }
    }

    pub fn manifest_and_serialize_json(
        &mut self,
        buf: &mut String,
        v: &Value,
        multiline: bool,
        indent: &str,
    ) -> EvalResult<()> {
        let manifested = self.manifest_json(v)?;
        serialize_json(&manifested, multiline, indent, buf);
        Ok(())
    }

    /// Expects the value to be a string and returns it.
    fn manifest_string(&mut self, buf: &mut String, v: &Value) -> EvalResult<()> {
        match v {
            Value::Str(s) => {
                buf.push_str(&s.to_string_value());
                Ok(())
            }
            _ => Err(Error::Runtime(RuntimeError::new(
                format!("expected string result, got: {}", v.type_name()),
                self.get_current_stack_trace(),
            ))),
        }
    }

    fn manifest_and_serialize_multi(
        &mut self,
        v: &Value,
        string_output_mode: bool,
        output_newline: bool,
    ) -> EvalResult<BTreeMap<String, String>> {
        let mut r = BTreeMap::new();
        let json = self.manifest_json(v)?;
        match json {
            Json::Object(fields) => {
                for (filename, file_json) in fields {
                    let mut buf = String::new();
                    if string_output_mode {
                        match file_json {
                            Json::String(val) => buf.push_str(&val),
                            other => {
                                let msg = format!(
                                    "multi mode: top-level object's key {} has a value of type {}, \
                                     should be a string",
                                    filename,
                                    go_type_of_json(&other)
                                );
                                return Err(Error::Runtime(RuntimeError::new(
                                    msg,
                                    self.get_current_stack_trace(),
                                )));
                            }
                        }
                    } else {
                        serialize_json(&file_json, true, "", &mut buf);
                    }
                    if output_newline {
                        buf.push('\n');
                    }
                    r.insert(filename, buf);
                }
            }
            _ => {
                let msg = format!(
                    "multi mode: top-level object was a {}, should be an object whose keys are \
                     filenames and values hold the JSON for that file.",
                    v.type_name()
                );
                return Err(Error::Runtime(RuntimeError::new(
                    msg,
                    self.get_current_stack_trace(),
                )));
            }
        }
        Ok(r)
    }

    fn manifest_and_serialize_yaml_stream(&mut self, v: &Value) -> EvalResult<Vec<String>> {
        let mut r = Vec::new();
        let json = self.manifest_json(v)?;
        match json {
            Json::Array(docs) => {
                for doc in docs {
                    let mut buf = String::new();
                    serialize_json(&doc, true, "", &mut buf);
                    buf.push('\n');
                    r.push(buf);
                }
            }
            _ => {
                let msg = format!(
                    "stream mode: top-level object was a {}, should be an array whose elements \
                     hold the JSON for each document in the stream.",
                    v.type_name()
                );
                return Err(Error::Runtime(RuntimeError::new(
                    msg,
                    self.get_current_stack_trace(),
                )));
            }
        }
        Ok(r)
    }

    pub fn json_to_value(&mut self, v: &Json) -> EvalResult<Value> {
        match v {
            Json::Null => Ok(Value::Null),

            Json::Array(elements) => {
                let mut elems = Vec::with_capacity(elements.len());
                for elem in elements {
                    let val = self.json_to_value(elem)?;
                    elems.push(CachedThunk::ready(val));
                }
                Ok(Value::Array(ArrayValue::new(elems)))
            }

            Json::Bool(b) => Ok(Value::Boolean(*b)),

            Json::Number(n) => builtins::make_double_check(self, *n),

            Json::Object(fields) => {
                let mut field_map = HashMap::with_capacity(fields.len());
                for (name, f) in fields {
                    let val = self.json_to_value(f)?;
                    field_map.insert(name.clone(), val);
                }
                Ok(Value::Object(build_object(
                    ObjectFieldHide::Inherit,
                    field_map,
                )))
            }

            Json::String(s) => Ok(Value::str(s)),
        }
    }

    // The standard library and external variables
    // -------------------------------------

    fn build_std_object(&mut self) -> Result<ObjectRef, Error> {
        let (obj_val, std_thunk) = self.evaluate_std()?;
        let obj = self.get_object(&obj_val)?;
        let mut builtin_fields = HashMap::new();
        for (name, builtin) in self.builtins.functions() {
            let function = Value::Func(Rc::new(FuncValue::Builtin(builtin.clone())));
            builtin_fields.insert(
                name.to_string(),
                SimpleObjectField {
                    field: Rc::new(UnboundField::Ready(function)),
                    hide: ObjectFieldHide::Hidden,
                },
            );
        }

        // The std object is a simple object; the builtins are added to its
        // fields.
        let std_obj = ObjectValue::with_added_fields(&obj, builtin_fields);
        // The standard library refers to itself through `$std`, which has to
        // see the builtins as well.
        std_thunk.fill(Value::Object(std_obj.clone()));
        Ok(std_obj)
    }

    fn evaluate_std(&mut self) -> EvalResult<(Value, ThunkRef)> {
        // We are bootstrapping std before it is properly available.  We need
        // "$std" for desugaring.  So, we're creating an empty thunk
        // (evaluating it would panic).  We will fill it manually before it's
        // evaluated, though.  This "std" does not have std.thisFile.
        let std_thunk = CachedThunk::empty();
        let mut bindings = BindingFrame::new();
        bindings.insert(Rc::from("$std"), std_thunk.clone());
        let before_std_env = Environment::new(Rc::new(bindings), SelfBinding::unbound());
        let node = std_ast()?;
        self.set_message_trace("During evaluation of std");
        let content = self.eval_in_clean_env(&before_std_env, &node, false);
        self.stack.clear_current_trace();
        let content = content?;
        std_thunk.fill(content.clone());
        Ok((content, std_thunk))
    }

    fn prepare_ext_vars(&mut self, ext: &ExtMap, kind: &str) -> HashMap<String, ThunkRef> {
        let mut result = HashMap::new();
        for (name, content) in ext.iter() {
            let diagnostic_file = format!("<{}:{}>", kind, name);
            let thunk = match &content.kind {
                ExtKind::Code => self.code_to_thunk(&diagnostic_file, &content.value),
                ExtKind::Node(node) => self.node_to_thunk(&diagnostic_file, node),
                ExtKind::Var => CachedThunk::ready(Value::str(&content.value)),
            };
            result.insert(name.clone(), thunk);
        }
        result
    }

    pub fn node_to_thunk(&self, filename: &str, node: &ExprRef) -> ThunkRef {
        let env = make_initial_env(filename, self.base_std());
        CachedThunk::new(env.shared(), node.clone())
    }

    pub fn code_to_thunk(&self, filename: &str, code: &str) -> ThunkRef {
        match crate::program::snippet_to_ast(filename, "", code) {
            // We should wrap the static error here within a runtime error,
            // because whether we get this error or not actually depends on
            // what happens in runtime (whether the import gets evaluated).
            // The same thinking applies to external variables.
            Err(err) => CachedThunk::failed(Error::Static(err)),
            Ok(node) => self.node_to_thunk(filename, &node),
        }
    }
}

/// Calls a native function, turning a panic in it into an error.
fn call_native_function(
    native: &NativeFunction,
    args: &[serde_json::Value],
) -> Result<serde_json::Value, String> {
    let hook = std::panic::take_hook();
    // The panic is reported as an error, so there is no need to print it.
    std::panic::set_hook(Box::new(|_| {}));
    let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| (native.func)(args)));
    std::panic::set_hook(hook);
    match result {
        Ok(result) => result,
        Err(payload) => {
            let message = if let Some(s) = payload.downcast_ref::<&str>() {
                s.to_string()
            } else if let Some(s) = payload.downcast_ref::<String>() {
                s.clone()
            } else {
                "unknown panic".to_string()
            };
            Err(format!(
                "native function {} panicked: {}",
                gofmt::quote(&native.name),
                message
            ))
        }
    }
}

/// Wraps in `"` and escapes stuff to make the string JSON-compliant and
/// human-readable.
pub fn unparse_string(v: &str) -> String {
    let mut buf = String::with_capacity(v.len() + 2);
    buf.push('"');
    for c in v.chars() {
        match c {
            '"' => buf.push_str("\\\""),
            '\\' => buf.push_str("\\\\"),
            '\u{8}' => buf.push_str("\\b"),
            '\u{c}' => buf.push_str("\\f"),
            '\n' => buf.push_str("\\n"),
            '\r' => buf.push_str("\\r"),
            '\t' => buf.push_str("\\t"),
            '\0' => buf.push_str("\\u0000"),
            _ => {
                let v = c as u32;
                if v < 0x20 || (0x7f..=0x9f).contains(&v) {
                    buf.push_str(&format!("\\u{:04x}", v));
                } else {
                    buf.push(c);
                }
            }
        }
    }
    buf.push('"');
    buf
}

pub fn unparse_number(v: f64) -> String {
    if v == v.floor() {
        return gofmt::format_float_integer(v);
    }

    // See "What Every Computer Scientist Should Know About Floating-Point
    // Arithmetic", Theorem 15.
    // http://docs.oracle.com/cd/E19957-01/806-3568/ncg_goldberg.html
    gofmt::format_float_precise(v)
}

/// The JSON representation of a manifested value.
#[derive(Clone, Debug)]
pub enum Json {
    Null,
    Bool(bool),
    Number(f64),
    String(String),
    Array(Vec<Json>),
    Object(BTreeMap<String, Json>),
}

/// Describes a JSON value like Go's `%T` verb would for the equivalent Go
/// value.
fn go_type_of_json(v: &Json) -> &'static str {
    match v {
        Json::Null => "<nil>",
        Json::Bool(_) => "bool",
        Json::Number(_) => "float64",
        Json::String(_) => "string",
        Json::Array(_) => "[]interface {}",
        Json::Object(_) => "map[string]interface {}",
    }
}

pub fn serialize_json(v: &Json, multiline: bool, indent: &str, buf: &mut String) {
    match v {
        Json::Null => buf.push_str("null"),

        Json::Array(elements) => {
            if elements.is_empty() {
                buf.push_str("[ ]");
            } else {
                let mut prefix;
                let indent2;
                if multiline {
                    prefix = "[\n".to_string();
                    indent2 = format!("{}   ", indent);
                } else {
                    prefix = "[".to_string();
                    indent2 = indent.to_string();
                }
                for elem in elements {
                    buf.push_str(&prefix);
                    buf.push_str(&indent2);
                    serialize_json(elem, multiline, &indent2, buf);
                    prefix = if multiline { ",\n" } else { ", " }.to_string();
                }
                if multiline {
                    buf.push('\n');
                }
                buf.push_str(indent);
                buf.push(']');
            }
        }

        Json::Bool(b) => buf.push_str(if *b { "true" } else { "false" }),

        Json::Number(n) => buf.push_str(&unparse_number(*n)),

        Json::Object(fields) => {
            if fields.is_empty() {
                buf.push_str("{ }");
            } else {
                let mut prefix;
                let indent2;
                if multiline {
                    prefix = "{\n".to_string();
                    indent2 = format!("{}   ", indent);
                } else {
                    prefix = "{".to_string();
                    indent2 = indent.to_string();
                }
                for (field_name, field_val) in fields {
                    buf.push_str(&prefix);
                    buf.push_str(&indent2);

                    buf.push_str(&unparse_string(field_name));
                    buf.push_str(": ");

                    serialize_json(field_val, multiline, &indent2, buf);

                    prefix = if multiline { ",\n" } else { ", " }.to_string();
                }

                if multiline {
                    buf.push('\n');
                }
                buf.push_str(indent);
                buf.push('}');
            }
        }

        Json::String(s) => buf.push_str(&unparse_string(s)),
    }
}

/// Converts a JSON value to the representation used by native functions.
pub fn json_to_serde(v: &Json) -> serde_json::Value {
    match v {
        Json::Null => serde_json::Value::Null,
        Json::Bool(b) => serde_json::Value::Bool(*b),
        // Numbers that happen to be integers are passed as integers, so that
        // they are serialized without a fractional part.
        Json::Number(n) if *n == n.trunc() && n.abs() <= i64::MAX as f64 => {
            serde_json::Value::Number(serde_json::Number::from(*n as i64))
        }
        Json::Number(n) => match serde_json::Number::from_f64(*n) {
            Some(number) => serde_json::Value::Number(number),
            None => serde_json::Value::Null,
        },
        Json::String(s) => serde_json::Value::String(s.clone()),
        Json::Array(elements) => {
            serde_json::Value::Array(elements.iter().map(json_to_serde).collect())
        }
        Json::Object(fields) => serde_json::Value::Object(
            fields
                .iter()
                .map(|(k, v)| (k.clone(), json_to_serde(v)))
                .collect(),
        ),
    }
}

/// Converts the representation used by native functions to a JSON value.
pub fn serde_to_json(v: &serde_json::Value) -> Json {
    match v {
        serde_json::Value::Null => Json::Null,
        serde_json::Value::Bool(b) => Json::Bool(*b),
        serde_json::Value::Number(n) => Json::Number(n.as_f64().unwrap_or(f64::NAN)),
        serde_json::Value::String(s) => Json::String(s.clone()),
        serde_json::Value::Array(elements) => {
            Json::Array(elements.iter().map(serde_to_json).collect())
        }
        serde_json::Value::Object(fields) => Json::Object(
            fields
                .iter()
                .map(|(k, v)| (k.clone(), serde_to_json(v)))
                .collect(),
        ),
    }
}

pub fn build_object(hide: ObjectFieldHide, fields: HashMap<String, Value>) -> ObjectRef {
    let field_map = fields
        .into_iter()
        .map(|(name, v)| {
            (
                name,
                SimpleObjectField {
                    field: Rc::new(UnboundField::Ready(v)),
                    hide,
                },
            )
        })
        .collect();
    ObjectValue::simple(
        Rc::new(BindingFrame::new()),
        field_map,
        Vec::new(),
        Vec::new(),
    )
}

pub fn make_initial_env(filename: &str, base_std: &ObjectRef) -> Environment {
    let mut file_specific_fields = HashMap::new();
    file_specific_fields.insert("thisFile".to_string(), Value::str(filename));
    let file_specific = build_object(ObjectFieldHide::Hidden, file_specific_fields);

    let std_thunk = CachedThunk::ready(Value::Object(ObjectValue::extended(
        base_std,
        &file_specific,
    )));

    let mut bindings = BindingFrame::new();
    bindings.insert(Rc::from("std"), std_thunk.clone());
    // Unavailable to the user; to be used with desugaring.
    bindings.insert(Rc::from("$std"), std_thunk);

    Environment::new(Rc::new(bindings), SelfBinding::unbound())
}

fn manifestation_trace() -> TraceElement {
    TraceElement {
        loc: Some(LocationRange::message("During manifestation")),
        context: None,
    }
}

fn evaluate_aux(i: &mut Interpreter, node: &ExprRef, tla: &ExtMap) -> EvalResult<Value> {
    let env = make_initial_env(&node.loc().file_name, i.base_std());
    i.set_message_trace("During evaluation");
    let result = i.eval_in_clean_env(&env, node, false);
    i.clear_current_trace();
    let result = result?;
    // If it's not a function, ignore the top-level arguments.
    if let Value::Func(f) = &result {
        let toplevel_arg_map = i.prepare_ext_vars(tla, "top-level-arg");
        let mut args = CallArguments::default();
        for (arg_name, thunk) in toplevel_arg_map {
            args.named.push(NamedCallArgument {
                name: Rc::from(arg_name.as_str()),
                thunk,
            });
        }
        // The order of named arguments is not observable, but a stable order
        // makes error messages deterministic.
        args.named.sort_by(|a, b| a.name.cmp(&b.name));
        let f = f.clone();
        i.set_message_trace("Top-level function call");
        let result = i.call_function(&f, args);
        i.clear_current_trace();
        return result;
    }
    Ok(result)
}

pub fn evaluate(
    i: &mut Interpreter,
    node: &ExprRef,
    tla: &ExtMap,
    string_output_mode: bool,
    output_newline: bool,
) -> EvalResult<String> {
    let result = evaluate_aux(i, node, tla)?;

    let mut buf = String::new();
    i.set_current_trace(manifestation_trace());
    let manifested = if string_output_mode {
        i.manifest_string(&mut buf, &result)
    } else {
        i.manifest_and_serialize_json(&mut buf, &result, true, "")
    };
    i.clear_current_trace();
    manifested?;
    if output_newline {
        buf.push('\n');
    }
    Ok(buf)
}

pub fn evaluate_multi(
    i: &mut Interpreter,
    node: &ExprRef,
    tla: &ExtMap,
    string_output_mode: bool,
    output_newline: bool,
) -> EvalResult<BTreeMap<String, String>> {
    let result = evaluate_aux(i, node, tla)?;

    i.set_current_trace(manifestation_trace());
    let manifested = i.manifest_and_serialize_multi(&result, string_output_mode, output_newline);
    i.clear_current_trace();
    manifested
}

pub fn evaluate_stream(
    i: &mut Interpreter,
    node: &ExprRef,
    tla: &ExtMap,
) -> EvalResult<Vec<String>> {
    let result = evaluate_aux(i, node, tla)?;

    i.set_current_trace(manifestation_trace());
    let manifested = i.manifest_and_serialize_yaml_stream(&result);
    i.clear_current_trace();
    manifested
}
