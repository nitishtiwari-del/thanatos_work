'use strict';

/**
 * jHiccup: the wrapper command. It measures platform hiccups while running
 * another program, without any change to that program:
 *
 *   jHiccup [options] node [node options] myApplication.js [arguments]
 *
 * or it attaches to an already running process:
 *
 *   jHiccup [options] -p <pid>
 *
 * A port of the original jHiccup shell script: the command line is split into
 * jHiccup options, the command, its options and the application arguments
 * exactly as the script splits it, and the derived HiccupMeter options are the
 * ones the script derives.
 */

const path = require('node:path');
const childProcess = require('node:child_process');

const io = require('./java/io');
const { AGENT_ARGS_VARIABLE, VERSION } = require('./index');

const PRELOAD_MODULE = path.join(__dirname, 'preload.js');
const AGENT_MODULE = path.join(__dirname, 'agent.js');
const ATTACHER_COMMAND = path.join(__dirname, '..', 'bin', 'jhiccup-attach.js');

const FLAG_OPTIONS = ['-v', '-0', '-c', '-o'];
const VALUE_OPTIONS = {
  '-d': 'delay', '-t': 'runTime', '-i': 'interval', '-r': 'resolution', '-l': 'logName', '-p': 'pid',
};

/** The first parsing pass of the script: jHiccup options, command, arguments. */
function splitCommandLine(args) {
  const jHiccupArgs = [];
  const commandArgs = [];
  const applicationArgs = [];
  let command = null;
  let readingValueOfOption = false;
  let readingCommandOptions = false;

  for (const arg of args) {
    if (command === null) {
      if (readingValueOfOption) {
        jHiccupArgs.push(arg);
        readingValueOfOption = false;
      } else if (FLAG_OPTIONS.includes(arg)) {
        jHiccupArgs.push(arg);
      } else if (arg.startsWith('-')) {
        jHiccupArgs.push(arg);
        readingValueOfOption = true;
      } else {
        command = arg;
        readingCommandOptions = true;
      }
    } else if (readingCommandOptions) {
      if (arg.startsWith('-')) {
        commandArgs.push(arg);
      } else {
        readingCommandOptions = false;
        applicationArgs.push(arg);
      }
    } else {
      applicationArgs.push(arg);
    }
  }
  return {
    jHiccupArgs, command, commandArgs, applicationArgs, incompleteOption: readingValueOfOption,
  };
}

/** The second parsing pass of the script: the jHiccup options themselves. */
function parseOptions(jHiccupArgs) {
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
    error: false,
  };
  let readingOption = null;
  for (const arg of jHiccupArgs) {
    if (readingOption !== null) {
      options[readingOption] = arg;
      readingOption = null;
    } else if (VALUE_OPTIONS[arg] !== undefined) {
      readingOption = VALUE_OPTIONS[arg];
    } else if (arg === '-c') {
      options.controlProcess = true;
    } else if (arg === '-0') {
      options.startTimeAtZero = true;
    } else if (arg === '-o') {
      options.logFormatCsv = true;
    } else if (arg === '-v') {
      options.verbose = true;
      io.out.println(`jHiccup version ${VERSION}`);
    } else {
      options.error = true;
    }
  }
  if (readingOption !== null) {
    options.error = true;
  }
  return options;
}

/** The HiccupMeter option string the script builds. */
function meterOptions(options) {
  let text = '';
  if (options.delay !== null) {
    text += `-d ${options.delay} `;
  }
  if (options.runTime !== null) {
    text += `-t ${options.runTime} `;
  }
  if (options.interval !== null) {
    text += `-i ${options.interval} `;
  }
  if (options.resolution !== null) {
    text += `-r ${options.resolution} `;
  }
  if (options.logName !== null) {
    text += `-l ${options.logName} `;
  }
  if (options.startTimeAtZero) {
    text += '-0 ';
  }
  if (options.logFormatCsv) {
    text += '-o ';
  }
  if (options.controlProcess) {
    text += '-c ';
  }
  if (options.verbose) {
    text += '-v ';
  }
  return text;
}

