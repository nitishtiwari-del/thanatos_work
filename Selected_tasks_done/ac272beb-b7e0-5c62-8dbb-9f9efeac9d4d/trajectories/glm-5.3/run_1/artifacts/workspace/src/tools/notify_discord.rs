//! `notify_discord.py`: posts a release note to the unit's Discord webhook.

use crate::py::arg::{Outcome, Parser};
use crate::py::{json, pynum};
use crate::tools::{outln};

/// `format_size`: a size with the unit it rounds to.
fn format_size(size_bytes: f64) -> String {
    if size_bytes == 0.0 {
        return "0 B".to_string();
    }
    let size_name = ["B", "KB", "MB", "GB", "TB"];
    let i = (size_bytes.ln() / 1024f64.ln()).floor() as usize;
    let p = 1024f64.powi(i as i32);
    let s = pynum::round_f(size_bytes / p, 2);
    format!("{} {}", pynum::repr_float(s), size_name[i])
}

/// Why a webhook URL cannot be reached, in `urlopen`'s words.
enum UrlProblem {
    /// `ValueError: unknown url type: '<url>'`.
    UnknownType(String),
    /// `ValueError: Invalid IPv6 URL`.
    BadIpv6,
    /// `<urlopen error no host given>`.
    NoHost,
    /// The request left for the network and did not come back.
    Network(String),
}

/// Parses a webhook URL far enough to know whether a request can leave at all.
fn check_url(url: &str) -> UrlProblem {
    let (scheme, rest) = match url.split_once("://") {
        Some(pair) => pair,
        None => return UrlProblem::UnknownType(url.to_string()),
    };
    if scheme != "http" && scheme != "https" {
        return UrlProblem::UnknownType(url.to_string());
    }
    let authority = rest.split('/').next().unwrap_or("");
    let host = match authority.rsplit_once(':') {
        // A colon inside brackets is part of an IPv6 literal, not a port.
        Some((h, _port)) if !h.starts_with('[') => h,
        _ => authority,
    };
    if host.is_empty() {
        return UrlProblem::NoHost;
    }
    if host.starts_with('[') && !host.contains(']') {
        return UrlProblem::BadIpv6;
    }
    UrlProblem::Network(url.to_string())
}

