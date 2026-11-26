#!/usr/bin/env node
/** `jHiccup`: runs a command with the jHiccup agent loaded. */

import { main } from '../src/jhiccup.js';

process.exitCode = await main(process.argv.slice(2));
