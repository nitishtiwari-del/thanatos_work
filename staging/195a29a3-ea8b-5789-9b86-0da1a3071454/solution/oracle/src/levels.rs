//! pino's level taxonomy. The numeric values are the observable contract of
//! the serialized record: a record's `level` field is the number this table
//! assigns, never the name and never a positional index.

/// Return the pino numeric level for a name, or `None` for an unknown name.
pub fn level_value(name: &str) -> Option<i64> {
    match name {
        "trace" => Some(10),
        "debug" => Some(20),
        "info" => Some(30),
        "warn" => Some(40),
        "error" => Some(50),
        "fatal" => Some(60),
        _ => None,
    }
}
