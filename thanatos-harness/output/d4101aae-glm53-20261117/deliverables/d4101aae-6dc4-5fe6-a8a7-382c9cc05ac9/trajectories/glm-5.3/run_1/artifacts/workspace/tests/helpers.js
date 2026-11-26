/**
 * Shared helpers for the ported test suite, mirroring `tests/conftest.py`.
 */

const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { execFileSync } = require("node:child_process");

/** The path containing the tests, like the `tests_path` fixture. */
const testsPath = path.resolve(__dirname);

/** The path containing the testing fixtures, like the `fixtures_path` fixture. */
const fixturesPath = path.join(testsPath, "fixtures");

/**
 * Create a temporary directory, like pytest's `tmp_path`.
 *
 * @returns {string} The directory path.
 */
function tmpPath() {
  return fs.mkdtempSync(path.join(os.tmpdir(), "bmv-test-"));
}

/**
 * Temporarily switch to a specific directory, like `inside_dir`.
 *
 * @param {string} dirpath The directory to switch to.
 * @param {Function} fn The function to run inside the directory.
 * @returns {*} The function's result.
 */
function insideDir(dirpath, fn) {
  const oldPath = process.cwd();
  try {
    process.chdir(dirpath);
    return fn();
  } finally {
    process.chdir(oldPath);
  }
}

/**
 * Run a command, capturing its output, like `subprocess.run(capture_output=True)`.
 *
 * @param {string[]} command The command and arguments.
 * @param {object} [opts] Options.
 * @param {string} [opts.cwd] The working directory.
 * @param {object} [opts.env] The environment.
 * @param {*} [opts.input] The stdin.
 * @returns {{returncode: number, stdout: string, stderr: string}} The result.
 */
function run(command, opts = {}) {
  try {
    const stdout = execFileSync(command[0], command.slice(1), {
      cwd: opts.cwd,
      env: opts.env,
      encoding: "utf8",
      input: opts.input,
    });
    return { returncode: 0, stdout, stderr: "" };
  } catch (err) {
    return { returncode: err.status ?? 1, stdout: err.stdout ?? "", stderr: err.stderr ?? "" };
  }
}

/**
 * Generate a simple temporary git repo and return the path, like the `git_repo` fixture.
 *
 * @param {string} [dirpath] The directory to initialize; a fresh temp dir by default.
 * @returns {string} The repo path.
 */
function gitRepo(dirpath = null) {
  const repoPath = dirpath ?? tmpPath();
  run(["git", "init", "--initial-branch=main"], { cwd: repoPath });
  run(["git", "config", "--local", "--type", "bool", "commit.gpgsign", "false"], { cwd: repoPath });
  run(["git", "config", "--local", "--type", "bool", "tag.gpgsign", "false"], { cwd: repoPath });
  return repoPath;
}

/**
 * Generate a simple temporary mercurial repo and return the path, like the `hg_repo` fixture.
 *
 * @param {string} [dirpath] The directory to initialize.
 * @returns {string} The repo path.
 */
function hgRepo(dirpath = null) {
  const repoPath = dirpath ?? tmpPath();
  run(["hg", "init"], { cwd: repoPath });
  return repoPath;
}

/**
 * Commit and tag inside a git repo, like `commit_configuration`.
 *
 * @param {string} repoPath The repo path.
 */
function commitConfiguration(repoPath) {
  run(["git", "add", "-A"], { cwd: repoPath });
  run(["git", "commit", "-m", "Initial Commit"], { cwd: repoPath });
  run(["git", "tag", "-a", "v1.2.3", "-m", "v1.2.3"], { cwd: repoPath });
}

/**
 * Get the configuration, version_config and version, like `get_config_data`.
 *
 * @param {object} overrides The configuration overrides.
 * @returns {[object, object, object]} The config, version config and version.
 */
function getConfigData(overrides) {
  const { getConfiguration } = require("../lib/bumpversion/config/index.js");
  const { VersionConfig } = require("../lib/bumpversion/versioning/version_config.js");
  const conf = getConfiguration("missing", overrides);
  const versionConfig = new VersionConfig(conf.parse, conf.serialize, conf.search, conf.replace, conf.parts);
  const version = versionConfig.parse(conf.currentVersion);
  return [conf, versionConfig, version];
}

/**
 * Get a semantic version from a string, like `get_semver`.
 *
 * @param {string} version The version string.
 * @returns {object} The version.
 */
function getSemver(version) {
  return getConfigData({ current_version: version })[2];
}

/**
 * Read a fixture file, like the `fixtures_path` fixture usage.
 *
 * @param {string} name The fixture name.
 * @returns {string} The file contents.
 */
function readFixture(name) {
  return fs.readFileSync(path.join(fixturesPath, name), "utf8");
}

/**
 * Assert that a function raises an error whose message matches, like `pytest.raises`.
 *
 * @param {Function} fn The function to run.
 * @param {RegExp|string|null} [match] The expected message pattern.
 * @returns {Error} The raised error.
 */
function assertRaises(fn, match = null) {
  try {
    fn();
  } catch (err) {
    if (match !== null) {
      const pattern = match instanceof RegExp ? match : new RegExp(match);
      assert.ok(pattern.test(err.message), `error message ${JSON.stringify(err.message)} does not match ${pattern}`);
    }
    return err;
  }
  throw new assert.AssertionError({ message: "DID NOT RAISE" });
}

