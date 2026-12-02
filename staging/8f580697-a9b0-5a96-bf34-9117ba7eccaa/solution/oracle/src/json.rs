// A minimal JSON line decoder, standard library only. It decodes exactly the
// shape the directive record needs: a flat object whose values are strings,
// numbers, booleans, or null. Anything that is not a top-level object, or that
// is not valid JSON, is reported so the caller can reproduce the source's
// malformed/exit contract. Reproducing serde is not the goal; reproducing the
// source's observable behaviour on the probe inputs is.

#[derive(Clone)]
pub enum Value {
    Str(String),
    Num(f64),
    Bool(bool),
    Null,
}

pub struct Object {
    pub keys: Vec<String>,
    pub vals: Vec<Value>,
}

impl Object {
    pub fn get(&self, key: &str) -> Option<&Value> {
        self.keys.iter().position(|k| k == key).map(|i| &self.vals[i])
    }
    pub fn contains(&self, key: &str) -> bool {
        self.keys.iter().any(|k| k == key)
    }
}

// Returns Ok(Some(object)) for a top-level object, Ok(None) for valid JSON that
// is not an object (a list, a bare scalar), and Err for invalid JSON. This
// three-way split is exactly what the source's "not valid json" versus "record
// is not an object" branches need.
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
    if is_object {
        match node {
            Node::Object(obj) => Ok(Some(obj)),
            _ => Ok(None),
        }
    } else {
        Ok(None)
    }
}

enum Node {
    Object(Object),
    Other,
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

    // Parse any value, returning Node::Object only for a top-level object; this
    // is used for the outer dispatch where only object-ness matters.
    fn parse_value(&mut self) -> Result<Node, ()> {
        self.skip_ws();
        match self.peek() {
            Some('{') => self.parse_object_node(),
            Some('[') => {
                self.parse_array()?;
                Ok(Node::Other)
            }
            Some('"') => {
                self.parse_string()?;
                Ok(Node::Other)
            }
            Some('t') | Some('f') => {
                self.parse_bool()?;
                Ok(Node::Other)
            }
            Some('n') => {
                self.parse_null()?;
                Ok(Node::Other)
            }
            Some(c) if c == '-' || c.is_ascii_digit() => {
                self.parse_number()?;
                Ok(Node::Other)
            }
            _ => Err(()),
        }
    }

    // A value parser used inside objects that returns the decoded scalar when it
    // is a string/number/bool/null, which the object builder needs.
    fn parse_member_value(&mut self) -> Result<Value, ()> {
        self.skip_ws();
        match self.peek() {
            Some('"') => Ok(Value::Str(self.parse_string()?)),
            Some('t') | Some('f') => Ok(Value::Bool(self.parse_bool()?)),
            Some('n') => {
                self.parse_null()?;
                Ok(Value::Null)
            }
            Some('{') => {
                self.parse_object_node()?;
                Ok(Value::Null)
            }
            Some('[') => {
                self.parse_array()?;
                Ok(Value::Null)
            }
            Some(c) if c == '-' || c.is_ascii_digit() => Ok(Value::Num(self.parse_number()?)),
            _ => Err(()),
        }
    }

    fn parse_object_node(&mut self) -> Result<Node, ()> {
        self.i += 1; // consume '{'
        let mut keys: Vec<String> = Vec::new();
        let mut vals: Vec<Value> = Vec::new();
        self.skip_ws();
        if self.peek() == Some('}') {
            self.i += 1;
            return Ok(Node::Object(Object { keys, vals }));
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
            let val = self.parse_member_value()?;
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
        Ok(Node::Object(Object { keys, vals }))
    }

    fn parse_array(&mut self) -> Result<(), ()> {
        self.i += 1; // consume '['
        self.skip_ws();
        if self.peek() == Some(']') {
            self.i += 1;
            return Ok(());
        }
        loop {
            self.parse_value()?;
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
        Ok(())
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
                        Some('b') => out.push('\u{0008}'),
                        Some('f') => out.push('\u{000C}'),
                        Some('u') => {
                            let mut code: u32 = 0;
                            for _ in 0..4 {
                                self.i += 1;
                                let d = self.peek().ok_or(())?;
                                code = code * 16 + d.to_digit(16).ok_or(())?;
                            }
                            out.push(char::from_u32(code).unwrap_or('\u{FFFD}'));
                        }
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
