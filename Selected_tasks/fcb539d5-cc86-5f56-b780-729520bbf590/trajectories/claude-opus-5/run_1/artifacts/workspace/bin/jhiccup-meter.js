#!/usr/bin/env node
'use strict';

// jhiccup-meter: org.jhiccup.HiccupMeter as a command.

const { main } = require('../src/index');

main(process.argv.slice(2));
