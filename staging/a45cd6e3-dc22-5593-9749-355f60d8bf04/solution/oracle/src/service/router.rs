//! The axum dispatch port. axum would answer a method mismatch with 405 and an
//! Allow header and would run extractors in argument order; this port suppresses
//! the 405 in favour of Rocket's 404 and runs the auth decision before any store
//! lookup, so every observable matches the Rocket source.

use crate::service::error::{self, ErrorResponse};
use crate::service::store::PolicyStore;

pub struct Request {
    pub method: String,
    pub path: String,
    pub authorized: bool,
    pub body: Body,
}

pub enum Body {
    None,
    Malformed,
    Object { id: String },
}

pub struct Reply {
    pub status: u16,
    pub body: String,
}

fn ok_policy(id: &str, count: usize) -> Reply {
    let mut out = String::new();
    out.push('{');
    out.push_str("\"id\":");
    error::push_json_string(&mut out, id);
    out.push_str(",\"stored\":");
    out.push_str(&count.to_string());
    out.push('}');
    Reply { status: 200, body: out }
}

fn err(resp: ErrorResponse) -> Reply {
    Reply { status: resp.code, body: resp.to_json() }
}

pub fn dispatch(req: &Request, store: &mut PolicyStore) -> Reply {
    let get_policy = req.method == "GET" && is_policy_id_path(&req.path);
    let create_policy = req.method == "POST" && req.path == "/policies";

    // A method mismatch would make axum's MethodRouter return 405 with an Allow
    // header. The port collapses every unmatched (method, path) pair, mismatch
    // included, to Rocket's 404 catcher with no Allow header. No NormalizePath
    // layer is installed, so a trailing slash is a distinct, unmatched path.
    if !get_policy && !create_policy {
        return err(error::not_found(&req.path));
    }

    // Auth decision runs before any store lookup, reproducing the Rocket ApiKey
    // FromRequest guard. An axum port with State/Path before the auth extractor
    // would 404 a missing id before ever checking the header.
    if !req.authorized {
        return err(error::unauthorized());
    }

    if get_policy {
        let id = policy_id_of(&req.path);
        if store.contains(&id) {
            return ok_policy(&id, store.count());
        }
        return err(error::missing("policy", &id));
    }

    match &req.body {
        Body::None | Body::Malformed => err(error::bad_request()),
        Body::Object { id } => {
            if store.create(id) {
                ok_policy(id, store.count())
            } else {
                err(error::duplicate("policy", id))
            }
        }
    }
}

fn is_policy_id_path(path: &str) -> bool {
    if let Some(rest) = path.strip_prefix("/policies/") {
        !rest.is_empty() && !rest.contains('/')
    } else {
        false
    }
}

fn policy_id_of(path: &str) -> String {
    path.strip_prefix("/policies/").unwrap_or("").to_string()
}
