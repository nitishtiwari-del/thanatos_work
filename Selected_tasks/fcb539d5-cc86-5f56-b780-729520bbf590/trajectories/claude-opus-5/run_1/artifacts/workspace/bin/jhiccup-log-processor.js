#!/usr/bin/env node
'use strict';

// jhiccup-log-processor: the HdrHistogram HistogramLogProcessor, the program the
// original jHiccupLogProcessor script runs.

const { main } = require('../src/hdr/log-processor');

main(process.argv.slice(2));
