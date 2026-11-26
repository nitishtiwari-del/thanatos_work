/** Tests for the Java behaviour the port reproduces. */

import assert from 'node:assert/strict';
import { test, describe } from 'node:test';

import { format } from '../src/java/format.js';
import {
  doubleToString,
  doubleToLong,
  parseDouble,
  parseInt as javaParseInt,
  parseLong,
} from '../src/java/numbers.js';
import { dateToString, formatYyMMddHHmm } from '../src/java/date.js';
import { parseBase64Binary, printBase64Binary } from '../src/java/base64.js';
import { Scanner } from '../src/java/scanner.js';
import { replaceAllLiteralPattern } from '../src/java/replace.js';

describe('Formatter', () => {
  test('%f rounds the shortest decimal representation half-up', () => {
    // String.format("%.1f", 0.15) is "0.2" in Java but "0.1" in C.
    assert.equal(format('%.1f', 0.15), '0.2');
    assert.equal(format('%.1f', 9.99), '10.0');
    assert.equal(format('%.3f', 1.5), '1.500');
    assert.equal(format('%.3f', 1000.0), '1000.000');
    assert.equal(format('%.1f', 0.001), '0.0');
    assert.equal(format('%.3f', 0.0009), '0.001');
    assert.equal(format('%.3f', 9223372036854775.808), '9223372036854776.000');
  });

  test('%f pads to the requested width', () => {
    assert.equal(format('%12.2f', 1234.5), '     1234.50');
    assert.equal(format('%7.3f', -1.25), ' -1.250');
    assert.equal(format('%.3f', -0), '-0.000');
  });

  test('%f prints the Java names of the special values', () => {
    assert.equal(format('%.3f', NaN), 'NaN');
    assert.equal(format('%.3f', Infinity), 'Infinity');
    assert.equal(format('%.3f', -Infinity), '-Infinity');
  });

  test('%d and %s', () => {
    assert.equal(format('%10d', 123n), '       123');
    assert.equal(format('%12s %14s', 'Value', 'Percentile'), '       Value     Percentile');
    assert.equal(format('%s', 99.0), '99.0');
  });
});

describe('Number parsing', () => {
  test('Double.parseDouble accepts the Java forms', () => {
    assert.equal(parseDouble('  7  '), 7);
    assert.equal(parseDouble('.5'), 0.5);
    assert.equal(parseDouble('5.'), 5);
    assert.equal(parseDouble('007'), 7);
    assert.equal(parseDouble('100'), 100);
    assert.equal(parseDouble('1.0f'), 1);
    assert.equal(parseDouble('0x1.8p3'), 12);
    assert.ok(Number.isNaN(parseDouble('NaN')));
    assert.equal(parseDouble('-Infinity'), -Infinity);
  });

  test('Double.parseDouble reports Java exception texts', () => {
    assert.throws(() => parseDouble(''), (e) => e.toString() === 'java.lang.NumberFormatException: empty String');
    assert.throws(
      () => parseDouble('1.2.3'),
      (e) => e.toString() === 'java.lang.NumberFormatException: multiple points',
    );
    assert.throws(
      () => parseDouble('1,000'),
      (e) => e.toString() === 'java.lang.NumberFormatException: For input string: "1,000"',
    );
  });

  test('Long.parseLong is exact at the range limits', () => {
    assert.equal(parseLong('9223372036854775807'), 9223372036854775807n);
    assert.equal(parseLong('-9223372036854775808'), -9223372036854775808n);
    assert.throws(() => parseLong('9223372036854775808'));
    assert.throws(() => parseLong('+'));
    // Character.digit accepts Unicode decimal digits.
    assert.equal(parseLong('\u0665'), 5n);
  });

  test('Integer.parseInt is bounded to the int range', () => {
    assert.equal(javaParseInt('-2147483648'), -2147483648);
    assert.throws(() => javaParseInt('2147483648'));
  });

  test('Double.toString follows the Java layout', () => {
    assert.equal(doubleToString(1.0), '1.0');
    assert.equal(doubleToString(0.001), '0.001');
    assert.equal(doubleToString(1e-4), '1.0E-4');
    assert.equal(doubleToString(1e7), '1.0E7');
    assert.equal(doubleToString(1234567.0), '1234567.0');
    assert.equal(doubleToString(-0), '-0.0');
  });

  test('the (long) cast truncates and saturates', () => {
    assert.equal(doubleToLong(1.9), 1);
    assert.equal(doubleToLong(-1.9), -1);
    assert.equal(doubleToLong(NaN), 0);
    assert.equal(doubleToLong(Infinity), 9223372036854775807);
  });
});

