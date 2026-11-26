#!/usr/bin/env node
/**
 * The bump-my-version command line entry point, mirroring
 * `bumpversion/__main__.py`.
 */

const { cli, main } = require("../lib/bumpversion/cli.js");

try {
  process.exit(main(cli, null, null));
} catch (err) {
  // Errors that reach this point are internal errors: print the message and
  // exit with a failure status, like an unhandled exception would.
  process.stderr.write(`${err && err.stack ? err.stack : err}\n`);
  process.exit(1);
}
