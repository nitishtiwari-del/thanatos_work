#!/usr/bin/env node
'use strict';

// jhiccup-attach: org.jhiccup.HiccupMeterAttacher as a command.

const { main } = require('../src/attacher');

main(process.argv.slice(2));
