'use strict';

// Port of jHiccup's org.jhiccup.HiccupMeterAttacher: attach to another Node.js
// process and launch the jHiccup agent in it.
//
// The original attaches to a JVM and loads the agent jar. The Node.js
// equivalent uses the inspector: the target process is asked (with SIGUSR1)
// to open its inspector, and the agent is started there over the debugger
// protocol with Runtime.evaluate.

import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
import { HiccupMeterConfiguration, defaultHiccupLogFileName } from './hiccupmeter.js';
import { systemExit } from './java/system.js';

// The bootstrap module that the inspector's require() loads in the target:
const bootstrapFile = path.join(path.dirname(new URL(import.meta.url).pathname),
  'attach-bootstrap.cjs');

const ATTACH_TIMEOUT_MS = 5000;

function processExists(pid) {
  try {
    process.kill(pid, 0);
    return true;
  } catch (e) {
    return e.code === 'EPERM'; // exists but not ours
  }
}

function sameUser(pid) {
  try {
    const stat = fs.readFileSync('/proc/' + pid + '/status', 'utf8');
    const m = /^Uid:\s+(\d+)/m.exec(stat);
    if (m) {
      return Number(m[1]) === process.getuid();
    }
  } catch (e) { /* not readable */ }
  return true;
}

function listeningPortsOfPid(pid) {
  // Listening TCP ports owned by the given process, found by correlating the
  // process's socket inodes with /proc/net/tcp.
  const inodes = new Set();
  let entries;
  try {
    entries = fs.readdirSync('/proc/' + pid + '/fd');
  } catch (e) {
    return [];
  }
  for (const entry of entries) {
    try {
      const target = fs.readlinkSync('/proc/' + pid + '/fd/' + entry);
      const m = /^socket:\[(\d+)\]$/.exec(target);
      if (m) inodes.add(m[1]);
    } catch (e) { /* gone */ }
  }
  const ports = [];
  for (const file of ['/proc/net/tcp', '/proc/net/tcp6']) {
    let text;
    try {
      text = fs.readFileSync(file, 'utf8');
    } catch (e) {
      continue;
    }
    for (const line of text.split('\n').slice(1)) {
      const f = line.trim().split(/\s+/);
      if (f.length < 10) continue;
      if (f[3] !== '0A') continue; // LISTEN
      if (!inodes.has(f[9])) continue;
      ports.push(parseInt(f[1].split(':')[1], 16));
    }
  }
  return ports;
}

function httpGetJson(port, pathSuffix, timeoutMs) {
  return new Promise((resolve, reject) => {
    const req = http.get({
      host: '127.0.0.1',
      port,
      path: pathSuffix,
      timeout: timeoutMs,
    }, (res) => {
      let body = '';
      res.setEncoding('utf8');
      res.on('data', (chunk) => { body += chunk; });
      res.on('end', () => {
        try {
          resolve(JSON.parse(body));
        } catch (e) {
          reject(e);
        }
      });
    });
    req.on('timeout', () => {
      req.destroy(new Error('timeout'));
    });
    req.on('error', (e) => reject(e));
  });
}