/**
 * Capture what the code under test writes to stdout, like pytest's `capsys`.
 *
 * @param {Function} fn The function to run.
 * @returns {string} The captured output.
 */
function captureStdout(fn) {
  let captured = "";
  const original = process.stdout.write;
  process.stdout.write = (chunk, ...rest) => {
    if (typeof chunk === "string") captured += chunk;
    return true;
  };
  try {
    fn();
  } finally {
    process.stdout.write = original;
  }
  return captured;
}

/**
 * Capture log records, like pytest's `caplog`.
 *
 * The logger's level is set to the given level for the duration, and every
 * record is collected with its level and message.
 *
 * @param {Function} fn The function to run.
 * @param {string} [level] The level to set, like `caplog.set_level`.
 * @returns {{records: Array, text: string, value: *}} The captured records, their
 *   text and the function's return value.
 */
function captureLog(fn, level = "DEBUG") {
  const { getRootLogger } = require("../lib/bumpversion/ui.js");
  const logger = getRootLogger();
  const records = [];
  const handler = { emit: (record) => records.push(record) };
  const previousLevel = logger.level;
  const previousForced = logger.forcedLevel;
  logger.handlers.push(handler);
  logger.forcedLevel = level;
  let value;
  try {
    value = fn();
  } finally {
    logger.forcedLevel = previousForced;
    logger.setLevel(previousLevel);
    logger.handlers.pop();
  }
  const text = records.map((record) => record.message).join("\n");
  return { records, text, value };
}

/**
 * Patch a reference in a module's patchable namespace, like `unittest.mock.patch`.
 *
 * Every call to the patched reference is recorded, and the returned object
 * restores the original on `restore()`, like exiting a mocker fixture.
 *
 * @param {object} refsObj The module's `refs` namespace.
 * @param {string} name The reference name.
 * @param {Function|null} implementation The replacement, or null for a mock
 *   that records calls and returns undefined.
 * @returns {{calls: Array, restore: Function}} The recorded calls.
 */
function patchRef(refsObj, name, implementation) {
  const calls = [];
  const original = refsObj[name];
  refsObj[name] = (...args) => {
    calls.push(args);
    if (implementation === null) return undefined;
    return implementation(...args);
  };
  return { calls, restore: () => (refsObj[name] = original) };
}

/**
 * Patch a reference in a module's patchable namespace with a plain value.
 *
 * Unlike {@link patchRef}, the value replaces the reference itself (like
 * `unittest.mock.patch` of a module attribute that is an object, such as a
 * logger), not a wrapper recording calls.
 *
 * @param {object} refsObj The module's `refs` namespace.
 * @param {string} name The reference name.
 * @param {*} value The replacement value.
 * @returns {{restore: Function}} A function restoring the original.
 */
function patchValue(refsObj, name, value) {
  const original = refsObj[name];
  refsObj[name] = value;
  return { restore: () => (refsObj[name] = original) };
}

/**
 * A logger mock, like `unittest.mock.patch` of a module's logger.
 *
 * Each level's calls are recorded in `calls[level]`, and `indent` and
 * `dedent` are recorded too.
 *
 * @returns {object} The mock logger.
 */
function mockLogger() {
  const calls = {};
  const make = (level) => {
    calls[level] = [];
    return (...args) => calls[level].push(args);
  };
  return {
    calls,
    info: make("info"),
    warning: make("warning"),
    debug: make("debug"),
    error: make("error"),
    exception: make("exception"),
    indent: make("indent"),
    dedent: make("dedent"),
  };
}

/**
 * Compare two values for deep strict equality.
 *
 * @param {*} left The left value.
 * @param {*} right The right value.
 * @returns {boolean} Whether they are deeply equal.
 */
function deepStrictEqual(left, right) {
  try {
    assert.deepStrictEqual(left, right);
    return true;
  } catch {
    return false;
  }
}

/**
 * Assert calls appear as a contiguous run, like `Mock.assert_has_calls`.
 *
 * Extra calls may come before or after the expected run.
 *
 * @param {Array} calls The recorded calls, each an array of arguments.
 * @param {Array} expected The expected calls, each an array of arguments.
 * @param {string} [message] The assertion message.
 */
function assertHasCalls(calls, expected, message = "") {
  assert.ok(
    calls.some((_, index) =>
      expected.every((call, i) => index + i < calls.length && deepStrictEqual(calls[index + i], call)),
    ),
    `${message} expected calls not found in ${JSON.stringify(calls)}`,
  );
}

/**
 * Assert at least one call matches, like `Mock.assert_any_call`.
 *
 * @param {Array} calls The recorded calls, each an array of arguments.
 * @param {Array} expected The expected call arguments.
 */
function assertAnyCall(calls, expected) {
  assert.ok(
    calls.some((call) => deepStrictEqual(call, expected)),
    `expected call not found in ${JSON.stringify(calls)}`,
  );
}

module.exports = {
  assert,
  assertAnyCall,
  assertHasCalls,
  captureLog,
  assertRaises,
  captureStdout,
  commitConfiguration,
  fixturesPath,
  getConfigData,
  getSemver,
  gitRepo,
  hgRepo,
  insideDir,
  mockLogger,
  patchRef,
  patchValue,
  readFixture,
  run,
  testsPath,
  tmpPath,
};
