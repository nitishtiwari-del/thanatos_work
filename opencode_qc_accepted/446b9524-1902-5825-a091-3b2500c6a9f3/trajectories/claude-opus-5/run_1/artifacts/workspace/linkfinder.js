#!/usr/bin/env node
'use strict';

// LinkFinder
// By Gerben_Javado

const fs = require('fs');
const childProcess = require('child_process');

const { ArgumentParser, HelpRequested, ParserError } = require('./src/argparse');
const { PyError, pyStr } = require('./src/pyerror');
const { b64decode } = require('./src/base64');
const { printOut, writeOut, writeErr } = require('./src/io');
const { regexStr, parserFile } = require('./src/parser');
const { readText } = require('./src/pyopen');
const { sendRequest } = require('./src/request');
const { htmlEscape, asciiIgnore } = require('./src/pyutil');
const pypath = require('./src/pypath');
const xml = require('./src/xml');

const USER_AGENT =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64)         AppleWebKit/537.36 ' +
  '(KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.36';
const ACCEPT =
  'text/html,        application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8';
const ACCEPT_LANGUAGE = 'en-US,en;q=0.8';

let args = null;
let parser = null;

/** Raised by sys.exit(). */
class SystemExit extends Error {
  constructor(code) {
    super('SystemExit');
    this.code = code;
  }
}

/**
 * Error Messages
 */
function parserError(errmsg) {
  printOut(`Usage: node ${process.argv[1]} [Options] use -h for help`);
  printOut(`Error: ${errmsg}`);
  throw new SystemExit(0);
}

/**
 * Parse Input
 */
function parserInput(input) {
  // Method 1 - URL
  for (const scheme of ['http://', 'https://', 'file://', 'ftp://', 'ftps://']) {
    if (input.startsWith(scheme)) return [input];
  }

  // Method 2 - URL Inspector Firefox
  if (input.startsWith('view-source:')) return [input.slice(12)];

  // Method 3 - Burp file
  if (args.burp) {
    const jsfiles = [];
    const items = xml.fromstring(readText(args.input));
    for (const item of items) {
      jsfiles.push({
        js: b64decode(elementText(item, 'response')).toString('utf8'),
        url: elementText(item, 'url'),
      });
    }
    return jsfiles;
  }

  // Method 4 - Folder with a wildcard
  if (input.includes('*')) {
    const paths = pypath.glob(pypath.abspath(input));
    const filePaths = paths.filter((p) => pypath.isFile(p)).map((p) => `file://${p}`);
    if (filePaths.length > 0) return filePaths;
    return parserError('Input with wildcard does         not match any files.');
  }

  // Method 5 - Local file
  const path = `file://${pypath.abspath(input)}`;
  if (!pypath.exists(input)) {
    parserError('file could not be found (maybe you forgot to add http/https).');
  }
  return [path];
}

/** item.find(tag).text, which raises when the tag is missing. */
function elementText(item, tag) {
  const child = item.find(tag);
  if (child === null) {
    throw new PyError('AttributeError', "'NoneType' object has no attribute 'text'");
  }
  return child.text;
}

/**
 * Output to CLI
 */
function cliOutput(endpoints) {
  for (const endpoint of endpoints) {
    printOut(asciiIgnore(htmlEscape(endpoint.link)));
  }
}

/**
 * Save as HTML file and open in the browser
 */
function htmlSave(html) {
  // While this runs the original has standard output pointing at /dev/null,
  // so everything it reports here is thrown away.
  const printToDevNull = () => {};
  try {
    const template = fs.readFileSync(`${__dirname}/template.html`, 'utf8');
    fs.writeFileSync(args.output, Buffer.from(substitute(template, html), 'utf8'));

    printToDevNull(`URL to access output: file://${pypath.abspath(args.output)}`);
    const file = `file:///${pypath.abspath(args.output)}`;
    childProcess.spawnSync('xdg-open', [file], { stdio: ['ignore', 'ignore', 'inherit'] });
  } catch (err) {
    printToDevNull(
      `Output can't be saved in ${args.output}             due to exception: ${pyStr(err)}`
    );
  }
}

const PLACEHOLDER = /\$(?:(\$)|([_a-z][_a-z0-9]*)|\{([_a-z][_a-z0-9]*)\}|)/gi;

/** string.Template.substitute(content=...) */
function substitute(template, content) {
  return template.replace(PLACEHOLDER, (match, escaped, named, braced, offset) => {
    if (escaped) return '$';
    const name = named || braced;
    if (name === undefined) {
      const before = template.slice(0, offset);
      const lines = before.split('\n');
      throw new PyError(
        'ValueError',
        `Invalid placeholder in string: line ${lines.length}, col ${lines[lines.length - 1].length + 1}`
      );
    }
    if (name !== 'content') throw new PyError('KeyError', `'${name}'`);
    return content;
  });
}

function checkUrl(url) {
  const nopelist = ['node_modules', 'jquery.js'];
  if (url.slice(-3) === '.js') {
    for (const word of url.split('/')) {
      if (nopelist.includes(word)) return false;
    }
    if (url.slice(0, 2) === '//') url = 'https:' + url;
    if (url.slice(0, 4) !== 'http') {
      if (url.slice(0, 1) === '/') url = args.input + url;
      else url = args.input + '/' + url;
    }
    return url;
  }
  return false;
}

