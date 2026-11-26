'use strict';

const assert = require('node:assert');
const { test } = require('node:test');

const { fromString } = require('../lib/pyxml');
const { ParseError } = require('../lib/errors');
const { escapeHtml, toAscii, fileSection, substitute } = require('../lib/report');
const { ArgumentParser, ExitError, pyInt } = require('../lib/pyargparse');

function parserAt(terminalWidth) {
  const parser = new ArgumentParser({ prog: 'linkfinder.js', terminalWidth });
  parser.addArgument(['-i', '--input'], { help: 'Input a: URL, file or folder.', required: true });
  parser.addArgument(['-t', '--timeout'], {
    help: 'How many seconds to wait',
    default: 10,
    type: pyInt,
    metavar: '<seconds>',
  });
  return parser;
}

test('help uses the Python 3.9 layout', () => {
  assert.strictEqual(
    parserAt(80).formatHelp(),
    [
      'usage: linkfinder.js [-h] -i INPUT [-t <seconds>]',
      '',
      'optional arguments:',
      '  -h, --help            show this help message and exit',
      '  -i INPUT, --input INPUT',
      '                        Input a: URL, file or folder.',
      '  -t <seconds>, --timeout <seconds>',
      '                        How many seconds to wait',
      '',
    ].join('\n')
  );
});

test('help wraps at a narrow width', () => {
  assert.strictEqual(
    parserAt(30).formatHelp(),
    [
      'usage: linkfinder.js [-h] -i',
      '                     INPUT',
      '                     [-t <seconds>]',
      '',
      'optional arguments:',
      '  -h, --help',
      '        show this help',
      '        message and exit',
      '  -i INPUT, --input INPUT',
      '        Input a: URL, file',
      '        or folder.',
      '  -t <seconds>, --timeout <seconds>',
      '        How many seconds to',
      '        wait',
      '',
    ].join('\n')
  );
});

test('usage errors report like argparse', () => {
  const expectError = (argv, message) => {
    assert.throws(
      () => parserAt(80).parseArgs(argv),
      (err) =>
        err instanceof ExitError &&
        err.status === 2 &&
        err.output ===
          `usage: linkfinder.js [-h] -i INPUT [-t <seconds>]\nlinkfinder.js: error: ${message}\n`,
      argv.join(' ')
    );
  };
  expectError([], 'the following arguments are required: -i/--input');
  expectError(['-i', 'x', '-t', 'abc'], "argument -t/--timeout: invalid int value: 'abc'");
  expectError(['-i', 'x', '--nope'], 'unrecognized arguments: --nope');
  expectError(['-i'], 'argument -i/--input: expected one argument');
});

test('options are parsed like argparse', () => {
  assert.deepStrictEqual(parserAt(80).parseArgs(['-i', 'x']), { input: 'x', timeout: 10 });
  assert.deepStrictEqual(parserAt(80).parseArgs(['--inp=y', '-t', '5']), {
    input: 'y',
    timeout: 5,
  });
});

test('burp documents report expat reasons and positions', () => {
  const root = fromString('<items><item><url><![CDATA[http://x/1.js]]></url></item></items>');
  assert.strictEqual(root.find('item').find('url').text, 'http://x/1.js');

  const cases = [
    ['', 'no element found: line 1, column 0'],
    ['var a = "api/user";\n', 'syntax error: line 1, column 0'],
    ['<items><item>', 'no element found: line 1, column 13'],
    ['<items></item>', 'mismatched tag: line 1, column 9'],
    ['{"json": true}', 'not well-formed (invalid token): line 1, column 0'],
  ];
  for (const [document, message] of cases) {
    assert.throws(
      () => fromString(document),
      (err) => err instanceof ParseError && err.message === message,
      document
    );
  }
});

test('report output escapes and highlights like the original', () => {
  assert.strictEqual(escapeHtml(`<a href="x">&'`), '&lt;a href=&quot;x&quot;&gt;&amp;&#x27;');
  assert.strictEqual(toAscii('/caf\u00e9/x.js'), '/caf/x.js');
  assert.strictEqual(
    fileSection('file:///a.js', [{ link: '/api/$x', context: 'var a = "/api/$x";' }], 16),
    '\n                <h1>File: <a href="file:///a.js" target="_blank" rel="nofollow noopener noreferrer">file:///a.js</a></h1>\n' +
      "                <div><a href='/api/$x' class='text'>/api/$x</a>" +
      "<div class='container'>var a = &quot;<span style='background-color:yellow'>/api/$x</span>&quot;;</div></div>"
  );
  assert.strictEqual(substitute('<p>$content</p>', { content: 'a$b$$c' }), '<p>a$b$$c</p>');
});
