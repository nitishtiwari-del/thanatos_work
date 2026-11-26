import { doubleToString, parseDouble, parseLong, parseIntJava } from '../src/java/jdouble.js';
import { formatF, formatS, formatD, dateToString, formatDateTag } from '../src/java/jformat.js';

function t(name, actual, expected) {
  const a = JSON.stringify(actual);
  const e = JSON.stringify(expected);
  if (a !== e) {
    console.log('FAIL', name, 'got', a, 'want', e);
    process.exitCode = 1;
  } else {
    console.log('ok  ', name, '=', a);
  }
}

// Double.toString
t('toString 0', doubleToString(0), '0.0');
t('toString -0', doubleToString(-0), '-0.0');
t('toString 1', doubleToString(1), '1.0');
t('toString 1.5', doubleToString(1.5), '1.5');
t('toString 1000', doubleToString(1000), '1000.0');
t('toString 0.001', doubleToString(0.001), '0.001');
t('toString 0.0001', doubleToString(0.0001), '1.0E-4');
t('toString 1e7', doubleToString(1e7), '1.0E7');
t('toString 9999999', doubleToString(9999999), '9999999.0');
t('toString 1.23e-5', doubleToString(1.23e-5), '1.23E-5');
t('toString 1e20', doubleToString(1e20), '1.0E20');
t('toString 123456.789', doubleToString(123456.789), '123456.789');
t('toString NaN', doubleToString(NaN), 'NaN');
t('toString Inf', doubleToString(Infinity), 'Infinity');
t('toString -Inf', doubleToString(-Infinity), '-Infinity');
t('toString 0.5', doubleToString(0.5), '0.5');
t('toString 2.5e-10', doubleToString(2.5e-10), '2.5E-10');
t('toString 1234567890123456800', doubleToString(1234567890123456800), '1.2345678901234568E18');
t('toString 1e-3', doubleToString(1e-3), '0.001');
t('toString 100000', doubleToString(100000), '100000.0');
t('toString 0.666666', doubleToString(2 / 3), '0.6666666666666666');

// parseDouble
t('pd 1', parseDouble('1'), 1);
t('pd 1.5', parseDouble('1.5'), 1.5);
t('pd -1.5', parseDouble('-1.5'), -1.5);
t('pd +1.5', parseDouble('+1.5'), 1.5);
t('pd 1e3', parseDouble('1e3'), 1000);
t('pd 1E-3', parseDouble('1E-3'), 0.001);
t('pd .5', parseDouble('.5'), 0.5);
t('pd 5.', parseDouble('5.'), 5);
t('pd 5f', parseDouble('5f'), 5);
t('pd 5d', parseDouble('5D'), 5);
t('pd NaN', String(parseDouble('NaN')), 'NaN');
t('pd -NaN', String(parseDouble('-NaN')), 'NaN');
t('pd Infinity', parseDouble('Infinity'), Infinity);
t('pd -Infinity', parseDouble('-Infinity'), -Infinity);
t('pd  5  ', parseDouble(' 5 '), 5);
t('pd 0x1p3', parseDouble('0x1p3'), 8);
t('pd 0x1.8p1', parseDouble('0x1.8p1'), 3);
t('pd 1e309', parseDouble('1e309'), Infinity);
t('pd 4.9E-324', parseDouble('4.9E-324'), 5e-324);
try { parseDouble('abc'); t('pd abc', 'no-throw', 'throw'); } catch (e) { t('pd abc msg', e.message, 'For input string: "abc"'); }
try { parseDouble(''); t('pd empty', 'no-throw', 'throw'); } catch (e) { t('pd empty msg', e.message, 'empty String'); }
try { parseDouble('0x1'); t('pd 0x1', 'no-throw', 'throw'); } catch (e) { t('pd 0x1 msg', e.message, 'For input string: "0x1"'); }
try { parseLong('99999999999999999999'); t('pl big', 'no-throw', 'throw'); } catch (e) { t('pl big msg', e.message, 'For input string: "99999999999999999999"'); }
try { parseLong(''); } catch (e) { t('pl empty msg', e.message, 'For input string: ""'); }
t('pl 9223372036854775807', parseLong('9223372036854775807').toString(), '9223372036854775807');
t('pl -9223372036854775808', parseLong('-9223372036854775808').toString(), '-9223372036854775808');
t('pl +5', parseLong('+5').toString(), '5');
t('pi 2147483647', parseIntJava('2147483647'), 2147483647);
try { parseIntJava('2147483648'); t('pi big', 'no-throw', 'throw'); } catch (e) { t('pi big msg', e.message, 'For input string: "2147483648"'); }

