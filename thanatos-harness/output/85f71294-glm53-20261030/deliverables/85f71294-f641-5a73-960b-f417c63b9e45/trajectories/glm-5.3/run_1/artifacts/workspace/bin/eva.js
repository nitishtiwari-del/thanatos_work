#!/usr/bin/env node
/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { EarlyExit, UsageError, parseArguments } from '../src/cli.js';
import { FunctionContext, evalExpr } from '../src/index.js';
import { format } from '../src/fmt.js';
import { runRepl } from '../src/repl.js';

/**
 * Evaluate the expression of the command line once, print its result and
 * report a failure of the evaluation on stderr.
 *
 * @param {{fix: number, base: number, input: string}} config
 * @param {FunctionContext} ctx
 * @returns {number} exit code
 */
function commandMode(config, ctx) {
  try {
    const ans = evalExpr(ctx, config.fix, config.input, 0);
    process.stdout.write(`${format(config.base, config.fix, ans)}\n`);
    return 0;
  } catch (error) {
    process.stderr.write(`${error.message}\n`);
    return 1;
  }
}

/**
 * Run the program: evaluate the expression the command line gave once, or
 * start the REPL when it did not.
 *
 * @returns {Promise<number>} exit code
 */
async function main() {
  const config = parseArguments(process.argv.slice(2));
  const ctx = new FunctionContext(config.angleUnit);
  if (config.input === '') {
    return runRepl(config, ctx);
  }
  return commandMode(config, ctx);
}

try {
  process.exitCode = await main();
} catch (error) {
  if (error instanceof EarlyExit) {
    process.stdout.write(error.output);
    process.exitCode = error.exitCode;
  } else if (error instanceof UsageError) {
    process.stderr.write(error.message);
    process.exitCode = error.exitCode;
  } else {
    throw error;
  }
}
