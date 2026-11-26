/**
 * The jHiccup agent. `agentmain` starts a HiccupMeter inside the process that
 * calls it, which is how `jhiccup-attach` injects jHiccup into a running
 * Node process, and how `src/preload.js` instruments a starting one.
 */

export { agentmain } from './hiccup-meter.js';
