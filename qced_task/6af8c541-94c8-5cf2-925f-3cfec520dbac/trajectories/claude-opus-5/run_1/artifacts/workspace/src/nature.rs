//! `Nature` describes what the type checker knows about a value. It is a port
//! of `checker/nature`, restricted to the types reachable with a JSON
//! environment.

use std::collections::BTreeMap;
use std::rc::Rc;

use crate::builtin::Function;
use crate::govalue::{StringMap, Value};
use crate::types::{Kind, Type};

/// The checks used by `Nature::is_any_of`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Check {
    Bool,
    String,
    Integer,
    Number,
    Map,
    Array,
    Time,
    Duration,
}

#[derive(Clone, Debug, Default)]
pub struct Nature {
    /// The type of the value; `None` means unknown.
    pub typ: Option<Type>,
    pub kind: Kind,
    /// True when the value is the `nil` literal.
    pub nil: bool,
    /// True when a map has a known, closed set of fields.
    pub strict: bool,
    /// True when the nature came from a method, so the receiver counts as an
    /// input argument.
    pub method: bool,
    pub is_integer: bool,
    pub is_float: bool,
    /// Whether the Go nature would carry a `*TypeData`.
    pub has_type_data: bool,
    /// For predicates the nature of the output; for arrays the element nature.
    pub reference: Option<Rc<Nature>>,
    /// Known fields of a map-like nature.
    pub fields: Option<Rc<BTreeMap<String, Nature>>>,
    pub default_map_value: Option<Rc<Nature>>,
    /// The builtin or user function this nature describes.
    pub func: Option<&'static Function>,
}

impl Nature {
    pub fn unknown() -> Nature {
        Nature::default()
    }

    pub fn of_nil() -> Nature {
        Nature {
            nil: true,
            ..Nature::default()
        }
    }

    /// `nature.FromType`
    pub fn from_type(t: Type) -> Nature {
        let kind = t.kind();
        Nature {
            kind,
            has_type_data: matches!(kind, Kind::Struct | Kind::Func),
            is_integer: t.is_builtin_integer(),
            is_float: t.is_builtin_float(),
            typ: Some(t),
            ..Nature::default()
        }
    }

    pub fn from_opt_type(t: Option<Type>) -> Nature {
        match t {
            Some(t) => Nature::from_type(t),
            None => Nature::unknown(),
        }
    }

    /// `nature.NatureOf` for a runtime value.
    pub fn of_value(value: &Value) -> Nature {
        match value {
            Value::Nil => Nature::of_nil(),
            other => Nature::from_type(other.go_type()),
        }
    }

    /// The nature of a JSON environment, like `conf.EnvWithCache` for a map.
    pub fn of_env(env: &StringMap) -> Nature {
        let mut fields = BTreeMap::new();
        for (name, value) in env.iter() {
            fields.insert(name.clone(), Nature::of_value(value));
        }
        let mut nt = Nature::from_type(Type::string_any_map());
        nt.has_type_data = true;
        nt.strict = true;
        nt.fields = Some(Rc::new(fields));
        nt
    }

    pub fn is_any(&self) -> bool {
        matches!(self.typ, Some(Type::Any))
    }

    pub fn is_unknown(&self) -> bool {
        (self.typ.is_none() && !self.nil) || self.is_any()
    }

    /// `Nature.String`
    pub fn describe(&self) -> String {
        match &self.typ {
            Some(t) => t.to_string(),
            None => "unknown".to_string(),
        }
    }

    pub fn deref(&self) -> Nature {
        match &self.typ {
            Some(Type::Ptr(inner)) => {
                let mut t = (**inner).clone();
                while let Type::Ptr(next) = t {
                    t = (*next).clone();
                }
                Nature::from_type(t)
            }
            _ => self.clone(),
        }
    }

    pub fn key(&self) -> Nature {
        if self.kind == Kind::Map {
            if let Some(key) = self.typ.as_ref().and_then(|t| t.key()) {
                return Nature::from_type(key);
            }
        }
        Nature::unknown()
    }