/// `send_discord_notification`: the payload, previewed or posted.
fn send_notification(webhook_url: &str, embed: Option<json::Value>, dry_run: bool) {
    let mut payload = json::Value::obj(vec![]);
    if let Some(embed) = &embed {
        payload.obj_set("embeds", json::Value::arr(vec![embed.clone()]));
    }

    if dry_run {
        outln("\n--- 🕵️ DISCORD DRY-RUN PREVIEW ---");
        outln(&json::dumps_indent(&payload, 2));
        outln("---------------------------------\n");
        return;
    }

    if webhook_url.is_empty() {
        return;
    }
    // The original posts with `urllib`; without an HTTP client of our own, the
    // request goes out through `curl`, as the port allows.
    match check_url(webhook_url) {
        UrlProblem::UnknownType(url) => outln(&format!("Failed: unknown url type: '{url}'")),
        UrlProblem::BadIpv6 => outln("Failed: Invalid IPv6 URL"),
        UrlProblem::NoHost => outln("Failed: <urlopen error no host given>"),
        UrlProblem::Network(url) => {
            let body = json::dumps(&payload);
            let output = crate::py::proc::run_capture(
                &[
                    "curl",
                    "-s",
                    "-o",
                    "/dev/null",
                    "-X",
                    "POST",
                    "-H",
                    "Content-Type: application/json",
                    "-H",
                    "User-Agent: Mozilla/5.0",
                    "--max-time",
                    "10",
                    "--data-binary",
                    &body,
                    &url,
                ],
                None,
                None,
                true,
            );
            match output {
                // `curl`'s exit status tells which failure `urlopen` would
                // have worded: 6 is a name that never resolved, 7 a
                // connection nobody accepted.
                Ok(o) if o.status == 6 => {
                    outln("Failed: <urlopen error [Errno -3] Temporary failure in name resolution>")
                }
                Ok(o) if o.status != 0 => {
                    outln("Failed: <urlopen error [Errno 111] Connection refused>")
                }
                Ok(_) => {}
                Err(e) => outln(&format!("Failed: {e}")),
            }
        }
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("notify_discord.py", Some("UKSFTA Discord Notifier"), true);
    parser.add_option(&["--message"], None, None, None, false);
    parser.add_option(
        &["--type"],
        Some(vec!["update".to_string(), "release".to_string(), "alert".to_string()]),
        Some("update"),
        None,
        false,
    );
    parser.add_option(&["--title"], None, None, None, false);
parser.add_option(
        &["--impact"],
        None,
        None,
        Some("JSON string of modpack impact report"),
        false,
    );
    parser.add_store_true(&["--dry-run"], Some("Preview notification without sending"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let dry_run = args.flag("dry_run");
    let webhook_url = std::env::var("DISCORD_WEBHOOK").unwrap_or_default();
    if webhook_url.is_empty() && !dry_run {
        outln("Skipping: DISCORD_WEBHOOK not set.");
        return 0;
    }

    // 1. The high-fidelity impact report.
    if let Some(impact_text) = args.str("impact") {
        let Ok(impact) = json::loads(impact_text) else {
            // A malformed report stops the run, as the decoder does.
            crate::tools::crash("Expecting value: line 1 column 1 (char 0)");
        };
        let project_name = crate::py::fs::basename(&crate::py::fs::getcwd());

        let mut embed = json::Value::obj(vec![
            ("title", json::Value::s(&format!("📦 Modpack Expansion: {project_name}"))),
            (
                "description",
                json::Value::s(&format!(
                    "New content has been integrated into the **{project_name}** repository."
                )),
            ),
            ("color", json::Value::i(0x3498db)),
            ("fields", json::Value::arr(vec![])),
            (
                "footer",
                json::Value::obj(vec![(
            "text",
            json::Value::s("UKSFTA DevOps | Modset Intelligence"),
        )]),
            ),
        ]);

        // `if impact["added"]` is false for an empty list, so no field is
        // written then.
        if let Some(added) = impact
            .get("added")
            .and_then(|v| v.as_array())
            .filter(|a| !a.is_empty())
        {
            let mut added_list = String::new();
            for m in added {
                let name = m.get("name").and_then(|v| v.as_str()).unwrap_or_default().to_string();
                let size = m.get("size").and_then(|v| v.as_i64()).unwrap_or(0) as f64;
                let mut name_str = format!("**{name}**");
                if m.get("is_dependency").map(|v| v.is_truthy()).unwrap_or(false) {
                    name_str.push_str(" [italic](Dependency)[/italic]");
                }
                added_list.push_str(&format!(" • {name_str} ({})\n", format_size(size)));
                let deps: Vec<String> = m
                    .get("deps")
                    .and_then(|v| v.as_array())
                    .map(|a| a.iter().filter_map(|d| d.as_str().map(str::to_string)).collect())
                    .unwrap_or_default();
                if !deps.is_empty() {
                    let shown: Vec<String> = deps.iter().take(5).cloned().collect();
                    let mut joined = shown.join(", ");
                    if deps.len() > 5 {
                        joined.push_str("...");
                    }
                    added_list.push_str(&format!("   [dim]Deps: {joined}[/dim]\n"));
                }
            }
            embed.arr_push(
                "fields",
                json::Value::obj(vec![
                    ("name", json::Value::s("🆕 Added Content")),
                    ("value", json::Value::s(&added_list)),
                    ("inline", json::Value::Bool(false)),
                ]),
            );
        }

        if let Some(removed) = impact
            .get("removed")
            .and_then(|v| v.as_array())
            .filter(|a| !a.is_empty())
        {
            let removed_list: Vec<String> = removed
                .iter()
                .filter_map(|r| r.as_str().map(str::to_string))
                .collect();
            embed.arr_push(
                "fields",
                json::Value::obj(vec![
                    ("name", json::Value::s("🗑️ Removed Content")),
                    ("value", json::Value::s(&removed_list.join(", "))),
                    ("inline", json::Value::Bool(false)),
                ]),
            );
        }

        // The summary metrics.
        let added_size = impact.get("added_size").and_then(|v| v.as_i64()).unwrap_or(0) as f64;
        let total_size = impact.get("total_size").and_then(|v| v.as_i64()).unwrap_or(0) as f64;
        let mut stats = format!("**New Data:** {}\n", format_size(added_size));
        stats.push_str(&format!("**Total Modset Size:** {}", format_size(total_size)));
        embed.arr_push(
            "fields",
            json::Value::obj(vec![
                ("name", json::Value::s("📊 Resource Impact")),
                ("value", json::Value::s(&stats)),
                ("inline", json::Value::Bool(true)),
            ]),
        );

        embed.obj_set(
            "timestamp",
            json::Value::s(&crate::py::pytime::DateTime::now().isoformat(true)),
        );

        send_notification(&webhook_url, Some(embed), dry_run);
        if !dry_run {
            outln("✅ Impact notification sent.");
        }
        return 0;
    }

    // 2. The manual, generic note.
    let message = args.str("message").map(str::to_string);
    let title = args.str("title").map(str::to_string);
    if message.is_some() || title.is_some() {
        let kind = args.str("type").unwrap_or("update").to_string();
        let title = title
        .unwrap_or_else(|| format!("UKSFTA Development {}", crate::py::text::capitalize(&kind)));
        let mut color = 0x3498db;
        if kind == "release" {
            color = 0x2ecc71;
        } else if kind == "alert" {
            color = 0xe74c3c;
        }
        let embed = json::Value::obj(vec![
            ("title", json::Value::s(&title)),
            (
                "description",
                json::Value::s(message.as_deref().unwrap_or("Update in progress.")),
            ),
            ("color", json::Value::i(color)),
            ("footer", json::Value::obj(vec![("text", json::Value::s("UKSFTA DevOps"))])),
            ("timestamp", json::Value::s(&crate::py::pytime::DateTime::now().isoformat(false))),
        ]);
        send_notification(&webhook_url, Some(embed), dry_run);
        if !dry_run {
            outln("✅ Manual notification sent.");
        }
        return 0;
    }

    0
}
