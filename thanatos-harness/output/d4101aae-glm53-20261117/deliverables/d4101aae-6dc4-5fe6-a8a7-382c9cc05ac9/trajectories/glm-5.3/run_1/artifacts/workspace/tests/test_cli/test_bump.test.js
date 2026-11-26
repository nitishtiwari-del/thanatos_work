/**
 * Tests the bump CLI subcommand, ported from `tests/test_cli/test_bump.py`.
 */

const { describe, test } = require("node:test");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const { cli } = require("../../lib/bumpversion/cli.js");
const bumpModule = require("../../lib/bumpversion/bump.js");
const { invokeInProcess } = require("../runner.js");
const {
  assert,
  captureLog,
  fixturesPath,
  gitRepo,
  hgRepo,
  insideDir,
  readFixture,
  run,
  tmpPath,
} = require("../helpers.js");

/**
 * Patch `bumpversion.commands.bump.do_bump`, like `mocker.patch`.
 *
 * @returns {{calls: Array, restore: Function}} The recorded calls.
 */
function patchDoBump() {
  const calls = [];
  const original = bumpModule.doBump;
  bumpModule.doBump = (...args) => {
    calls.push(args);
  };
  return {
    calls,
    callCount: () => calls.length,
    restore: () => {
      bumpModule.doBump = original;
    },
  };
}

/** Dedent a template literal, like `textwrap.dedent`. */
function dedent(text) {
  const lines = text.replace(/^\n/, "").replace(/\n[ \t]*$/, "").split("\n");
  const indent = Math.min(...lines.filter((l) => l.trim() !== "").map((l) => l.match(/^ */)[0].length));
  return lines.map((l) => l.slice(indent)).join("\n");
}

const HG_AVAILABLE = (() => {
  const { execFileSync } = require("node:child_process");
  try {
    execFileSync("hg", ["--version"], { stdio: "ignore" });
    return true;
  } catch {
    return false;
  }
})();

describe("TestNoConfiguredFilesOption", () => {
  // Tests around the behavior of the --no-configured-files option.
  test("test_no_files_marked_to_modify", () => {
    // No files are sent to the `do_bump` function if the --no-configured-files option is used.
    const mock = patchDoBump();
    try {
      const tmp = tmpPath();
      const result = insideDir(tmp, () =>
        invokeInProcess(cli, ["bump", "--current-version", "1.0.0", "--no-configured-files", "patch"]),
      );
      assert.equal(result.exitCode, 0);

      const passedConfig = mock.calls[0][2];
      assert.equal(passedConfig.files.length, 0);
    } finally {
      mock.restore();
    }
  });

  test("test_file_args_marked_to_modify", () => {
    // File paths marked in the command-line arguments are sent to the `do_bump` function.
    const mock = patchDoBump();
    try {
      const tmp = tmpPath();
      const result = insideDir(tmp, () =>
        invokeInProcess(cli, [
          "bump",
          "--current-version",
          "1.0.0",
          "--no-configured-files",
          "patch",
          "do-this-file.txt",
        ]),
      );
      assert.equal(result.exitCode, 0);

      const passedConfig = mock.calls[0][2];
      assert.equal(passedConfig.files.length, 1);
      assert.equal(passedConfig.files[0].filename, "do-this-file.txt");
    } finally {
      mock.restore();
    }
  });

  test("test_unmatched_configured_glob_is_ignored", () => {
    // A configured glob that matches nothing doesn't fail when configured files aren't used.
    const mock = patchDoBump();
    try {
      const tmp = tmpPath();
      fs.writeFileSync(
        path.join(tmp, ".bumpversion.toml"),
        "[tool.bumpversion]\n" +
          'current_version = "1.0.0"\n\n' +
          "[[tool.bumpversion.files]]\n" +
          'glob = "**/*requirements.txt"\n',
        "utf8",
      );
      const result = insideDir(tmp, () =>
        invokeInProcess(cli, ["bump", "--no-configured-files", "patch", "do-this-file.txt"]),
      );
      assert.equal(result.exitCode, 0);

      const passedConfig = mock.calls[0][2];
      assert.deepEqual(
        passedConfig.filesToModify.map((f) => f.filename),
        ["do-this-file.txt"],
      );
    } finally {
      mock.restore();
    }
  });
});