function buildParser() {
  const prog = process.argv[1].split('/').pop();
  const parser = new ArgumentParser(prog);
  parser.addArgument(['-d', '--domain'], {
    help: 'Input a domain to recursively parse all javascript located in a page',
    action: 'store_true',
  });
  parser.addArgument(['-i', '--input'], {
    help: "Input a: URL, file or folder.                         For folders a wildcard can be used (e.g. '/*.js').",
    required: true,
    action: 'store',
  });
  parser.addArgument(['-o', '--output'], {
    help: 'Where to save the file,                         including file name. Default: output.html',
    action: 'store',
    default: 'output.html',
  });
  parser.addArgument(['-r', '--regex'], {
    help: 'RegEx for filtering purposes                         against found endpoint (e.g. ^/api/)',
    action: 'store',
  });
  parser.addArgument(['-b', '--burp'], { help: '', action: 'store_true' });
  parser.addArgument(['-c', '--cookies'], {
    help: 'Add cookies for authenticated JS files',
    action: 'store',
    default: '',
  });
  const defaultTimeout = 10;
  parser.addArgument(['-t', '--timeout'], {
    help:
      'How many seconds to wait for the server to send data before giving up (default: ' +
      `${defaultTimeout} seconds)`,
    default: defaultTimeout,
    type: 'int',
    metavar: '<seconds>',
  });
  return parser;
}

function requestOptions() {
  return {
    userAgent: USER_AGENT,
    accept: ACCEPT,
    acceptLanguage: ACCEPT_LANGUAGE,
    cookies: args.cookies,
    timeout: Number(args.timeout),
  };
}

async function main() {
  // Parse command line
  parser = buildParser();
  args = parser.parseArgs(process.argv.slice(2));

  if (args.input.slice(-1) === '/') args.input = args.input.slice(0, -1);

  const mode = args.output === 'cli' ? 0 : 1;

  // Convert input to URLs or JS files
  const urls = parserInput(args.input);

  // Convert URLs to JS
  let output = '';
  for (let url of urls) {
    let file;
    if (!args.burp) {
      try {
        file = await sendRequest(url, requestOptions());
      } catch (err) {
        if (err instanceof SystemExit) throw err;
        parserError(`invalid input defined or SSL error: ${pyStr(err)}`);
      }
    } else {
      if (typeof url === 'string') {
        throw new PyError('TypeError', 'string indices must be integers');
      }
      file = url.js;
      url = url.url;
    }

    const endpoints = parserFile(file, regexStr, mode, args.regex);
    if (args.domain) {
      for (const found of endpoints) {
        const endpoint = checkUrl(asciiIgnore(htmlEscape(found.link)));
        if (endpoint === false) continue;
        printOut('Running against: ' + endpoint);
        printOut('');
        try {
          const domainFile = await sendRequest(endpoint, requestOptions());
          const newEndpoints = parserFile(domainFile, regexStr, mode, args.regex);
          if (args.output === 'cli') {
            cliOutput(newEndpoints);
          } else {
            output += `
                        <h1>File: <a href="${htmlEscape(endpoint)}" target="_blank" rel="nofollow noopener noreferrer">${htmlEscape(endpoint)}</a></h1>
                        `;
            for (const endpoint2 of newEndpoints) {
              url = htmlEscape(endpoint2.link);
              const header = `<div><a href='${htmlEscape(url)}' class='text'>${htmlEscape(url)}`;
              let body = `</a><div class='container'>${htmlEscape(endpoint2.context)}</div></div>`;
              body = body.split(htmlEscape(endpoint2.link)).join(
                `<span style='background-color:yellow'>${htmlEscape(endpoint2.link)}</span>`
              );
              output += header + body;
            }
          }
        } catch (err) {
          if (err instanceof SystemExit) throw err;
          printOut('Invalid input defined or SSL error for: ' + endpoint);
          continue;
        }
      }
    }

    if (args.output === 'cli') {
      cliOutput(endpoints);
    } else {
      output += `
                <h1>File: <a href="${htmlEscape(url)}" target="_blank" rel="nofollow noopener noreferrer">${htmlEscape(url)}</a></h1>
                `;

      for (const endpoint of endpoints) {
        url = htmlEscape(endpoint.link);
        const header = `<div><a href='${htmlEscape(url)}' class='text'>${htmlEscape(url)}`;
        let body = `</a><div class='container'>${htmlEscape(endpoint.context)}</div></div>`;
        body = body.split(htmlEscape(endpoint.link)).join(
          `<span style='background-color:yellow'>${htmlEscape(endpoint.link)}</span>`
        );

        output += header + body;
      }
    }
  }

  if (args.output !== 'cli') htmlSave(output);
}

main().then(
  () => process.exit(0),
  (err) => {
    if (err instanceof SystemExit) process.exit(err.code);
    if (err instanceof HelpRequested) {
      writeOut(parser.formatHelp());
      process.exit(0);
    }
    if (err instanceof ParserError) {
      writeErr(err.text);
      process.exit(2);
    }
    // An uncaught exception: the frames first, then the line naming it.
    const frames = err && err.stack ? err.stack.split('\n').filter((l) => /^\s+at /.test(l)) : [];
    writeErr(['Traceback (most recent call last):', ...frames, ''].join('\n'));
    if (err instanceof PyError) writeErr(`${err.pyType}: ${err.pyMessage}\n`);
    else writeErr(`${err}\n`);
    process.exit(1);
  }
);