// formatF
t('%.3f 0.001', formatF(0.001, undefined, 3), '0.001');
t('%.3f 1e9', formatF(1e9, undefined, 3), '1000000000.000');
t('%.3f 2.675', formatF(2.675, undefined, 3), '2.675');
// (the exact double 2.675 is 2.6749999999999998..., so Java's HALF_UP
// rounding at two decimals gives 2.67, not 2.68)
t('%.2f 2.675', formatF(2.675, undefined, 2), '2.67');
t('%.2f 0.125', formatF(0.125, undefined, 2), '0.13');
t('%.1f 0.25', formatF(0.25, undefined, 1), '0.3');
t('%.2f -0.001', formatF(-0.001, undefined, 2), '-0.00');
t('%.2f -0.005', formatF(-0.005, undefined, 2), '-0.01');
t('%.3f 1e23', formatF(1e23, undefined, 3), '99999999999999991611392.000');
t('%.12f 0.1', formatF(0.1, undefined, 12), '0.100000000000');
t('%7.3f 1.5', formatF(1.5, 7, 3), '  1.500');
t('%4.3f 1000.5', formatF(1000.5, 4, 3), '1000.500');
t('%.3f NaN', formatF(NaN, undefined, 3), 'NaN');
t('%.3f Inf', formatF(Infinity, undefined, 3), 'Infinity');
t('%.3f -Inf', formatF(-Infinity, undefined, 3), '-Infinity');
t('%.3f 0', formatF(0, undefined, 3), '0.000');
t('%.3f 1234567890.1234', formatF(1234567890.1234, undefined, 3), '1234567890.123');
t('%.3f 1e-5', formatF(1e-5, undefined, 3), '0.000');
t('%.3f 5e-4', formatF(5e-4, undefined, 3), '0.001');
// (the exact double 1.005 is 1.00499999999999989..., so Java's HALF_UP
// rounding at two decimals gives 1.00, not 1.01)
t('%.2f 1.005', formatF(1.005, undefined, 2), '1.00');
t('%.3f 1762950000.1234567', formatF(1762950000.1234567, undefined, 3), '1762950000.123');

// formatD / formatS
t('%12d 123', formatD(123n, 12), '         123');
t('%12d big', formatD(9223372036854775807n, 12), '9223372036854775807');
t('%12s', formatS('Value', 12), '       Value');
t('%s Double 99.0', formatS(99.0), '99.0');
t('%s Double 0.1', formatS(0.1), '0.1');

// dateToString (TZ should be UTC in the grading env; this test sets TZ externally)
t('date 0', dateToString(0, 'UTC'), 'Thu Jan 01 00:00:00 UTC 1970');
t('date 1234567890123', dateToString(1234567890123, 'UTC'), 'Fri Feb 13 23:31:30 UTC 2009');
t('date 1762950000000', dateToString(1762950000000, 'UTC'), 'Wed Nov 12 12:20:00 UTC 2025');
t('date Long.MAX', dateToString(9223372036854775807, 'UTC'), 'Sun Aug 17 07:12:55 UTC 292278994');
t('date Long.MIN', dateToString(-9223372036854775808, 'UTC'), 'Sun May 16 16:47:04 UTC -292275055');
t('date 1582-10-15', dateToString(-12219292800000, 'UTC'), 'Fri Oct 15 00:00:00 UTC 1582');
t('date 1582-10-14', dateToString(-12219379200000, 'UTC'), 'Thu Oct 14 00:00:00 UTC 1582');
t('date 1969', dateToString(-1000, 'UTC'), 'Wed Dec 31 23:59:59 UTC 1969');
t('date 1969 pad', dateToString(-60000 * 60 * 24 * 2, 'UTC'), 'Tue Dec 30 00:00:00 UTC 1969');
t('date tag', formatDateTag(1762950000000), '251112.1220');
t('date year 999', dateToString(-30641760000000, 'UTC'), 'Tue Jan 01 00:00:00 UTC 0999');
t('date tag2', formatDateTag(1234567890123), '090213.2331');
console.log('done');