function sleepMs(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

// Find the inspector of a process that was just asked to open one: returns
// the web socket debugger url.
async function findInspector(pid) {
  const before = new Set(listeningPortsOfPid(pid));
  // Ask the process to start its inspector (Node.js opens it on SIGUSR1):
  try {
    process.kill(pid, 'SIGUSR1');
  } catch (e) {
    throw new Error('signal failed');
  }
  const deadline = Date.now() + ATTACH_TIMEOUT_MS;
  while (Date.now() < deadline) {
    await sleepMs(50);
    const candidates = listeningPortsOfPid(pid).filter((p) => !before.has(p));
    if (candidates.length === 0) {
      // (if the process already had an inspector, it will not open a new one)
      for (const p of before) candidates.push(p);
    }
    for (const port of candidates) {
      try {
        const targets = await httpGetJson(port, '/json/list', 500);
        if (targets && targets.length > 0 && targets[0].webSocketDebuggerUrl) {
          return targets[0].webSocketDebuggerUrl;
        }
      } catch (e) { /* not the inspector (yet) */ }
    }
  }
  throw new Error('inspector not found');
}

// Evaluate an expression in the target process, waiting for the result.
async function inspectorEvaluate(wsUrl, expression) {
  return new Promise((resolve, reject) => {
    let ws;
    try {
      ws = new WebSocket(wsUrl);
    } catch (e) {
      reject(e);
      return;
    }
    let done = false;
    const finish = (err, result) => {
      if (done) return;
      done = true;
      try { ws.close(); } catch (e) { /* ignore */ }
      if (err) reject(err); else resolve(result);
    };
    setTimeout(() => finish(new Error('evaluate timeout')), ATTACH_TIMEOUT_MS);
    ws.addEventListener('error', () => finish(new Error('websocket error')));
    ws.addEventListener('close', () => finish(new Error('websocket closed')));
    ws.addEventListener('message', (event) => {
      let msg;
      try {
        msg = JSON.parse(event.data);
      } catch (e) {
        return;
      }
      if (msg.id !== 1) return;
      if (msg.error) {
        finish(new Error(msg.error.message || 'evaluate error'));
      } else {
        finish(null, msg.result);
      }
    });
    ws.addEventListener('open', () => {
      ws.send(JSON.stringify({
        id: 1,
        method: 'Runtime.evaluate',
        params: {
          expression,
          awaitPromise: true,
          returnByValue: true,
          includeCommandLineAPI: true,
        },
      }));
    });
  });
}

// The target process must be a Node.js process we may signal:
function looksLikeNodeProcess(pid) {
  try {
    const exe = fs.readlinkSync('/proc/' + pid + '/exe');
    return /node(\.exe)?$/.test(path.basename(exe));
  } catch (e) {
    try {
      const cmdline = fs.readFileSync('/proc/' + pid + '/cmdline', 'utf8');
      return /node/.test(cmdline.split('\0')[0]);
    } catch (e2) {
      return false;
    }
  }
}

export async function attacherMain(args) {
  const config = new HiccupMeterConfiguration(args, defaultHiccupLogFileName);

  if (config.error) {
    systemExit(1);
  }

  if (!config.attachToProcess) {
    process.stderr.write('HiccupMeterAttacher: must be used with -p option.\n');
    systemExit(1);
  }

  // We are supposed to attach to another process and launch a jHiccup agent
  // there, not here.
  if (config.verbose) {
    process.stdout.write('Attaching to process ' + config.pidOfProcessToAttachTo +
      ' and launching jHiccup agent from jar ' + config.agentJarFileName +
      ' with args: ' + config.agentArgs + '\n');
  }

  const pid = Number(config.pidOfProcessToAttachTo);
  try {
    if (!Number.isInteger(pid) || !processExists(pid)) {
      throw new Error('no such process');
    }
    if (!sameUser(pid)) {
      throw new Error('process is not owned by this user');
    }
    if (!looksLikeNodeProcess(pid)) {
      throw new Error('not a Node.js process');
    }
    const agentFile = path.resolve(config.agentJarFileName);
    const wsUrl = await findInspector(pid);
    // The inspector's evaluate context cannot perform dynamic imports, but a
    // module that require() loads can. The committed bootstrap loads the agent:
    const expression =
      'require(' + JSON.stringify(bootstrapFile) + ')(' +
      JSON.stringify(pathToFileURL(agentFile).href) + ', ' +
      JSON.stringify(config.agentArgs) + ').then(() => "jHiccup agent started")';
    await inspectorEvaluate(wsUrl, expression);
    systemExit(0);
  } catch (ex) {
    if (ex && ex.name === 'java.lang.SystemExit') {
      throw ex;
    }
    // The original prints the stack trace of the attach failure and exits 1:
    process.stderr.write(
      'com.sun.tools.attach.AttachNotSupportedException: ' +
      'Unable to open socket file: target process not responding or HotSpot VM not loaded\n');
    systemExit(1);
  }
}
