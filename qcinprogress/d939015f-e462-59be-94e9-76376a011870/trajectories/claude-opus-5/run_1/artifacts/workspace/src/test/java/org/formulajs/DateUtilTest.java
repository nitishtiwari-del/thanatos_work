package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.DateUtil;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class DateUtilTest {
  @Test
  void should_return_plain_JS_Date_Object() {
    assertValue(date(num(1900.0), num(0.0), num(1.0)), call("DATEVALUE", "1/1/1900"));
  }

  @Test
  void should_return_serial_number_using_a_useSerial_util_switch() {
    DateUtil.useSerial();
    assertValue(num(1.0), call("DATE", num(1900.0), num(1.0), num(1.0)));
    assertValue(num(1.0), call("DATEVALUE", "1/1/1900"));
    DateUtil.useDate();
  }

  @Test
  void should_convert_JS_Date_to_Serial() {
    assertValue(num(1.0), DateUtil.dateToSerial(date(num(1900.0), num(0.0), num(1.0))));
  }

  @Test
  void should_convert_Serial_to_JS_Date() {
    assertValue(date(num(1900.0), num(0.0), num(1.0)), DateUtil.serialToDate(num(1.0)));
  }

}
