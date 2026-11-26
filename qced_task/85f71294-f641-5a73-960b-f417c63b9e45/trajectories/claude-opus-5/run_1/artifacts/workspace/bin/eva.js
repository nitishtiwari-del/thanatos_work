#!/usr/bin/env node
/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { CalcError } from '../src/error.js';
import { EarlyExit, UsageError, parseArguments } from '../src/cli.js';
import { FunctionContext } from '../src/lex.js';
import { evalExpr } from '../src/index.js';
import { format } from '../src/fmt.js';
import { runRepl } from '../src/repl.js';

/** Command mode: evaluate the expression once and print the result. */
function runCommand({ angleUnit, fix, base, input }) {
  const ctx = new FunctionContext(angleUnit);
  try {
    const ans = evalExpr(ctx, fix, input, 0);
    process.stdout.write(`${format(base, fix, ans)}\n`);
  } catch (error) {
    if (!(error instanceof CalcError)) {
      throw error;
    }
    process.stderr.write(`${error.toString()}\n`);
    process.exitCode = 1;
  }
}

async function main() {
  let configuration;
  try {
    configuration = parseArguments(process.argv.slice(2));
  } catch (error) {
    if (error instanceof EarlyExit) {
      process.stdout.write(error.output);
      return;
    }
    if (error instanceof UsageError) {
      process.stderr.write(error.message);
      process.exitCode = error.exitCode;
      return;
    }
    throw error;
  }
  if (configuration.input !== '') {
    runCommand(configuration);
    return;
  }
  await runRepl(configuration);
}

await main();
