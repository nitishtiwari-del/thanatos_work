package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.DateTime;
import org.formulajs.lib.DateUtil;
import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class DateTimeTest {
  @Test
  void should_thrown_an_error_in_case_of_malformed_input() {
    assertValue(Errors.NUM, call("DATE", num(-1.0), num(1.0), num(1.0)));
    assertValue(Errors.VALUE, call("DATE", "invalid"));
  }

  @Test
  void should_return_a_Serial_number() {
    DateUtil.useSerial();
    assertValue(num(39507.0), call("DATE", num(2008.0), num(2.0), num(29.0)));
    DateUtil.useDate();
  }

  @Test
  void DATEDIF() {
    assertValue(num(2.0), call("DATEDIF", "1/1/2001", "1/1/2003", "Y"));
    assertValue(num(2.0), call("DATEDIF", "1/1/2001", "3/1/2003", "Y"));
    assertValue(num(440.0), call("DATEDIF", "6/1/2001", "8/15/2002", "D"));
    assertValue(num(9.0), call("DATEDIF", "2007-01-01", "2007-01-10", "d"));
    assertValue(num(0.0), call("DATEDIF", "2007-01-01", "2007-01-31", "m"));
    assertValue(num(1.0), call("DATEDIF", "2007-01-01", "2007-02-01", "m"));
    assertValue(num(1.0), call("DATEDIF", "2007-01-01", "2007-02-28", "m"));
    assertValue(num(364.0), call("DATEDIF", "2007-01-01", "2007-12-31", "d"));
    assertValue(num(0.0), call("DATEDIF", "2007-01-01", "2007-01-31", "y"));
    assertValue(num(547.0), call("DATEDIF", "2007-01-01", "2008-07-01", "d"));
    assertValue(num(18.0), call("DATEDIF", "2007-01-01", "2008-07-01", "m"));
    assertValue(num(6.0), call("DATEDIF", "2007-01-01", "2008-07-01", "ym"));
    assertValue(num(182.0), call("DATEDIF", "2007-01-01", "2008-07-01", "yd"));
    assertValue(num(181.0), call("DATEDIF", "2008-01-01", "2009-07-01", "yd"));
    assertValue(num(30.0), call("DATEDIF", "2007-01-01", "2007-01-31", "md"));
    assertValue(num(0.0), call("DATEDIF", "2007-02-01", "2009-03-01", "md"));
    assertValue(num(0.0), call("DATEDIF", "2008-02-01", "2009-03-01", "md"));
    assertValue(num(0.0), call("DATEDIF", "2008-02-01", "2009-03-01", "md"));
    assertValue(num(14.0), call("DATEDIF", "1959-07-20", "2020-05-04", "md"));
  }

  @Test
  void should_parse_a_date_string() {
    assertValue(date(num(1900.0), num(0.0), num(1.0)), call("DATEVALUE", "1/1/1900"));
    assertValue(date(num(9999.0), num(11.0), num(31.0)), call("DATEVALUE", "12/31/9999"));
    assertValue(Errors.VALUE, call("DATEVALUE", "foo bar"));
    assertValue(Errors.VALUE, call("DATEVALUE", num(1.0)));
  }

  @Test
  void should_return_a_Serial_number_() {
    DateUtil.useSerial();
    assertValue(num(39507.0), call("DATEVALUE", "02/29/2008"));
    DateUtil.useDate();
  }

  @Test
  void DAY() {
    assertValue(num(1.0), call("DAY", num(1.0)));
    assertValue(num(31.0), call("DAY", num(2958465.0)));
    assertValue(num(1.0), call("DAY", "1"));
    assertValue(num(1.0), call("DAY", "1/1/1900"));
    assertValue(num(1.0), call("DAY", date(num(1900.0), num(0.0), num(1.0))));
    assertValue(Errors.NUM, call("DAY", num(-1.0)));
    assertValue(Errors.VALUE, call("DAY", "a"));
  }

  @Test
  void DAYS() {
    assertValue(num(1.0), call("DAYS", num(2.0), num(1.0)));
    assertValue(num(1.0), call("DAYS", "1/2/1900", "1/1/1900"));
    assertValue(num(1.0), call("DAYS", date(num(1900.0), num(1.0), num(2.0)), date(num(1900.0), num(1.0), num(1.0))));
    assertValue(Errors.VALUE, call("DAYS", "a", num(1.0)));
    assertValue(Errors.VALUE, call("DAYS", num(1.0), "a"));
    assertValue(num(0.0), call("DAYS", "1/1/1900 00:20", "1/1/1900 01:30"));
    assertValue(num(0.0), call("DAYS", DateTime.NOW(), DateTime.TODAY()));
  }

  @Test
  void DAYS360() {
    assertValue(num(1.0), call("DAYS360", "1/1/1901", "1/2/1901", Boolean.TRUE));
    assertValue(num(359.0), call("DAYS360", "1/1/1901", "12/31/1901", Boolean.TRUE));
    assertValue(num(360.0), call("DAYS360", "1/1/1901", "1/1/1902", Boolean.TRUE));
    assertValue(num(30.0), call("DAYS360", "1/1/1901", "2/1/1901", Boolean.TRUE));
    assertValue(num(1.0), call("DAYS360", "1/1/1901", "1/2/1901", Boolean.FALSE));
    assertValue(num(1.0), call("DAYS360", "1/1/1901", "1/2/1901"));
    assertValue(num(360.0), call("DAYS360", "1/1/1901", "12/31/1901", Boolean.FALSE));
    assertValue(num(360.0), call("DAYS360", "1/1/1901", "12/31/1901"));
    assertValue(num(360.0), call("DAYS360", "1/1/1901", "1/1/1902", Boolean.FALSE));
    assertValue(num(30.0), call("DAYS360", "1/1/1901", "2/1/1901", Boolean.FALSE));
    assertValue(num(330.0), call("DAYS360", "1/30/1901", "12/31/1901", Boolean.FALSE));
    assertValue(Errors.VALUE, call("DAYS360", "1/1/1901", "a"));
    assertValue(Errors.VALUE, call("DAYS360", "a", "1/2/1901"));
    assertValue(Errors.VALUE, call("DAYS360", "1/1/1901", "1/2/1901", "a"));
  }

  @Test
  void should_compute_EDATE() {
    assertValue(Errors.VALUE, call("EDATE", "a", num(0.0)));
    assertValue(Errors.VALUE, call("EDATE", "1/1/1900", "a"));
    assertValue(date(num(2011.0), num(1.0), num(23.0)), call("EDATE", date(num(2011.0), num(0.0), num(23.0)), num(1.0)));
    assertValue(date(num(2023.0), num(3.0), num(27.0)), call("EDATE", date(num(2023.0), num(2.0), num(27.0)), num(1.0)));
    assertValue(date(num(2023.0), num(3.0), num(28.0)), call("EDATE", date(num(2023.0), num(2.0), num(28.0)), num(1.0)));
    assertValue(date(num(2023.0), num(3.0), num(29.0)), call("EDATE", date(num(2023.0), num(2.0), num(29.0)), num(1.0)));
    assertValue(date(num(2023.0), num(3.0), num(30.0)), call("EDATE", date(num(2023.0), num(2.0), num(30.0)), num(1.0)));
    assertValue(date(num(2023.0), num(3.0), num(30.0)), call("EDATE", date(num(2023.0), num(2.0), num(31.0)), num(1.0)));
    assertValue(date(num(2023.0), num(1.0), num(27.0)), call("EDATE", date(num(2023.0), num(2.0), num(27.0)), num(-1.0)));
    assertValue(date(num(2023.0), num(1.0), num(28.0)), call("EDATE", date(num(2023.0), num(2.0), num(28.0)), num(-1.0)));
    assertValue(date(num(2023.0), num(1.0), num(28.0)), call("EDATE", date(num(2023.0), num(2.0), num(29.0)), num(-1.0)));
    assertValue(date(num(2023.0), num(1.0), num(28.0)), call("EDATE", date(num(2023.0), num(2.0), num(30.0)), num(-1.0)));
    assertValue(date(num(2023.0), num(1.0), num(28.0)), call("EDATE", date(num(2023.0), num(2.0), num(31.0)), num(-1.0)));
    assertValue(date(num(2008.0), num(1.0), num(29.0)), call("EDATE", date(num(2008.0), num(2.0), num(31.0)), num(-1.0)));
    assertValue(date(num(2100.0), num(1.0), num(28.0)), call("EDATE", date(num(2100.0), num(2.0), num(31.0)), num(-1.0)));
  }

  @Test
  void should_return_Serial() {
    DateUtil.useSerial();
    assertValue(num(39507.0), call("EDATE", date(num(2008.0), num(2.0), num(31.0)), num(-1.0)));
    DateUtil.useDate();
  }

  @Test
  void EOMONTH() {
    assertValue(Errors.VALUE, call("EOMONTH", "a", num(0.0)));
    assertValue(Errors.VALUE, call("EOMONTH", "1/1/1900", "a"));
    assertValue(date(num(2006.0), num(0.0), num(31.0)), call("EOMONTH", "1/1/2005", num(12.0)));
    assertValue(date(num(2011.0), num(1.0), num(28.0)), call("EOMONTH", date(num(2011.0), num(0.0), num(2.0)), num(1.0)));
  }

  @Test
  void should_return_Serial_() {
    DateUtil.useSerial();
    assertValue(num(38748.0), call("EOMONTH", "1/1/2005", num(12.0)));
    DateUtil.useDate();
  }

  @Test
  void HOUR() {
    assertValue(num(0.0), call("HOUR", "1/1/1900"));
    assertValue(num(1.0), call("HOUR", "1/1/1900 1:00"));
    assertValue(Errors.VALUE, call("HOUR", "a"));
  }

  @Test
  void ISOWEEKNUM() {
    assertValue(num(1.0), call("ISOWEEKNUM", "1/1/1901"));
    assertValue(num(2.0), call("ISOWEEKNUM", "1/8/1901"));
    assertValue(num(52.0), call("ISOWEEKNUM", "12/29/1901"));
    assertValue(num(23.0), call("ISOWEEKNUM", "6/6/1902"));
    assertValue(Errors.VALUE, call("ISOWEEKNUM", "a"));
    assertValue(num(5.0), call("ISOWEEKNUM", date("2021-02-04T00:00:00.123Z")));
  }

  @Test
  void MINUTE() {
    assertValue(num(0.0), call("MINUTE", "1/1/1901"));
    assertValue(num(1.0), call("MINUTE", "1/1/1901 1:01"));
    assertValue(Errors.VALUE, call("MINUTE", "a"));
  }

  @Test
  void MONTH() {
    assertValue(num(1.0), call("MONTH", "1/1/1900"));
    assertValue(num(12.0), call("MONTH", "12/1/1900"));
    assertValue(Errors.VALUE, call("MONTH", "a"));
  }

  @Test
  void NETWORKDAYS() {
    assertValue(num(1.0), call("NETWORKDAYS", "2013-12-04", "2013-12-04"));
    assertValue(num(2.0), call("NETWORKDAYS", "2013-12-04", "2013-12-05"));
    assertValue(num(3.0), call("NETWORKDAYS", "2013-12-04", "2013-12-06"));
    assertValue(num(3.0), call("NETWORKDAYS", "2013-12-04", "2013-12-07"));
    assertValue(num(3.0), call("NETWORKDAYS", "2013-12-04", "2013-12-08"));
    assertValue(num(4.0), call("NETWORKDAYS", "2013-12-04", "2013-12-09"));
    assertValue(num(0.0), call("NETWORKDAYS", "2013-12-07", "2013-12-07"));
    assertValue(num(0.0), call("NETWORKDAYS", "2013-12-07", "2013-12-08"));
    assertValue(num(1.0), call("NETWORKDAYS", "12/4/2013", "12/4/2013"));
    assertValue(num(22.0), call("NETWORKDAYS", "12/4/2013", "1/4/2014", "1/1/2014"));
    assertValue(num(20.0), call("NETWORKDAYS", "12/4/2013", "1/4/2014", array("1/1/2014", "1/2/2014", "1/3/2014")));
    assertValue(Errors.VALUE, call("NETWORKDAYS", "a", "1/2/1900"));
    assertValue(Errors.VALUE, call("NETWORKDAYS", "1/1/1900", "a"));
    assertValue(Errors.VALUE, call("NETWORKDAYS", "1/1/1900", "2/1/1900", "a"));
  }

  @Test
  void NETWORKDAYS_INTL() {
    assertValue(num(2.0), call("NETWORKDAYS.INTL", "12/4/2013", "12/5/2013"));
    assertValue(num(0.0), call("NETWORKDAYS.INTL", "12/8/2013", "12/9/2013", num(2.0)));
    assertValue(Errors.VALUE, call("NETWORKDAYS.INTL", "12/4/2013", "12/4/2013", num(-1.0)));
    assertValue(Errors.VALUE, call("NETWORKDAYS.INTL", "1/1/2021", "2/24/2021", "smlkml"));
    assertValue(Errors.VALUE, call("NETWORKDAYS.INTL", "1/1/2021", "2/24/2021", "00011"));
    assertValue(num(32.0), call("NETWORKDAYS.INTL", "1/1/2021", "2/24/2021", "0001101"));
    assertValue(num(4.0), call("NETWORKDAYS.INTL", "11/01/2021", "11/30/2021", "1110111"));
  }

  @Test
  void should_be_able_to_return_Serial() {
    DateUtil.useSerial();
    DateUtil.useDate();
  }

  @Test
  void SECOND() {
    assertValue(num(0.0), call("SECOND", "1/1/1900"));
    assertValue(num(1.0), call("SECOND", "1/1/1900 1:00:01"));
    assertValue(Errors.VALUE, call("SECOND", "a"));
  }

  @Test
  void TIME() {
    assertValue(num(0.0), call("TIME", num(0.0), num(0.0), num(0.0)));
    assertApproximately(num(0.04237268518518519), call("TIME", num(1.0), num(1.0), num(1.0)), num(1e-9));
    assertValue(Errors.NUM, call("TIME", num(-1.0), num(-1.0), num(-1.0)));
    assertValue(Errors.VALUE, call("TIME", "invalid"));
  }

  @Test
  void TIMEVALUE() {
    assertValue(num(0.0), call("TIMEVALUE", "1/1/1900 00:00:00"));
    assertApproximately(num(0.5), call("TIMEVALUE", "1/1/1900 12:00:00"), num(1e-9));
    assertValue(Errors.VALUE, call("TIMEVALUE", "a"));
  }

  @Test
  void should_return_Serial__() {
    DateUtil.useSerial();
    DateUtil.useDate();
  }

  @Test
  void WEEKDAY() {
    assertValue(num(3.0), call("WEEKDAY", "1/1/1901"));
    assertValue(num(2.0), call("WEEKDAY", "1/1/1901", num(2.0)));
    assertValue(Errors.VALUE, call("WEEKDAY", "a"));
  }

  @Test
  void WEEKNUM() {
    assertValue(num(1.0), call("WEEKNUM", "1/1/1900"));
    assertValue(num(5.0), call("WEEKNUM", "2/1/1900"));
    assertValue(num(6.0), call("WEEKNUM", "2/1/1909", num(2.0)));
    assertValue(num(1.0), call("WEEKNUM", "1/1/1901", num(21.0)));
    assertValue(Errors.VALUE, call("WEEKNUM", "a"));
  }

  @Test
  void WORKDAY() {
    assertValue(Errors.VALUE, call("WORKDAY", "a", num(1.0), "1/2/1900"));
    assertValue(Errors.VALUE, call("WORKDAY", "1/1/1900", "a"));
    assertValue(Errors.VALUE, call("WORKDAY", "1/1/1900", num(1.0), "a"));
    assertValue(Errors.VALUE, call("WORKDAY", "1/1/1900", num(-1.0)));
  }

  @Test
  void WORKDAY_INTL() {
    assertValue(Errors.VALUE, call("WORKDAY.INTL", "1/1/1900", num(1.0), "a"));
  }

  @Test
  void YEAR() {
    assertValue(num(1900.0), call("YEAR", "1/1/1900"));
    assertValue(Errors.VALUE, call("YEAR", "a"));
  }

  @Test
  void YEARFRAC() {
    assertApproximately(num(0.002777777777777778), call("YEARFRAC", "1/1/1900", "1/2/1900"), num(1e-3));
    assertApproximately(num(0.16666666666666666), call("YEARFRAC", "1/31/1900", "3/31/1900", num(0.0)), num(1e-3));
    assertApproximately(num(0.002777777777777778), call("YEARFRAC", "1/31/1900", "2/1/1900", num(0.0)), num(1e-3));
    assertApproximately(num(0.16666666666666666), call("YEARFRAC", "1/30/1900", "3/31/1900", num(0.0)), num(1e-3));
    assertApproximately(num(0.0027397260273972603), call("YEARFRAC", "1/1/1900", "1/2/1900", num(1.0)), num(1e-3));
    assertValue(num(1.0), call("YEARFRAC", "1/1/1904", "1/1/1905", num(1.0)));
    assertValue(num(1.0), call("YEARFRAC", "5/1/1903", "5/1/1904", num(1.0)));
    assertApproximately(num(0.00273224043715847), call("YEARFRAC", "1/1/1904", "1/2/1904", num(1.0)), num(1e-3));
    assertApproximately(num(0.002777777777777778), call("YEARFRAC", "1/1/1900", "1/2/1900", num(2.0)), num(1e-3));
    assertApproximately(num(0.0027397260273972603), call("YEARFRAC", "1/1/1900", "1/2/1900", num(3.0)), num(1e-3));
    assertApproximately(num(0.002777777777777778), call("YEARFRAC", "1/1/1900", "1/2/1900", num(4.0)), num(1e-3));
    assertValue(Errors.VALUE, call("YEARFRAC", "a", "1/2/1900"));
    assertValue(Errors.VALUE, call("YEARFRAC", "1/1/1900", "a"));
  }

}
