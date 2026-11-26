'use strict';

// Port of jHiccup's org.jhiccup.HiccupMeter (2.0.11-SNAPSHOT) and its
// HiccupMeterConfiguration, plus the SingleWriterRecorder behavior the meter
// relies on.

import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { execSync } from 'node:child_process';
import { Histogram, ByteBuffer } from './hdr/histogram.js';
import { HistogramLogWriter } from './hdr/logwriter.js';
import { format, dateToString, formatDateTag } from './java/jformat.js';
import { doubleToString } from './java/jdouble.js';
import { parseDouble, parseLong, parseIntJava } from './java/jdouble.js';
import { JavaException } from './logprocessor.js';
import { systemExit } from './java/system.js';

export const VERSION = '2.0.11-SNAPSHOT';
const versionString = 'jHiccup version ' + VERSION;
export const defaultHiccupLogFileName = 'hiccup.%date.%pid.hlog';

// ---------------------------------------------------------------------------
// Java string.replaceAll replacement-string semantics (used by the log file
// name fill-in): $n refers to a group (none exist in our patterns, so $0 is
// the whole match and $n for n>0 is an error), \x escapes x.
// ---------------------------------------------------------------------------
function javaReplacementError(message) {
  throw new JavaException('java.lang.IllegalArgumentException', message);
}

function appendJavaReplacement(out, replacement, matchedText) {
  // Java's Matcher.appendReplacement (JDK 8) replacement string semantics.
  let cursor = 0;
  while (cursor < replacement.length) {
    let nextChar = replacement.charAt(cursor);
    cursor++;
    if (nextChar === '$') {
      // Skip the $ and read the first group digit; the JDK does no bounds
      // check, so a trailing $ raises StringIndexOutOfBoundsException:
      if (cursor >= replacement.length) {
        throw new JavaException('java.lang.StringIndexOutOfBoundsException',
          'String index out of range: ' + cursor);
      }
      let refNum = replacement.charCodeAt(cursor++) - 48;
      if ((refNum < 0) || (refNum > 9)) {
        throw new JavaException('java.lang.IllegalArgumentException', 'Illegal group reference');
      }
      // Capture the largest legal group number:
      while (cursor < replacement.length) {
        const nextDigit = replacement.charCodeAt(cursor) - 48;
        if ((nextDigit < 0) || (nextDigit > 9)) break;
        refNum = refNum * 10 + nextDigit;
        cursor++;
      }
      if (refNum > 0) {
        // (the fill-in patterns have no capture groups)
        throw new JavaException('java.lang.IndexOutOfBoundsException', 'No group ' + refNum);
      }
      out.push(matchedText); // group 0: the whole match
    } else if (nextChar === '\\') {
      if (cursor >= replacement.length) {
        throw new JavaException('java.lang.IllegalArgumentException',
          'character to be escaped is missing');
      }
      nextChar = replacement.charAt(cursor);
      cursor++;
      out.push(nextChar);
    } else {
      out.push(nextChar);
    }
  }
}

function javaReplaceAll(input, literal, replacement) {
  // String.replaceAll with a literal pattern and Java replacement semantics
  // (the fill-in patterns %pid, %date and %host have no regex metacharacters,
  // and no capture groups).
  let result = '';
  let from = 0;
  let replaced = false;
  while (true) {
    const idx = input.indexOf(literal, from);
    if (idx < 0) break;
    result += input.slice(from, idx);
    const piece = [];
    appendJavaReplacement(piece, replacement, literal);
    result += piece.join('');
    from = idx + literal.length;
    replaced = true;
  }
  if (!replaced) return input;
  return result + input.slice(from);
}

// ---------------------------------------------------------------------------
// The log file name fill-in
// ---------------------------------------------------------------------------
function hostResolvable(hostname) {
  if (!hostname) return false;
  // /etc/hosts first (as glibc's "files" service would):
  try {
    const hosts = fs.readFileSync('/etc/hosts', 'utf8');
    for (const line of hosts.split('\n')) {
      const comment = line.indexOf('#');
      if (comment >= 0) line = line.slice(0, comment);
      const fields = line.trim().split(/\s+/).filter((f) => f.length > 0);
      for (let i = 1; i < fields.length; i++) {
        if (fields[i] === hostname) return true;
      }
    }
  } catch (e) { /* no /etc/hosts */ }
  // Then name service lookup (nsswitch: dns, mdns, ...):
  try {
    execSync('getent hosts ' + hostname, { stdio: 'ignore' });
    return true;
  } catch (e) {
    return false;
  }
}

