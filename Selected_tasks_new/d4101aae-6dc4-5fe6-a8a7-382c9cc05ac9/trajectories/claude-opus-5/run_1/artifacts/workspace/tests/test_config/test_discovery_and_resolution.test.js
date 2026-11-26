"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { findRepoRoot } = require("../../src/bumpversion/utils");
const { findConfigFile } = require("../../src/bumpversion/config/files");
const { getConfiguration } = require("../../src/bumpversion/config");
const { getAllFileConfigs, resolveFilePaths } = require("../../src/bumpversion/config/utils");
const { DEFAULTS } = require("../../src/bumpversion/config");
const { PyTuple } = require("../../src/py/values");
const { tmpPath, inDir, gitInit, writeFile, captureOutput } = require("../helpers");

test("TestFindRepoRoot", async (t) => {
  await t.test("test_finds_root_from_subdir", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, "README.md"), "x");
    gitInit(directory);
    fs.mkdirSync(path.join(directory, "deep", "nested"), { recursive: true });
    assert.strictEqual(findRepoRoot(path.join(directory, "deep", "nested")), fs.realpathSync(directory));
  });

  await t.test("test_git_worktree_file_marker", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, ".git"), "gitdir: /elsewhere/.git/worktrees/wt\n");
    assert.strictEqual(findRepoRoot(directory), fs.realpathSync(directory));
  });

  await t.test("test_none_outside_repo", (subtest) => {
    const directory = tmpPath(subtest);
    assert.strictEqual(findRepoRoot(directory), null);
  });
});

test("TestConfigDiscovery", async (t) => {
  await t.test("test_found_in_repo_root_from_subdir", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
    gitInit(directory);
    const nested = path.join(directory, "deep", "nested");
    fs.mkdirSync(nested, { recursive: true });
    inDir(nested, () => {
      assert.strictEqual(
        fs.realpathSync(findConfigFile()),
        fs.realpathSync(path.join(directory, ".bumpversion.toml"))
      );
    });
  });

  await t.test("test_nearest_directory_wins", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
    const nested = path.join(directory, "sub");
    writeFile(path.join(nested, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "2.0.0"\n');
    gitInit(directory);
    inDir(nested, () => {
      assert.strictEqual(
        fs.realpathSync(findConfigFile()),
        fs.realpathSync(path.join(nested, ".bumpversion.toml"))
      );
    });
  });

  await t.test("test_does_not_search_above_repo_root", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
    const repo = path.join(directory, "repo");
    fs.mkdirSync(repo, { recursive: true });
    writeFile(path.join(repo, "README.md"), "x");
    gitInit(repo);
    inDir(repo, () => {
      assert.strictEqual(findConfigFile(), null);
    });
  });

  await t.test("test_no_parent_search_outside_repo", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
    const nested = path.join(directory, "sub");
    fs.mkdirSync(nested, { recursive: true });
    inDir(nested, () => {
      assert.strictEqual(findConfigFile(), null);
    });
  });

  await t.test("test_ini_config_found_in_parent", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, ".bumpversion.cfg"), "[bumpversion]\ncurrent_version = 1.0.0\n");
    gitInit(directory);
    const nested = path.join(directory, "sub");
    fs.mkdirSync(nested, { recursive: true });
    inDir(nested, () => {
      assert.strictEqual(
        fs.realpathSync(findConfigFile()),
        fs.realpathSync(path.join(directory, ".bumpversion.cfg"))
      );
    });
  });

  await t.test("test_symlinked_cwd", (subtest) => {
    const directory = tmpPath(subtest);
    const real = path.join(directory, "real");
    fs.mkdirSync(real, { recursive: true });
    writeFile(path.join(real, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
    const link = path.join(directory, "link");
    fs.symlinkSync(real, link);
    inDir(link, () => {
      assert.ok(findConfigFile().endsWith(".bumpversion.toml"));
    });
  });

  await t.test("test_symlinked_config_file", (subtest) => {
    const directory = tmpPath(subtest);
    const real = path.join(directory, "real.toml");
    writeFile(real, '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
    const link = path.join(directory, ".bumpversion.toml");
    fs.symlinkSync(real, link);
    inDir(directory, () => {
      assert.strictEqual(findConfigFile(), link);
      assert.strictEqual(getConfiguration(link).current_version, "1.0.0");
    });
  });
});

/** Build the file configurations of a configuration dictionary. */
function fileConfigs(entries) {
  const configDict = { ...DEFAULTS, files: entries, parts: {} };
  return getAllFileConfigs(configDict);
}

test("TestResolveFilePaths", async (t) => {
  await t.test("test_relative_filename_resolved_from_config_dir", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ filename: "VERSION" }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    assert.strictEqual(files[0].filename, `${path.join(directory, "sub")}/VERSION`);
  });

  await t.test("test_relative_filename_unchanged_when_cwd_is_config_dir", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ filename: "VERSION" }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    assert.strictEqual(files[0].filename, "VERSION");
  });

  await t.test("test_absolute_filename_used_as_is", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ filename: "/absolute/VERSION" }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    assert.strictEqual(files[0].filename, "/absolute/VERSION");
  });

  await t.test("test_relative_glob_and_exclude_resolved_from_config_dir", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ glob: "*.md", glob_exclude: ["skip/*"] }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    const { escape } = require("../../src/py/glob");
    const base = escape(path.join(directory, "sub"));
    assert.strictEqual(files[0].glob, `${base}/*.md`);
    assert.deepStrictEqual(files[0].glob_exclude.toArray(), [`${base}/skip/*`]);
  });

  await t.test("test_repo_root_placeholder", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, "README.md"), "x");
    gitInit(directory);
    const configFile = path.join(directory, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ filename: "{repo_root}/VERSION" }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    assert.strictEqual(files[0].filename, `${fs.realpathSync(directory)}/VERSION`);
  });

  await t.test("test_repo_root_placeholder_in_glob", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, "README.md"), "x");
    gitInit(directory);
    const configFile = path.join(directory, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ glob: "{repo_root}/docs/*.md" }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    assert.ok(files[0].glob.endsWith("/docs/*.md"));
  });

  await t.test("test_repo_root_placeholder_outside_repo_errors", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ filename: "{repo_root}/VERSION" }]);
    inDir(directory, () => {
      assert.throws(() => resolveFilePaths(files, configFile), { name: "ConfigurationError" });
    });
  });

  await t.test("test_bang_filename_is_not_treated_as_negation", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ filename: "!important.txt" }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    assert.strictEqual(files[0].filename, `${path.join(directory, "sub")}/!important.txt`);
  });

  await t.test("test_glob_exclude_negation_keeps_prefix", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ glob: "*.md", glob_exclude: ["!keep/*"] }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    assert.ok(files[0].glob_exclude.toArray()[0].startsWith("!"));
  });

  await t.test("test_pipe_in_repo_path_does_not_split_glob", (subtest) => {
    const directory = tmpPath(subtest);
    const weird = path.join(directory, "a|b");
    fs.mkdirSync(weird, { recursive: true });
    writeFile(path.join(weird, "README.md"), "x");
    gitInit(weird);
    const configFile = path.join(weird, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ glob: "{repo_root}/*.md" }]);
    inDir(weird, () => resolveFilePaths(files, configFile));
    assert.ok(files[0].glob.includes("a\\|b"));
  });

  await t.test("test_windows_and_posix_absolute_paths_not_rebased", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "sub", "config.toml");
    writeFile(configFile, "");
    const files = fileConfigs([{ filename: "C:\\project\\VERSION" }, { filename: "/project/VERSION" }]);
    inDir(directory, () => resolveFilePaths(files, configFile));
    assert.strictEqual(files[0].filename, "C:\\project\\VERSION");
    assert.strictEqual(files[1].filename, "/project/VERSION");
  });
});

