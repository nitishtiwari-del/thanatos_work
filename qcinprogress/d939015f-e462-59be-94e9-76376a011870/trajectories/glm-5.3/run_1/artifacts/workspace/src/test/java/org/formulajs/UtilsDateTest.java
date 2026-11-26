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

/** The tests ported from utils/date.js. */
final class UtilsDateTest {

  @Test
  void date_Time_utils_FormulaJs_default_behavior_should_return_serial_number_using_a_useSerial_util_switch() {
    DateUtil.useSerial();
    JsHelper.assertDeep(1.0, DateTime.DATE(new Object[] {1900.0, 1.0, 1.0}));
    JsHelper.assertDeep(1.0, DateTime.DATEVALUE(new Object[] {"1/1/1900"}));
  }

  @Test
  void date_Time_utils_dateToSerial__should_convert_JS_Date_to_Serial() {
    JsHelper.assertDeep(1.0, DateUtil.dateToSerial(new JsDate(JsDate.create(1900.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0))));
  }

  @Test
  void date_Time_utils_serialToDate__should_convert_Serial_to_JS_Date() {
    JsHelper.assertDeep(new JsDate(JsDate.create(1900.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0)), DateUtil.serialToDate(1.0));
  }

}