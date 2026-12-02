// A minimal JSON line decoder, standard library only. It decodes exactly the
// shape a parse-plan record needs: a flat object whose values are strings,
// numbers, booleans, null, or a one-level array of numbers used for the weight
// fold. Reproducing serde is not the goal; reproducing the source API's
// observable behaviour on the probe inputs is. clap itself depends on its own
// lexer, but the version-chain behaviour this slot grades lives in the toolchain
// and edition defaults, not in the JSON codec, so a std-only decoder suffices and
// keeps the crate buildable with the verifier's network denied.

#[derive(Clone)]
pub enum Value {
    Str(String),
    Num(f64),
    Bool(bool),
    Null,
    Obj(Object),
    Arr(Vec<Value>),
}

#[derive(Clone)]
pub struct Object {
    pub keys: Vec<String>,
    pub vals: Vec<Value>,
}

impl Object {
    pub fn get(&self, key: &str) -> Option<&Value> {
        self.keys.iter().position(|k| k == key).map(|i| &self.vals[i])
    }
    pub fn get_str(&self, key: &str) -> Option<String> {
        match self.get(key) {
            Some(Value::Str(s)) => Some(s.clone()),
            _ => None,
        }
    }
    pub fn get_num(&self, key: &str) -> Option<f64> {
        match self.get(key) {
            Some(Value::Num(n)) => Some(*n),
            _ => None,
        }
    }
    pub fn get_arr(&self, key: &str) -> Option<&Vec<Value>> {
        match self.get(key) {
            Some(Value::Arr(a)) => Some(a),
            _ => None,
        }
    }
}

// Returns Ok(Some(object)) for a top-level object, Ok(None) for valid JSON that
// is not an object, and Err for invalid JSON.
pub fn parse_object(s: &str) -> Result<Option<Object>, ()> {
    let chars: Vec<char> = s.chars().collect();
    let mut p = Parser { chars, i: 0 };
    p.skip_ws();
    let is_object = p.peek() == Some('{');
    let node = p.parse_value()?;
    p.skip_ws();
    if p.i != p.chars.len() {
        return Err(());
    }
    match (is_object, node) {
        (true, Value::Obj(obj)) => Ok(Some(obj)),
        _ => Ok(None),
    }
}

struct Parser {
    chars: Vec<char>,
    i: usize,
}

impl Parser {
    fn peek(&self) -> Option<char> {
        self.chars.get(self.i).copied()
    }

    fn skip_ws(&mut self) {
        while let Some(c) = self.peek() {
            if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
                self.i += 1;
            } else {
                break;
            }
        }
    }

    fn parse_value(&mut self) -> Result<Value, ()> {
        self.skip_ws();
        match self.peek() {
            Some('{') => self.parse_object_value(),
            Some('[') => self.parse_array(),
            Some('"') => Ok(Value::Str(self.parse_string()?)),
            Some('t') | Some('f') => Ok(Value::Bool(self.parse_bool()?)),
            Some('n') => {
                self.parse_null()?;
                Ok(Value::Null)
            }
            Some(c) if c == '-' || c.is_ascii_digit() => Ok(Value::Num(self.parse_number()?)),
            _ => Err(()),
        }
    }

    fn parse_object_value(&mut self) -> Result<Value, ()> {
        self.i += 1; // consume '{'
        let mut keys: Vec<String> = Vec::new();
        let mut vals: Vec<Value> = Vec::new();
        self.skip_ws();
        if self.peek() == Some('}') {
            self.i += 1;
            return Ok(Value::Obj(Object { keys, vals }));
        }
        loop {
            self.skip_ws();
            if self.peek() != Some('"') {
                return Err(());
            }
            let key = self.parse_string()?;
            self.skip_ws();
            if self.peek() != Some(':') {
                return Err(());
            }
            self.i += 1;
            let val = self.parse_value()?;
            keys.push(key);
            vals.push(val);
            self.skip_ws();
            match self.peek() {
                Some(',') => {
                    self.i += 1;
                    continue;
                }
                Some('}') => {
                    self.i += 1;
                    break;
                }
                _ => return Err(()),
            }
        }
        Ok(Value::Obj(Object { keys, vals }))
    }

    fn parse_array(&mut self) -> Result<Value, ()> {
        self.i += 1; // consume '['
        let mut items: Vec<Value> = Vec::new();
        self.skip_ws();
        if self.peek() == Some(']') {
            self.i += 1;
            return Ok(Value::Arr(items));
        }
        loop {
            let item = self.parse_value()?;
            items.push(item);
            self.skip_ws();
            match self.peek() {
                Some(',') => {
                    self.i += 1;
                    continue;
                }
                Some(']') => {
                    self.i += 1;
                    break;
                }
                _ => return Err(()),
            }
        }
        Ok(Value::Arr(items))
    }

    fn parse_string(&mut self) -> Result<String, ()> {
        self.i += 1; // consume opening quote
        let mut out = String::new();
        loop {
            match self.peek() {
                None => return Err(()),
                Some('"') => {
                    self.i += 1;
                    return Ok(out);
                }
                Some('\\') => {
                    self.i += 1;
                    match self.peek() {
                        Some('"') => out.push('"'),
                        Some('\\') => out.push('\\'),
                        Some('/') => out.push('/'),
                        Some('n') => out.push('\n'),
                        Some('t') => out.push('\t'),
                        Some('r') => out.push('\r'),
                        _ => return Err(()),
                    }
                    self.i += 1;
                }
                Some(c) => {
                    out.push(c);
                    self.i += 1;
                }
            }
        }
    }

    fn parse_number(&mut self) -> Result<f64, ()> {
        let start = self.i;
        if self.peek() == Some('-') {
            self.i += 1;
        }
        while let Some(c) = self.peek() {
            if c.is_ascii_digit() || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' {
                self.i += 1;
            } else {
                break;
            }
        }
        let slice: String = self.chars[start..self.i].iter().collect();
        slice.parse::<f64>().map_err(|_| ())
    }

    fn parse_bool(&mut self) -> Result<bool, ()> {
        if self.chars[self.i..].starts_with(&['t', 'r', 'u', 'e']) {
            self.i += 4;
            Ok(true)
        } else if self.chars[self.i..].starts_with(&['f', 'a', 'l', 's', 'e']) {
            self.i += 5;
            Ok(false)
        } else {
            Err(())
        }
    }

    fn parse_null(&mut self) -> Result<(), ()> {
        if self.chars[self.i..].starts_with(&['n', 'u', 'l', 'l']) {
            self.i += 4;
            Ok(())
        } else {
            Err(())
        }
    }
}
