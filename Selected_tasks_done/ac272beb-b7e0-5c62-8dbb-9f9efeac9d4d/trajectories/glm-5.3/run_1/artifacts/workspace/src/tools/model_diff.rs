//! `model_diff.rs` — the port of `model_diff.py`, which compares two P3Ds
//! through the forensic binary's structural report.

use std::collections::BTreeSet;

use crate::py::{fs, proc, pyregex};
use crate::tools::{outln, tools_root};

/// The toolbox's debinarizer, as the original locates it.
fn debinarizer() -> fs::PyPath {
    fs::PyPath::new(&tools_root())
        .join("bin")
        .join("linux-x64")
        .join("debinarizer")
}

/// The metadata one asset's report carries.
struct P3dInfo {
    mass: f64,
    lods: Vec<(String, i64)>,
    textures: BTreeSet<String>,
    selections: BTreeSet<String>,
    proxies: BTreeSet<String>,
}

/// `extract_section`: the items a `[Section]` header lists.
fn extract_section(section_name: &str, blob: &str) -> BTreeSet<String> {
    let header = format!("[{section_name}]");
    let pattern = format!("{}{}", pyregex::escape(&header), r"(.*?)(?=\n\s*\[|$)");
    let re = pyregex::compile(
        &pattern,
        pyregex::Flags { dot_all: true, ..pyregex::Flags::default() },
    )
        .expect("static pattern");
    let mut items = BTreeSet::new();
    if let Some(m) = re.search(blob) {
        if let Some(group) = m.group(1) {
            for line in group.trim().split('\n') {
                let line = line.trim();
                if line.starts_with('-') {
                    items.insert(line[1..].trim().to_string());
                }
            }
        }
    }
    items
}

/// `parse_p3d_info`: the forensic report, or nothing when it cannot be read.
fn parse_p3d_info(p3d_path: &str) -> Option<P3dInfo> {
    if !debinarizer().exists() {
        return None;
    }

    let cmd = vec![debinarizer().as_str().to_string(), p3d_path.to_string(), "-info".to_string()];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    let output = proc::run_capture(&refs, None, Some(15.0), true).ok()?.stdout;

    let mut info = P3dInfo {
        mass: 0.0,
        lods: Vec::new(),
        textures: BTreeSet::new(),
        selections: BTreeSet::new(),
        proxies: BTreeSet::new(),
    };

    // The mass, in the report's own units.
    let mass_re = pyregex::compile(r"Mass:\s+([\d\.]+)", pyregex::Flags::default())
        .expect("static pattern");
    if let Some(m) = mass_re.search(&output) {
        if let Some(g) = m.group(1) {
            info.mass = g.parse().unwrap_or(0.0);
        }
    }

    // The LODs, in the order the report lists them.
    let lod_re = pyregex::compile(r"-\s+([\d\.E\+\-]+):\s+(\d+)\s+pts", pyregex::Flags::default())
        .expect("static pattern");
    for m in lod_re.find_iter(&output) {
        if let (Some(res), Some(pts)) = (m.group(1), m.group(2)) {
            let pts: i64 = pts.parse().unwrap_or(0);
            if let Some(slot) = info.lods.iter_mut().find(|(k, _)| k == res) {
                slot.1 = pts;
            } else {
                info.lods.push((res.to_string(), pts));
            }
        }
    }

    info.textures = extract_section("VFS Links", &output);
    info.selections = extract_section("Named Selections", &output);
    info.proxies = extract_section("Proxies", &output);

    Some(info)
}

/// `compare_assets`: the two reports, side by side.
fn compare_assets(path_a: &str, path_b: &str) {
    let info_a = parse_p3d_info(path_a);
    let info_b = parse_p3d_info(path_b);

    let (Some(info_a), Some(info_b)) = (info_a, info_b) else {
        outln("❌ Error: Failed to parse one or both assets.");
        return;
    };

    outln(&format!(
        "\n🔍 [Asset Comparison] {} vs {}",
        fs::basename(path_a),
        fs::basename(path_b)
    ));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    // 1. The mass, with the change between them.
    let diff_mass = info_b.mass - info_a.mass;
    let status = if diff_mass.abs() > 0.01 { "CHANGED" } else { "IDENTICAL" };
    outln(&format!(
        "  Mass: {} -> {} ({status})",
        crate::py::pynum::format_fixed(info_a.mass, 2),
        crate::py::pynum::format_fixed(info_b.mass, 2)
    ));

    // 2. The LODs, in resolution order.
    let mut all_res: Vec<String> = Vec::new();
    for (k, _) in info_a.lods.iter().chain(info_b.lods.iter()) {
        if !all_res.contains(k) {
            all_res.push(k.clone());
        }
    }
    let res_to_float = |r: &str| r.parse::<f64>().unwrap_or(0.0);
    all_res.sort_by(|a, b| {
        res_to_float(a)
            .partial_cmp(&res_to_float(b))
            .unwrap_or(std::cmp::Ordering::Equal)
    });

    outln("\n  [LOD Integrity]");
    for res in &all_res {
        let v_a = info_a.lods.iter().find(|(k, _)| k == res).map(|(_, v)| *v).unwrap_or(0);
        let v_b = info_b.lods.iter().find(|(k, _)| k == res).map(|(_, v)| *v).unwrap_or(0);
        let marker = if v_a == 0 {
            "➕"
        } else if v_b == 0 {
            "➖"
        } else if v_a != v_b {
            "⚡"
        } else {
            " "
        };
        outln(&format!(
            "    {marker} LOD {} | Vertices: {} -> {}",
            crate::py::pynum::pad(res.clone(), 10, true, ' '),
            crate::py::pynum::pad(v_a.to_string(), 6, false, ' '),
            crate::py::pynum::pad(v_b.to_string(), 6, true, ' ')
        ));
    }

    // 3. The structural comparison, in name order.
    let print_structural_diff = |label: &str, set_a: &BTreeSet<String>, set_b: &BTreeSet<String>| {
        let added: Vec<&String> = set_b.difference(set_a).collect();
        let removed: Vec<&String> = set_a.difference(set_b).collect();
        outln(&format!("\n  [{label}]"));
        if added.is_empty() && removed.is_empty() {
            outln("    ✅ Identical");
            return;
        }
        for r in removed {
            outln(&format!("    ➖ {r}"));
        }
        for a in added {
            outln(&format!("    ➕ {a}"));
        }
    };
    print_structural_diff("VFS Links", &info_a.textures, &info_b.textures);
    print_structural_diff("Named Selections", &info_a.selections, &info_b.selections);
    print_structural_diff("Proxies", &info_a.proxies, &info_b.proxies);
    outln("\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.len() < 2 {
        outln("Usage: model_diff.py <file_a.p3d> <file_b.p3d>");
        return 1;
    }
    compare_assets(&argv[0], &argv[1]);
    0
}