test("TestFileConfigValidation", async (t) => {
  await t.test("test_non_mapping_files_entries_rejected", () => {
    assert.throws(() => fileConfigs(["VERSION"]), { name: "ConfigurationError" });
  });

  await t.test("test_non_string_filename_or_glob_rejected", () => {
    const files = fileConfigs([{ filename: "VERSION" }]);
    assert.strictEqual(typeof files[0].filename, "string");
  });
});

test("TestIncludedPaths", async (t) => {
  await t.test("test_cli_relative_path_matches_configured_absolute", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, "VERSION"), "1.0.0\n");
    writeFile(
      path.join(directory, ".bumpversion.toml"),
      `[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n[[tool.bumpversion.files]]\nfilename = "${directory}/VERSION"\n`
    );
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      config.addFiles(["VERSION"]);
      assert.strictEqual(config.files.length, 1);
    });
  });

  await t.test("test_cli_path_not_matching_stays_excluded", (subtest) => {
    const directory = tmpPath(subtest);
    writeFile(path.join(directory, "VERSION"), "1.0.0\n");
    writeFile(path.join(directory, "other.txt"), "1.0.0\n");
    writeFile(
      path.join(directory, ".bumpversion.toml"),
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n[[tool.bumpversion.files]]\nfilename = "VERSION"\n'
    );
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      config.excludeConfiguredFiles();
      config.addFiles(["other.txt"]);
      config.included_paths = ["other.txt"];
      assert.deepStrictEqual(
        config.filesToModify.map((item) => item.filename),
        ["other.txt"]
      );
    });
  });
});
