#!/usr/bin/env node
// LinkFinder
// By Gerben_Javado
'use strict';

const path = require('node:path');

const { PythonError } = require('./lib/errors');
const { ParserExit, parserError, parserInput, sendRequest } = require('./lib/input');
const { parserFile } = require('./lib/parser');
const { ArgumentParser, ExitError, pyInt } = require('./lib/pyargparse');
const { escapeHtml, toAscii, fileSection, htmlSave } = require('./lib/report');

const DEFAULT_TIMEOUT = 10;
// Indentation of the report sections, as the original lays them out
const SECTION_INDENT = 16;
const DOMAIN_SECTION_INDENT = 24;

/** The width argparse formats the help for: $COLUMNS, the terminal or 80. */
function terminalWidth() {
  const columns = Number.parseInt(process.env.COLUMNS ?? '', 10);
  if (Number.isInteger(columns) && columns > 0) {
    return columns;
  }
  return process.stdout.columns || 80;
}

function buildParser() {
  const parser = new ArgumentParser({
    prog: path.basename(process.argv[1] ?? 'linkfinder.js'),
    terminalWidth: terminalWidth(),
  });
  parser.addArgument(['-d', '--domain'], {
    help: 'Input a domain to recursively parse all javascript located in a page',
    action: 'store_true',
  });
  parser.addArgument(['-i', '--input'], {
    help: "Input a: URL, file or folder. For folders a wildcard can be used (e.g. '/*.js').",
    required: true,
    action: 'store',
  });
  parser.addArgument(['-o', '--output'], {
    help: 'Where to save the file, including file name. Default: output.html',
    action: 'store',
    default: 'output.html',
  });
  parser.addArgument(['-r', '--regex'], {
    help: 'RegEx for filtering purposes against found endpoint (e.g. ^/api/)',
    action: 'store',
  });
  parser.addArgument(['-b', '--burp'], {
    help: '',
    action: 'store_true',
  });
  parser.addArgument(['-c', '--cookies'], {
    help: 'Add cookies for authenticated JS files',
    action: 'store',
    default: '',
  });
  parser.addArgument(['-t', '--timeout'], {
    help:
      'How many seconds to wait for the server to send data before giving up (default: ' +
      `${DEFAULT_TIMEOUT} seconds)`,
    default: DEFAULT_TIMEOUT,
    type: pyInt,
    metavar: '<seconds>',
  });
  return parser;
}

/** Print the endpoints, one per line, HTML escaped and limited to ASCII. */
function cliOutput(endpoints) {
  for (const endpoint of endpoints) {
    process.stdout.write(`${toAscii(escapeHtml(endpoint.link))}\n`);
  }
}

/** The JavaScript file an endpoint found on a page points at, if any. */
function checkUrl(url, input) {
  const nopelist = ['node_modules', 'jquery.js'];
  if (url.slice(-3) !== '.js') {
    return false;
  }
  for (const word of url.split('/')) {
    if (nopelist.includes(word)) {
      return false;
    }
  }
  if (url.slice(0, 2) === '//') {
    url = 'https:' + url;
  }
  if (url.slice(0, 4) !== 'http') {
    url = url.slice(0, 1) === '/' ? input + url : `${input}/${url}`;
  }
  return url;
}

/** Scan every JavaScript file the endpoints of a page refer to. */
async function parseDomain(endpoints, args, mode) {
  let output = '';
  for (const found of endpoints) {
    const endpoint = checkUrl(toAscii(escapeHtml(found.link)), args.input);
    if (endpoint === false) {
      continue;
    }
    process.stdout.write(`Running against: ${endpoint}\n`);
    process.stdout.write('\n');
    try {
      const file = await sendRequest(endpoint, args);
      const newEndpoints = parserFile(file, { mode, moreRegex: args.regex });
      if (args.output === 'cli') {
        cliOutput(newEndpoints);
      } else {
        output += fileSection(endpoint, newEndpoints, DOMAIN_SECTION_INDENT);
      }
    } catch {
      process.stdout.write(`Invalid input defined or SSL error for: ${endpoint}\n`);
    }
  }
  return output;
}

async function main() {
  // Parse command line
  const args = buildParser().parseArgs(process.argv.slice(2));

  if (args.input.endsWith('/')) {
    args.input = args.input.slice(0, -1);
  }

  const mode = args.output === 'cli' ? 0 : 1;

  // Convert input to URLs or JS files
  const inputs = parserInput(args.input, args);

  // Convert URLs to JS
  let output = '';
  for (const input of inputs) {
    let url = input;
    let file;
    if (!args.burp) {
      try {
        file = await sendRequest(url, args);
      } catch (err) {
        parserError(`invalid input defined or SSL error: ${err.message}`);
      }
    } else {
      file = input.js;
      url = input.url;
    }

    const endpoints = parserFile(file, { mode, moreRegex: args.regex });
    if (args.domain) {
      output += await parseDomain(endpoints, args, mode);
    }

    if (args.output === 'cli') {
      cliOutput(endpoints);
    } else {
      output += fileSection(url, endpoints, SECTION_INDENT);
    }
  }

  if (args.output !== 'cli') {
    htmlSave(args.output, output);
  }
}

main().catch((err) => {
  if (err instanceof ExitError) {
    // argparse writes help to stdout and usage errors to stderr
    const stream = err.status === 0 ? process.stdout : process.stderr;
    stream.write(err.output);
    process.exitCode = err.status;
    return;
  }
  if (err instanceof ParserExit) {
    const script = path.basename(process.argv[1] ?? 'linkfinder.js');
    process.stdout.write(`Usage: node ${script} [Options] use -h for help\n`);
    process.stdout.write(`Error: ${err.message}\n`);
    return;
  }
  if (err instanceof PythonError) {
    // the original has no top level handler, so these end the run
    process.stderr.write(`${err.pythonLine}\n`);
    process.exitCode = 1;
    return;
  }
  throw err;
});
