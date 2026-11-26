/** End-to-end tests for the five commands. */

import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { execFile } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { test, describe, before, after } from 'node:test';

const BIN = fileURLToPath(new URL('../bin/', import.meta.url));
const SRC = fileURLToPath(new URL('../src/', import.meta.url));

let workDir;

before(() => {
  workDir = fs.mkdtempSync(path.join(os.tmpdir(), 'jhiccup-test-'));
});

after(() => {
  fs.rmSync(workDir, { recursive: true, force: true });
});

function run(command, args, options = {}) {
  return new Promise((resolve) => {
    execFile(
      command,
      args,
      {
        cwd: workDir,
        env: { TZ: 'UTC', LANG: 'en_US.UTF-8', PATH: process.env.PATH, ...options.env },
        timeout: 25000,
      },
      (error, stdout, stderr) => {
        resolve({ status: error && error.code !== undefined ? error.code : 0, stdout, stderr });
      },
    );
  });
}

const node = (script, args = [], options) =>
  run(process.execPath, [script, ...args], options);

describe('jhiccup-meter', () => {
  test('logs the intervals of an input file', async () => {
    fs.writeFileSync(path.join(workDir, 'in.txt'), '10 1.5\n20 2.5\n5000 30.0\n6000 1.0\n');
    const result = await node(`${BIN}jhiccup-meter.js`, ['-f', 'in.txt', '-l', 'f.hlog', '-r', '1']);
    assert.equal(result.status, 0);
    const lines = fs.readFileSync(path.join(workDir, 'f.hlog'), 'utf8').split('\n');
    assert.equal(lines[0], '#[Logged with jHiccup version 2.0.11-SNAPSHOT]');
    assert.equal(lines[1], '#[Histogram log format version 1.3]');
    assert.match(lines[2], /^#\[Data read from input file "in\.txt" at \w{3} \w{3} \d\d /);
    assert.equal(
      lines[3],
      '"StartTimestamp","Interval_Length","Interval_Max","Interval_Compressed_Histogram"',
    );
    assert.match(lines[4], /^0\.000,5\.000,30\.015,HISTFAAAA/);
    assert.match(lines[5], /^5\.000,5\.000,1\.004,HISTFAAAA/);
  });

  test('reports an invalid option and still creates the log file', async () => {
    const result = await node(`${BIN}jhiccup-meter.js`, ['-l', 'bad.hlog', '-zzz']);
    assert.equal(result.status, 1);
    assert.equal(result.stdout, '');
    assert.ok(
      result.stderr.startsWith(
        'Error: launched with the following args:\n-l bad.hlog -zzz \n' +
          'Which was parsed as an error, indicated by the following exception:\n' +
          'java.lang.Exception: Invalid args: -zzz\n',
      ),
    );
    assert.equal(fs.readFileSync(path.join(workDir, 'bad.hlog'), 'utf8'), '');
  });

  test('rejects a negative resolution before opening the log file', async () => {
    const result = await node(`${BIN}jhiccup-meter.js`, ['-l', 'neg.hlog', '-r', '-1']);
    assert.equal(result.status, 1);
    assert.equal(result.stderr, 'resolutionMs must be positive.\n');
    assert.equal(fs.existsSync(path.join(workDir, 'neg.hlog')), false);
  });

  test('refuses the -p option', async () => {
    const result = await node(`${BIN}jhiccup-meter.js`, ['-l', 'p.hlog', '-p', '1', '-j', 'x']);
    assert.equal(result.status, 1);
    assert.equal(
      result.stderr,
      'Cannot use -p option with HiccupMeter (use HiccupMeterAttacher instead)\n',
    );
  });

  test('reports a missing input file', async () => {
    const result = await node(`${BIN}jhiccup-meter.js`, ['-l', 'nf.hlog', '-f', 'missing.txt']);
    assert.equal(result.status, 255);
    assert.equal(result.stderr, 'HiccupMeter: Failed to open input file "missing.txt"\n');
  });

  test('fills in %pid, %date and %host in the log file name', async () => {
    const result = await node(`${BIN}jhiccup-meter.js`, ['-f', 'in.txt', '-l', 'n.%host.%date.%pid.hlog'], {
      env: { HOSTNAME: 'testhost' },
    });
    assert.equal(result.status, 0);
    const names = fs.readdirSync(workDir).filter((name) => name.startsWith('n.testhost.'));
    assert.equal(names.length, 1);
    assert.match(names[0], /^n\.testhost\.\d{6}\.\d{4}\.\d+\.hlog$/);
  });

  test('reports a host name that the fill-in rejects', async () => {
    const result = await node(`${BIN}jhiccup-meter.js`, ['-f', 'in.txt', '-l', 'h.%host.hlog'], {
      env: { HOSTNAME: 'a$b' },
    });
    assert.equal(result.status, 1);
    assert.ok(
      result.stderr.includes(
        'java.lang.IllegalArgumentException: Illegal group reference',
      ),
    );
    assert.equal(fs.readFileSync(path.join(workDir, 'h.%host.hlog'), 'utf8'), '');
  });

  test('records live samples and exits at the end of -t', async () => {
    const result = await node(`${BIN}jhiccup-meter.js`, [
      '-l', 'live.hlog', '-t', '1500', '-i', '500', '-0',
    ]);
    assert.equal(result.status, 0);
    const lines = fs
      .readFileSync(path.join(workDir, 'live.hlog'), 'utf8')
      .split('\n')
      .filter((line) => line !== '');
    assert.match(lines[2], /^#\[StartTime: \d+\.\d{3} \(seconds since epoch\), \w{3} \w{3} /);
    const intervals = lines.slice(4);
    assert.ok(intervals.length >= 2, `expected interval lines, got ${intervals.length}`);
    // With -0 the first interval starts below one second.
    assert.ok(Number(intervals[0].split(',')[0]) < 1.0);
  });
});

describe('jhiccup-log-processor', () => {
  test('writes the interval, percentile and moving window logs', async () => {
    fs.writeFileSync(path.join(workDir, 'p.txt'), '10 1.0\n2000 5.0\n');
    await node(`${BIN}jhiccup-meter.js`, ['-f', 'p.txt', '-l', 'p.hlog', '-r', '1', '-i', '1000']);
    const result = await node(`${BIN}jhiccup-log-processor.js`, [
      '-i', 'p.hlog', '-o', 'p', '-mwp', '99.0',
    ]);
    assert.equal(result.status, 0);
    const interval = fs.readFileSync(path.join(workDir, 'p'), 'utf8');
    assert.ok(
      interval.startsWith(
        '#[Interval percentile log between 0.000 and <Infinite> seconds (relative to StartTime)]\n' +
          'Time: IntervalPercentiles:count ( 50% 90% Max ) TotalPercentiles:count' +
          ' ( 50% 90% 99% 99.9% 99.99% Max )\n',
      ),
      interval,
    );
    const hgrm = fs.readFileSync(path.join(workDir, 'p.hgrm'), 'utf8');
    assert.ok(hgrm.includes('       Value     Percentile TotalCount 1/(1-Percentile)'));
    const mwp = fs.readFileSync(path.join(workDir, 'p.mwp'), 'utf8');
    assert.ok(mwp.includes("Time: WindoCount 99.0%'ile Max"));
  });

  test('reads the log from standard input', async () => {
    const result = await run('sh', [
      '-c',
      `"${process.execPath}" "${BIN}jhiccup-log-processor.js" < p.hlog`,
    ]);
    assert.equal(result.status, 0);
    assert.ok(result.stdout.includes('#[Buckets ='));
  });

  test('reports an invalid option', async () => {
    const result = await node(`${BIN}jhiccup-log-processor.js`, ['-zzz']);
    assert.equal(result.status, 1);
    assert.ok(
      result.stderr.startsWith(
        'Error: Histogram Log Processor version 2.1.12 launched with the following args:\n' +
          '-zzz \nWhich was parsed as an error, indicated by the following exception:\n' +
          'java.lang.Exception: Invalid args: -zzz\n',
      ),
    );
  });

  test('reports a malformed log line with its line number', async () => {
    fs.writeFileSync(
      path.join(workDir, 'bad.hlog'),
      '#[StartTime: 1.0 (seconds since epoch), x]\n1.0,2.0,3.0,NOTBASE64!!\n',
    );
    const result = await node(`${BIN}jhiccup-log-processor.js`, ['-i', 'bad.hlog']);
    assert.equal(result.status, 1);
    assert.equal(
      result.stderr,
      'Log file parsing error at line number 0: line appears to be malformed.\n',
    );
  });

  test('an empty log leaves the percentile output empty', async () => {
    fs.writeFileSync(path.join(workDir, 'empty.hlog'), '');
    const result = await node(`${BIN}jhiccup-log-processor.js`, ['-i', 'empty.hlog']);
    assert.equal(result.status, 0);
    assert.equal(result.stdout, '');
    assert.ok(
      result.stderr.startsWith(
        'Exception in thread "HistogramLogProcessor" java.lang.NullPointerException\n',
      ),
    );
  });
});

describe('jhiccup-idle', () => {
  test('idles for the requested time', async () => {
    const result = await run('sh', [
      '-c',
      `sleep 2 | "${process.execPath}" "${BIN}jhiccup-idle.js" -v -t 300`,
    ]);
    assert.equal(result.status, 0);
    assert.equal(result.stdout, 'Executing: idler -v -t 300\nIdling for 300msec...\n');
  });

  test('exits with status 1 when standard input is severed', async () => {
    const result = await run('sh', [
      '-c',
      `"${process.execPath}" "${BIN}jhiccup-idle.js" -t 5000 < /dev/null`,
    ]);
    assert.equal(result.status, 1);
  });

  test('reports an invalid option', async () => {
    const result = await node(`${BIN}jhiccup-idle.js`, ['-zzz']);
    assert.equal(result.status, 1);
    assert.equal(result.stderr, 'Usage: java Idle [-v] [-n] [-t runTimeMs]\n');
  });
});

describe('jhiccup-attach', () => {
  test('prints the derived agent arguments and fails on an unknown pid', async () => {
    const result = await node(`${BIN}jhiccup-attach.js`, [
      '-v', '-p', '999999', '-j', 'J.jar', '-i', '5', '-t', '7', '-r', '0.5', '-0',
    ]);
    assert.equal(result.status, 1);
    assert.equal(
      result.stdout,
      'Attaching to process 999999 and launching jHiccup agent from jar J.jar' +
        ' with args: -d 0 -i 5 -0 -s 2 -r 0.5 -t 7 -v\n',
    );
  });

  test('requires the -p option', async () => {
    const result = await node(`${BIN}jhiccup-attach.js`, ['-j', 'J.jar']);
    assert.equal(result.status, 1);
    assert.equal(result.stderr, 'HiccupMeterAttacher: must be used with -p option.\n');
  });
});

describe('the agent', () => {
  test('instruments a program without changing its output or status', async () => {
    fs.writeFileSync(path.join(workDir, 'app.mjs'), 'console.log("app output");\n');
    const result = await node('app.mjs', [], {
      env: { JHICCUP_AGENT_ARGS: '-v,-l,a.hlog', NODE_OPTIONS: `--import ${SRC}preload.js` },
    });
    assert.equal(result.status, 0);
    assert.equal(result.stdout, 'app output\n');
    assert.equal(result.stderr, '');
    const log = fs.readFileSync(path.join(workDir, 'a.hlog'), 'utf8').split('\n');
    assert.equal(log[0], '# Executing: HiccupMeter -v -l a.hlog');
    assert.equal(log[1], '#[Logged with jHiccup version 2.0.11-SNAPSHOT]');
  });

  test('starts no meter when JHICCUP_AVOID_RECURSION is set', async () => {
    const result = await node('app.mjs', [], {
      env: {
        JHICCUP_AGENT_ARGS: '-l r.hlog',
        JHICCUP_AVOID_RECURSION: 'true',
        NODE_OPTIONS: `--import ${SRC}preload.js`,
      },
    });
    assert.equal(result.status, 0);
    assert.equal(fs.existsSync(path.join(workDir, 'r.hlog')), false);
  });

  test('ends the process on a configuration error', async () => {
    const result = await node('app.mjs', [], {
      env: { JHICCUP_AGENT_ARGS: '-zzz', NODE_OPTIONS: `--import ${SRC}preload.js` },
    });
    assert.equal(result.status, 1);
    assert.equal(result.stdout, '');
    assert.ok(result.stderr.includes('java.lang.Exception: Invalid args: -zzz'));
  });
});

describe('jHiccup', () => {
  test('runs the command with the agent loaded', async () => {
    const result = await node(`${BIN}jHiccup.js`, [
      '-l', 'w.hlog', process.execPath, 'app.mjs',
    ]);
    assert.equal(result.status, 0);
    assert.equal(result.stdout, 'app output\n');
    const log = fs.readFileSync(path.join(workDir, 'w.hlog'), 'utf8');
    assert.ok(log.startsWith('#[Logged with jHiccup version 2.0.11-SNAPSHOT]\n'));
  });

  test('passes the command exit status through', async () => {
    fs.writeFileSync(path.join(workDir, 'fail.mjs'), 'process.exit(3);\n');
    const result = await node(`${BIN}jHiccup.js`, [
      '-l', 'e.hlog', process.execPath, 'fail.mjs',
    ]);
    assert.equal(result.status, 3);
  });

  test('prints its usage on an invalid command line', async () => {
    const result = await node(`${BIN}jHiccup.js`, ['-zzz', process.execPath, 'app.mjs']);
    assert.equal(result.status, 255);
    assert.ok(result.stdout.includes('Usage:'));
    assert.ok(result.stdout.startsWith(`-zzz ${process.execPath} app.mjs\njHiccup version 2.0.10\n`));
  });

  test('rejects a command together with -p', async () => {
    const result = await node(`${BIN}jHiccup.js`, ['-p', '1', process.execPath, 'app.mjs']);
    assert.equal(result.status, 255);
    assert.ok(result.stdout.includes('Usage:'));
  });
});

describe('the control process', () => {
  test('writes its own log beside the main one and ends with its parent', async () => {
    const result = await node(`${BIN}jhiccup-meter.js`, [
      '-l', 'c.hlog', '-c', '-t', '1200', '-i', '400',
    ]);
    assert.equal(result.status, 0);
    const controlLog = fs.readFileSync(path.join(workDir, 'c.hlog.c'), 'utf8');
    assert.ok(controlLog.startsWith('#[Logged with jHiccup version 2.0.11-SNAPSHOT]\n'));
  });
});
