'use strict';

// Loading this module starts jHiccup in the process:
//
//   node --import <jHiccup>/src/preload.js myApplication.js
//
// with the HiccupMeter options taken from JHICCUP_AGENT_ARGS. It is the
// equivalent of "java -javaagent:jHiccup.jar=<options>", and runs before the
// application does.

const { premain } = require('./agent');
const { AGENT_ARGS_VARIABLE } = require('./index');

premain(process.env[AGENT_ARGS_VARIABLE]);
