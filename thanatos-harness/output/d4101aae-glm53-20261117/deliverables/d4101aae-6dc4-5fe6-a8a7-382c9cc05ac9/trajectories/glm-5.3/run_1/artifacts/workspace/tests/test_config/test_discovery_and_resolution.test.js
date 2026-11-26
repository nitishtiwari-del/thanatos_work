/**
 * Tests for config discovery through parent directories and file path
 * resolution, ported from `tests/test_config/test_discovery_and_resolution.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const path = require("node:path");

const { getConfiguration } = require("../../lib/bumpversion/config/index.js");
const { findConfigFile } = require("../../lib/bumpversion/config/files.js");
const { updateIniConfigFile } = require("../../lib/bumpversion/config/files_legacy.js");
const { ConfigurationError } = require("../../lib/bumpversion/exceptions.js");
const { findRepoRoot } = require("../../lib/bumpversion/utils.js");
const { escape: globEscape } = require("../../lib/wcmatch/glob.js");
const { assert, insideDir, tmpPath } = require("../helpers.js");

const CFG = '[tool.bumpversion]\ncurrent_version = "1.0.0"\n';

/**
 * Resolve a path like Python's `Path.resolve`, resolving symlinks for the
 * components that exist and keeping the rest.
 *
 * @param {string} p The path.
 * @returns {string} The resolved path.
 */
function pyResolve(p) {
  const { dirname, join } = path;
  const absolute = path.resolve(p);
  const parts = [];
  let current = absolute;
  while (true) {
    if (fs.existsSync(current)) {
      return fs.realpathSync(current) + (parts.length ? `/${parts.reverse().join("/")}` : "");
    }
    parts.push(path.basename(current));
    const parent = dirname(current);
    if (parent === current) return current + (parts.length ? `/${parts.reverse().join("/")}` : "");
    current = parent;
  }
}

/**
 * Create a fake repo with a nested working directory, like `make_repo`.
 *
 * @param {string} root The repository root.
 * @param {string} [marker] The repository marker.
 * @returns {string} The nested subdirectory.
 */
function makeRepo(root, marker = ".git") {
  fs.mkdirSync(path.join(root, marker), { recursive: true });
  const sub = path.join(root, "pkg", "sub");
  fs.mkdirSync(sub, { recursive: true });
  return sub;
}

describe("TestFindRepoRoot", () => {
  // Tests for find_repo_root.
  for (const marker of [".git", ".hg"]) {
    test(`test_finds_root_from_subdir[${marker}]`, () => {
      // Finds root from subdir.
      const tmp = tmpPath();
      const sub = makeRepo(tmp, marker);
      assert.equal(findRepoRoot(sub), tmp);
    });
  }

  test("test_git_worktree_file_marker", () => {
    // Git worktree file marker.
    const tmp = tmpPath();
    fs.mkdirSync(tmp, { recursive: true });
    fs.writeFileSync(path.join(tmp, ".git"), "gitdir: elsewhere", "utf8");
    assert.equal(findRepoRoot(tmp), tmp);
  });

  test("test_none_outside_repo", () => {
    // None outside repo.
    const tmp = tmpPath();
    fs.mkdirSync(tmp, { recursive: true });
    assert.equal(findRepoRoot(tmp), null);
  });
});

describe("TestFindConfigInParents", () => {
  // Tests for config discovery through parent directories.
  test("test_found_in_repo_root_from_subdir", () => {
    // Found in repo root from subdir.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    fs.writeFileSync(path.join(tmp, ".bumpversion.toml"), CFG, "utf8");
    insideDir(sub, () => {
      assert.equal(findConfigFile(), path.join(tmp, ".bumpversion.toml"));
    });
  });

  test("test_nearest_directory_wins", () => {
    // Nearest directory wins.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    fs.writeFileSync(path.join(tmp, ".bumpversion.toml"), CFG, "utf8");
    fs.writeFileSync(path.join(tmp, "pkg", "pyproject.toml"), CFG, "utf8");
    insideDir(sub, () => {
      assert.equal(findConfigFile(), path.join(tmp, "pkg", "pyproject.toml"));
    });
  });

  test("test_does_not_search_above_repo_root", () => {
    // Does not search above repo root.
    const tmp = tmpPath();
    const repo = path.join(tmp, "repo");
    const sub = makeRepo(repo);
    fs.writeFileSync(path.join(tmp, ".bumpversion.toml"), CFG, "utf8");
    insideDir(sub, () => {
      assert.equal(findConfigFile(), null);
    });
  });

  test("test_no_parent_search_outside_repo", () => {
    // No parent search outside repo.
    const tmp = tmpPath();
    const child = path.join(tmp, "child");
    fs.mkdirSync(child, { recursive: true });
    fs.writeFileSync(path.join(tmp, ".bumpversion.toml"), CFG, "utf8");
    insideDir(child, () => {
      assert.equal(findConfigFile(), null);
    });
  });
});

