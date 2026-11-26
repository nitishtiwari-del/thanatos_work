// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
// A modified version of the test file from the following repository:
// Date.parse with progressive enhancement for ISO 8601 <https://github.com/csnover/js-iso8601>
// NON-CONFORMANT EDITION. (c) 2011 Colin Snover <http://zetafleet.com>, released under the MIT licence.
package com.jquense.yup;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.jquense.yup.js.JsDateParse;
import com.jquense.yup.util.ParseIsoDate;
import org.junit.jupiter.api.Test;

/**
 * The tests of the ISO 8601 parser the date schema reads, ported from test/util/parseIsoDate.ts. The
 * local times are UTC here, as the command pins {@code TZ=UTC}.
 */
class ParseIsoDateTest {

  private static final double SIX_HOURS = 6 * 60 * 60 * 1000;
  private static final double SIX_HOURS_THIRTY = SIX_HOURS + 30 * 60 * 1000;
  private static final double EPOCH_LOCAL_TIME = JsDateParse.make(1970, 0, 1, 0, 0, 0, 0);

  private static double local(
      double year, double month, double day, double hour, double minute, double second, double ms) {
    return JsDateParse.make(year, month, day, hour, minute, second, ms);
  }

  private static double utc(double year, double month, double day) {
    return JsDateParse.makeUtc((long) year, (long) month, (long) day, 0, 0, 0, 0);
  }

