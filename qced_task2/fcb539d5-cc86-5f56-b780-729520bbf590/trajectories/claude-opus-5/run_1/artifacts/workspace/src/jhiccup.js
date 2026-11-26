/**
 * Port of the original `jHiccup` launcher script: a wrapper that runs a
 * command with the jHiccup agent loaded, or attaches jHiccup to an already
 * running process.
 */

import { spawn } from 'node:child_process';
import os from 'node:os';
import { fileURLToPath } from 'node:url';

import { AGENT_FILE } from './hiccup-meter.js';
import { stdout, stderr } from './java/printstream.js';
import { main as attacherMain } from './hiccup-meter-attacher.js';

/** The version the launcher script reports. */
const JHICCUP_VERSION = '2.0.10';

const PRELOAD_FILE = fileURLToPath(new URL('./preload.js', import.meta.url));

const FLAG_ARGS = new Set(['-v', '-0', '-c', '-o']);
const VALUE_ARGS = new Set(['-d', '-t', '-i', '-r', '-l', '-p']);

const USAGE = [
  'Usage:',
  '  jHiccup [-d startupDelayMsec] [-t runTimeMsec] [-i recordingIntervalMsec] [-l logname]',
  '               [-r sampleResolutionMsec] [-c] [-p pidOfProcessToAttachTo]',
  '  or:',
  '  jHiccup [-d startupDelayMsec] [-t runTimeMsec] [-i recordingIntervalMsec] [-l logname]',
  '               [-r sampleResolutionMsec] [-c] <java command line>',
  'Where:',
  ' -l logname                Sets the log files to <logname> and <logname>.hgrm',
  '                           (default <logname> is "hiccup.yymmdd.hhmm.pid") ',
  '                           (replaces occurrences of %pid and %date with appropriate info)',
  ' -o                        Output log files in CSV format',
  ' -c                        Concurrently start a control process to record hiccups',
  '                           experienced by an Idle load running on a separate jvm',
  '                           in log files <logname>.c and <logname>.c.hgrm',
  ' -p pidOfProcessToAttachTo Attach to the process with given pid and inject jHiccup as an agent',
  '                           (no default)',
  ' -d startupDelayMsec       Sets the delay, in milliseconds before sampling starts',
  '                           (default 0)',
  ' -t runTimeMsec            Limit measurement and logging time',
  '                           (default 0, for infinite)',
  ' -0                        Start logfile timestamps at 0 (as opposed to JVM uptime at start point)',
  '                           (default off)',
  ' -i recordingIntervalMsec  Sets the reporting interval in milliseconds',
  '                           (default 5000)',
  ' -r sampleResolutionMsec   Sets the sampling resolution in milliseconds',
  '                           (default 1)',
  ' -v                        Verbose output',
];

/** Splits the command line into jHiccup options and the command to run. */
function splitCommandLine(args) {
  const jHiccupArgs = [];
  const commandArgs = [];
  let readingValue = false;
  let command = null;
  for (const arg of args) {
    if (command === null) {
      if (readingValue) {
        jHiccupArgs.push(arg);
        readingValue = false;
      } else if (FLAG_ARGS.has(arg)) {
        jHiccupArgs.push(arg);
      } else if (arg.startsWith('-')) {
        jHiccupArgs.push(arg);
        readingValue = true;
      } else {
        command = arg;
      }
    } else {
      commandArgs.push(arg);
    }
  }
  return { jHiccupArgs, command, commandArgs };
}

/** Parses the collected jHiccup options the way the launcher script does. */
function parseJHiccupArgs(jHiccupArgs) {
  const options = {
    delay: null,
    runTime: null,
    interval: null,
    resolution: null,
    logName: null,
    pid: null,
    controlProcess: false,
    startTimeAtZero: false,
    logFormatCsv: false,
    verbose: false,
  };
  const valueFor = {
    '-d': 'delay',
    '-t': 'runTime',
    '-i': 'interval',
    '-r': 'resolution',
    '-l': 'logName',
    '-p': 'pid',
  };
  let pendingOption = null;
  let parseError = false;
  for (const arg of jHiccupArgs) {
    if (pendingOption !== null) {
      options[valueFor[pendingOption]] = arg;
      pendingOption = null;
    } else if (VALUE_ARGS.has(arg)) {
      pendingOption = arg;
    } else if (arg === '-c') options.controlProcess = true;
    else if (arg === '-0') options.startTimeAtZero = true;
    else if (arg === '-o') options.logFormatCsv = true;
    else if (arg === '-v') {
      options.verbose = true;
      stdout.println(`jHiccup version ${JHICCUP_VERSION}`);
    } else parseError = true;
  }
  if (pendingOption !== null) parseError = true;
  return { options, parseError };
}

/** The HiccupMeter option string the launcher passes to the agent. */
function agentOptionString(options) {
  let text = '';
  if (options.delay !== null) text += `-d ${options.delay} `;
  if (options.runTime !== null) text += `-t ${options.runTime} `;
  if (options.interval !== null) text += `-i ${options.interval} `;
  if (options.resolution !== null) text += `-r ${options.resolution} `;
  if (options.logName !== null) text += `-l ${options.logName} `;
  if (options.startTimeAtZero) text += '-0 ';
  if (options.logFormatCsv) text += '-o ';
  if (options.controlProcess) text += '-c ';
  if (options.verbose) text += '-v ';
  return text;
}

function printUsage(args) {
  stdout.println(args.join(' '));
  stdout.println(`jHiccup version ${JHICCUP_VERSION}`);
  for (const line of USAGE) stdout.println(line);
}

function runCommand(command, commandArgs, javaAgentOptions, verbose) {
  const childArgs = ['--import', PRELOAD_FILE, ...commandArgs];
  if (verbose) {
    stdout.println(`jHiccup executing: ${command} ${childArgs.join(' ')}`);
  }
  return new Promise((resolve) => {
    const child = spawn(command, childArgs, {
      stdio: 'inherit',
      env: { ...process.env, JHICCUP_AGENT_ARGS: javaAgentOptions },
    });
    child.on('error', (e) => {
      stderr.println(`jHiccup: ${command}: ${e.code === 'ENOENT' ? 'not found' : e.message}`);
      resolve(127);
    });
    child.on('exit', (code, signal) =>
      resolve(signal === null ? code : 128 + (os.constants.signals[signal] ?? 0)),
    );
  });
}

/** The `jHiccup` command. */
async function main(args) {
  const { jHiccupArgs, command, commandArgs } = splitCommandLine(args);
  const { options, parseError } = parseJHiccupArgs(jHiccupArgs);

  // A command and a -p option are mutually exclusive.
  if (parseError || (command !== null && options.pid !== null)) {
    printUsage(args);
    return 255;
  }

  const agentOptions = agentOptionString(options);

  if (options.pid !== null) {
    const attacherArgs = [
      ...agentOptions.trimEnd().split(' ').filter((part) => part !== ''),
      '-j',
      AGENT_FILE,
      '-p',
      options.pid,
    ];
    if (options.verbose) {
      stdout.println(`jHiccup executing: jhiccup-attach ${attacherArgs.join(' ')}`);
    }
    return attacherMain(attacherArgs);
  }

  if (command === null) {
    stderr.println('jHiccup: no command to run and no -p pidOfProcessToAttachTo given');
    return 127;
  }

  return runCommand(command, commandArgs, agentOptions, options.verbose);
}

export { main, splitCommandLine, parseJHiccupArgs, agentOptionString, JHICCUP_VERSION };
