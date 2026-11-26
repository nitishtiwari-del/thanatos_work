//! `mod_classifier.py`: weighs a Workshop mod's description to decide
//! whether it belongs on the server, the client, or both.

use crate::py::arg::{Outcome, Parser};
use crate::py::{json, pynum, pyregex};
use crate::tools::{outln};

/// The patterns that mark a client-side-only requirement.
const CLIENT_PATTERNS: &[(&str, i64)] = &[
    (r"client[- ]?side (only|mod)", 100),
    (r"not (required|needed) on (the )?server", 80),
    (r"optional (for|on) (the )?server", 70),
    (r"visuals? only", 60),
    (r"sounds? only", 50),
    (r"interface|hud|ui only", 60),
    (r"local(ly)? only", 40),
    (r"no server[- ]?side (needed|req)", 80),
    (r"work(s)? without the mod on the server", 90),
    (r"no key(s)? included", 30),
    (r"not signed", 20),
];

/// The patterns that mark a requirement on both sides.
const BOTH_PATTERNS: &[(&str, i64)] = &[
    (r"(required|needed|must be) on (both|all|server and client)", 100),
    (r"(must|needs to|required to) be installed on (the )?server and (all )?clients?", 150),
    (r"required on both", 100),
    (r"both server and client", 100),
    (r"sync(hroniz(e|ation))? (is )?required", 80),
    (r"place(able)? in (the )?editor", 50),
    (r"server (needs|requires) (the )?mod", 70),
    (r"signature(s)? (included|required)", 40),
    (r"server (key|bikey)", 40),
    (r"mod (is|must be) signed", 30),
    (r"v\d+\.\d+\.\d+", 10),
];

/// The patterns that mark a server-side-only requirement.
const SERVER_PATTERNS: &[(&str, i64)] = &[
    (r"server[- ]?side (only|mod)", 100),
    (r"not (required|needed) (by|on) clients?", 80),
    (r"clients? (do not|don't) need", 80),
    (r"dedicated server only", 90),
    (r"admin tool|logging", 40),
    (r"server[- ]?side script", 70),
];

/// The tags whose presence marks content, and their weight.
const CONTENT_TAGS: &[(&str, i64)] = &[
    ("weapon", 80),
    ("vehicle", 80),
    ("terrain", 90),
    ("map", 90),
    ("unit", 80),
    ("gear", 70),
    ("uniform", 70),
    ("object", 60),
    ("building", 60),
    ("equipment", 80),
];

/// `fetch_workshop_page`: the mod's Workshop page, fetched with the same
/// request the original sends.
fn fetch_workshop_page(published_id: &str) -> Option<String> {
    let url = format!("https://steamcommunity.com/sharedfiles/filedetails/?id={published_id}");
    let headers = "User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36";
    // Without an HTTP client of its own, the request goes out through `curl`,
    // as the port allows, with the original's timeout.
    let output = crate::py::proc::run_capture(
        &["curl", "-s", "--max-time", "10", "-H", headers, &url],
        None,
        None,
        true,
    );
    match output {
        Ok(o) if o.status == 0 => Some(o.stdout),
        _ => None,
    }
}

