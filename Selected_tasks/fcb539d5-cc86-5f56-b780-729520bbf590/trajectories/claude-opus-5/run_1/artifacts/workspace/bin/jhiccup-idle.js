#!/usr/bin/env node
'use strict';

// jhiccup-idle: org.jhiccup.Idle as a command.

const { main } = require('../src/idle');

main(process.argv.slice(2));