    pub fn elem(&self) -> Nature {
        match self.kind {
            Kind::Ptr => Nature::from_opt_type(self.typ.as_ref().and_then(|t| t.elem())),
            Kind::Map => {
                if self.has_type_data {
                    if let Some(default) = &self.default_map_value {
                        return (**default).clone();
                    }
                }
                Nature::from_opt_type(self.typ.as_ref().and_then(|t| t.elem()))
            }
            Kind::Slice | Kind::Array => {
                if let Some(reference) = &self.reference {
                    return (**reference).clone();
                }
                Nature::from_opt_type(self.typ.as_ref().and_then(|t| t.elem()))
            }
            _ => Nature::unknown(),
        }
    }

    /// `Nature.AssignableTo`
    pub fn assignable_to(&self, other: &Nature) -> bool {
        if self.nil
            && matches!(
                other.kind,
                Kind::Ptr | Kind::Interface | Kind::Chan | Kind::Func | Kind::Map | Kind::Slice
            )
        {
            return true;
        }
        let (Some(from), Some(to)) = (&self.typ, &other.typ) else {
            return false;
        };
        if self.kind != other.kind && other.kind != Kind::Interface {
            return false;
        }
        from.assignable_to(to)
    }

    pub fn method_by_name(&self, name: &str) -> Option<Nature> {
        let t = self.typ.as_ref()?;
        let method = t.method_by_name(name)?;
        let mut nt = Nature::from_type(method.typ.clone());
        nt.method = true;
        Some(nt)
    }

    pub fn num_methods(&self) -> usize {
        self.typ.as_ref().map(|t| t.num_methods()).unwrap_or(0)
    }

    fn func_type(&self) -> Option<&crate::types::FuncType> {
        self.typ.as_ref().and_then(|t| t.func_type())
    }

    pub fn num_in(&self) -> usize {
        self.func_type().map(|f| f.ins.len()).unwrap_or(0)
    }

    pub fn num_out(&self) -> usize {
        self.func_type().map(|f| f.outs.len()).unwrap_or(0)
    }

    pub fn is_variadic(&self) -> bool {
        self.func_type().map(|f| f.variadic).unwrap_or(false)
    }

    pub fn in_at(&self, i: usize) -> Nature {
        match self.func_type().and_then(|f| f.ins.get(i).cloned()) {
            Some(t) => Nature::from_type(t),
            None => Nature::unknown(),
        }
    }

    /// The element type of a variadic parameter, like `Nature.InElem`.
    pub fn in_elem(&self, i: usize) -> Nature {
        self.in_at(i).elem()
    }

    pub fn out_at(&self, i: usize) -> Nature {
        match self.func_type().and_then(|f| f.outs.get(i).cloned()) {
            Some(t) => Nature::from_type(t),
            None => Nature::unknown(),
        }
    }

    pub fn is_first_arg_unknown(&self) -> bool {
        match self.func_type() {
            Some(f) => match f.ins.first() {
                Some(t) => Nature::from_type(t.clone()).is_unknown(),
                None => false,
            },
            None => false,
        }
    }

    pub fn is_number(&self) -> bool {
        self.is_integer || self.is_float
    }

    pub fn promote_numeric(&self, rhs: &Nature) -> Nature {
        if self.is_unknown() || rhs.is_unknown() {
            return Nature::unknown();
        }
        if self.is_float || rhs.is_float {
            return Nature::from_type(Type::Float64);
        }
        Nature::from_type(Type::Int)
    }

    pub fn is_time(&self) -> bool {
        self.typ.as_ref() == Some(&Type::Time)
    }

    pub fn is_duration(&self) -> bool {
        self.typ.as_ref() == Some(&Type::Duration)
    }

    pub fn is_bool(&self) -> bool {
        self.kind == Kind::Bool
    }

    pub fn is_string(&self) -> bool {
        self.kind == Kind::String
    }

    pub fn is_byte_slice(&self) -> bool {
        self.typ.as_ref().map(|t| *t == Type::byte_slice()) == Some(true)
    }

    pub fn is_array(&self) -> bool {
        matches!(self.kind, Kind::Slice | Kind::Array)
    }