test("test_bump_nested_regex", () => {
  // Run the `bump` subcommand with a nested regex configuration.
  const tmp = tmpPath();
  const cffPath = path.join(tmp, "citation.cff");
  fs.writeFileSync(cffPath, "cff-version: 1.2.0\ndate-released: 2023-09-19\n", "utf8");
  const content = readFixture("regex_test_config.toml");
  fs.writeFileSync(path.join(tmp, ".bumpversion.toml"), content, "utf8");

  const result = insideDir(tmp, () => invokeInProcess(cli, ["bump", "-vv", "patch"]));

  assert.equal(result.exitCode, 0);

  const now = new Date().toISOString().slice(0, 10);
  assert.equal(fs.readFileSync(cffPath, "utf8"), `cff-version: 1.2.0\ndate-released: ${now}\n`);
});

test("test_missing_explicit_config_file", () => {
  // The command-line processor should raise an exception if the config file is missing.
  const tmp = tmpPath();
  const result = insideDir(tmp, () => invokeInProcess(cli, ["bump", "--config-file", "missing-file.cfg"]));
  assert.notEqual(result.exitCode, 0);
  assert.ok(result.output.includes("'missing-file.cfg' does not exist."));
});

test("test_cli_options_override_config", () => {
  // The command-line processor should override the config file.
  const tmp = tmpPath();
  const configPath = path.join(tmp, "this_config.toml");
  fs.copyFileSync(path.join(fixturesPath, "basic_cfg.toml"), configPath);
  const mock = patchDoBump();
  try {
    const result = insideDir(tmp, () =>
      invokeInProcess(cli, [
        "bump",
        "--config-file",
        configPath,
        "--current-version",
        "1.1.0",
        "--new-version",
        "1.2.0",
        "--allow-dirty",
        "--parse",
        "XXX(?P<spam>\\d+);(?P<blob>\\d+);(?P<slurp>\\d+)",
        "--serialize",
        "XXX{spam};{blob};{slurp}",
        "--search",
        "my-search",
        "--replace",
        "my-replace",
        "--no-commit",
        "--no-tag",
        "slurp",
        "do-this-file.txt",
      ]),
    );

    assert.equal(result.exitCode, 0);
    assert.equal(mock.calls.length, 1);
    assert.equal(mock.calls[0][0], "slurp");
    assert.equal(mock.calls[0][1], "1.2.0");
    const theConfig = mock.calls[0][2];
    assert.equal(theConfig.currentVersion, "1.1.0");
    assert.ok(theConfig.allowDirty);
    assert.equal(theConfig.parse, "XXX(?P<spam>\\d+);(?P<blob>\\d+);(?P<slurp>\\d+)");
    assert.deepEqual([...theConfig.serialize], ["XXX{spam};{blob};{slurp}"]);
    assert.equal(theConfig.search, "my-search");
    assert.equal(theConfig.replace, "my-replace");
    assert.equal(theConfig.commit, false);
    assert.equal(theConfig.tag, false);
    assert.equal(theConfig.files.length, 4);
    assert.deepEqual(
      new Set(theConfig.files.map((f) => f.filename)),
      new Set(["setup.py", "bumpversion/__init__.py", "CHANGELOG.md", "do-this-file.txt"]),
    );
    assert.equal(mock.calls[0][3], configPath);
  } finally {
    mock.restore();
  }
});

for (const [repoName, scmCommand, id] of [["gitRepo", "git", "git"], ["hgRepo", "hg", "hg"]]) {
  test(`test_dirty_work_dir_raises_error[${id}]`, { skip: scmCommand === "hg" && !HG_AVAILABLE }, () => {
    // A dirty working directory should raise an error.
    const repoPath = repoName === "gitRepo" ? gitRepo() : hgRepo();
    const result = insideDir(repoPath, () => {
      fs.writeFileSync(path.join(repoPath, "dirty2"), "i'm dirty! 1.1.1", "utf8");
      run([scmCommand, "add", "dirty2"], { cwd: repoPath });

      return invokeInProcess(cli, [
        "bump",
        "patch",
        "--current-version",
        "1.1.1",
        "-vv",
        "--no-allow-dirty",
        "dirty2",
      ]);
    });

    assert.ok(result.output.includes("working directory is not clean"));
  });
}

test("test_non_scm_operations_if_scm_not_installed", () => {
  // Everything works except SCM commands if the SCM is unusable.
  const tmp = tmpPath();
  const versionPath = path.join(tmp, "VERSION");
  fs.writeFileSync(versionPath, "31.0.3", "utf8");

  insideDir(tmp, () => {
    const savedPath = process.env.PATH;
    process.env.PATH = "";
    try {
      invokeInProcess(cli, ["bump", "major", "--current-version", "31.0.3", "VERSION"]);
    } finally {
      process.env.PATH = savedPath;
    }
  });

  assert.equal(fs.readFileSync(versionPath, "utf8"), "32.0.0");
});

