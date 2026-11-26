#!/usr/bin/env node
/** `jhiccup-log-processor`: the HdrHistogram histogram log processor. */

import { main } from '../src/hdr/log-processor.js';

process.exitCode = main(process.argv.slice(2));
