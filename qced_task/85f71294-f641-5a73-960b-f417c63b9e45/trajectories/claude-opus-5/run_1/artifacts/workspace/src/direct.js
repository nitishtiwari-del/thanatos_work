/* Reading lines without line editing, rustyline's `readline_direct`: used when
 * stdin is not a terminal and for the terminals it does not support. */

import { graphemes } from './unicode.js';

const NEWLINE = 0x0a;
const BACKSPACE = '\u0008';

const DECODER = new TextDecoder('utf-8', { fatal: true });

/** Drop every backspace together with the grapheme cluster before it. */
function applyBackspace(text) {
  const clusters = [];
  for (const cluster of graphemes(text)) {
    if (cluster === BACKSPACE) {
      clusters.pop();
    } else {
      clusters.push(cluster);
    }
  }
  return clusters.join('');
}

/** Turn one raw line into an event, as `read_line` followed by trimming does. */
function lineEvent(data) {
  let end = data.length;
  if (end > 0 && data[end - 1] === NEWLINE) {
    end -= 1;
    if (end > 0 && data[end - 1] === 0x0d) {
      end -= 1;
    }
  }
  let text;
  try {
    text = DECODER.decode(data.subarray(0, end));
  } catch (error) {
    if (!(error instanceof TypeError)) {
      throw error;
    }
    return {
      kind: 'error',
      message: 'Io(Error { kind: InvalidData, message: "stream did not contain valid UTF-8" })',
    };
  }
  return { kind: 'line', line: applyBackspace(text) };
}

/**
 * Read lines from `input` until the end of the input.
 *
 * `prompt` is written before every read when it is not `null`.
 */
export async function* readLines(input, write, prompt) {
  const chunks = input[Symbol.asyncIterator]();
  let buffer = Buffer.alloc(0);
  let ended = false;
  try {
    for (;;) {
      if (prompt !== null) {
        write(prompt);
      }
      while (buffer.indexOf(NEWLINE) === -1 && !ended) {
        const { value, done } = await chunks.next();
        if (done) {
          ended = true;
        } else {
          buffer = Buffer.concat([buffer, value]);
        }
      }
      const newline = buffer.indexOf(NEWLINE);
      if (newline === -1 && buffer.length === 0) {
        return;
      }
      const end = newline === -1 ? buffer.length : newline + 1;
      const line = buffer.subarray(0, end);
      buffer = buffer.subarray(end);
      yield lineEvent(line);
    }
  } finally {
    input.pause();
    input.destroy();
  }
}
