//! The ErrorResponse envelope and the Rocket catcher titles.

/// The error body Rocket serialises. The field order here IS the wire order:
/// serde_json walks a struct in declaration order, so reason precedes
/// description precedes code on the wire. A port that keys the body from a map
/// or reorders the fields changes the bytes.
pub struct ErrorResponse {
    pub reason: String,
    pub description: String,
    pub code: u16,
}

impl ErrorResponse {
    /// Serialise in struct-declaration order with compact separators, the shape
    /// rocket::serde::json emits.
    pub fn to_json(&self) -> String {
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

/// Rocket catcher for an unmatched route or method mismatch. The title string
/// is the fixed catcher text; the description interpolates the request path.
pub fn not_found(path: &str) -> ErrorResponse {
    ErrorResponse {
        reason: "The requested resource was not found".to_string(),
        description: format!("The requested resource {path} was not found"),
        code: 404,
    }
}

/// Rocket 400 catcher for a malformed or empty request body.
pub fn bad_request() -> ErrorResponse {
    ErrorResponse {
        reason: "The request content is not valid".to_string(),
        description: "The request could not be understood by the server due to malformed syntax."
            .to_string(),
        code: 400,
    }
}

/// AgentError::Duplicate rendered through the shared Responder: 409 with the
/// Conflict title and the formatted thiserror message as the description.
pub fn duplicate(object: &str, id: &str) -> ErrorResponse {
    ErrorResponse {
        reason: "The requested resource already exists".to_string(),
        description: format!("{object} with the given id({id}) already exists"),
        code: 409,
    }
}

/// AgentError::NotFound rendered through the shared Responder: 404 with the
/// NotFound title and the formatted thiserror message as the description.
pub fn missing(object: &str, id: &str) -> ErrorResponse {
    ErrorResponse {
        reason: "The requested resource was not found".to_string(),
        description: format!(" {object} with the given id({id}) not found"),
        code: 404,
    }
}

/// The ApiKey guard rejection: 401 with the Unauthorized title.
pub fn unauthorized() -> ErrorResponse {
    ErrorResponse {
        reason: "You are not authorized to perform this action".to_string(),
        description: "The request requires a valid Authorization header".to_string(),
        code: 401,
    }
}

/// Minimal JSON string escaper covering the characters these bodies use.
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
