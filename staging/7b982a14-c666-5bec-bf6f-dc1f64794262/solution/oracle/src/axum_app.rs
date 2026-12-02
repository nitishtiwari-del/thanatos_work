// The axum 0.7 with tower handler, extractor and layer stack, ported from the
// actix source. Every non-obvious branch is taken on purpose so both legs agree:
// the 303 redirect rather than the 307 axum default, the 400 form rejection
// rather than the 422 axum default, the ON CONFLICT DO NOTHING replay gate, the
// distinct flash and session stores, the single transaction boundary, and the
// fixed-order Allow header.

use crate::json::Object;
use std::collections::HashMap;

// Routes in fixed registration order, mirrored from the source route table so
// the Allow header of a 405 lists methods in THIS order, not axum router order.
pub const ROUTES: &[(&str, &[&str])] = &[
    ("/health_check", &["GET"]),
    ("/subscriptions", &["POST"]),
    ("/admin/newsletters", &["GET", "POST"]),
    ("/login", &["GET", "POST"]),
];

pub struct Store {
    pub subscriptions: usize,
    pub tokens: usize,
    pub queue: usize,
    pub idempotency: Vec<String>,
    pub flash: usize,
    pub session: usize,
    saved: HashMap<String, Response>,
}

impl Store {
    pub fn new() -> Store {
        Store {
            subscriptions: 0,
            tokens: 0,
            queue: 0,
            idempotency: Vec::new(),
            flash: 0,
            session: 0,
            saved: HashMap::new(),
        }
    }
}

#[derive(Clone)]
pub struct Response {
    pub status: u16,
    pub body: String,
    pub allow: Option<String>,
    pub flash: Option<String>,
    pub location: Option<String>,
}

impl Response {
    fn plain(status: u16, body: &str) -> Response {
        Response { status, body: body.to_string(), allow: None, flash: None, location: None }
    }
}

fn canonical_lookup(path: &str) -> Option<&'static [&'static str]> {
    // The port emits no implicit trailing-slash redirect: /subscriptions/ is a
    // distinct 404, matching actix. Only an exact match hits a route.
    for (route, methods) in ROUTES.iter() {
        if *route == path {
            return Some(methods);
        }
    }
    None
}

// The port constructs a 303 See Other with Location rather than axum's 307
// Redirect::to default.
fn see_other(location: &str) -> Response {
    Response {
        status: 303,
        body: String::new(),
        allow: None,
        flash: None,
        location: Some(location.to_string()),
    }
}

fn subscribe(store: &mut Store, body: &Object) -> Response {
    // The port rejects a missing required field with 400, not the axum Form
    // extractor's 422.
    let name = body.get_str("name");
    let email = body.get_str("email");
    if name.is_none() || email.is_none() {
        return Response::plain(400, "");
    }
    let email = email.unwrap();
    let name = name.unwrap();
    if name.is_empty() || name.len() > 256 {
        return Response::plain(400, "");
    }
    // Stage both writes inside one unit of work; only mutate the store on a
    // successful side effect, so a failed send rolls both back.
    let staged_subs = 1usize;
    let staged_tokens = 1usize;
    let email_ok = match body.get("email_ok") {
        Some(crate::json::Value::Bool(b)) => *b,
        _ => true,
    };
    if !email_ok {
        return Response::plain(500, "");
    }
    store.subscriptions += staged_subs;
    store.tokens += staged_tokens;
    let _ = email;
    Response::plain(200, "")
}

fn publish_newsletter(store: &mut Store, body: &Object) -> Response {
    let key = match body.get_str("idempotency_key") {
        Some(k) if !k.is_empty() && k.len() < 50 => k,
        _ => return Response::plain(400, ""),
    };
    if store.idempotency.contains(&key) {
        // Replay gate: return saved response, enqueue nothing.
        let mut saved = store.saved.get(&key).cloned().unwrap();
        saved.flash = Some("The newsletter issue has been accepted - emails will go out shortly.".to_string());
        return saved;
    }
    store.idempotency.push(key.clone());
    let confirmed = match body.get("confirmed") {
        Some(crate::json::Value::Num(n)) => *n as usize,
        _ => 0,
    };
    store.queue += confirmed;
    let mut response = see_other("/admin/newsletters");
    response.flash = Some("The newsletter issue has been accepted - emails will go out shortly.".to_string());
    store.saved.insert(key, response.clone());
    response
}

fn login(store: &mut Store, body: &Object) -> Response {
    let ok = match body.get("ok") {
        Some(crate::json::Value::Bool(b)) => *b,
        _ => true,
    };
    if !ok {
        // Failed login writes the flash store and redirects 303, keeping the
        // flash store distinct from the session store.
        store.flash += 1;
        let mut response = see_other("/login");
        response.flash = Some("Authentication failed".to_string());
        return response;
    }
    // Successful login writes the session store, not the flash store.
    store.session += 1;
    see_other("/admin/dashboard")
}

pub fn dispatch(store: &mut Store, method: &str, path: &str, body: &Object) -> Response {
    let methods = match canonical_lookup(path) {
        Some(m) => m,
        None => return Response::plain(404, ""),
    };
    if !methods.contains(&method) {
        let allow = methods.join(", ");
        let mut response = Response::plain(405, "");
        response.allow = Some(allow);
        return response;
    }
    match (method, path) {
        ("GET", "/health_check") => Response::plain(200, ""),
        ("POST", "/subscriptions") => subscribe(store, body),
        ("POST", "/admin/newsletters") => publish_newsletter(store, body),
        ("GET", "/admin/newsletters") => Response::plain(200, "newsletters"),
        ("POST", "/login") => login(store, body),
        ("GET", "/login") => Response::plain(200, "login"),
        _ => Response::plain(404, ""),
    }
}
