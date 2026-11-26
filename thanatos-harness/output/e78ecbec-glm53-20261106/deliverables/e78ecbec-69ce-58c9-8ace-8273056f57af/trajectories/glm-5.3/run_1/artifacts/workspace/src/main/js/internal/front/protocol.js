/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.  The ASF licenses this file to You under the
  Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The protocol the command and the front end share: the front end's own error, the writers the library prints to and
 * the text they hold.
 */

/**
 * The error the front end raises for a request it cannot read or a member it cannot accept. It aborts the request
 * where it is found, so results computed before it are not reported.
 */
export class RequestError extends Error {
  /**
   * Constructs the error of a request the front end rejects.
   *
   * @param {string} message the message the error reports
   */
  constructor(message) {
    super(message);
    this.name = 'RequestError';
  }
}

/**
 * An error the front end raises for a state the runtime rejects, which the response reports as the state the
 * original's runtime reports.
 */
export class IllegalStateException extends Error {
  /**
   * Constructs the error of a state the runtime rejects.
   *
   * @param {string} message the message the error reports
   */
  constructor(message) {
    super(message);
    this.name = 'IllegalStateException';
  }
}

/**
 * An error the front end raises when a spec the request builds throws, so the whole request becomes the error
 * response of the exception the spec threw.
 */
export class Wrapped extends Error {
  #cause;

  /**
   * Constructs the error of a spec that threw.
   *
   * @param {*} cause the exception the spec threw
   */
  constructor(cause) {
    super(cause instanceof Error ? cause.message : String(cause));
    this.name = 'Wrapped';
    this.#cause = cause;
  }

  /** The exception the spec threw. */
  get cause() {
    return this.#cause;
  }
}

/**
 * Answers a writer that collects the text written to it, as a {@code StringWriter} does.
 *
 * @returns {Object} the writer, with {@code append} and {@code toString}
 */
export function stringWriter() {
  let text = '';
  return {
    append(value) {
      text += `${value}`;
      return this;
    },
    toString() {
      return text;
    },
  };
}

/**
 * Answers a print writer over a string writer, as the runtime's {@code PrintWriter} does.
 *
 * @param {Object} [writer] the string writer it writes to, or a new one
 * @returns {Object} the print writer, with {@code print}, {@code println} and {@code flush}, whose
 *          {@code writer} is the string writer it writes to
 */
export function printWriter(writer = stringWriter()) {
  return {
    writer,
    print(value) {
      writer.append(`${value}`);
    },
    println(value) {
      writer.append(value === undefined || value === null ? '\n' : `${value}\n`);
    },
    flush() {
      // the string writer the print writer writes to holds the text already
    },
    toString() {
      return writer.toString();
    },
  };
}

/**
 * Answers a print stream that collects the text written to it, as the runtime's {@code PrintStream} over a
 * {@code ByteArrayOutputStream} does: every unpaired surrogate becomes the question mark the default charset's
 * encoder writes for it.
 *
 * @returns {Object} the stream, with {@code print}, {@code println} and {@code flush}
 */
export function printStream() {
  let text = '';
  return {
    print(value) {
      text += encodePrintable(`${value}`);
    },
    println(value) {
      text += `${encodePrintable(value === undefined ? '' : `${value}`)}\n`;
    },
    flush() {
      // the buffer the stream writes to holds the text already
    },
    toString() {
      return text;
    },
  };
}

/**
 * Answers the text the default charset's encoder writes for a string, whose unpaired surrogates become question
 * marks.
 *
 * @param {string} value the string
 * @returns {string} the encoded text
 */
function encodePrintable(value) {
  let text = '';
  for (let i = 0; i < value.length; i++) {
    const code = value.charCodeAt(i);
    if (code >= 0xd800 && code <= 0xdbff) {
      const next = i + 1 < value.length ? value.charCodeAt(i + 1) : 0;
      if (next >= 0xdc00 && next <= 0xdfff) {
        text += value.substring(i, i + 2);
        i++;
      } else {
        text += '?';
      }
    } else if (code >= 0xdc00 && code <= 0xdfff) {
      text += '?';
    } else {
      text += value.charAt(i);
    }
  }
  return text;
}

/**
 * Answers the writer the system output of the library writes to, which the front end sets for each request.
 *
 * @param {function(string)} writer the writer that takes the text the system output writes
 * @returns {Object} the output, with an {@code append} method
 */
export function systemOutput(writer) {
  return {
    append(value) {
      writer(`${value}`);
      return this;
    },
  };
}
