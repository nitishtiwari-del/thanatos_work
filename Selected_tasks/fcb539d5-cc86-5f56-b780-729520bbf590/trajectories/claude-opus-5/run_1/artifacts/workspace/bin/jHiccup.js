#!/usr/bin/env node
'use strict';

// jHiccup: the wrapper command.

const { main } = require('../src/wrapper');

main(process.argv.slice(2));
