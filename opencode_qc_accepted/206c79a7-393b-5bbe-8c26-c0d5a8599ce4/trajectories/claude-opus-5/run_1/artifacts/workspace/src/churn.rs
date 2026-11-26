//! Weekly churn limits enforced between two README revisions.

use std::collections::{HashMap, HashSet};

use crate::structure::{casefold, validate_text, Resource};

/// How many entries may change in a single revision.
const MAX_CHANGED: usize = 6;
/// How many entries may be added on balance in a single revision.
const MAX_NET_ADDITIONS: isize = 3;
/// How many entries of the foundational section may change in a single revision.
const MAX_FOUNDATIONAL_CHANGES: usize = 1;
/// The section whose entries count as foundational.
const FOUNDATIONAL_SECTION: &str = "learn";

/// Compare two README revisions and report the churn limits they exceed.
pub fn validate_churn(base_text: &str, current_text: &str) -> Vec<String> {
    let base = validate_text(base_text);
    let current = validate_text(current_text);
    if !base.errors.is_empty() || !current.errors.is_empty() {
        return vec![
            "cannot calculate churn until both README versions are structurally valid".to_string(),
        ];
    }

    let base_entries = resource_map(&base.resources);
    let current_entries = resource_map(&current.resources);
    let mut changed = 0;
    let mut foundational_changes = 0;
    let titles: HashSet<&String> = base_entries.keys().chain(current_entries.keys()).collect();
    for title in titles {
        let before = base_entries.get(title).copied();
        let after = current_entries.get(title).copied();
        if signature(before) == signature(after) {
            continue;
        }
        changed += 1;
        if [before, after]
            .into_iter()
            .flatten()
            .any(|resource| casefold(&resource.section) == FOUNDATIONAL_SECTION)
        {
            foundational_changes += 1;
        }
    }
    let net_additions = current.resources.len() as isize - base.resources.len() as isize;

    let mut errors = Vec::new();
    if changed > MAX_CHANGED {
        errors.push(format!(
            "churn limit exceeded: {changed} resource entries changed (maximum {MAX_CHANGED})"
        ));
    }
    if net_additions > MAX_NET_ADDITIONS {
        errors.push(format!(
            "churn limit exceeded: {net_additions} net entries added (maximum {MAX_NET_ADDITIONS})"
        ));
    }
    if foundational_changes > MAX_FOUNDATIONAL_CHANGES {
        errors.push(format!(
            "churn limit exceeded: {foundational_changes} foundational entries changed \
             (maximum {MAX_FOUNDATIONAL_CHANGES})"
        ));
    }
    errors
}

/// Index the resources by their case-insensitive title.
fn resource_map(resources: &[Resource]) -> HashMap<String, &Resource> {
    resources
        .iter()
        .map(|resource| (casefold(&resource.title), resource))
        .collect()
}

/// The parts of an entry whose change counts as churn.
fn signature(resource: Option<&Resource>) -> Option<(&str, &str, &str, &str)> {
    resource.map(|resource| {
        (
            resource.section.as_str(),
            resource.category.as_str(),
            resource.url.as_str(),
            resource.description.as_str(),
        )
    })
}