describe("TestFileResolution", () => {
  // Tests for resolving file paths relative to the config directory.
  /**
   * Write a config file containing the given files TOML.
   *
   * @param {string} root The root directory.
   * @param {string} filesToml The `[[tool.bumpversion.files]]` TOML.
   * @returns {string} The config file path.
   */
  function config(root, filesToml) {
    const cfg = path.join(root, ".bumpversion.toml");
    fs.writeFileSync(cfg, CFG + filesToml, "utf8");
    return cfg;
  }

  test("test_relative_filename_resolved_from_config_dir", () => {
    // Relative filename resolved from config dir.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nfilename = "pkg/__init__.py"\n');
    const conf = insideDir(sub, () => getConfiguration(cfg));
    assert.equal(conf.files[0].filename, path.join(tmp, "pkg", "__init__.py"));
  });

  test("test_relative_filename_unchanged_when_cwd_is_config_dir", () => {
    // Relative filename unchanged when cwd is config dir.
    const tmp = tmpPath();
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nfilename = "a.py"\n');
    const conf = insideDir(tmp, () => getConfiguration(cfg));
    assert.equal(conf.files[0].filename, "a.py");
  });

  test("test_absolute_filename_used_as_is", () => {
    // Absolute filename used as is.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const absolute = path.join(tmp, "elsewhere.py");
    const cfg = config(tmp, `[[tool.bumpversion.files]]\nfilename = "${absolute.split(path.sep).join("/")}"\n`);
    const conf = insideDir(sub, () => getConfiguration(cfg));
    assert.equal(conf.files[0].filename, absolute.split(path.sep).join("/"));
  });

  test("test_relative_glob_and_exclude_resolved_from_config_dir", () => {
    // Relative glob and exclude resolved from config dir.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    fs.writeFileSync(path.join(tmp, "pkg", "a.py"), "1.0.0", "utf8");
    fs.writeFileSync(path.join(tmp, "pkg", "skip.py"), "1.0.0", "utf8");
    const cfg = config(
      tmp,
      '[[tool.bumpversion.files]]\nglob = "pkg/*.py"\nglob_exclude = ["pkg/skip.py"]\n',
    );
    const resolved = insideDir(sub, () => {
      const conf = getConfiguration(cfg);
      return Object.keys(conf.resolvedFilemap);
    });
    assert.deepEqual(resolved, [`${path.join(tmp, "pkg", "a.py")}`]);
  });

  test("test_repo_root_placeholder", () => {
    // Repo root placeholder.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nfilename = "{repo_root}/lib/__init__.py"\n');
    const conf = insideDir(sub, () => getConfiguration(cfg));
    assert.equal(conf.files[0].filename, path.join(tmp, "lib", "__init__.py"));
  });

  test("test_repo_root_placeholder_in_glob", () => {
    // Repo root placeholder in glob.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nglob = "{repo_root}/lib/*.py"\n');
    const conf = insideDir(sub, () => getConfiguration(cfg));
    assert.equal(conf.files[0].glob, `${globEscape(tmp.split(path.sep).join("/"))}/lib/*.py`);
  });

  test("test_repo_root_placeholder_outside_repo_errors", () => {
    // Repo root placeholder outside repo errors.
    const tmp = tmpPath();
    fs.mkdirSync(tmp, { recursive: true });
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nfilename = "{repo_root}/a.py"\n');
    insideDir(tmp, () => {
      assert.throws(
        () => getConfiguration(cfg),
        (err) => {
          assert.ok(err instanceof ConfigurationError);
          assert.ok(err.message.includes("repo_root"));
          return true;
        },
      );
    });
  });
});

