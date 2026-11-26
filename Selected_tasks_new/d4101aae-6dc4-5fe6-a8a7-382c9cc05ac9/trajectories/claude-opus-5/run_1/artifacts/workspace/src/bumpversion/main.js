"use strict";

const { buildCli } = require("./cli");
const { ClickException, NoArgsIsHelpError, Exit } = require("../click/errors");
const { formatError } = require("../click/richhelp");

/** The program name used in help and error output. */
const PROG_NAME = "bump-my-version";

/**
 * Run the command line interface.
 *
 * @param {string[]} [argv] The command line arguments without the program name.
 * @returns {number} The exit code.
 */
function main(argv = process.argv.slice(2)) {
  const cli = buildCli();
  try {
    const ctx = cli.makeContext(PROG_NAME, argv);
    cli.invoke(ctx);
    return 0;
  } catch (error) {
    if (error instanceof NoArgsIsHelpError) {
      process.stdout.write(`${error.message}\n`);
      return error.exitCode;
    }
    if (error instanceof Exit) return error.exitCode;
    if (error instanceof ClickException) {
      process.stderr.write(formatError(error));
      return error.exitCode;
    }
    throw error;
  }
}

module.exports = { main, PROG_NAME };
