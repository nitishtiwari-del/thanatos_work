#!/usr/bin/env node
'use strict';

// Command line front door for ansikit.
//
// Exit contract:
//   0  success
//   2  usage error (unknown flag, unknown subcommand, missing argument)
//   3  unknown style name; stderr names the offending token
//   4  payload path could not be read

const fs = require('fs');
const { rgbToAnsi256, adjust, paletteSlot } = require('../lib/styles');
const { measure, compose, rank, wrap } = require('../lib/render');

const COMMANDS = ['style', 'rank', 'measure', 'ansi256', 'adjust', 'slot'];

function fail(code) {
  process.exit(code);
}

function parseArgs(argv) {
  const opts = { format: 'json', command: '', rest: [], file: '' };
  let index = 0;
  while (index < argv.length) {
    const token = argv[index];
    if (token === '--format') {
      index += 1;
      if (index >= argv.length || (argv[index] !== 'json' && argv[index] !== 'text')) {
        fail(2);
      }
      opts.format = argv[index];
    } else if (token === '--file') {
      index += 1;
      if (index >= argv.length) {
        fail(2);
      }
      opts.file = argv[index];
    } else if (token.startsWith('-')) {
      fail(2);
    } else if (!opts.command) {
      opts.command = token;
    } else {
      opts.rest.push(token);
    }
    index += 1;
  }
  if (!COMMANDS.includes(opts.command)) {
    fail(2);
  }
  return opts;
}

function readPayload(opts) {
  if (opts.file) {
    try {
      return fs.readFileSync(opts.file, 'utf8');
    } catch (error) {
      process.stderr.write('ansikit: cannot read ' + opts.file + '\n');
      fail(4);
    }
  }
  return opts.rest.join(' ');
}

function jsonLine(value) {
  return JSON.stringify(value) + '\n';
}

function main() {
  const opts = parseArgs(process.argv.slice(2));

  if (opts.command === 'ansi256') {
    if (opts.rest.length < 3) {
      fail(2);
    }
    const red = Number.parseInt(opts.rest[0], 10);
    const green = Number.parseInt(opts.rest[1], 10);
    const blue = Number.parseInt(opts.rest[2], 10);
    if (!Number.isFinite(red) || !Number.isFinite(green) || !Number.isFinite(blue)) {
      fail(2);
    }
    process.stdout.write(String(rgbToAnsi256(red, green, blue)) + '\n');
    return;
  }

  if (opts.command === 'adjust') {
    if (opts.rest.length < 1) {
      fail(2);
    }
    const value = Number.parseInt(opts.rest[0], 10);
    if (!Number.isFinite(value)) {
      fail(2);
    }
    process.stdout.write(String(adjust(value)) + '\n');
    return;
  }

  if (opts.command === 'slot') {
    if (opts.rest.length < 1) {
      fail(2);
    }
    const code = Number.parseInt(opts.rest[0], 10);
    if (!Number.isFinite(code)) {
      fail(2);
    }
    process.stdout.write(String(paletteSlot(code)) + '\n');
    return;
  }

  if (opts.command === 'measure') {
    const payload = readPayload(opts);
    const report = measure(payload);
    if (opts.format === 'text') {
      process.stdout.write(
        'units=' + report.units
        + ' runes=' + report.runes
        + ' ratio=' + JSON.stringify(report.ratio)
        + '\n',
      );
      return;
    }
    process.stdout.write(jsonLine(report));
    return;
  }

  // style and rank both take a comma-separated style chain as the first arg.
  if (opts.rest.length < 1) {
    fail(2);
  }
  const names = opts.rest[0].split(',').filter(part => part.length > 0);
  let segments;
  try {
    segments = compose(names);
  } catch (error) {
    process.stderr.write('ansikit: ' + error.message + '\n');
    fail(3);
  }

  if (opts.command === 'rank') {
    process.stdout.write(jsonLine(rank(segments)));
    return;
  }

  // style: wrap the remaining args (joined by space) in the composed codes.
  const payload = opts.rest.length > 1 ? opts.rest.slice(1).join(' ') : '';
  if (opts.format === 'text') {
    const names2 = Object.keys(segments);
    process.stdout.write(names2.join(',') + ':' + payload + '\n');
    return;
  }
  process.stdout.write(jsonLine({ output: wrap(segments, payload) }));
}

main();