/// `classify_mod`: the verdict on one mod, which 
/// also builds on.
pub fn classify_mod(published_id: &str) -> Option<json::Value> {
    let html_content = fetch_workshop_page(published_id)?;

    // The title, whose absence leaves the plain id.
    let title_re = pyregex::compile(
        r#"<div class="workshopItemTitle">(.*?)</div>"#,
        pyregex::Flags::default(),
    )
    .expect("static pattern");
    let title = match title_re.search(&html_content) {
        Some(m) => m
            .group(1)
            .map(str::to_string)
            .unwrap_or_default()
            .trim()
            .to_string(),
        None => format!("Mod {published_id}"),
    };

    // The description, flattened to text and split into sentences.
    let description = match pyregex::compile(
        r#"<div class="workshopItemDescription" id="highlightContent">(.*?)</div>"#,
        pyregex::Flags { dot_all: true, ..pyregex::Flags::default() },
    )
    .expect("static pattern")
    .search(&html_content)
    {
        Some(m) => m.group(1).map(str::to_string).unwrap_or_default().trim().to_string(),
        None => String::new(),
    };
    let tag_re = pyregex::compile(r"<.*?>", pyregex::Flags::default()).expect("static pattern");
    let clean_desc = tag_re.sub(" ", &description, None);
    let space_re = pyregex::compile(r"\s+", pyregex::Flags::default()).expect("static pattern");
    let clean_desc = space_re.sub(" ", &clean_desc, None);
    let sentence_re = pyregex::compile(r"[.!?]", pyregex::Flags::default())
        .expect("static pattern");
    let desc_sentences: Vec<String> = sentence_re
        .split(&clean_desc)
        .into_iter()
        .filter(|s| s.trim().chars().count() > 5)
        .map(|s| s.trim().to_string())
        .collect();

    // The required tags the page carries.
    let tags_re =
        pyregex::compile(r#"requiredtags%5B%5D=(.*?)["']"#, pyregex::Flags::default())
            .expect("static pattern");
    let mut tags: Vec<String> = tags_re
        .find_iter(&html_content)
        .into_iter()
        .map(|m| m.group(1).map(|g| unquote(g)).unwrap_or_default())
        .collect();
    tags.sort();
    tags.dedup();

    // The scores, accumulated per requirement type.
    let mut scores: Vec<(&str, i64)> = vec![("Client", 0), ("Server", 0), ("Both", 0)];
    let mut evidence: Vec<json::Value> = Vec::new();

    // The order the original checks them in decides the evidence order.
    let groups: [(&str, &[(&str, i64)]); 3] = [
        ("Client", CLIENT_PATTERNS),
        ("Server", SERVER_PATTERNS),
        ("Both", BOTH_PATTERNS),
    ];
    for (label, patterns) in groups {
        for (pattern, weight) in patterns {
            let re = pyregex::compile(
                pattern,
                pyregex::Flags { ignore_case: true, ..pyregex::Flags::default() },
            ).ok()?;
            for m in re.find_iter(&clean_desc) {
                let slot = scores.iter_mut().find(|(l, _)| l == &label).expect("label present");
                slot.1 += *weight;
                // The snippet widens to the sentence it sits in.
                let mut snippet = m.group0().to_string();
                for sentence in &desc_sentences {
                    if sentence.to_lowercase().contains(&snippet.to_lowercase()) {
                        snippet = sentence.clone();
                        break;
                    }
                }
                evidence.push(json::Value::obj(vec![
                    ("type", json::Value::s(label)),
                    ("text", json::Value::s(snippet.trim())),
                    ("weight", json::Value::i(*weight)),
                    ("pattern", json::Value::s(pattern)),
                ]));
            }
        }
    }

    // The tags add their own weight to "Both".
    for tag in &tags {
        let tag_lower = tag.to_lowercase();
        for (c_tag, weight) in CONTENT_TAGS {
            if tag_lower.contains(c_tag) {
                let slot = scores.iter_mut().find(|(l, _)| l == &"Both").expect("label present");
                slot.1 += *weight;
                evidence.push(json::Value::obj(vec![
                    ("type", json::Value::s("Both")),
                    ("text", json::Value::s(&format!("Mod Tag Match: '{tag}'"))),
                    ("weight", json::Value::i(*weight)),
                ]));
            }
        }
    }

    let total: i64 = scores.iter().map(|(_, v)| *v).sum();
    let mut summary: Vec<json::Value> = Vec::new();
    for label in ["Client", "Both", "Server"] {
        let val = scores
            .iter()
            .find(|(l, _)| l == &label)
            .map(|(_, v)| *v)
            .unwrap_or(0);
        // `round(x, 1)`: the percentage with one decimal.
        let pct = if total > 0 {
            crate::py::pynum::round_f(val as f64 / total as f64 * 100.0, 1)
        } else {
            0.0
        };
        summary.push(json::Value::obj(vec![
            ("label", json::Value::s(label)),
            ("score", json::Value::i(val)),
            ("pct", json::Value::Float(pct)),
        ]));
    }

    // The verdict, by percentage.
    let mut sorted = summary.clone();
    sorted.sort_by(|a, b| {
        b.get("pct")
            .and_then(|v| v.as_f64())
            .unwrap_or(0.0)
            .partial_cmp(&a.get("pct").and_then(|v| v.as_f64()).unwrap_or(0.0))
            .unwrap_or(std::cmp::Ordering::Equal)
    });
    let top = if total > 0 {
        sorted[0].clone()
    } else {
        json::Value::obj(vec![
            ("label", json::Value::s("Indecisive")),
            ("pct", json::Value::Float(0.0)),
        ])
    };

    // The evidence, by weight.
    evidence.sort_by(|a, b| {
        b.get("weight")
            .and_then(|v| v.as_i64())
            .unwrap_or(0)
            .cmp(&a.get("weight").and_then(|v| v.as_i64()).unwrap_or(0))
    });

    Some(json::Value::obj(vec![
        ("id", json::Value::s(published_id)),
        ("title", json::Value::s(&title)),
        ("result", json::Value::s(top.get("label").and_then(|v| v.as_str()).unwrap_or(""))),
        ("confidence", top.get("pct").cloned().unwrap_or(json::Value::Float(0.0))),
        ("evidence", json::Value::arr(evidence)),
        ("tags", json::Value::arr(tags.iter().map(|t| json::Value::s(t)).collect())),
        ("scores", json::Value::arr(summary)),
    ]))
}

/// `urllib.parse.unquote`: percent-decoding, plus the `+` the original leaves.
fn unquote(s: &str) -> String {
    let bytes = s.as_bytes();
    let mut out: Vec<u8> = Vec::new();
    let mut i = 0usize;
    while i < bytes.len() {
        if bytes[i] == b'%' && i + 2 < bytes.len() {
            let hex = &s[i + 1..i + 3];
            if let Ok(v) = u8::from_str_radix(hex, 16) {
                out.push(v);
                i += 3;
                continue;
            }
        }
        out.push(bytes[i]);
        i += 1;
    }
    String::from_utf8_lossy(&out).into_owned()
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("mod_classifier.py", Some("UKSFTA Advanced Mod Classifier"), true);
parser.add_positional(
        "url_or_id",
        crate::py::arg::Nargs::One,
        None,
        None,
        Some("Steam Workshop URL or ID"),
    );
    parser.add_store_true(&["--json"], Some("Output result as JSON"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let url_or_id = args.str("url_or_id").unwrap_or("").to_string();
    let mid_re = pyregex::compile(r"(?:id=)?(\d{8,})", pyregex::Flags::default())
        .expect("static pattern");
    let Some(mid) = mid_re.search(&url_or_id).and_then(|m| m.group(1).map(str::to_string)) else {
        outln("Error: Invalid Workshop ID/URL.");
        return 1;
    };

    let Some(data) = classify_mod(&mid) else {
        outln(&format!("Failed to fetch mod {mid}"));
        return 1;
    };

    if args.flag("json") {
        outln(&json::dumps_indent(&data, 2));
        return 0;
    }

    let result = data.get("result").and_then(|v| v.as_str()).unwrap_or("");
    let confidence = data.get("confidence").cloned().unwrap_or(json::Value::Float(0.0));
    outln(&format!(
        "Verdict: {result} ({}%)",
        pynum::repr_float(confidence.as_f64().unwrap_or(0.0))
    ));
    if let Some(evidence) = data.get("evidence").and_then(|v| v.as_array()) {
        for e in evidence {
            let kind = e.get("type").and_then(|v| v.as_str()).unwrap_or("");
            let t = e.get("text").and_then(|v| v.as_str()).unwrap_or("");
            outln(&format!(" - [{kind}] {t}"));
        }
    }
    0
}