  private static double utc(
      double year, double month, double day, double hour, double minute, double second, double ms) {
    return JsDateParse.makeUtc((long) year, (long) month, (long) day, (long) hour, (long) minute,
        (long) second, (long) ms);
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The plain dates

  @Test
  void parsesPlainDates() {
    assertEquals(EPOCH_LOCAL_TIME, ParseIsoDate.parseIsoDate("1970-01-01"));
    assertEquals(local(2001, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("2001"));
    assertEquals(local(2001, 1, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("2001-02"));
    assertEquals(local(2001, 1, 3, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("2001-02-03"));
    assertEquals(local(-2001, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("-002001"));
    assertEquals(local(-2001, 1, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("-002001-02"));
    assertEquals(local(-2001, 1, 3, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("-002001-02-03"));
    assertEquals(local(10000, 1, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("+010000-02"));
    assertEquals(local(10000, 1, 3, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("+010000-02-03"));
    assertEquals(local(-10000, 1, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("-010000-02"));
    assertEquals(local(-10000, 1, 3, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("-010000-02-03"));
  }

  /**
   * The runtime's date constructor and Date.UTC carry a two-digit year over to the century it shares
   * with 1900, so the timestamps the reader builds from one do the same.
   */
  @Test
  void carriesTwoDigitYearsToThe1900s() {
    assertEquals(local(1900, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("0000-01-01"));
    assertEquals(local(1999, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("0099-01-01"));
    assertEquals(utc(1900, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("0000-01-01T00:00:00Z"));
    assertEquals(utc(1999, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("0099-01-01T00:00Z"));
    assertEquals(
        utc(1999, 0, 1, 8, 0, 0, 0), ParseIsoDate.parseIsoDate("0099-01-01T10:00:00+02:00"));
    // A three-digit year stays its own.
    assertEquals(local(100, 0, 1, 0, 0, 0, 0), ParseIsoDate.parseIsoDate("0100-01-01"));
  }

  @Test
  void refusesDatesWithoutDigits() {
    assertTrue(Double.isNaN(ParseIsoDate.parseIsoDate("asdf")));
    assertTrue(Double.isNaN(ParseIsoDate.parseIsoDate("1970-as-df")));
  }

  @Test
  void fallsBackToTheRuntimeForShortForms() {
    assertEquals(EPOCH_LOCAL_TIME, ParseIsoDate.parseIsoDate("1970-01-"));
    assertEquals(EPOCH_LOCAL_TIME, ParseIsoDate.parseIsoDate("19700101"));
    assertEquals(EPOCH_LOCAL_TIME, ParseIsoDate.parseIsoDate("197001"));
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The date-times

  @Test
  void parsesDateTimesWithoutATimeZone() {
    assertEquals(local(2001, 1, 3, 4, 5, 0, 0), ParseIsoDate.parseIsoDate("2001-02-03T04:05"));
    assertEquals(local(2001, 1, 3, 4, 5, 6, 0), ParseIsoDate.parseIsoDate("2001-02-03T04:05:06"));
    assertEquals(
        local(2001, 1, 3, 4, 5, 6, 7), ParseIsoDate.parseIsoDate("2001-02-03T04:05:06.007"));
  }

  @Test
  void parsesDateTimesWithTheZuluZone() {
    assertEquals(utc(2001, 1, 3, 4, 5, 0, 0), ParseIsoDate.parseIsoDate("2001-02-03T04:05Z"));
    assertEquals(utc(2001, 1, 3, 4, 5, 6, 0), ParseIsoDate.parseIsoDate("2001-02-03T04:05:06Z"));
    assertEquals(
        utc(2001, 1, 3, 4, 5, 6, 7), ParseIsoDate.parseIsoDate("2001-02-03T04:05:06.007Z"));
  }

  @Test
  void parsesDateTimesWithAnOffsetZone() {
    assertEquals(utc(2001, 1, 3, 4, 5, 0, 0), ParseIsoDate.parseIsoDate("2001-02-03T04:05-00:00"));
    assertEquals(utc(2001, 1, 3, 4, 5, 6, 0), ParseIsoDate.parseIsoDate("2001-02-03T04:05:06-00:00"));
    assertEquals(
        utc(2001, 1, 3, 4, 5, 6, 7), ParseIsoDate.parseIsoDate("2001-02-03T04:05:06.007-00:00"));

    assertEquals(utc(2001, 1, 3, 4, 5, 0, 0), ParseIsoDate.parseIsoDate("2001-02-03T04:05+00:00"));
    assertEquals(utc(2001, 1, 3, 4, 5, 6, 0), ParseIsoDate.parseIsoDate("2001-02-03T04:05:06+00:00"));
    assertEquals(
        utc(2001, 1, 3, 4, 5, 6, 7), ParseIsoDate.parseIsoDate("2001-02-03T04:05:06.007+00:00"));

    assertEquals(
        utc(2001, 1, 3, 4, 5, 0, 0) + SIX_HOURS_THIRTY,
        ParseIsoDate.parseIsoDate("2001-02-03T04:05-06:30"));
    assertEquals(
        utc(2001, 1, 3, 4, 5, 6, 0) + SIX_HOURS_THIRTY,
        ParseIsoDate.parseIsoDate("2001-02-03T04:05:06-06:30"));
    assertEquals(
        utc(2001, 1, 3, 4, 5, 6, 7) + SIX_HOURS_THIRTY,
        ParseIsoDate.parseIsoDate("2001-02-03T04:05:06.007-06:30"));

    assertEquals(
        utc(2001, 1, 3, 4, 5, 0, 0) - SIX_HOURS_THIRTY,
        ParseIsoDate.parseIsoDate("2001-02-03T04:05+06:30"));
    assertEquals(
        utc(2001, 1, 3, 4, 5, 6, 0) - SIX_HOURS_THIRTY,
        ParseIsoDate.parseIsoDate("2001-02-03T04:05:06+06:30"));
    assertEquals(
        utc(2001, 1, 3, 4, 5, 6, 7) - SIX_HOURS_THIRTY,
        ParseIsoDate.parseIsoDate("2001-02-03T04:05:06.007+06:30"));
  }

  @Test
  void parsesIncompleteDateTimes() {
    assertEquals(
        local(2001, 0, 1, 4, 5, 6, 7), ParseIsoDate.parseIsoDate("2001T04:05:06.007"));
    assertEquals(
        local(2001, 1, 1, 4, 5, 6, 7), ParseIsoDate.parseIsoDate("2001-02T04:05:06.007"));
    assertEquals(local(-10000, 0, 1, 4, 5, 0, 0), ParseIsoDate.parseIsoDate("-010000T04:05"));
    assertEquals(local(-10000, 1, 1, 4, 5, 0, 0), ParseIsoDate.parseIsoDate("-010000-02T04:05"));
    assertEquals(local(-10000, 1, 3, 4, 5, 0, 0), ParseIsoDate.parseIsoDate("-010000-02-03T04:05"));
  }

  @Test
  void fallsBackForInvalidDateTimes() {
    assertEquals(EPOCH_LOCAL_TIME, ParseIsoDate.parseIsoDate("1970-01-01 00:00:00"));
    assertEquals(EPOCH_LOCAL_TIME, ParseIsoDate.parseIsoDate("1970-01-01T00:00:00.000000"));
    assertEquals(EPOCH_LOCAL_TIME, ParseIsoDate.parseIsoDate("1970-01-01T00:00:00,000"));
    assertEquals(JsDateParse.parse("1970-01-01T00:00:00+0630"),
        ParseIsoDate.parseIsoDate("1970-01-01T00:00:00+0630"));
    assertEquals(EPOCH_LOCAL_TIME, ParseIsoDate.parseIsoDate("1970-01-01T0000"));
    assertTrue(Double.isNaN(ParseIsoDate.parseIsoDate("1970-01-01T00:00.000")));
  }
}
