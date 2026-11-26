/**
 * A CLI runner for the tests, mirroring click's `CliRunner`.
 *
 * The runner spawns the command as a child process and captures stdout and
 * stderr, like `CliRunner.invoke` with the default `mix_stderr` behavior.
 */

const { spawnSync } = require("node:child_process");
const path = require("node:path");

const CLI_PATH = path.resolve(__dirname, "..", "bin", "bump-my-version.js");

/**
 * The result of an invocation, like click's `Result`.
 */
class Result {
  /**
   * @param {number} exitCode The exit code.
   * @param {string} output The mixed output (stdout, then stderr).
   * @param {string} stdout The standard output.
   * @param {string} stderr The standard error.
   */
  constructor(exitCode, output, stdout, stderr) {
    this.exitCode = exitCode;
    this.output = output;
    this.stdout = stdout;
    this.stderr = stderr;
  }
}

/**
 * Invoke the command line interface, like `CliRunner.invoke`.
 *
 * @param {Function} _cli The CLI group; the port runs the bin script.
 * @param {string[]} args The arguments.
 * @param {object} [opts] Options.
 * @param {string} [opts.cwd] The working directory.
 * @param {string} [opts.input] The standard input.
 * @param {object} [opts.env] Extra environment variables.
 * @returns {Result} The result.
 */
function invokeCli(_cli, args, opts = {}) {
  const env = { ...process.env, ...(opts.env ?? {}) };
  delete env.BUMPVERSION_SERIALIZE;
  delete env.BUMPVERSION_INCLUDED_PATHS;
  delete env.BUMPVERSION_EXCLUDED_PATHS;
  const result = spawnSync(process.execPath, [CLI_PATH, ...args], {
    cwd: opts.cwd ?? process.cwd(),
    env,
    input: opts.input ?? "",
    encoding: "utf8",
  });
  const stdout = result.stdout ?? "";
  const stderr = result.stderr ?? "";
  return new Result(result.status, stdout + stderr, stdout, stderr);
}

/**
 * Invoke the command in this process, like `CliRunner.invoke` on the Python
 * side. Streams are captured by wrapping the process streams, so module-level
 * patches (like `mocker.patch`) are visible to the command.
 *
 * @param {object} cliObj The CLI group.
 * @param {string[]} args The arguments.
 * @param {object} [opts] Options.
 * @param {string} [opts.cwd] The working directory.
 * @param {string} [opts.input] The standard input.
 * @param {object} [opts.env] Extra environment variables.
 * @returns {Result} The result.
 */
function invokeInProcess(cliObj, args, opts = {}) {
  const { main } = require("../lib/click/command.js");
  const oldCwd = process.cwd();
  if (opts.cwd) process.chdir(opts.cwd);
  const savedEnv = process.env;
  if (opts.env) process.env = { ...process.env, ...opts.env };
  let stdout = "";
  let stderr = "";
  const originalOut = process.stdout.write;
  const originalErr = process.stderr.write;
  process.stdout.write = (chunk, ...rest) => {
    if (typeof chunk === "string") stdout += chunk;
    return true;
  };
  process.stderr.write = (chunk, ...rest) => {
    if (typeof chunk === "string") stderr += chunk;
    return true;
  };
  let exitCode = 0;
  let exception = null;
  try {
    exitCode = main(cliObj, [...args], null);
  } catch (err) {
    // Click's CliRunner records an unhandled exception and exits with 1.
    exception = err;
    exitCode = 1;
  } finally {
    process.stdout.write = originalOut;
    process.stderr.write = originalErr;
    if (opts.env) process.env = savedEnv;
    if (opts.cwd) process.chdir(oldCwd);
  }
  const result = new Result(exitCode, stdout + stderr, stdout, stderr);
  result.exception = exception;
  return result;
}

module.exports = {
  Result,
  invokeCli,
  invokeInProcess,
};
