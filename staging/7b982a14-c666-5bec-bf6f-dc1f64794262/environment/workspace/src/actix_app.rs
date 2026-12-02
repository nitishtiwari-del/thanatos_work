// The actix-web handler, extractor and middleware layer, re-created faithfully
// and offline. Every behaviour here is the observable contract of the newsletter
// API's framework surface, not an implementation detail: the status contract,
// the redirect kind, the transaction rollback scope, the idempotency replay
// semantics, and the flash-versus-session store destination.

use crate::json::Object;
use std::collections::HashMap;

// Routes in fixed registration order. The Allow header of a 405 lists the
// permitted methods in THIS order, which actix-web preserves from the route
// table rather than from any hash iteration.
pub const ROUTES: &[(&str, &[&str])] = &[
    ("/health_check", &["GET"]),
    ("/subscriptions", &["POST"]),
    ("/admin/newsletters", &["GET", "POST"]),
    ("/login", &["GET", "POST"]),
];

// One store write recorded as an observable effect. The destination names which
// backend actually received the write: the subscriptions table, the tokens
// table, the delivery queue, the idempotency table, the signed-cookie flash
// store, or the session store.
pub struct Effect {
    pub store: String,
    pub count: usize,
}

// The persisted state across the whole invocation. Each named counter is one
// backend destination, kept separate so a write that lands in the wrong store is
// observable rather than hidden behind a single total.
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
    // The flash message this response queued, if any, which the next render
    // consumes exactly once from the signed-cookie store.
    pub flash: Option<String>,
    pub location: Option<String>,
}

impl Response {
    fn plain(status: u16, body: &str) -> Response {
        Response { status, body: body.to_string(), allow: None, flash: None, location: None }
    }
}

fn canonical_lookup(path: &str) -> Option<&'static [&'static str]> {
    // actix-web does NOT redirect a trailing slash, so /subscriptions/ does not
    // resolve to /subscriptions. Only an exact match hits a route.
    for (route, methods) in ROUTES.iter() {
        if *route == path {
            return Some(methods);
        }
    }
    None
}

// see_other reproduces actix-web's HttpResponse::SeeOther: status 303 with a
// Location header. The axum default for Redirect::to is 307, which this must
// never emit.
fn see_other(location: &str) -> Response {
    Response {
        status: 303,
        body: String::new(),
        allow: None,
        flash: None,
        location: Some(location.to_string()),
    }
}

// subscribe opens one transaction, writes the subscriptions row and the
// subscription_tokens row, then sends the confirmation email, and only commits
// if every step succeeded. The email send is driven by the request field
// "email_ok": false forces the send to fail, so the ? short-circuits before
// commit and BOTH writes roll back. A port that commits before the side effect
// lands the subscriber row in the wrong boundary.
fn subscribe(store: &mut Store, body: &Object) -> Response {
    // web::Form rejects a body missing a required field with 400 Bad Request.
    let name = body.get_str("name");
    let email = body.get_str("email");
    if name.is_none() || email.is_none() {
        return Response::plain(400, "");
    }
    let email = email.unwrap();
    // Domain validation: an empty or over-long name is a ValidationError, which
    // actix maps to 400 via ResponseError, not a 422.
    let name = name.unwrap();
    if name.is_empty() || name.len() > 256 {
        return Response::plain(400, "");
    }
    // Begin the transaction. Stage both writes, then attempt the side effect.
    let staged_subs = 1usize;
    let staged_tokens = 1usize;
    let email_ok = match body.get("email_ok") {
        Some(crate::json::Value::Bool(b)) => *b,
        _ => true,
    };
    if !email_ok {
        // Send failed: the handler returns Err before commit, so the transaction
        // rolls back and neither staged write persists.
        return Response::plain(500, "");
    }
    store.subscriptions += staged_subs;
    store.tokens += staged_tokens;
    let _ = email;
    Response::plain(200, "")
}

// publish_newsletter runs try_processing: an idempotency key already seen means
// the saved response is returned and NO new delivery tasks are enqueued. A fresh
// key inserts one issue, enqueues the delivery tasks for every confirmed
// subscriber, saves the response, and redirects 303.
fn publish_newsletter(store: &mut Store, body: &Object) -> Response {
    let key = match body.get_str("idempotency_key") {
        Some(k) if !k.is_empty() && k.len() < 50 => k,
        _ => return Response::plain(400, ""),
    };
    if store.idempotency.contains(&key) {
        // Replay: return the saved response and enqueue nothing.
        let mut saved = store.saved.get(&key).cloned().unwrap();
        saved.flash = Some("The newsletter issue has been accepted - emails will go out shortly.".to_string());
        return saved;
    }
    // Fresh key: record it, insert the issue, enqueue one task per confirmed
    // subscriber. The confirmed count is carried on the request as "confirmed".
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

// login writes user_id into the SESSION store and renews the session; a flash is
// NOT used here, so the effect destination is the session store, never the flash
// store.
fn login(store: &mut Store, body: &Object) -> Response {
    let ok = match body.get("ok") {
        Some(crate::json::Value::Bool(b)) => *b,
        _ => true,
    };
    if !ok {
        // A failed login queues a flash error and redirects 303 to /login.
        store.flash += 1;
        let mut response = see_other("/login");
        response.flash = Some("Authentication failed".to_string());
        return response;
    }
    // Successful login: write user_id into the session store, redirect 303.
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