    pub fn is_map(&self) -> bool {
        self.kind == Kind::Map
    }

    pub fn is_struct(&self) -> bool {
        self.kind == Kind::Struct
    }

    pub fn is_func(&self) -> bool {
        self.kind == Kind::Func
    }

    pub fn is_pointer(&self) -> bool {
        self.kind == Kind::Ptr
    }

    pub fn is_any_of(&self, checks: &[Check]) -> bool {
        checks.iter().any(|check| match check {
            Check::Bool => self.is_bool(),
            Check::String => self.is_string(),
            Check::Integer => self.is_integer,
            Check::Number => self.is_number(),
            Check::Map => self.is_map(),
            Check::Array => self.is_array(),
            Check::Time => self.is_time(),
            Check::Duration => self.is_duration(),
        })
    }

    pub fn comparable_to(&self, rhs: &Nature) -> bool {
        self.is_unknown()
            || rhs.is_unknown()
            || self.nil
            || rhs.nil
            || self.is_number() && rhs.is_number()
            || self.is_duration() && rhs.is_duration()
            || self.is_time() && rhs.is_time()
            || self.is_array() && rhs.is_array()
            || self.assignable_to(rhs)
    }

    pub fn maybe_compatible(&self, rhs: &Nature, checks: &[Check]) -> bool {
        let lhs_unknown = self.is_unknown();
        let rhs_unknown = rhs.is_unknown();
        lhs_unknown && (rhs_unknown || rhs.is_any_of(checks))
            || rhs_unknown && self.is_any_of(checks)
    }

    /// `[]interface {}` with this nature as the element nature.
    pub fn make_array_of(&self) -> Nature {
        let mut nt = Nature::from_type(Type::any_slice());
        nt.reference = Some(Rc::new(self.clone()));
        nt
    }

    /// A predicate nature: `func(interface {}) out` with `reference` holding
    /// the nature of the body.
    pub fn predicate(body: Nature) -> Nature {
        let outs = if body.is_unknown() {
            vec![Type::Any]
        } else if !body.nil {
            vec![body.typ.clone().unwrap_or(Type::Any)]
        } else {
            Vec::new()
        };
        let mut nt = Nature::from_type(Type::func(vec![Type::Any], outs));
        nt.reference = Some(Rc::new(body));
        nt
    }

    /// `Nature.IsFastMap`
    pub fn is_fast_map(&self) -> bool {
        matches!(&self.typ, Some(Type::Map(key, value)) if **key == Type::Str && **value == Type::Any)
    }

    /// `Nature.Get`
    pub fn get(&self, name: &str) -> Option<Nature> {
        if self.kind == Kind::Map && self.has_type_data {
            return self.fields.as_ref().and_then(|f| f.get(name).cloned());
        }
        self.method_by_name(name)
    }

    /// A nature carrying a function, like the natures the checker builds for
    /// builtins.
    pub fn of_function(func: &'static Function) -> Nature {
        let mut nt = Nature::from_type(func.signature());
        nt.has_type_data = true;
        nt.func = Some(func);
        nt
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn unknown_and_any_are_distinct_but_both_unknown() {
        assert!(Nature::unknown().is_unknown());
        assert!(Nature::from_type(Type::Any).is_unknown());
        assert!(!Nature::from_type(Type::Int).is_unknown());
        assert!(!Nature::of_nil().is_unknown());
    }

    #[test]
    fn nil_is_assignable_to_reference_kinds() {
        let nil = Nature::of_nil();
        assert!(nil.assignable_to(&Nature::from_type(Type::Any)));
        assert!(nil.assignable_to(&Nature::from_type(Type::any_slice())));
        assert!(!nil.assignable_to(&Nature::from_type(Type::Int)));
    }

    #[test]
    fn describe_matches_go_type_names() {
        assert_eq!(Nature::unknown().describe(), "unknown");
        assert_eq!(Nature::from_type(Type::Int).describe(), "int");
        assert_eq!(Nature::of_nil().describe(), "unknown");
    }
}