describe("TestCliPathsAndGaps", () => {
  // Tests for CLI path handling and edge cases in path resolution.
  /**
   * Write a config file containing the given files TOML.
   *
   * @param {string} root The root directory.
   * @param {string} filesToml The `[[tool.bumpversion.files]]` TOML.
   * @returns {string} The config file path.
   */
  function config(root, filesToml) {
    const cfg = path.join(root, ".bumpversion.toml");
    fs.writeFileSync(cfg, CFG + filesToml, "utf8");
    return cfg;
  }

  test("test_cli_relative_path_matches_configured_absolute", () => {
    // Cli relative path matches configured absolute.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    fs.writeFileSync(path.join(tmp, "pkg", "a.py"), "1.0.0", "utf8");
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nfilename = "pkg/a.py"\n');
    const names = insideDir(sub, () => {
      const conf = getConfiguration(cfg);
      conf.excludedPaths = [...Object.keys(conf.resolvedFilemap)];
      conf.addFiles(["../a.py"]);
      conf.includedPaths = ["../a.py"];
      return new Set(conf.filesToModify.map((f) => f.filename));
    });
    // the CLI spelling of an already-configured file is not added again
    const expected = new Set([path.join(tmp, "pkg", "a.py").split(path.sep).join("/")]);
    assert.deepEqual(names, expected);
  });

  test("test_bang_filename_is_not_treated_as_negation", () => {
    // Bang filename is not treated as negation.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nfilename = "!weird.py"\n');
    const conf = insideDir(sub, () => getConfiguration(cfg));
    assert.equal(conf.files[0].filename, path.join(tmp, "!weird.py").split(path.sep).join("/"));
  });

  test("test_cli_path_not_matching_stays_excluded", () => {
    // Cli path not matching stays excluded.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nfilename = "pkg/a.py"\n');
    const filenames = insideDir(sub, () => {
      const conf = getConfiguration(cfg);
      conf.excludedPaths = [...Object.keys(conf.resolvedFilemap)];
      conf.addFiles(["other.py"]);
      conf.includedPaths = ["other.py"];
      return conf.filesToModify.map((f) => f.filename);
    });
    assert.deepEqual(filenames, ["other.py"]);
  });

  test("test_symlinked_cwd", () => {
    // Symlinked cwd.
    const tmp = tmpPath();
    const real = path.join(tmp, "real");
    makeRepo(real);
    const link = path.join(tmp, "link");
    fs.symlinkSync(real, link);
    const cfg = config(real, '[[tool.bumpversion.files]]\nfilename = "pkg/a.py"\n');
    const filenames = insideDir(path.join(link, "pkg", "sub"), () => {
      const conf = getConfiguration(path.join(link, ".bumpversion.toml"));
      assert.equal(findConfigFile(), pyResolve(cfg));
      conf.excludedPaths = [...Object.keys(conf.resolvedFilemap)];
      conf.addFiles(["../a.py"]);
      conf.includedPaths = ["../a.py"];
      return conf.filesToModify.map((f) => f.filename);
    });
    assert.deepEqual(filenames, [pyResolve(path.join(real, "pkg", "a.py"))]);
  });

  test("test_symlinked_config_file", () => {
    // Symlinked config file.
    const tmp = tmpPath();
    const real = path.join(tmp, "real");
    const sub = makeRepo(real);
    const cfg = config(real, '[[tool.bumpversion.files]]\nfilename = "pkg/a.py"\n');
    const link = path.join(tmp, "elsewhere.toml");
    fs.symlinkSync(cfg, link);
    const conf = insideDir(sub, () => getConfiguration(link));
    // relative names are anchored at the real config's directory
    assert.equal(conf.files[0].filename, pyResolve(path.join(real, "pkg", "a.py")));
  });

  test("test_ini_config_found_in_parent", () => {
    // Ini config found in parent.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const cfg = path.join(tmp, ".bumpversion.cfg");
    fs.writeFileSync(cfg, "[bumpversion]\ncurrent_version = 1.0.0\n\n[bumpversion:file:pkg/a.py]\n", "utf8");
    insideDir(sub, () => {
      assert.equal(findConfigFile(), cfg);
      const conf = getConfiguration(cfg);
      assert.equal(conf.files[0].filename, path.join(tmp, "pkg", "a.py").split(path.sep).join("/"));
      updateIniConfigFile(cfg, "1.0.0", "1.0.1");
    });
    assert.ok(fs.readFileSync(cfg, "utf8").includes("current_version = 1.0.1"));
  });

  test("test_glob_exclude_negation_keeps_prefix", () => {
    // Glob exclude negation keeps prefix.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const cfg = config(tmp, '[[tool.bumpversion.files]]\nglob = "pkg/*.py"\nglob_exclude = ["!pkg/a.py"]\n');
    const conf = insideDir(sub, () => getConfiguration(cfg));
    assert.deepEqual([...conf.files[0].globExclude], [
      `!${globEscape(tmp.split(path.sep).join("/"))}/pkg/a.py`,
    ]);
  });

  test("test_pipe_in_repo_path_does_not_split_glob", () => {
    // Pipe in repo path does not split glob.
    const tmp = tmpPath();
    const root = path.join(tmp, "a|b");
    const sub = makeRepo(root);
    fs.writeFileSync(path.join(root, "pkg", "x.py"), "1.0.0", "utf8");
    const cfg = config(root, '[[tool.bumpversion.files]]\nglob = "pkg/*.py"\n');
    const resolved = insideDir(sub, () => {
      const conf = getConfiguration(cfg);
      return Object.keys(conf.resolvedFilemap);
    });
    assert.deepEqual(resolved, [`${path.join(root, "pkg", "x.py")}`]);
  });

  for (const [entry, id] of [
    ["files = [1, 'x']", "files-1-and-x"],
    ["files = [[]]", "files-empty-array"],
  ]) {
    test(`test_non_mapping_files_entries_rejected[${id}]`, () => {
      // Non mapping files entries rejected.
      const tmp = tmpPath();
      fs.mkdirSync(tmp, { recursive: true });
      const cfg = path.join(tmp, ".bumpversion.toml");
      fs.writeFileSync(cfg, CFG.replace("[tool.bumpversion]\n", `[tool.bumpversion]\n${entry}\n`), "utf8");
      insideDir(tmp, () => {
        assert.throws(
          () => getConfiguration(cfg),
          (err) => {
            assert.ok(err instanceof ConfigurationError);
            assert.ok(err.message.includes("files"));
            return true;
          },
        );
      });
    });
  }

  for (const [line, id] of [
    ["filename = 1", "filename-1"],
    ["glob = 1", "glob-1"],
    ["glob = ['a']", "glob-array"],
  ]) {
    test(`test_non_string_filename_or_glob_rejected[${id}]`, () => {
      // Non string filename or glob rejected.
      const tmp = tmpPath();
      fs.mkdirSync(tmp, { recursive: true });
      const cfg = path.join(tmp, ".bumpversion.toml");
      fs.writeFileSync(cfg, `${CFG}[[tool.bumpversion.files]]\n${line}\n`, "utf8");
      insideDir(tmp, () => {
        assert.throws(() => getConfiguration(cfg), { name: "ValidationError" });
      });
    });
  }

  test("test_windows_and_posix_absolute_paths_not_rebased", () => {
    // Windows and posix absolute paths not rebased.
    const tmp = tmpPath();
    const sub = makeRepo(tmp);
    const cfg = config(
      tmp,
      '[[tool.bumpversion.files]]\nfilename = "/abs/a.py"\n' +
        '[[tool.bumpversion.files]]\nfilename = "C:\\\\abs\\\\b.py"\n',
    );
    const conf = insideDir(sub, () => getConfiguration(cfg));
    assert.deepEqual(
      conf.files.map((f) => f.filename),
      ["/abs/a.py", "C:\\abs\\b.py"],
    );
  });
});
