//! Validate the structure and links in the curated README.

mod churn;
mod http;
mod links;
mod structure;
mod url;

pub use churn::validate_churn;
pub use links::{
    check_link, check_links, classify_exception, classify_status, LinkError, Severity, USER_AGENT,
};
pub use structure::{validate_text, Resource, Validation};
pub use url::{normalize_url, ValueError};
