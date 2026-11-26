#!/usr/bin/env node
/** `jhiccup-idle`: an idle workload, useful for demonstrating the wrapper. */

import { main } from '../src/idle.js';

process.exitCode = await main(process.argv.slice(2));
