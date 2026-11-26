//! `doc_generator.py`: builds the Markdown function manual from the SQF
//! headers of every addon.

use crate::py::{fs, pyregex, text};
use crate::tools::{crash, outln};

/// One function's documentation, as the header describes it.
struct Function {
    description: String,
    params: Vec<String>,
    returns: String,
    example: Option<String>,
    name: String,
}

/// `parse_header`: the docblock fields of a function file.
fn parse_header(content: &str) -> Function {
    let icase = pyregex::Flags { ignore_case: true, ..pyregex::Flags::default() };
    let dotall = pyregex::Flags {
        ignore_case: true,
        dot_all: true,
        ..pyregex::Flags::default()
    };

    let mut description = "No description provided.".to_string();
    if let Ok(re) = pyregex::compile(r"Description:\s*([^\n]*)", icase) {
        if let Some(m) = re.search(content) {
            if let Some(g) = m.group(1) {
                description = g.trim().to_string();
            }
        }
    }

    let param_pattern = pyregex::compile(r"Parameter\(s\)?:\s*([^\n]*)", icase)
        .expect("static pattern");
    let mut found = param_pattern.findall(content);
    if found.is_empty() {
        found = pyregex::compile(r"Arguments:\s*([^\n]*)", icase)
            .expect("static pattern")
            .findall(content);
    }
    let params: Vec<String> = found
        .into_iter()
        .map(|p| p.trim().to_string())
        .filter(|p| !p.is_empty())
        .collect();

    let mut returns = "Nothing".to_string();
    if let Some(m) = pyregex::compile(r"Return:\s*([^\n]*)", icase)
        .expect("static pattern")
        .search(content)
    {
        if let Some(g) = m.group(1) {
            returns = g.trim().to_string();
        }
    }

    let mut example = None;
    if let Some(m) = pyregex::compile(r"Example:\s*\n?\s*(.*?)(?=\n\n|\*/)", dotall)
        .expect("static pattern")
        .search(content)
    {
        if let Some(g) = m.group(1) {
            example = Some(g.trim().to_string());
        }
    }

    Function { description, params, returns, example, name: String::new() }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: doc_generator.py <project_path>");
        return 1;
    }
    generate_docs(&argv[0]);
    0
}

/// Writes `docs/FUNCTION_LIBRARY.md` from the functions it finds.
fn generate_docs(project_path: &str) {
    let root = fs::PyPath::new(project_path);
    outln(&format!("📖 Generating Master API Manual for: {}", root.name()));

    let mut output_md = format!("# 🛠 UKSFTA Function Library: {}\n\n", root.name());
    output_md.push_str("Automatically generated API reference for unit components.\n\n");

    let addons_dir = root.join("addons");
    if !addons_dir.exists() {
        return;
    }

    // Category -> the functions it holds.
    let mut found_functions: Vec<(String, Vec<Function>)> = Vec::new();

    for sqf in addons_dir.rglob("fn_*.sqf") {
        // The component is the first folder below `addons`.
        let relative = sqf
            .relative_to(&addons_dir)
            .unwrap_or_else(|_| fs::PyPath::new(sqf.as_str()));
        let parts = relative.parts();
        let category = text::capitalize(parts.first().map(String::as_str).unwrap_or(""));

        match found_functions.iter_mut().find(|(c, _)| c == &category) {
            Some((_, funcs)) => funcs.push(parse_and_name(&sqf)),
            None => found_functions.push((category, vec![parse_and_name(&sqf)])),
        }
    }

    if found_functions.is_empty() {
        outln("  No functions found.");
        return;
    }

    let mut found_functions = found_functions;
    found_functions.sort_by(|a, b| a.0.cmp(&b.0));
    for (cat, mut funcs) in found_functions {
        output_md.push_str(&format!("## 📦 Component: {cat}\n\n"));
        funcs.sort_by(|a, b| a.name.cmp(&b.name));
        for func in &funcs {
            output_md.push_str(&format!("### `{}`\n", func.name));
            output_md.push_str(&format!("{}\n\n", func.description));

            if !func.params.is_empty() {
                output_md.push_str("**Arguments:**\n");
                for p in &func.params {
                    output_md.push_str(&format!("- {p}\n"));
                }
                output_md.push('\n');
            }

            output_md.push_str(&format!("**Returns:** {}\n\n", func.returns));

            if let Some(example) = &func.example {
                output_md.push_str("**Example:**\n");
                output_md.push_str(&format!("```sqf\n{example}\n```\n\n"));
            }

            output_md.push_str("---\n\n");
        }
    }

    let docs_out = root.join("docs").join("FUNCTION_LIBRARY.md");
    if let Err(e) = fs::makedirs(&fs::dirname(docs_out.as_str())) {
        crash(&e.to_string());
    }
    if let Err(e) = fs::write_text(docs_out.as_str(), &output_md) {
        crash(&e.to_string());
    }
    let shown = docs_out
        .relative_to(&fs::PyPath::new(project_path))
        .unwrap_or_else(|_| fs::PyPath::new(docs_out.as_str()));
    outln(&format!("  ✅ Manual generated: {}", shown.as_str()));
}

/// Reads a function file and names it as the manual does.
fn parse_and_name(sqf: &fs::PyPath) -> Function {
    let content = fs::read_text_ignore(sqf.as_str()).unwrap_or_default();
    let mut data = parse_header(&content);
    data.name = sqf.stem().replace("fn_", "uksf_");
    data
}
