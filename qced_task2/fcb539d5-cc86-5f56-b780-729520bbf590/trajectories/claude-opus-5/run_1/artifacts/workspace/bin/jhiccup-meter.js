#!/usr/bin/env node
/** `jhiccup-meter`: the HiccupMeter program. */

import { main } from '../src/hiccup-meter.js';

process.exitCode = await main(process.argv.slice(2));
