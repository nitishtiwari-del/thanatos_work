"use strict";

const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { execFileSync } = require("node:child_process");

const REPO_ROOT = path.resolve(__dirname, "..");
const FIXTURES_PATH = path.join(__dirname, "fixtures");

/**
 * Create a temporary directory for a test and remove it afterwards.
 *
 * @param {object} t The `node:test` context.
 * @returns {string} The path of the temporary directory.
 */
function tmpPath(t) {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), "bumpversion-test-"));
  t.after(() => fs.rmSync(directory, { recursive: true, force: true }));
  return directory;
}

/**
 * Run a callback with the process working directory changed.
 *
 * @param {string} directory The directory to run in.
 * @param {Function} callback The callback to run.
 * @returns {*} The return value of the callback.
 */
function inDir(directory, callback) {
  const previous = process.cwd();
  process.chdir(directory);
  try {
    return callback();
  } finally {
    process.chdir(previous);
  }
}

/**
 * Capture everything written to stdout and stderr while running a callback.
 *
 * @param {Function} callback The callback to run.
 * @returns {{out: string, err: string, value: *}} The captured output.
 */
function captureOutput(callback) {
  const originalOut = process.stdout.write;
  const originalErr = process.stderr.write;
  let out = "";
  let err = "";
  process.stdout.write = (chunk) => {
    out += chunk;
    return true;
  };
  process.stderr.write = (chunk) => {
    err += chunk;
    return true;
  };
  try {
    const value = callback();
    return { out, err, value };
  } finally {
    process.stdout.write = originalOut;
    process.stderr.write = originalErr;
  }
}

/**
 * Run the command line interface in a subprocess.
 *
 * @param {string[]} args The command arguments.
 * @param {{cwd?: string, env?: object, columns?: string}} [options] Process options.
 * @returns {{status: number, stdout: string, stderr: string}} The result.
 */
function runCli(args, options = {}) {
  const env = { ...process.env, TERM: "dumb", COLUMNS: options.columns || "80", ...(options.env || {}) };
  try {
    const stdout = execFileSync(process.execPath, [path.join(REPO_ROOT, "bin", "bump-my-version.js"), ...args], {
      cwd: options.cwd || process.cwd(),
      env,
      encoding: "utf-8",
      stdio: ["ignore", "pipe", "pipe"],
    });
    return { status: 0, stdout, stderr: "" };
  } catch (error) {
    return {
      status: error.status === null || error.status === undefined ? 1 : error.status,
      stdout: error.stdout || "",
      stderr: error.stderr || "",
    };
  }
}

/**
 * Initialise a git repository in a directory and commit everything in it.
 *
 * @param {string} directory The directory.
 * @param {{message?: string}} [options] Commit options.
 */
function gitInit(directory, options = {}) {
  const run = (args) =>
    execFileSync("git", args, {
      cwd: directory,
      encoding: "utf-8",
      env: {
        ...process.env,
        GIT_AUTHOR_NAME: "Test",
        GIT_AUTHOR_EMAIL: "test@example.com",
        GIT_COMMITTER_NAME: "Test",
        GIT_COMMITTER_EMAIL: "test@example.com",
        GIT_AUTHOR_DATE: "2024-02-29T13:45:12+00:00",
        GIT_COMMITTER_DATE: "2024-02-29T13:45:12+00:00",
      },
      stdio: ["ignore", "pipe", "pipe"],
    });
  run(["init", "-q", "--initial-branch=main", "."]);
  run(["add", "-A"]);
  run(["commit", "-q", "-m", options.message || "initial"]);
  return run;
}

/**
 * Is a command available on this system?
 *
 * @param {string} command The command name.
 * @returns {boolean} `true` when the command can be run.
 */
function hasCommand(command) {
  try {
    execFileSync(command, ["--version"], { stdio: "ignore" });
    return true;
  } catch (error) {
    return false;
  }
}

/**
 * Write a file, creating its parent directories.
 *
 * @param {string} filePath The file path.
 * @param {string} contents The contents to write.
 */
function writeFile(filePath, contents) {
  fs.mkdirSync(path.dirname(filePath), { recursive: true });
  fs.writeFileSync(filePath, contents, "utf-8");
}

/**
 * Run a callback with the clock frozen, like `freezegun.freeze_time`.
 *
 * @param {string} isoDate The instant to freeze at, e.g. `2020-05-01`.
 * @param {Function} callback The callback to run.
 * @returns {*} The return value of the callback.
 */
function freezeTime(isoDate, callback) {
  const { PyDateTime } = require("../src/py/datetime");
  const originalNow = PyDateTime.now;
  const originalUtcnow = PyDateTime.utcnow;
  const frozen = new Date(isoDate.includes("T") ? isoDate : `${isoDate}T00:00:00Z`);
  PyDateTime.now = () => new PyDateTime(frozen, true);
  PyDateTime.utcnow = () => new PyDateTime(frozen, true);
  try {
    return callback();
  } finally {
    PyDateTime.now = originalNow;
    PyDateTime.utcnow = originalUtcnow;
  }
}

module.exports = {
  REPO_ROOT,
  FIXTURES_PATH,
  tmpPath,
  inDir,
  captureOutput,
  runCli,
  gitInit,
  hasCommand,
  writeFile,
  freezeTime,
};
