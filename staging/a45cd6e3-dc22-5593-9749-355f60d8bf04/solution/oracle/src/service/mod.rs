//! axum 0.7 + utoipa service model for the cedar-agent port.
//!
//! The Rocket agent/ tree is gone; this service/ tree is its axum replacement.
//! The router, the error envelope and the store reproduce the Rocket 0.5
//! observables exactly, taking the non-obvious branch at each framework
//! asymmetry so both legs of the measurement agree.

pub mod error;
pub mod router;
pub mod store;
