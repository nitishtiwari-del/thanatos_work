'use strict';

// Preload module for `node --import <repository>/src/preload.js <script>`:
// starts jHiccup inside that Node.js process, with the HiccupMeter options
// taken from the JHICCUP_AGENT_ARGS environment variable.
//
// On a configuration error the meter's error text (which the configuration
// constructor writes to standard error) is followed by process termination
// with status 1, before the host script runs.

import { agentmain } from './agent.js';

const argsString = process.env.JHICCUP_AGENT_ARGS === undefined
  ? null
  : process.env.JHICCUP_AGENT_ARGS;

try {
  await agentmain(argsString);
} catch (e) {
  process.exit(1);
}
