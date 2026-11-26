'use strict';

// The jHiccup agent: started inside a Node.js process (the equivalent of the
// original's javaagent). src/preload.js runs this with node --import, and the
// attacher starts it over the inspector protocol.

import { agentmain } from './meter.js';

export { agentmain };

// When run directly (node src/agent.js), behave like the agent entry point:
if (process.argv[1] && process.argv[1].endsWith('agent.js')) {
  agentmain(process.env.JHICCUP_AGENT_ARGS ?? null).catch(() => process.exit(1));
}
