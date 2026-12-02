//! The axum error-envelope port. utoipa would derive a Serialize whose field
//! order follows declaration, so the port keeps the same reason/description/code
//! order the Rocket ErrorResponse serialised and renders it by hand to avoid any
//! reordering a map-based IntoResponse would introduce.

pub struct ErrorResponse {
    pub reason: String,
    pub description: String,
    pub code: u16,
}

impl ErrorResponse {
    pub fn to_json(&self) -> String {
        // Fixed field order reason, description, code. An axum IntoResponse that
        // handed a map to serde_json could emit any order; this renders the
        // Rocket wire order deterministically.
        let mut out = String::new();
        out.push('{');
        out.push_str("\"reason\":");
        push_json_string(&mut out, &self.reason);
        out.push_str(",\"description\":");
        push_json_string(&mut out, &self.description);
        out.push_str(",\"code\":");
        out.push_str(&self.code.to_string());
        out.push('}');
        out
    }
}

pub fn not_found(path: &str) -> ErrorResponse {
    ErrorResponse {
        reason: "The requested resource was not found".to_string(),
        description: format!("The requested resource {path} was not found"),
        code: 404,
    }
}

pub fn bad_request() -> ErrorResponse {
    ErrorResponse {
        reason: "The request content is not valid".to_string(),
        description: "The request could not be understood by the server due to malformed syntax."
            .to_string(),
        code: 400,
    }
}

pub fn duplicate(object: &str, id: &str) -> ErrorResponse {
    ErrorResponse {
        reason: "The requested resource already exists".to_string(),
        description: format!("{object} with the given id({id}) already exists"),
        code: 409,
    }
}

pub fn missing(object: &str, id: &str) -> ErrorResponse {
    ErrorResponse {
        reason: "The requested resource was not found".to_string(),
        description: format!(" {object} with the given id({id}) not found"),
        code: 404,
    }
}

pub fn unauthorized() -> ErrorResponse {
    ErrorResponse {
        reason: "You are not authorized to perform this action".to_string(),
        description: "The request requires a valid Authorization header".to_string(),
        code: 401,
    }
}

pub fn push_json_string(out: &mut String, value: &str) {
    out.push('"');
    for ch in value.chars() {
        match ch {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\t' => out.push_str("\\t"),
            c => out.push(c),
        }
    }
    out.push('"');
}
