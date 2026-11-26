#!/usr/bin/env node
/* eva - an easy to use calculator REPL similar to bc(1)
 * Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import { FunctionContext, evalExpr } from '../src/index.js';
import { format } from '../src/fmt.js';
import { parseArguments, EarlyExit } from '../src/cli.js';
import { runRepl } from '../src/repl.js';

const main = async () => {
  let configuration;
  try {
    configuration = parseArguments(process.argv.slice(2));
  } catch (error) {
    if (error instanceof EarlyExit) {
      process.stdout.write(error.output);
      process.exitCode = error.exitCode;
      return;
    }
    process.stderr.write(error.message);
    process.exitCode = error.exitCode;
    return;
  }

  if (configuration.input !== '') {
    // command mode //
    const ctx = new FunctionContext(configuration.angleUnit);
    try {
      const answer = evalExpr(ctx, configuration.fix, configuration.input, 0);
      process.stdout.write(`${format(configuration.base, configuration.fix, answer)}\n`);
    } catch (error) {
      process.stderr.write(`${error.toString()}\n`);
      process.exitCode = 1;
    }
    return;
  }

  // REPL mode //
  process.exitCode = await runRepl(configuration);
};

main().catch((error) => {
  process.stderr.write(`Error: ${error}\n`);
  process.exitCode = 1;
});
