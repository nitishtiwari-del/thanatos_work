'use strict';

/**
 * The jHiccup agent: starts a HiccupMeter inside the process it is loaded in,
 * with the options taken from the JHICCUP_AGENT_ARGS environment variable (see
 * preload.js) or from the string an attacher passes to agentmain().
 *
 * These are the ports of org.jhiccup.HiccupMeter's premain() and agentmain().
 */

const { commonMain, AVOID_RECURSION_VARIABLE } = require('./index');
const { split } = require('./java/lang');

/** The agent option string is split the way the original splits it. */
function argumentsOf(argsString) {
  return (argsString !== null && argsString !== undefined && argsString !== '')
    ? split(argsString, /[ ,;]+/)
    : [];
}

function avoidRecursion() {
  // If this is a -c invocation, we do not want the agent to do anything.
  return process.env[AVOID_RECURSION_VARIABLE] !== undefined;
}

/** Started in an already running process (by jhiccup-attach). */
function agentmain(argsString) {
  if (avoidRecursion()) {
    return null;
  }
  return commonMain(argumentsOf(argsString), false);
}

/** Started before the application (by preload.js). */
function premain(argsString) {
  if (avoidRecursion()) {
    return null;
  }
  return commonMain(argumentsOf(argsString), true);
}

exports.agentmain = agentmain;
exports.premain = premain;
exports.argumentsOf = argumentsOf;
