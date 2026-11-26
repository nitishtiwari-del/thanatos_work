/**
 * The module `node --import` loads to run jHiccup alongside an application,
 * the Node equivalent of the original's `-javaagent:jHiccup.jar="<options>"`.
 *
 * The HiccupMeter options come from the JHICCUP_AGENT_ARGS environment
 * variable, and JHICCUP_AVOID_RECURSION suppresses the meter so that a control
 * process does not start one of its own.
 */

import { agentmain } from './agent.js';

agentmain(process.env.JHICCUP_AGENT_ARGS);