export function fillInPidAndDate(logFileName) {
  if (logFileName === null || logFileName === undefined) {
    // Java's String.replaceAll on a null receiver throws:
    throw new JavaException('java.lang.NullPointerException', '');
  }
  const processID = String(process.pid);
  const formattedDate = formatDateTag(Date.now());

  logFileName = javaReplaceAll(logFileName, '%pid', processID);
  logFileName = javaReplaceAll(logFileName, '%date', formattedDate);

  try {
    // Extract host name from environment variables or IP address:
    let host = process.env.HOSTNAME;
    if (host === undefined) {
      host = process.env.HOST;
    }
    if (host === undefined) {
      host = process.env.COMPUTERNAME;
    }
    if (host === undefined) {
      host = os.hostname();
      if (!hostResolvable(host)) {
        // InetAddress.getLocalHost() throws UnknownHostException, which the
        // original's fill-in swallows, leaving %host as-is:
        return logFileName;
      }
    }
    logFileName = javaReplaceAll(logFileName, '%host', host);
  } catch (e) {
    // The original's fill-in only swallows UnknownHostException; every other
    // failure (e.g. a replacement string the Matcher rejects) propagates:
    throw e;
  }
  return logFileName;
}

// ---------------------------------------------------------------------------
// HiccupMeterConfiguration
// ---------------------------------------------------------------------------
export class HiccupMeterConfiguration {
  constructor(args, defaultLogFileName) {
    this.terminateWithStdInput = false;
    this.resolutionMs = 1.0;
    this.runTimeMs = 0n;
    this.reportingIntervalMs = 5000n;
    this.startDelayMs = 0n;
    this.startDelayMsExplicitlySpecified = false;

    this.verbose = false;
    this.allocateObjects = false;
    this.logFileName = defaultLogFileName;
    this.logFileExplicitlySpecified = false;
    this.inputFileName = null;
    this.fillInZerosInInputFile = false;
    this.logFormatCsv = false;

    this.launchControlProcess = false;
    this.launchControlProcessHeapSizeMBFilter = 0n;
    this.controlProcessLogFileName = null;
    this.controlProcessCommand = null;
    this.controlProcessJvmArgsExplicitlySpecified = false;
    this.controlProcessJvmArgs = undefined;

    this.attachToProcess = false;
    this.pidOfProcessToAttachTo = null;
    this.agentJarFileName = null;
    this.agentArgs = null;

    this.startTimeAtZero = false;

    this.lowestTrackableValue = 1000n * 20n; // default to ~20usec best-case resolution
    this.highestTrackableValue = 30n * 24n * 3600n * 1000n * 1000n * 1000n; // 1 Month
    this.numberOfSignificantValueDigits = 2;

    this.error = false;
    this.errorMessage = '';

    let i = 0;
    try {
      while (i < args.length) {
        const next = (idx) => {
          const j = idx + 1;
          if (j >= args.length) {
            throw new JavaException('java.lang.ArrayIndexOutOfBoundsException', String(j));
          }
          return [args[j], j];
        };
        if (args[i] === '-v') {
          this.verbose = true;
        } else if (args[i] === '-0') {
          this.startTimeAtZero = true;
        } else if (args[i] === '-a') {
          this.allocateObjects = true;
        } else if (args[i] === '-p') {
          this.attachToProcess = true;
          [this.pidOfProcessToAttachTo, i] = next(i);
        } else if (args[i] === '-j') {
          [this.agentJarFileName, i] = next(i);
        } else if (args[i] === '-terminateWithStdInput') {
          this.terminateWithStdInput = true;
        } else if (args[i] === '-i') {
          let v; [v, i] = next(i);
          this.reportingIntervalMs = parseLong(v);
        } else if (args[i] === '-t') {
          let v; [v, i] = next(i);
          this.runTimeMs = parseLong(v);
        } else if (args[i] === '-d') {
          let v; [v, i] = next(i);
          this.startDelayMs = parseLong(v);
          this.startDelayMsExplicitlySpecified = true;
        } else if (args[i] === '-r') {
          let v; [v, i] = next(i);
          this.resolutionMs = parseDouble(v);
        } else if (args[i] === '-s') {
          let v; [v, i] = next(i);
          this.numberOfSignificantValueDigits = parseIntJava(v);
        } else if (args[i] === '-l') {
          let v; [v, i] = next(i);
          this.logFileName = v;
          this.logFileExplicitlySpecified = true;
        } else if (args[i] === '-f') {
          let v; [v, i] = next(i);
          this.inputFileName = v;
          this.lowestTrackableValue = 1n; // drop to ~1 nsec resolution when processing files
        } else if (args[i] === '-fz') {
          this.fillInZerosInInputFile = true;
        } else if (args[i] === '-c') {
          this.launchControlProcess = true;
        } else if (args[i] === '-cfmb') {
          let v; [v, i] = next(i);
          this.launchControlProcessHeapSizeMBFilter = parseLong(v);
        } else if (args[i] === '-x') {
          let v; [v, i] = next(i);
          this.controlProcessJvmArgs = v;
          this.controlProcessJvmArgsExplicitlySpecified = true;
        } else if (args[i] === '-o') {
          this.logFormatCsv = true;
        } else {
          throw new JavaException('java.lang.Exception', 'Invalid args: ' + args[i]);
        }
        i++;
      }

      this.logFileName = fillInPidAndDate(this.logFileName);

      if (this.attachToProcess) {
        if (!this.startDelayMsExplicitlySpecified) {
          this.startDelayMs = 0n;
        }

        if (this.agentJarFileName === null) {
          throw new JavaException('java.lang.Exception',
            'Invalid args, missing agent jar file name, specify with -j option');
        }
        this.agentArgs = '-d ' + this.startDelayMs +
          ' -i ' + this.reportingIntervalMs +
          ((this.startTimeAtZero) ? ' -0' : '') +
          ' -s ' + this.numberOfSignificantValueDigits +
          ' -r ' + doubleToString(this.resolutionMs);

        if (this.runTimeMs !== 0n) {
          this.agentArgs += ' -t ' + this.runTimeMs;
        }

        if (this.logFileExplicitlySpecified) {
          this.agentArgs += ' -l ' + this.logFileName;
        }

        if (this.launchControlProcess) {
          this.agentArgs += ' -c';
        }

        if (this.controlProcessJvmArgsExplicitlySpecified) {
          this.agentArgs += ' -x ' + this.controlProcessJvmArgs;
        }

        if (this.verbose) {
          this.agentArgs += ' -v';
        }

        if (this.logFormatCsv) {
          this.agentArgs += ' -o';
        }
      }

      if (this.launchControlProcess && (this.launchControlProcessHeapSizeMBFilter > 0n)) {
        // (the -cfmb heap size comparison has no Node.js equivalent; a
        // control process is always launched when requested)
      }

      if (this.launchControlProcess) {
        // java.io.File: parent is everything up to the last separator, name is
        // what follows it (trailing separators are not part of the name).
        const filePath = this.logFileName;
        let sepIdx = filePath.lastIndexOf('/');
        let parentFileNamePart = null;
        let childFileNamePart = filePath;
        if (sepIdx >= 0) {
          childFileNamePart = filePath.slice(sepIdx + 1);
          parentFileNamePart = filePath.slice(0, sepIdx);
          if (parentFileNamePart === '') parentFileNamePart = '/';
        }
        // Derive control process log file name from logFileName:
        this.controlProcessLogFileName = parentFileNamePart === null
          ? childFileNamePart + '.c'
          : parentFileNamePart + '/' + childFileNamePart + '.c';

        // Derive controlProcessCommand (a jHiccup meter run in a separate
        // Node.js process):
        const jhiccupMeterCommand = process.execPath + ' ' + meterBinPath();
        this.controlProcessCommand =
          jhiccupMeterCommand +
          ' -l ' + this.controlProcessLogFileName +
          ' -i ' + this.reportingIntervalMs +
          ' -d ' + this.startDelayMs +
          ((this.startTimeAtZero) ? ' -0' : '') +
          ((this.logFormatCsv) ? ' -o' : '') +
          ' -s ' + this.numberOfSignificantValueDigits +
          ' -r ' + doubleToString(this.resolutionMs) +
          ' -terminateWithStdInput';
      }
      if (this.resolutionMs < 0) {
        process.stderr.write('resolutionMs must be positive.\n');
        systemExit(1);
      }
    } catch (e) {
      if (e && e.name === 'java.lang.SystemExit') {
        throw e;
      }
      this.error = true;
      this.errorMessage = 'Error: launched with the following args:\n';

      for (const arg of args) {
        this.errorMessage += arg + ' ';
      }
      this.errorMessage += '\nWhich was parsed as an error, indicated by the following exception:\n' + e;

      process.stderr.write(this.errorMessage + '\n');

      const validArgs =
        '"[-v] [-c] [-x controlProcessArgs] [-o] [-0] [-n] [-p pidOfProcessToAttachTo] [-j jHiccupJarFileName] ' +
        '[-i reportingIntervalMs] [-h] [-t runTimeMs] [-d startDelayMs] ' +
        '[-l logFileName] [-r resolutionMs] [-terminateWithStdInput] [-f inputFileName]"\n';

      process.stderr.write('valid arguments = ' + validArgs + '\n');

      process.stderr.write(
        ' [-h]                        help\n' +
        ' [-v]                        verbose\n' +
        ' [-l logFileName]            Log hiccup information into logFileName and logFileName.hgrm\n' +
        '                             (will replace occurrences of %pid and %date with appropriate information)\n' +
        ' [-o]                        Output log files in CSV format\n' +
        ' [-c]                        Launch a control process in a separate JVM\n' +
        '                             logging hiccup data into logFileName.c and logFileName.c.hgrm\n' +
        ' [-cfmb controlProcessArgs]  Control process filter heap size (in MB): only launch control proc if\n' +
        '                             this process\'s heap size is larger than the -cfmb parameter\n' +
        ' [-x controlProcessArgs]     Pass additional args to the control process JVM\n' +
        ' [-p pidOfProcessToAttachTo] Attach to the process with given pid and inject jHiccup as an agent\n' +
        ' [-j jHiccupJarFileName]     File name for the jHiccup.jar file, and required with [-p] option above\n' +
        ' [-d startDelayMs]           Delay the beginning of hiccup measurement by\n' +
        '                             startDelayMs milliseconds [default 0]\n' +
        ' [-0]                        Start timestamps at 0 (as opposed to at JVM runtime at start point)\n' +
        ' [-a]                        Allocate a throwaway object on every sample [default false]\n' +
        ' [-i reportingIntervalMs]    Set reporting interval [default 5000]\n' +
        ' [-r resolutionMs]           Set sampling resolution in milliseconds [default 1]\n' +
        ' [-t runTimeMs]              Limit measurement time [default 0, for infinite]\n' +
        ' [-terminateWithStdInput]    Take over standard input, and terminate process when\n' +
        '                             standard input is severed (useful for control\n' +
        '                             processes that wish to terminate when their launching\n' +
        '                             parent does).\n' +
        ' [-f inputFileName]          Read timestamp and latency data from input file\n' +
        '                             instead of sampling it directly\n' +
        ' [-fz]                       (applies only in conjunction with -f) fill in blank time ranges' +
        '                             with zero values. Useful e.g. when processing GC-log derived input.\n' +
        ' [-s numberOfSignificantValueDigits]\n');
    }
  }
}

// The path of the jhiccup-meter command, as the control process uses it:
function meterBinPath() {
  const here = path.dirname(new URL(import.meta.url).pathname);
  return path.join(here, '..', 'bin', 'jhiccup-meter');
}
