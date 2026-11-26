/**
 * Port of `org.jhiccup.HiccupMeterAttacher`: attaches to another process and
 * starts a jHiccup agent inside it.
 *
 * Java uses the JVM attach API; the equivalent for a running Node process is
 * its inspector, which `SIGUSR1` opens, so the agent module is loaded through
 * an inspector `Runtime.evaluate` call.
 */

import { HiccupMeterConfiguration, defaultHiccupLogFileName } from './hiccup-meter.js';
import { stdout, stderr } from './java/printstream.js';

const INSPECTOR_HOST = '127.0.0.1';
const INSPECTOR_PORT = 9229;
const ATTACH_TIMEOUT_MS = 10000;

const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function inspectorWebSocketUrl(deadline) {
  for (;;) {
    try {
      const response = await fetch(`http://${INSPECTOR_HOST}:${INSPECTOR_PORT}/json/list`);
      const targets = await response.json();
      const target = targets.find((t) => t.webSocketDebuggerUrl);
      if (target) return target.webSocketDebuggerUrl;
    } catch {
      // The inspector is not listening yet.
    }
    if (Date.now() > deadline) throw new Error('timed out waiting for the inspector to open');
    await delay(50);
  }
}

function evaluateInTarget(webSocketUrl, expression) {
  return new Promise((resolve, reject) => {
    const socket = new WebSocket(webSocketUrl);
    socket.addEventListener('error', () => reject(new Error('inspector connection failed')));
    socket.addEventListener('open', () => {
      socket.send(
        JSON.stringify({
          id: 1,
          method: 'Runtime.evaluate',
          params: { expression, awaitPromise: true, includeCommandLineAPI: true },
        }),
      );
    });
    socket.addEventListener('message', (event) => {
      const message = JSON.parse(event.data);
      if (message.id !== 1) return;
      socket.close();
      if (message.error) reject(new Error(message.error.message));
      else if (message.result && message.result.exceptionDetails) {
        reject(new Error(message.result.exceptionDetails.text));
      } else resolve();
    });
  });
}

/** Starts the agent inside the running Node process with the given pid. */
async function attach(pid, agentFileName, agentArgs) {
  process.kill(Number(pid), 'SIGUSR1');
  const webSocketUrl = await inspectorWebSocketUrl(Date.now() + ATTACH_TIMEOUT_MS);
  // An inspector evaluation has no dynamic import callback, so the agent is
  // loaded through a require created from Node's own module builtin.
  const expression =
    `process.getBuiltinModule('module').createRequire(${JSON.stringify(agentFileName)})` +
    `(${JSON.stringify(agentFileName)}).agentmain(${JSON.stringify(agentArgs)})`;
  await evaluateInTarget(webSocketUrl, expression);
}

/** `HiccupMeterAttacher.main`. */
async function main(args) {
  const config = new HiccupMeterConfiguration(args, defaultHiccupLogFileName);

  if (config.error) return 1;

  if (!config.attachToProcess) {
    stderr.println('HiccupMeterAttacher: must be used with -p option.');
    return 1;
  }

  try {
    if (config.verbose) {
      stdout.println(
        `Attaching to process ${config.pidOfProcessToAttachTo} and launching jHiccup agent` +
          ` from jar ${config.agentJarFileName} with args: ${config.agentArgs}`,
      );
    }
    await attach(config.pidOfProcessToAttachTo, config.agentJarFileName, config.agentArgs);
    return 0;
  } catch (e) {
    stderr.println(`HiccupMeterAttacher: failed to attach to process ${config.pidOfProcessToAttachTo}: ${e.message}`);
    return 1;
  }
}

export { main, attach };
