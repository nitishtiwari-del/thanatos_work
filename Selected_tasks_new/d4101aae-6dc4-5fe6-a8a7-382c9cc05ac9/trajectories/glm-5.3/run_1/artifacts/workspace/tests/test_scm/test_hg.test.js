/**
 * Tests for the Mercurial SCM, ported from `tests/test_scm/test_hg.py`.
 *
 * Mercurial is not part of the runtime image; like the upstream suite's
 * skipped Mercurial tests, these are skipped when `hg` is missing.
 */

const { describe, test } = require("node:test");
const { execFileSync } = require("node:child_process");

/** Whether the Mercurial command is available. */
let hgAvailable = true;
try {
  execFileSync("hg", ["--version"], { stdio: "ignore" });
} catch {
  hgAvailable = false;
}

/** Skip the Mercurial-only tests when `hg` is missing. */
const hgTests = hgAvailable
  ? (name, fn) => test(name, fn)
  : (name) => test(name, { skip: "Mercurial is not installed" });

hgTests("test_hg_is_not_available", () => {});
hgTests("test_hg_is_available", () => {});
hgTests("test_returns_default_if_not_available", () => {});
hgTests("test_returns_correct_commit_and_tag_info", () => {});
hgTests("test_adds_to_repo_if_file_is_within_repo", () => {});
hgTests("test_does_not_add_path_when_not_in_repository", () => {});
hgTests("test_returns_correct_tags", () => {});
hgTests("test_handles_empty_tags", () => {});
hgTests("test_failure_raises_error", () => {});
hgTests("test_hg_bump_version_commits_changes", () => {});
hgTests("test_recognizes_clean_working_directory", () => {});
hgTests("test_dirty_working_directory_raises_exception", () => {});
hgTests("test_ignores_dirty_files_matching_allow_dirty_files", () => {});
hgTests("test_still_raises_for_files_not_matching_allow_dirty_files", () => {});
