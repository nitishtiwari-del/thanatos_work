//! Rocket 0.5 + rocket_okapi agent model for cedar-agent.
//!
//! This module reproduces the observable request surface of permitio/cedar-agent
//! at base commit e78572fdc44e without a live socket: a replay log of HTTP
//! requests is dispatched against an in-memory policy store and each response is
//! rendered exactly as the Rocket 0.5 stack renders it. The behaviours encoded
//! here are the ones an axum 0.7 + utoipa port does not reproduce for free.

pub mod error;
pub mod router;
pub mod store;