for (const [versionPart, id] of [
  ["charlie", "bad_version_component"],
  ["", "missing_version_component"],
]) {
  test(`test_detects_bad_or_missing_version_component[${id}]`, () => {
    // It properly detects bad or missing version part.
    const tmp = tmpPath();
    const versionPath = path.join(tmp, "VERSION");
    fs.writeFileSync(versionPath, "31.0.3", "utf8");

    const result = insideDir(tmp, () => {
      const savedPath = process.env.PATH;
      process.env.PATH = "";
      try {
        const args = ["bump", "--current-version", "31.0.3"];
        if (versionPart) args.push(versionPart);
        args.push("VERSION");
        return invokeInProcess(cli, args);
      } finally {
        process.env.PATH = savedPath;
      }
    });

    // Click's CliRunner records the raised `BadArgumentUsage` as the result's
    // exception; the port surfaces it as a non-zero exit code.
    assert.notEqual(result.exitCode, 0);
    assert.ok(result.output.includes("Unknown version component:"));
  });
}

test("test_ignores_missing_files_with_option", () => {
  // The replace subcommand should ignore missing.
  const tmp = tmpPath();
  fs.writeFileSync(
    path.join(tmp, ".bumpversion.toml"),
    "[tool.bumpversion]\n" +
      'current_version = "0.0.1"\n' +
      "allow_dirty = true\n\n" +
      "[[tool.bumpversion.files]]\n" +
      'filename = "VERSION"\n' +
      "regex = false\n",
    "utf8",
  );

  const result = insideDir(tmp, () =>
    invokeInProcess(cli, [
      "bump",
      "--verbose",
      "--no-regex",
      "--no-configured-files",
      "--ignore-missing-files",
      "minor",
      "VERSION",
    ]),
  );

  assert.equal(result.exitCode, 0);
});

test("test_dash_in_tag_matches_current_version", () => {
  // A tag name with a slash matches the current version from the tag.
  const repoPath = gitRepo();
  const result = insideDir(repoPath, () => {
    const configToml = dedent(`
      [tool.bumpversion]
      current_version = "4.0.3-beta+build.1047"
      parse = "(?P<major>\\\\d+)\\\\.(?P<minor>\\\\d+)\\\\.(?P<patch>\\\\d+)(-(?P<release>[0-9A-Za-z]+))?(\\\\+build\\\\.(?P<build>.[0-9A-Za-z]+))?"
      serialize = [
          "{major}.{minor}.{patch}-{release}+build.{build}",
          "{major}.{minor}.{patch}+build.{build}"
      ]
      commit = true
      message = "Bump version: {current_version} -> {new_version}"
      tag = false
      tag_name = "app/{new_version}"
      tag_message = "Version app/{new_version}"
      allow_dirty = false

      [tool.bumpversion.parts.release]
      values = [
          "beta",
          "rc",
          "final"
      ]
      optional_value = "final"

      [tool.bumpversion.parts.build]
      first_value = 1000
      independent = true
      always_increment = true
  `);
    fs.writeFileSync(path.join(repoPath, ".bumpversion.toml"), configToml, "utf8");
    run(["git", "add", ".bumpversion.toml"], { cwd: repoPath });
    run(["git", "commit", "-m", "added file"], { cwd: repoPath });
    run(["git", "tag", "-a", "app/4.0.3-beta+build.1047", "-m", "added tag"], { cwd: repoPath });

    return invokeInProcess(cli, ["bump", "-vv", "--tag", "--commit", "patch"]);
  });

  assert.equal(result.exitCode, 0);
});

test("test_current_version_not_required_in_config", () => {
  // The current version is not required in the configuration.
  const tmp = tmpPath();
  const configContents = "[tool.bumpversion]\nallow_dirty = true\n\n";
  fs.writeFileSync(path.join(tmp, ".bumpversion.toml"), configContents, "utf8");

  const result = insideDir(tmp, () =>
    invokeInProcess(cli, ["bump", "-vv", "--current-version", "1.0.0", "--dry-run", "minor"]),
  );

  assert.equal(result.exitCode, 0);
  assert.equal(fs.readFileSync(path.join(tmp, ".bumpversion.toml"), "utf8"), configContents);
});