function printUsage() {
  io.out.println(`jHiccup version ${VERSION}`);
  io.out.println('Usage:');
  io.out.println('  jHiccup [-d startupDelayMsec] [-t runTimeMsec] [-i recordingIntervalMsec] [-l logname]');
  io.out.println('               [-r sampleResolutionMsec] [-c] [-p pidOfProcessToAttachTo]');
  io.out.println('  or:');
  io.out.println('  jHiccup [-d startupDelayMsec] [-t runTimeMsec] [-i recordingIntervalMsec] [-l logname]');
  io.out.println('               [-r sampleResolutionMsec] [-c] <command line>');
  io.out.println('Where:');
  io.out.println(' -l logname                Sets the log files to <logname> and <logname>.hgrm');
  io.out.println('                           (default <logname> is "hiccup.yymmdd.hhmm.pid") ');
  io.out.println('                           (replaces occurrences of %pid and %date with appropriate info)');
  io.out.println(' -o                        Output log files in CSV format');
  io.out.println(' -c                        Concurrently start a control process to record hiccups');
  io.out.println('                           experienced by an idle load running in a separate process');
  io.out.println('                           in log files <logname>.c and <logname>.c.hgrm');
  io.out.println(' -p pidOfProcessToAttachTo Attach to the process with given pid and inject jHiccup as an agent');
  io.out.println('                           (no default)');
  io.out.println(' -d startupDelayMsec       Sets the delay, in milliseconds before sampling starts');
  io.out.println('                           (default 0)');
  io.out.println(' -t runTimeMsec            Limit measurement and logging time');
  io.out.println('                           (default 0, for infinite)');
  io.out.println(' -0                        Start logfile timestamps at 0 (as opposed to process uptime at start point)');
  io.out.println('                           (default off)');
  io.out.println(' -i recordingIntervalMsec  Sets the reporting interval in milliseconds');
  io.out.println('                           (default 5000)');
  io.out.println(' -r sampleResolutionMsec   Sets the sampling resolution in milliseconds');
  io.out.println('                           (default 1)');
  io.out.println(' -v                        Verbose output');
}

function execute(command, args, environment, verbose) {
  if (verbose) {
    io.out.println(`jHiccup executing: ${[command, ...args].join(' ')}`);
  }
  const result = childProcess.spawnSync(command, args, {
    stdio: 'inherit',
    env: environment,
  });
  if (result.error !== undefined && result.error !== null) {
    // The original is a shell script, and a failed exec ends it with 127.
    io.err.println(`jHiccup: ${command}: command not found`);
    io.exit(127);
  }
  if (result.signal !== null && result.signal !== undefined) {
    process.kill(process.pid, result.signal);
  }
  io.exit(result.status === null ? 1 : result.status);
}

function main(args) {
  const commandLine = splitCommandLine(args.filter((arg) => arg.length > 0));
  const options = parseOptions(commandLine.jHiccupArgs);
  if (commandLine.incompleteOption) {
    options.error = true;
  }
  // Should not have both a command and a -p option:
  if (commandLine.command !== null && options.pid !== null) {
    options.error = true;
  }
  if (options.error) {
    printUsage();
    io.exit(-1);
  }

  const jHiccupOptions = meterOptions(options);

  if (options.pid !== null) {
    // Prepare and execute attach command:
    const attachArguments = `${jHiccupOptions}-j ${AGENT_MODULE} -p ${options.pid} `;
    execute(process.execPath,
      [ATTACHER_COMMAND, ...attachArguments.split(' ').filter((part) => part.length > 0)],
      process.env, options.verbose);
    return;
  }

  if (commandLine.command === null) {
    printUsage();
    io.exit(-1);
  }

  execute(commandLine.command,
    ['--import', PRELOAD_MODULE, ...commandLine.commandArgs, ...commandLine.applicationArgs],
    { ...process.env, [AGENT_ARGS_VARIABLE]: jHiccupOptions },
    options.verbose);
}

module.exports = { main, splitCommandLine, parseOptions, meterOptions };
