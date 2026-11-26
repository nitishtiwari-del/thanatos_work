'use strict';

// Bootstrap used by jhiccup-attach to start the jHiccup agent inside another
// Node.js process, over the inspector protocol. The attacher evaluates a
// require() of this file (a CommonJS module, because the inspector's evaluate
// context cannot perform dynamic imports directly) and calls the exported
// function, which then loads the ESM agent module and starts it.

module.exports = async function jHiccupAttachBootstrap(agentFileUrl, agentArgsString) {
  const agentModule = await import(agentFileUrl);
  await agentModule.agentmain(agentArgsString);
};
