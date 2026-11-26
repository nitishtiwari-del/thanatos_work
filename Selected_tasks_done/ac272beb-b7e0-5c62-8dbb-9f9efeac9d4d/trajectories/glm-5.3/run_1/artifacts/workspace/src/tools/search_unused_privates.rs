//! `search_unused_privates.py`: reports the `private` variables a file declares
//! but never uses.

use crate::py::arg::{Outcome, Parser};
use crate::py::{fs, pyregex};
use crate::tools::{crash, out, outln};

/// The tokens of every private declaration of the file, sorted and unique.
fn get_private_declare(content: &str) -> Vec<String> {
    let mut priv_declared: Vec<String> = Vec::new();
    let flags = pyregex::Flags::default();

    let priv_line = pyregex::compile("private.*", flags).expect("static pattern");
    let mut priv_srch_declared = priv_line.findall(content);
    priv_srch_declared.sort();
    priv_srch_declared.dedup();
    let priv_dec_str = priv_srch_declared.concat();

    let token = pyregex::compile(r#"(?<![_a-zA-Z0-9])(_[a-zA-Z]*?)[ ,\}\]\)";]"#, flags)
        .expect("static pattern");
    let mut priv_split = token.findall_g1(&priv_dec_str);
    priv_split.sort();
    priv_split.dedup();
    priv_declared.extend(priv_split);

    let decl_line = pyregex::compile(
        r"params \[.*\]|PARAMS_[0-9].*|EXPLODE_[0-9]_PVT.*|DEFAULT_PARAM.*|KEY_PARAM.*|IGNORE_PRIVATE_WARNING.*",
        flags,
    )
    .expect("static pattern");
    let mut priv_srch_declared = decl_line.findall(content);
    priv_srch_declared.sort();
    priv_srch_declared.dedup();
    let priv_dec_str = priv_srch_declared.concat();

    let mut priv_split = token.findall_g1(&priv_dec_str);
    priv_split.sort();
    priv_split.dedup();
    priv_declared.extend(priv_split);

    priv_declared
}

/// Reports one file's unused privates, returning how many were found.
fn check_privates(filepath: &str) -> usize {
    let content = fs::read_text(filepath).unwrap_or_else(|e| crash(&e.to_string()));

    let flags = pyregex::Flags::default();
    let token = pyregex::compile(r#"(?<![_a-zA-Z0-9])(_[a-zA-Z]*?)[ ,\}\]\)";]"#, flags)
        .expect("static pattern");
    let priv_use = token.findall_g1(&content);

    let mut priv_declared = get_private_declare(&content);

    // The engine's own variables are exempt.
    for name in ["_this", "_x", "_forEachIndex", "_forEachIndex", "_forEachindex"] {
        if let Some(pos) = priv_declared.iter().position(|v| v == name) {
            priv_declared.remove(pos);
        }
    }
    let mut priv_use = priv_use;
    for name in ["_this", "_x", "_forEachIndex", "_forEachIndex", "_forEachindex"] {
        if let Some(pos) = priv_use.iter().position(|v| v == name) {
            priv_use.remove(pos);
        }
    }

    let mut unused: Vec<String> = Vec::new();
    for s in &priv_declared {
        if priv_use.iter().filter(|u| *u == s).count() == 1 {
            let lowered: Vec<String> = unused.iter().map(|u| u.to_lowercase()).collect();
            if !lowered.contains(&s.to_lowercase()) {
                unused.push(s.clone());
            }
        }
    }

    if unused.is_empty() {
        return 0;
    }
    out(&format!("{filepath}\n"));

    let mut private_output = String::from("private[");
    let mut first = true;
    for bad_priv in &unused {
        if first {
            first = false;
            private_output.push('"');
            private_output.push_str(bad_priv);
        } else {
            private_output.push_str("\", \"");
            private_output.push_str(bad_priv);
        }
    }
    private_output.push_str("\"];");
    out(&format!("{private_output}\n"));

    let mut bad_count_file = 0usize;
    for bad_priv in &unused {
        out(&format!("\t{bad_priv}\n"));
        bad_count_file += 1;
    }
    bad_count_file
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    outln("#########################");
    outln("# Search your Privates  #");
    outln("#   (~ ACE 33664af)     #");
    outln("#########################");

    let mut parser = Parser::new("search_unused_privates.py", None, true);
    parser.add_option(
        &["-m", "--module"],
        None,
        None,
        Some("only search specified module addon folder"),
        false,
    );
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };
    let module = args.str("module").unwrap_or(".").to_string();

    let root = format!("../addons/{}", module);
    let mut sqf_list = Vec::new();
    for item in fs::walk(&root) {
        for filename in fs::fnmatch_filter(&item.files, "*.sqf") {
            sqf_list.push(fs::join(&item.root, &filename));
        }
    }

    let mut bad_count = 0usize;
    for filename in &sqf_list {
        bad_count += check_privates(filename);
    }

    outln(&format!("Bad Count {bad_count}"));
    0
}