describe('Date.toString', () => {
  test('uses the Gregorian calendar from the 1582 cutover onwards', () => {
    assert.equal(dateToString(0), 'Thu Jan 01 00:00:00 UTC 1970');
    assert.equal(dateToString(1700000000000), 'Tue Nov 14 22:13:20 UTC 2023');
    assert.equal(dateToString(-12219292800000), 'Fri Oct 15 00:00:00 UTC 1582');
  });

  test('uses the Julian calendar before the cutover', () => {
    // The day before Gregorian 1582-10-15 is Julian 1582-10-04.
    assert.equal(dateToString(-12219292800001), 'Thu Oct 04 23:59:59 UTC 1582');
    assert.equal(dateToString(-62135596800000), 'Mon Jan 03 00:00:00 UTC 1');
  });

  test('covers the whole long range', () => {
    assert.equal(dateToString(9223372036854775807n), 'Sun Aug 17 07:12:55 UTC 292278994');
    assert.equal(dateToString(-9223372036854775808n), 'Sun Dec 02 16:47:04 UTC 292269055');
  });

  test('SimpleDateFormat("yyMMdd.HHmm")', () => {
    assert.equal(formatYyMMddHHmm(0), '700101.0000');
    assert.equal(formatYyMMddHHmm(1700000000000), '231114.2213');
  });
});

describe('Base64', () => {
  test('round trips', () => {
    const bytes = new Uint8Array([0, 1, 2, 253, 254, 255]);
    assert.deepEqual(parseBase64Binary(printBase64Binary(bytes)), bytes);
  });

  test('rejects malformed input the way java.util.Base64 does', () => {
    assert.throws(
      () => parseBase64Binary('A'),
      (e) => e.toString().endsWith('Input byte[] should at least have 2 bytes for base64 bytes'),
    );
    assert.throws(
      () => parseBase64Binary('AAAAA'),
      (e) => e.toString().endsWith('Last unit does not have enough valid bits'),
    );
    assert.throws(
      () => parseBase64Binary('AA!='),
      (e) => e.toString().endsWith('Illegal base64 character 21'),
    );
    assert.throws(
      () => parseBase64Binary('QQ=X'),
      (e) => e.toString().endsWith('Input byte array has wrong 4-byte ending unit'),
    );
  });
});

describe('Scanner', () => {
  test('reads whitespace delimited doubles with the en_US number forms', () => {
    const scanner = new Scanner('10 1.5\n1,234 7\n');
    assert.equal(scanner.nextDouble(), 10);
    assert.equal(scanner.nextDouble(), 1.5);
    assert.equal(scanner.nextLine(), '');
    assert.equal(scanner.nextDouble(), 1234);
    assert.equal(scanner.nextDouble(), 7);
  });

  test('produces the empty tokens a single character delimiter implies', () => {
    const scanner = new Scanner('a,,b').useDelimiter('[ ,\\r\\n]');
    assert.equal(scanner.next(), 'a');
    assert.equal(scanner.next(), '');
    assert.equal(scanner.next(), 'b');
  });

  test('nextLine consumes through the line separator', () => {
    const scanner = new Scanner('one\r\n\ntwo');
    assert.equal(scanner.nextLine(), 'one');
    assert.equal(scanner.nextLine(), '');
    assert.equal(scanner.nextLine(), 'two');
    assert.equal(scanner.hasNextLine(), false);
  });

  test('a token that does not match throws InputMismatchException', () => {
    const scanner = new Scanner('abc');
    assert.throws(() => scanner.nextDouble(), (e) => e.toString() === 'java.util.InputMismatchException');
  });
});

describe('String.replaceAll', () => {
  test('expands the replacement string', () => {
    assert.equal(replaceAllLiteralPattern('a-%host-b', '%host', 'node1'), 'a-node1-b');
    assert.equal(replaceAllLiteralPattern('%host%host', '%host', 'x'), 'xx');
    assert.equal(replaceAllLiteralPattern('%host', '%host', '$0'), '%host');
    assert.equal(replaceAllLiteralPattern('%host', '%host', '\\$'), '$');
  });

  test('rejects malformed replacements as Java does', () => {
    assert.throws(
      () => replaceAllLiteralPattern('%host', '%host', 'a$b'),
      (e) => e.toString() === 'java.lang.IllegalArgumentException: Illegal group reference',
    );
    assert.throws(
      () => replaceAllLiteralPattern('%host', '%host', '$1'),
      (e) => e.toString() === 'java.lang.IndexOutOfBoundsException: No group 1',
    );
    assert.throws(
      () => replaceAllLiteralPattern('%host', '%host', 'a\\'),
      (e) => e.toString() === 'java.lang.IllegalArgumentException: character to be escaped is missing',
    );
  });
});
