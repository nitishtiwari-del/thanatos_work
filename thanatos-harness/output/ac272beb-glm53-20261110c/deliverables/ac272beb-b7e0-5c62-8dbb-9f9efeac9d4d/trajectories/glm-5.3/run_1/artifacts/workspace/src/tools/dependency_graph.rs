//! `dependency_graph.py`: maps which unit projects depend on which, and
//! reports the circles.

use std::collections::HashSet;

use crate::py::{fs, pyregex};
use crate::tools::{outln, tools_root};

/// One project in the graph.
struct Node {
    deps: HashSet<String>,
}

/// The unit's projects: the `UKSFTA-` folders beside the toolbox that look
/// like HEMTT projects.
fn get_projects() -> Vec<fs::PyPath> {
    let parent = fs::dirname(&tools_root());
    let mut out = Vec::new();
    if let Ok(entries) = fs::PyPath::new(&parent).iterdir() {
        for d in entries {
            if d.is_dir()
                && d.name().starts_with("UKSFTA-")
                && d.join(".hemtt/project.toml").exists()
            {
                out.push(d);
            }
        }
    }
    out
}

/// The patch names of every project and the projects each one needs.
fn analyze_dependencies(projects: &[fs::PyPath]) -> Vec<(String, Node)> {
    let mut graph: Vec<(String, Node)> = Vec::new();
    let mut all_unit_patches: Vec<(String, String)> = Vec::new();

    let flags = pyregex::Flags { multiline: true, dot_all: true, ..pyregex::Flags::default() };
    let patch_re = pyregex::compile(
        r"class\s+CfgPatches\s*\{[^}]*class\s+([a-zA-Z0-9_]+)",
        flags,
    )
    .expect("static pattern");
    let req_re = pyregex::compile(r"requiredAddons\[\]\s*=\s*\{([^}]*)\}", flags)
        .expect("static pattern");

    // 1. Every project's own patches.
    for p in projects {
        let mut project_patches: Vec<String> = Vec::new();
        for config in p.rglob("config.cpp") {
            if config.as_str().contains(".hemttout") {
                continue;
            }
            // The original lets a missing config file stop the run.
            let content = fs::read_text_ignore(config.as_str()).unwrap_or_default();
            for m in patch_re.findall(&content) {
                match all_unit_patches.iter_mut().find(|(name, _)| name == &m) {
                    Some(entry) => entry.1 = p.name(),
                    None => all_unit_patches.push((m.clone(), p.name())),
                }
                project_patches.push(m);
            }
        }
        // The project's own patch names feed the map above; only the
        // dependencies it ends up with are reported.
        let _ = project_patches;
        graph.push((p.name(), Node { deps: HashSet::new() }));
    }

    // 2. Which of those patches each project requires.
    for (i, p) in projects.iter().enumerate() {
        for config in p.rglob("config.cpp") {
            if config.as_str().contains(".hemttout") {
                continue;
            }
            let content = fs::read_text_ignore(config.as_str()).unwrap_or_default();
            if let Some(rm) = req_re.search(&content) {
                let raw = rm.group(1).unwrap_or("");
                for r in raw.split(',') {
                    let name = r.trim().replace('"', "").replace('\'', "");
                    if name.is_empty() {
                        continue;
                    }
                    if let Some((_, target_project)) =
                        all_unit_patches.iter().find(|(patch, _)| patch == &name)
                    {
                        if target_project != &p.name() {
                            graph[i].1.deps.insert(target_project.clone());
                        }
                    }
                }
            }
        }
    }

    graph
}

/// The cycles of the graph, as the original's depth-first search finds them.
fn find_circular_dependencies(graph: &[(String, Node)]) -> Vec<Vec<String>> {
    let mut circular: Vec<Vec<String>> = Vec::new();
    for (start_node, _) in graph {
        let mut visited: HashSet<String> = HashSet::new();
        let mut stack: Vec<(String, Vec<String>)> =
            vec![(start_node.clone(), vec![start_node.clone()])];
        while let Some((node, path)) = stack.pop() {
            let Some((_, current)) = graph.iter().find(|(name, _)| name == &node) else {
                continue;
            };
            for neighbor in &current.deps {
                if neighbor == start_node {
                    let mut full = path.clone();
                    full.push(neighbor.clone());
                    circular.push(full);
                } else if !visited.contains(neighbor) {
                    visited.insert(neighbor.clone());
                    let mut next_path = path.clone();
                    next_path.push(neighbor.clone());
                    stack.push((neighbor.clone(), next_path));
                }
            }
        }
    }
    circular
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    let projects = get_projects();
    let graph = analyze_dependencies(&projects);
    let circular = find_circular_dependencies(&graph);

    let header = "\n🕸️  [Strategic Intelligence] Unit Dependency Map";
    let separator = " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━";
    outln(header);
    outln(separator);

    let mut sorted_graph = graph.iter().collect::<Vec<_>>();
    sorted_graph.sort_by(|a, b| a.0.cmp(&b.0));
    for (proj, data) in &sorted_graph {
        let deps: Vec<&str> = data.deps.iter().map(String::as_str).collect();
        let deps = if deps.is_empty() { "None".to_string() } else { deps.join(", ") };
        outln(&format!(
            "  {} -> {deps}",
            crate::py::pynum::pad(proj.to_string(), 20, true, ' ')
        ));
    }

    if !circular.is_empty() {
        outln("\n  [🚨 CIRCULAR DEPENDENCY ALERT]");
        for path in &circular {
            outln(&format!("    ❌ {}", path.join(" -> ")));
        }
    } else {
        outln("\n  ✅ PASS: No circular dependencies detected.");
    }

    outln(&format!("{separator}\n"));
    0
}
