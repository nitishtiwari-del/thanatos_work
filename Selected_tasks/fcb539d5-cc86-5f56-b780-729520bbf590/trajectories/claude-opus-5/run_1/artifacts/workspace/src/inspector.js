'use strict';

// A minimal Chrome DevTools Protocol client: enough to make a running Node.js
// process evaluate an expression. This is how jHiccup attaches its agent to an
// already running process, the way HiccupMeterAttacher uses the JVM attach API.

const net = require('node:net');
const http = require('node:http');
const crypto = require('node:crypto');

const INSPECTOR_HOST = '127.0.0.1';
const INSPECTOR_PORT = 9229;

function httpGetJson(port, requestPath, timeoutMillis) {
  return new Promise((resolve, reject) => {
    const request = http.get({
      host: INSPECTOR_HOST, port, path: requestPath, timeout: timeoutMillis,
    }, (response) => {
      let body = '';
      response.setEncoding('utf8');
      response.on('data', (chunk) => {
        body += chunk;
      });
      response.on('end', () => {
        try {
          resolve(JSON.parse(body));
        } catch (error) {
          reject(error);
        }
      });
    });
    request.on('timeout', () => request.destroy(new Error('inspector request timed out')));
    request.on('error', reject);
  });
}

function sleep(millis) {
  return new Promise((resolve) => setTimeout(resolve, millis));
}

/** Waits for the inspector of the signalled process to accept connections. */
async function waitForDebuggerUrl(port, deadline) {
  for (;;) {
    try {
      const targets = await httpGetJson(port, '/json/list', 1000);
      const target = targets.find((candidate) => candidate.webSocketDebuggerUrl);
      if (target) {
        return target.webSocketDebuggerUrl;
      }
    } catch (error) {
      // The inspector may not be listening yet.
    }
    if (Date.now() >= deadline) {
      return null;
    }
    await sleep(100);
  }
}

function openWebSocket(url) {
  const { hostname, port, pathname } = new URL(url);
  const key = crypto.randomBytes(16).toString('base64');
  return new Promise((resolve, reject) => {
    const socket = net.connect({ host: hostname, port: Number(port) }, () => {
      socket.write(`GET ${pathname} HTTP/1.1\r\n`
        + `Host: ${hostname}:${port}\r\n`
        + 'Upgrade: websocket\r\n'
        + 'Connection: Upgrade\r\n'
        + `Sec-WebSocket-Key: ${key}\r\n`
        + 'Sec-WebSocket-Version: 13\r\n\r\n');
    });
    let handshake = Buffer.alloc(0);
    const onData = (chunk) => {
      handshake = Buffer.concat([handshake, chunk]);
      const end = handshake.indexOf('\r\n\r\n');
      if (end < 0) {
        return;
      }
      socket.removeListener('data', onData);
      const header = handshake.subarray(0, end).toString('latin1');
      if (!/^HTTP\/1\.1 101/.test(header)) {
        socket.destroy();
        reject(new Error(`inspector handshake failed: ${header.split('\r\n')[0]}`));
        return;
      }
      socket.unshift(handshake.subarray(end + 4));
      resolve(socket);
    };
    socket.on('data', onData);
    socket.on('error', reject);
  });
}

function encodeTextFrame(text) {
  const payload = Buffer.from(text, 'utf8');
  const mask = crypto.randomBytes(4);
  let header;
  if (payload.length < 126) {
    header = Buffer.from([0x81, 0x80 | payload.length]);
  } else if (payload.length < 65536) {
    header = Buffer.alloc(4);
    header[0] = 0x81;
    header[1] = 0x80 | 126;
    header.writeUInt16BE(payload.length, 2);
  } else {
    header = Buffer.alloc(10);
    header[0] = 0x81;
    header[1] = 0x80 | 127;
    header.writeBigUInt64BE(BigInt(payload.length), 2);
  }
  const masked = Buffer.from(payload);
  for (let index = 0; index < masked.length; index++) {
    masked[index] ^= mask[index % 4];
  }
  return Buffer.concat([header, mask, masked]);
}

/** Reads complete, unfragmented server frames out of a growing buffer. */
function decodeFrames(buffer) {
  const messages = [];
  let offset = 0;
  for (;;) {
    if (buffer.length - offset < 2) {
      break;
    }
    const opcode = buffer[offset] & 0x0f;
    let length = buffer[offset + 1] & 0x7f;
    let headerLength = 2;
    if (length === 126) {
      if (buffer.length - offset < 4) {
        break;
      }
      length = buffer.readUInt16BE(offset + 2);
      headerLength = 4;
    } else if (length === 127) {
      if (buffer.length - offset < 10) {
        break;
      }
      length = Number(buffer.readBigUInt64BE(offset + 2));
      headerLength = 10;
    }
    if (buffer.length - offset < headerLength + length) {
      break;
    }
    const payload = buffer.subarray(offset + headerLength, offset + headerLength + length);
    if (opcode === 0x1) {
      messages.push(payload.toString('utf8'));
    }
    offset += headerLength + length;
  }
  return { messages, rest: buffer.subarray(offset) };
}

/**
 * Makes the process listening on the inspector port evaluate an expression.
 * Returns the protocol result, or throws if the process cannot be reached.
 */
async function evaluateInProcess(expression, deadline, port = INSPECTOR_PORT) {
  const url = await waitForDebuggerUrl(port, deadline);
  if (url === null) {
    return null;
  }
  const socket = await openWebSocket(url);
  try {
    return await new Promise((resolve, reject) => {
      let buffer = Buffer.alloc(0);
      socket.on('data', (chunk) => {
        buffer = Buffer.concat([buffer, chunk]);
        const { messages, rest } = decodeFrames(buffer);
        buffer = rest;
        for (const message of messages) {
          const parsed = JSON.parse(message);
          if (parsed.id === 1) {
            resolve(parsed);
          }
        }
      });
      socket.on('error', reject);
      socket.on('close', () => reject(new Error('inspector connection closed')));
      socket.write(encodeTextFrame(JSON.stringify({
        id: 1,
        method: 'Runtime.evaluate',
        params: { expression, awaitPromise: false, includeCommandLineAPI: true },
      })));
    });
  } finally {
    socket.destroy();
  }
}

module.exports = { evaluateInProcess, INSPECTOR_PORT };