test("test_remote_config_doesnt_update", () => {
  // The current version is not required in the configuration. The upstream
  // `git_repo` fixture reuses the test's `tmp_path`, so the config file lives
  // in the repository.
  const tmp = tmpPath();
  const repoPath = gitRepo(tmp);
  const configFile = path.join(tmp, ".bumpversion.toml");
  const configContents = '[tool.bumpversion]\nallow_dirty = true\n\n[[tool.bumpversion.files]]\nfilename = "readme.md"\n';
  fs.writeFileSync(configFile, configContents, "utf8");
  const myfile = path.join(repoPath, "readme.md");
  fs.writeFileSync(myfile, "version = 1.0.0\n", "utf8");

  const result = insideDir(repoPath, () =>
    invokeInProcess(cli, ["bump", "-vv", "--current-version", "1.0.0", `--config-file=${configFile}`, "minor"]),
  );

  assert.equal(result.exitCode, 0);
  assert.equal(fs.readFileSync(configFile, "utf8"), configContents);
  assert.equal(fs.readFileSync(myfile, "utf8"), "version = 1.1.0\n");
});

test("test_moveable_tags", () => {
  // Moveable tags are recorded in a dry run.
  const repoPath = gitRepo();
  const configFile = path.join(repoPath, ".bumpversion.toml");
  fs.copyFileSync(path.join(fixturesPath, "basic_cfg_moveable.toml"), configFile);
  fs.writeFileSync(path.join(repoPath, "CHANGELOG.md"), "**unreleased**");
  const mkdirPath = path.join(repoPath, "example");
  fs.mkdirSync(mkdirPath);
  fs.writeFileSync(path.join(mkdirPath, "__init__.py"), '__version__ = "1.0.0"');

  const { text } = insideDir(repoPath, () => {
    run(["git", "add", "."], { cwd: repoPath });
    run(["git", "commit", "-m", "added files"], { cwd: repoPath });

    return captureLog(() => invokeInProcess(cli, ["bump", "-vv", "--dry-run", "minor"]));
  });

  assert.ok(text.includes("Would tag moveable tag 'v1'"), `missing in log: ${text.slice(0, 400)}`);
});

describe("TestToOption", () => {
  // Tests around the --to option.
  test("test_sets_part_to_value", () => {
    const tmp = tmpPath();
    const { text } = insideDir(tmp, () =>
      captureLog(
        () => invokeInProcess(cli, ["bump", "--current-version", "0.9.3", "--dry-run", "major", "--to", "1"]),
        "INFO",
      ),
    );
    const result = text;
    assert.ok(result.includes("New version will be '1.0.0'"), `log: ${result}`);
  });

  test("test_conflicts_with_new_version", () => {
    const tmp = tmpPath();
    const result = insideDir(tmp, () =>
      invokeInProcess(cli, ["bump", "--current-version", "0.9.3", "--new-version", "1.0.0", "major", "--to", "1"]),
    );
    assert.notEqual(result.exitCode, 0);
    assert.ok(result.output.includes("--to"));
  });

  test("test_requires_a_part", () => {
    const tmp = tmpPath();
    const result = insideDir(tmp, () => invokeInProcess(cli, ["bump", "--current-version", "0.9.3", "--to", "1"]));
    assert.notEqual(result.exitCode, 0);
    assert.ok(result.output.includes("--to"));
  });

  test("test_unknown_part", () => {
    const tmp = tmpPath();
    const result = insideDir(tmp, () =>
      invokeInProcess(cli, ["bump", "--current-version", "0.9.3", "nope", "--to", "1"]),
    );
    assert.notEqual(result.exitCode, 0);
    assert.ok(result.output.includes("Unknown version component"));
  });

  test("test_include_bumps_filters_files", () => {
    const tmp = tmpPath();
    fs.writeFileSync(path.join(tmp, "a.txt"), "0.9.3");
    fs.writeFileSync(
      path.join(tmp, ".bumpversion.toml"),
      dedent(`
        [tool.bumpversion]
        current_version = "0.9.3"

        [[tool.bumpversion.files]]
        filename = "a.txt"
        include_bumps = ["minor"]
    `),
    );
    const result = insideDir(tmp, () => invokeInProcess(cli, ["bump", "major", "--to", "1", "--no-commit"]));
    assert.equal(result.exitCode, 0, result.output);
    assert.equal(fs.readFileSync(path.join(tmp, "a.txt"), "utf8"), "0.9.3");
  });
});
