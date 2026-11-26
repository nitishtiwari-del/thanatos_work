package org.formulajs;

import org.formulajs.formula.Common;
import org.formulajs.formula.CriteriaEval;
import org.formulajs.formula.DateUtil;
import org.formulajs.formula.DateTime;
import org.formulajs.formula.Database;
import org.formulajs.formula.Engineering;
import org.formulajs.formula.Errors;
import org.formulajs.formula.Financial;
import org.formulajs.formula.Information;
import org.formulajs.formula.Logical;
import org.formulajs.formula.LookupReference;
import org.formulajs.formula.MathTrig;
import org.formulajs.formula.Statistical;
import org.formulajs.formula.Symbols;
import org.formulajs.formula.Text;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsDate;
import org.formulajs.js.Undefined;
import org.junit.jupiter.api.Test;

/** The tests ported from date-time.js. */
final class DateTimeTest {

  @Test
  void date_Time_DATE_should_thrown_an_error_in_case_of_malformed_input() {
    JsHelper.assertDeep(Errors.NUM, DateTime.DATE(new Object[] {-1.0, 1.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DATE(new Object[] {"invalid"}));
  }

  @Test
  void date_Time_DATE_should_create_date() {
    Object date = DateTime.DATE(new Object[] {1900.0, 1.0, 1.0});
    JsHelper.assertDeep(1900.0, date.getFullYear());
    JsHelper.assertDeep(1.0, date.getDate());
  }

  @Test
  void date_Time_DATE_should_accept_negative_day_number() {
    Object date = DateTime.DATE(new Object[] {1900.0, 1.0, -1.0});
    JsHelper.assertDeep(1899.0, date.getFullYear());
    JsHelper.assertDeep(30.0, date.getDate());
  }

  @Test
  void date_Time_DATE_should_accept_negative_month_number() {
    Object date = DateTime.DATE(new Object[] {2000.0, -36.0, 1.0});
    JsHelper.assertDeep(1996.0, date.getFullYear());
    JsHelper.assertDeep(1.0, date.getDate());
  }

  @Test
  void date_Time_DATE_should_return_a_Serial_number() {
    JsHelper.assertDeep(39507.0, DateTime.DATE(new Object[] {2008.0, 2.0, 29.0}));
  }

  @Test
  void date_Time_DATE_should_be_Excel_behaviour_but_we_do_not_want_to_recreate_it() {
  }

  @Test
  void date_Time_DATEDIF() {
    JsHelper.assertDeep(2.0, DateTime.DATEDIF(new Object[] {"1/1/2001", "1/1/2003", "Y"}));
    JsHelper.assertDeep(2.0, DateTime.DATEDIF(new Object[] {"1/1/2001", "3/1/2003", "Y"}));
    JsHelper.assertDeep(440.0, DateTime.DATEDIF(new Object[] {"6/1/2001", "8/15/2002", "D"}));
    JsHelper.assertDeep(9.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2007-01-10", "d"}));
    JsHelper.assertDeep(0.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2007-01-31", "m"}));
    JsHelper.assertDeep(1.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2007-02-01", "m"}));
    JsHelper.assertDeep(1.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2007-02-28", "m"}));
    JsHelper.assertDeep(364.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2007-12-31", "d"}));
    JsHelper.assertDeep(0.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2007-01-31", "y"}));
    JsHelper.assertDeep(547.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2008-07-01", "d"}));
    JsHelper.assertDeep(18.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2008-07-01", "m"}));
    JsHelper.assertDeep(6.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2008-07-01", "ym"}));
    JsHelper.assertDeep(182.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2008-07-01", "yd"}));
    JsHelper.assertDeep(181.0, DateTime.DATEDIF(new Object[] {"2008-01-01", "2009-07-01", "yd"}));
    JsHelper.assertDeep(30.0, DateTime.DATEDIF(new Object[] {"2007-01-01", "2007-01-31", "md"}));
    JsHelper.assertDeep(0.0, DateTime.DATEDIF(new Object[] {"2007-02-01", "2009-03-01", "md"}));
    JsHelper.assertDeep(0.0, DateTime.DATEDIF(new Object[] {"2008-02-01", "2009-03-01", "md"}));
    JsHelper.assertDeep(0.0, DateTime.DATEDIF(new Object[] {"2008-02-01", "2009-03-01", "md"}));
    JsHelper.assertDeep(14.0, DateTime.DATEDIF(new Object[] {"1959-07-20", "2020-05-04", "md"}));
  }

  @Test
  void date_Time_DATEVALUE_should_parse_a_date_string() {
    JsHelper.assertDeep(new JsDate(JsDate.create(1900.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0)), DateTime.DATEVALUE(new Object[] {"1/1/1900"}));
    JsHelper.assertDeep(new JsDate(JsDate.create(9999.0, 11.0, 31.0, 0.0, 0.0, 0.0, 0.0)), DateTime.DATEVALUE(new Object[] {"12/31/9999"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DATEVALUE(new Object[] {"foo bar"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DATEVALUE(new Object[] {1.0}));
  }

  @Test
  void date_Time_DATEVALUE_should_return_a_Serial_number() {
    JsHelper.assertDeep(39507.0, DateTime.DATEVALUE(new Object[] {"02/29/2008"}));
  }

  @Test
  void date_Time_DAY() {
    JsHelper.assertDeep(1.0, DateTime.DAY(new Object[] {1.0}));
    JsHelper.assertDeep(31.0, DateTime.DAY(new Object[] {2958465.0}));
    JsHelper.assertDeep(1.0, DateTime.DAY(new Object[] {"1"}));
    JsHelper.assertDeep(1.0, DateTime.DAY(new Object[] {"1/1/1900"}));
    JsHelper.assertDeep(1.0, DateTime.DAY(new Object[] {new JsDate(JsDate.create(1900.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0))}));
    JsHelper.assertDeep(Errors.NUM, DateTime.DAY(new Object[] {-1.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DAY(new Object[] {"a"}));
  }

  @Test
  void date_Time_DAYS() {
    JsHelper.assertDeep(1.0, DateTime.DAYS(new Object[] {2.0, 1.0}));
    JsHelper.assertDeep(1.0, DateTime.DAYS(new Object[] {"1/2/1900", "1/1/1900"}));
    JsHelper.assertDeep(1.0, DateTime.DAYS(new Object[] {new JsDate(JsDate.create(1900.0, 1.0, 2.0, 0.0, 0.0, 0.0, 0.0)), new JsDate(JsDate.create(1900.0, 1.0, 1.0, 0.0, 0.0, 0.0, 0.0))}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DAYS(new Object[] {"a", 1.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DAYS(new Object[] {1.0, "a"}));
    JsHelper.assertDeep(0.0, DateTime.DAYS(new Object[] {"1/1/1900 00:20", "1/1/1900 01:30"}));
  }

  @Test
  void date_Time_DAYS360() {
    JsHelper.assertDeep(1.0, DateTime.DAYS360(new Object[] {"1/1/1901", "1/2/1901", Boolean.TRUE}));
    JsHelper.assertDeep(359.0, DateTime.DAYS360(new Object[] {"1/1/1901", "12/31/1901", Boolean.TRUE}));
    JsHelper.assertDeep(360.0, DateTime.DAYS360(new Object[] {"1/1/1901", "1/1/1902", Boolean.TRUE}));
    JsHelper.assertDeep(30.0, DateTime.DAYS360(new Object[] {"1/1/1901", "2/1/1901", Boolean.TRUE}));
    JsHelper.assertDeep(1.0, DateTime.DAYS360(new Object[] {"1/1/1901", "1/2/1901", Boolean.FALSE}));
    JsHelper.assertDeep(1.0, DateTime.DAYS360(new Object[] {"1/1/1901", "1/2/1901"}));
    JsHelper.assertDeep(360.0, DateTime.DAYS360(new Object[] {"1/1/1901", "12/31/1901", Boolean.FALSE}));
    JsHelper.assertDeep(360.0, DateTime.DAYS360(new Object[] {"1/1/1901", "12/31/1901"}));
    JsHelper.assertDeep(360.0, DateTime.DAYS360(new Object[] {"1/1/1901", "1/1/1902", Boolean.FALSE}));
    JsHelper.assertDeep(30.0, DateTime.DAYS360(new Object[] {"1/1/1901", "2/1/1901", Boolean.FALSE}));
    JsHelper.assertDeep(330.0, DateTime.DAYS360(new Object[] {"1/30/1901", "12/31/1901", Boolean.FALSE}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DAYS360(new Object[] {"1/1/1901", "a"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DAYS360(new Object[] {"a", "1/2/1901"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.DAYS360(new Object[] {"1/1/1901", "1/2/1901", "a"}));
  }

  @Test
  void date_Time_EDATE_should_compute_EDATE() {
    JsHelper.assertDeep(Errors.VALUE, DateTime.EDATE(new Object[] {"a", 0.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.EDATE(new Object[] {"1/1/1900", "a"}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2011.0, 1.0, 23.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2011.0, 0.0, 23.0, 0.0, 0.0, 0.0, 0.0)), 1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 3.0, 27.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 27.0, 0.0, 0.0, 0.0, 0.0)), 1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 3.0, 28.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 28.0, 0.0, 0.0, 0.0, 0.0)), 1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 3.0, 29.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 29.0, 0.0, 0.0, 0.0, 0.0)), 1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 3.0, 30.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 30.0, 0.0, 0.0, 0.0, 0.0)), 1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 3.0, 30.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 31.0, 0.0, 0.0, 0.0, 0.0)), 1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 1.0, 27.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 27.0, 0.0, 0.0, 0.0, 0.0)), -1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 1.0, 28.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 28.0, 0.0, 0.0, 0.0, 0.0)), -1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 1.0, 28.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 29.0, 0.0, 0.0, 0.0, 0.0)), -1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 1.0, 28.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 30.0, 0.0, 0.0, 0.0, 0.0)), -1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2023.0, 1.0, 28.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2023.0, 2.0, 31.0, 0.0, 0.0, 0.0, 0.0)), -1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2008.0, 1.0, 29.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2008.0, 2.0, 31.0, 0.0, 0.0, 0.0, 0.0)), -1.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2100.0, 1.0, 28.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2100.0, 2.0, 31.0, 0.0, 0.0, 0.0, 0.0)), -1.0}));
  }

  @Test
  void date_Time_EDATE_should_return_Serial() {
    JsHelper.assertDeep(39507.0, DateTime.EDATE(new Object[] {new JsDate(JsDate.create(2008.0, 2.0, 31.0, 0.0, 0.0, 0.0, 0.0)), -1.0}));
  }

  @Test
  void date_Time_EOMONTH_EOMONTH() {
    JsHelper.assertDeep(Errors.VALUE, DateTime.EOMONTH(new Object[] {"a", 0.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.EOMONTH(new Object[] {"1/1/1900", "a"}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2006.0, 0.0, 31.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EOMONTH(new Object[] {"1/1/2005", 12.0}));
    JsHelper.assertDeep(new JsDate(JsDate.create(2011.0, 1.0, 28.0, 0.0, 0.0, 0.0, 0.0)), DateTime.EOMONTH(new Object[] {new JsDate(JsDate.create(2011.0, 0.0, 2.0, 0.0, 0.0, 0.0, 0.0)), 1.0}));
  }

  @Test
  void date_Time_EOMONTH_should_return_Serial() {
    JsHelper.assertDeep(38748.0, DateTime.EOMONTH(new Object[] {"1/1/2005", 12.0}));
  }

  @Test
  void date_Time_HOUR() {
    JsHelper.assertDeep(0.0, DateTime.HOUR(new Object[] {"1/1/1900"}));
    JsHelper.assertDeep(1.0, DateTime.HOUR(new Object[] {"1/1/1900 1:00"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.HOUR(new Object[] {"a"}));
  }

  @Test
  void date_Time_ISOWEEKNUM() {
    JsHelper.assertDeep(1.0, DateTime.ISOWEEKNUM(new Object[] {"1/1/1901"}));
    JsHelper.assertDeep(2.0, DateTime.ISOWEEKNUM(new Object[] {"1/8/1901"}));
    JsHelper.assertDeep(52.0, DateTime.ISOWEEKNUM(new Object[] {"12/29/1901"}));
    JsHelper.assertDeep(23.0, DateTime.ISOWEEKNUM(new Object[] {"6/6/1902"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.ISOWEEKNUM(new Object[] {"a"}));
    JsHelper.assertDeep(5.0, DateTime.ISOWEEKNUM(new Object[] {JsDate.fromValue("2021-02-04T00:00:00.123Z")}));
  }

  @Test
  void date_Time_MINUTE() {
    JsHelper.assertDeep(0.0, DateTime.MINUTE(new Object[] {"1/1/1901"}));
    JsHelper.assertDeep(1.0, DateTime.MINUTE(new Object[] {"1/1/1901 1:01"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.MINUTE(new Object[] {"a"}));
  }

  @Test
  void date_Time_MONTH() {
    JsHelper.assertDeep(1.0, DateTime.MONTH(new Object[] {"1/1/1900"}));
    JsHelper.assertDeep(12.0, DateTime.MONTH(new Object[] {"12/1/1900"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.MONTH(new Object[] {"a"}));
  }

  @Test
  void date_Time_NETWORKDAYS() {
    JsHelper.assertDeep(1.0, DateTime.NETWORKDAYS(new Object[] {"2013-12-04", "2013-12-04"}));
    JsHelper.assertDeep(2.0, DateTime.NETWORKDAYS(new Object[] {"2013-12-04", "2013-12-05"}));
    JsHelper.assertDeep(3.0, DateTime.NETWORKDAYS(new Object[] {"2013-12-04", "2013-12-06"}));
    JsHelper.assertDeep(3.0, DateTime.NETWORKDAYS(new Object[] {"2013-12-04", "2013-12-07"}));
    JsHelper.assertDeep(3.0, DateTime.NETWORKDAYS(new Object[] {"2013-12-04", "2013-12-08"}));
    JsHelper.assertDeep(4.0, DateTime.NETWORKDAYS(new Object[] {"2013-12-04", "2013-12-09"}));
    JsHelper.assertDeep(0.0, DateTime.NETWORKDAYS(new Object[] {"2013-12-07", "2013-12-07"}));
    JsHelper.assertDeep(0.0, DateTime.NETWORKDAYS(new Object[] {"2013-12-07", "2013-12-08"}));
    JsHelper.assertDeep(1.0, DateTime.NETWORKDAYS(new Object[] {"12/4/2013", "12/4/2013"}));
    JsHelper.assertDeep(22.0, DateTime.NETWORKDAYS(new Object[] {"12/4/2013", "1/4/2014", "1/1/2014"}));
    JsHelper.assertDeep(20.0, DateTime.NETWORKDAYS(new Object[] {"12/4/2013", "1/4/2014", JsArray.of("1/1/2014", "1/2/2014", "1/3/2014")}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.NETWORKDAYS(new Object[] {"a", "1/2/1900"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.NETWORKDAYS(new Object[] {"1/1/1900", "a"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.NETWORKDAYS(new Object[] {"1/1/1900", "2/1/1900", "a"}));
  }

  @Test
  void date_Time_NETWORKDAYS_INTL() {
    JsHelper.assertDeep(2.0, DateTime.NETWORKDAYS_INTL(new Object[] {"12/4/2013", "12/5/2013"}));
    JsHelper.assertDeep(0.0, DateTime.NETWORKDAYS_INTL(new Object[] {"12/8/2013", "12/9/2013", 2.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.NETWORKDAYS_INTL(new Object[] {"12/4/2013", "12/4/2013", -1.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.NETWORKDAYS_INTL(new Object[] {"1/1/2021", "2/24/2021", "smlkml"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.NETWORKDAYS_INTL(new Object[] {"1/1/2021", "2/24/2021", "00011"}));
    JsHelper.assertDeep(32.0, DateTime.NETWORKDAYS_INTL(new Object[] {"1/1/2021", "2/24/2021", "0001101"}));
    JsHelper.assertDeep(4.0, DateTime.NETWORKDAYS_INTL(new Object[] {"11/01/2021", "11/30/2021", "1110111"}));
  }

  @Test
  void date_Time_NOW_NOW() {
  }

  @Test
  void date_Time_NOW_should_be_able_to_return_Serial() {
  }

  @Test
  void date_Time_SECOND() {
    JsHelper.assertDeep(0.0, DateTime.SECOND(new Object[] {"1/1/1900"}));
    JsHelper.assertDeep(1.0, DateTime.SECOND(new Object[] {"1/1/1900 1:00:01"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.SECOND(new Object[] {"a"}));
  }

  @Test
  void date_Time_TIME() {
    JsHelper.assertDeep(0.0, DateTime.TIME(new Object[] {0.0, 0.0, 0.0}));
    JsHelper.assertClose(0.04237268518518519, DateTime.TIME(new Object[] {1.0, 1.0, 1.0}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, DateTime.TIME(new Object[] {-1.0, -1.0, -1.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.TIME(new Object[] {"invalid"}));
  }

  @Test
  void date_Time_TIMEVALUE() {
    JsHelper.assertDeep(0.0, DateTime.TIMEVALUE(new Object[] {"1/1/1900 00:00:00"}));
    JsHelper.assertClose(0.5, DateTime.TIMEVALUE(new Object[] {"1/1/1900 12:00:00"}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, DateTime.TIMEVALUE(new Object[] {"a"}));
  }

  @Test
  void date_Time_TODAY_should_return_Serial() {
  }

  @Test
  void date_Time_WEEKDAY() {
    JsHelper.assertDeep(3.0, DateTime.WEEKDAY(new Object[] {"1/1/1901"}));
    JsHelper.assertDeep(2.0, DateTime.WEEKDAY(new Object[] {"1/1/1901", 2.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.WEEKDAY(new Object[] {"a"}));
  }

  @Test
  void date_Time_WEEKNUM() {
    JsHelper.assertDeep(1.0, DateTime.WEEKNUM(new Object[] {"1/1/1900"}));
    JsHelper.assertDeep(5.0, DateTime.WEEKNUM(new Object[] {"2/1/1900"}));
    JsHelper.assertDeep(6.0, DateTime.WEEKNUM(new Object[] {"2/1/1909", 2.0}));
    JsHelper.assertDeep(1.0, DateTime.WEEKNUM(new Object[] {"1/1/1901", 21.0}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.WEEKNUM(new Object[] {"a"}));
  }

  @Test
  void date_Time_WORKDAY() {
    JsHelper.assertDeep(Errors.VALUE, DateTime.WORKDAY(new Object[] {"a", 1.0, "1/2/1900"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.WORKDAY(new Object[] {"1/1/1900", "a"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.WORKDAY(new Object[] {"1/1/1900", 1.0, "a"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.WORKDAY(new Object[] {"1/1/1900", -1.0}));
  }

  @Test
  void date_Time_WORKDAY_INTL() {
    JsHelper.assertDeep(Errors.VALUE, DateTime.WORKDAY_INTL(new Object[] {"1/1/1900", 1.0, "a"}));
  }

  @Test
  void date_Time_YEAR() {
    JsHelper.assertDeep(1900.0, DateTime.YEAR(new Object[] {"1/1/1900"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.YEAR(new Object[] {"a"}));
  }

  @Test
  void date_Time_YEARFRAC() {
    JsHelper.assertClose(0.002777777777777778, DateTime.YEARFRAC(new Object[] {"1/1/1900", "1/2/1900"}), 1e-3);
    JsHelper.assertClose(0.16666666666666666, DateTime.YEARFRAC(new Object[] {"1/31/1900", "3/31/1900", 0.0}), 1e-3);
    JsHelper.assertClose(0.002777777777777778, DateTime.YEARFRAC(new Object[] {"1/31/1900", "2/1/1900", 0.0}), 1e-3);
    JsHelper.assertClose(0.16666666666666666, DateTime.YEARFRAC(new Object[] {"1/30/1900", "3/31/1900", 0.0}), 1e-3);
    JsHelper.assertClose(0.0027397260273972603, DateTime.YEARFRAC(new Object[] {"1/1/1900", "1/2/1900", 1.0}), 1e-3);
    JsHelper.assertDeep(1.0, DateTime.YEARFRAC(new Object[] {"1/1/1904", "1/1/1905", 1.0}));
    JsHelper.assertDeep(1.0, DateTime.YEARFRAC(new Object[] {"5/1/1903", "5/1/1904", 1.0}));
    JsHelper.assertClose(0.00273224043715847, DateTime.YEARFRAC(new Object[] {"1/1/1904", "1/2/1904", 1.0}), 1e-3);
    JsHelper.assertClose(0.002777777777777778, DateTime.YEARFRAC(new Object[] {"1/1/1900", "1/2/1900", 2.0}), 1e-3);
    JsHelper.assertClose(0.0027397260273972603, DateTime.YEARFRAC(new Object[] {"1/1/1900", "1/2/1900", 3.0}), 1e-3);
    JsHelper.assertClose(0.002777777777777778, DateTime.YEARFRAC(new Object[] {"1/1/1900", "1/2/1900", 4.0}), 1e-3);
    JsHelper.assertDeep(Errors.VALUE, DateTime.YEARFRAC(new Object[] {"a", "1/2/1900"}));
    JsHelper.assertDeep(Errors.VALUE, DateTime.YEARFRAC(new Object[] {"1/1/1900", "a"}));
  }

}