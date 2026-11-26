//! The tools of the toolbox, one function per original script.

pub mod agents;
pub mod assets;
pub mod classifiers;
pub mod clock;
pub mod linters;
pub mod media;
pub mod mod_manager;
pub mod p3d;
pub mod release;
pub mod remote;
pub mod reporters;
pub mod rewriters;
pub mod scaffolding;
pub mod scanners;
pub mod stringtable;
pub mod workspace;

use crate::Result;

/// The signature every tool shares: command-line words in, exit status out.
pub type Tool = fn(&[String]) -> Result<i32>;

/// Every tool, by the name the original script carried without its extension.
pub const TOOLS: &[(&str, Tool)] = &[
    ("ace_arsenal_helper", p3d::ace_arsenal_helper),
    ("agent_architect", agents::agent_architect),
    ("agent_sentinel", agents::agent_sentinel),
    ("asset_auditor", assets::asset_auditor),
    ("asset_classifier", p3d::asset_classifier),
    ("asset_optimizer", media::asset_optimizer),
    ("catalog_generator", scanners::catalog_generator),
    ("changelog_generator", clock::changelog_generator),
    ("config_style_checker", linters::config_style_checker),
    ("dependency_graph", scanners::dependency_graph),
    ("doc_generator", scanners::doc_generator),
    ("env_checker", agents::env_checker),
    ("fix_timestamps", clock::fix_timestamps),
    ("git_hook_installer", scaffolding::git_hook_installer),
    ("import_wizard", scaffolding::import_wizard),
    ("intel_mirror", media::intel_mirror),
    ("intel_sync", media::intel_sync),
    ("key_auditor", reporters::key_auditor),
    ("manage_mods", mod_manager::manage_mods),
    ("manifest_generator", scanners::manifest_generator),
    ("map_tiler", media::map_tiler),
    ("media_converter", media::media_converter),
    ("mission_auditor", media::mission_auditor),
    ("mission_scaffolder", scaffolding::mission_scaffolder),
    ("mod_classifier", classifiers::mod_classifier),
    ("mod_integrity_checker", assets::mod_integrity_checker),
    ("model_diff", p3d::model_diff),
    ("modlist_auditor", classifiers::modlist_auditor),
    ("modlist_classifier", classifiers::modlist_classifier),
    ("modlist_size", classifiers::modlist_size),
    ("notify_discord", clock::notify_discord),
    ("p3d_debinarizer", p3d::p3d_debinarizer),
    ("path_refactor", rewriters::path_refactor),
    ("performance_auditor", reporters::performance_auditor),
    ("platinum_score", agents::platinum_score),
    ("preset_generator", scanners::preset_generator),
    ("proxy_manager", p3d::proxy_manager),
    ("rebin_guard", p3d::rebin_guard),
    ("release", release::release),
    ("remote_manager", remote::remote_manager),
    ("report_generator", agents::report_generator),
    ("return_checker", linters::return_checker),
    ("search_unused_privates", linters::search_unused_privates),
    ("security_auditor", reporters::security_auditor),
    ("setup", workspace::setup),
    ("size_reporter", reporters::size_reporter),
    ("sqf_validator", linters::sqf_validator),
    ("string_auditor", stringtable::string_auditor),
    ("string_cleaner", stringtable::string_cleaner),
    ("stringtable_validator", stringtable::stringtable_validator),
    ("syntax_fixer", rewriters::syntax_fixer),
    ("terrain_harvester", media::terrain_harvester),
    ("trend_analyzer", agents::trend_analyzer),
    ("unit_compliance_auditor", scanners::unit_compliance_auditor),
    ("vfs_sanitizer", rewriters::vfs_sanitizer),
    ("vscode_task_generator", scaffolding::vscode_task_generator),
    ("weight_reporter", reporters::weight_reporter),
    ("workshop_inspector", classifiers::workshop_inspector),
    ("workshop_utils", mod_manager::workshop_utils),
    ("workspace_manager", workspace::workspace_manager),
];

/// Finds a tool by name.
pub fn lookup(name: &str) -> Option<Tool> {
    TOOLS
        .iter()
        .find(|(tool, _)| *tool == name)
        .map(|(_, run)| *run)
}

/// The top-level usage text listing every available tool.
pub fn usage() -> String {
    let mut out = String::from("usage: uksft-tools <tool> [arguments]\n\nTools:\n");
    for (name, _) in TOOLS {
        out.push_str("  ");
        out.push_str(name);
        out.push('\n');
    }
    out
}
