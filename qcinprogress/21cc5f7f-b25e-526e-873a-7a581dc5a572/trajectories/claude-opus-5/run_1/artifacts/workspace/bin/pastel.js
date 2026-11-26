#!/usr/bin/env node
// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { argv, env, exit, stderr, stdin, stdout } from 'node:process';

import { run } from '../src/cli/main.js';
import { StdinReader, StreamWriter } from '../src/cli/streams.js';

const out = new StreamWriter(1);

exit(
  run({
    argv: argv.slice(2),
    env,
    stdoutIsTerminal: stdout.isTTY === true,
    stderrIsTerminal: stderr.isTTY === true,
    stdinIsTerminal: stdin.isTTY === true,
    stdout: out,
    stderr: new StreamWriter(2, { autoFlush: true, flushBefore: out }),
    stdin: new StdinReader(),
  }),
);
