#!/usr/bin/env node
/** `jhiccup-attach`: starts a jHiccup agent inside a running Node process. */

import { main } from '../src/hiccup-meter-attacher.js';

process.exitCode = await main(process.argv.slice(2));
