//! The Rocket 0.5 dispatch model.
//!
//! Only two routes are declared, matching cedar-agent's policy surface used by
//! the replay: GET /policies/<id> (ApiKey guard, then lookup) and POST /policies
//! (ApiKey guard, then create). Everything else routes to a catcher. The method
//! mismatch, the guard ordering, the trailing-slash rule and the body-parse
//! failure are the framework behaviours an axum port must reproduce on purpose.

use crate::agent::error::{self, ErrorResponse};
use crate::agent::store::PolicyStore;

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

/// One rendered HTTP response: a status and a JSON body.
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

/// Dispatch one request exactly as the Rocket 0.5 stack does.
pub fn dispatch(req: &Request, store: &mut PolicyStore) -> Reply {
    // Rocket matches routes by (method, path). A trailing slash is part of the
    // path, so /policies and /policies/ are distinct and only the declared
    // forms match. An unmatched (method, path) pair, including a method
    // mismatch, forwards to the 404 catcher with NO Allow header.
    let get_policy = req.method == "GET" && is_policy_id_path(&req.path);
    let create_policy = req.method == "POST" && req.path == "/policies";

    if !get_policy && !create_policy {
        return err(error::not_found(&req.path));
    }

    // The ApiKey guard runs BEFORE the handler body, so a wrong/absent header
    // is 401 even when the handler would have 404'd on a missing id.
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

    // POST /policies. The body parse failure is answered by the 400 catcher,
    // not by a per-handler error.
    match &req.body {
        Body::None | Body::Malformed => err(error::bad_request()),
        Body::Object { id } => {
            // A duplicate id lands no write and returns 409; the store count
            // does not move. A new id lands the write and returns 200.
            if store.create(id) {
                ok_policy(id, store.count())
            } else {
                err(error::duplicate("policy", id))
            }
        }
    }
}

fn is_policy_id_path(path: &str) -> bool {
    // GET /policies/<id> with a single non-empty segment after the prefix and
    // no trailing slash. /policies/ (empty id) does not match, nor does a
    // deeper path.
    if let Some(rest) = path.strip_prefix("/policies/") {
        !rest.is_empty() && !rest.contains('/')
    } else {
        false
    }
}

fn policy_id_of(path: &str) -> String {
    path.strip_prefix("/policies/").unwrap_or("").to_string()
}
