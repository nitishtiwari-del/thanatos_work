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

/** The tests ported from math-trig.js. */
final class MathTrigTest {

  @Test
  void math_Trig_ABS() {
    JsHelper.assertDeep(0.0, MathTrig.ABS(new Object[0]));
    JsHelper.assertDeep(0.0, MathTrig.ABS(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ABS(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, MathTrig.ABS(new Object[] {-1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ABS(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ACOS() {
    JsHelper.assertDeep(MathTrig.ACOS(new Object[] {0.0}), MathTrig.ACOS(new Object[0]));
    JsHelper.assertDeep(MathTrig.ACOS(new Object[] {0.0}), MathTrig.ACOS(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ACOS(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.ACOS(new Object[] {100.0}));
    JsHelper.assertDeep(0.0, MathTrig.ACOS(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ACOS(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ACOSH() {
    JsHelper.assertDeep(Errors.NUM, MathTrig.ACOSH(new Object[0]));
    JsHelper.assertDeep(Errors.NUM, MathTrig.ACOSH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ACOSH(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.ACOSH(new Object[] {-100.0}));
    JsHelper.assertDeep(0.0, MathTrig.ACOSH(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ACOSH(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ACOT() {
    JsHelper.assertDeep(MathTrig.ACOT(new Object[] {0.0}), MathTrig.ACOT(new Object[0]));
    JsHelper.assertDeep(MathTrig.ACOT(new Object[] {0.0}), MathTrig.ACOT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ACOT(new Object[] {Errors.NA}));
    JsHelper.assertClose(0.7853981633974483, MathTrig.ACOT(new Object[] {1.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ACOT(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ACOTH() {
    JsHelper.assertDeep(Errors.NUM, MathTrig.ACOTH(new Object[0]));
    JsHelper.assertDeep(Errors.NUM, MathTrig.ACOTH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ACOTH(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.ACOTH(new Object[] {0.1}));
    JsHelper.assertDeep(Double.POSITIVE_INFINITY, MathTrig.ACOTH(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ACOTH(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_AGGREGATE() {
    JsHelper.assertDeep(2.0, MathTrig.AGGREGATE(new Object[] {1.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(3.0, MathTrig.AGGREGATE(new Object[] {2.0, 4.0, JsArray.of(1.0, 2.0, 3.0, "does not count")}));
    JsHelper.assertDeep(4.0, MathTrig.AGGREGATE(new Object[] {3.0, 4.0, JsArray.of(1.0, 2.0, 3.0, "counts")}));
    JsHelper.assertDeep(3.0, MathTrig.AGGREGATE(new Object[] {4.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.AGGREGATE(new Object[] {5.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(6.0, MathTrig.AGGREGATE(new Object[] {6.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.AGGREGATE(new Object[] {7.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertClose(0.816496580927726, MathTrig.AGGREGATE(new Object[] {8.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}), 1e-9);
    JsHelper.assertDeep(6.0, MathTrig.AGGREGATE(new Object[] {9.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.AGGREGATE(new Object[] {10.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertClose(0.6666666666666666, MathTrig.AGGREGATE(new Object[] {11.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}), 1e-9);
    JsHelper.assertDeep(2.0, MathTrig.AGGREGATE(new Object[] {12.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.AGGREGATE(new Object[] {13.0, 4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(2.0, MathTrig.AGGREGATE(new Object[] {14.0, 4.0, JsArray.of(1.0, 2.0, 3.0), 2.0}));
    JsHelper.assertDeep(2.0, MathTrig.AGGREGATE(new Object[] {15.0, 4.0, JsArray.of(1.0, 2.0, 3.0), 2.0}));
    JsHelper.assertClose(1.8, MathTrig.AGGREGATE(new Object[] {16.0, 4.0, JsArray.of(1.0, 2.0, 3.0), 0.4}), 1e-9);
    JsHelper.assertDeep(2.0, MathTrig.AGGREGATE(new Object[] {17.0, 4.0, JsArray.of(1.0, 2.0, 3.0), 2.0}));
    JsHelper.assertClose(1.6, MathTrig.AGGREGATE(new Object[] {18.0, 4.0, JsArray.of(1.0, 2.0, 3.0), 0.4}), 1e-9);
    JsHelper.assertDeep(2.0, MathTrig.AGGREGATE(new Object[] {19.0, 4.0, JsArray.of(1.0, 2.0, 3.0), 2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.AGGREGATE(new Object[] {"invalid", 4.0, JsArray.of(1.0, 2.0, 3.0), 2.0}));
  }

  @Test
  void math_Trig_ARABIC() {
    JsHelper.assertDeep(0.0, MathTrig.ARABIC(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ARABIC(new Object[] {Errors.NA}));
    JsHelper.assertDeep(10.0, MathTrig.ARABIC(new Object[] {"X"}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ARABIC(new Object[] {"ABC"}));
  }

  @Test
  void math_Trig_ASIN() {
    JsHelper.assertDeep(0.0, MathTrig.ASIN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ASIN(new Object[] {Errors.NA}));
    JsHelper.assertClose(0.5235987755982989, MathTrig.ASIN(new Object[] {0.5}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, MathTrig.ASIN(new Object[] {-100.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ASIN(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ASINH() {
    JsHelper.assertDeep(0.0, MathTrig.ASINH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ASINH(new Object[] {Errors.NA}));
    JsHelper.assertClose(0.48121182505960347, MathTrig.ASINH(new Object[] {0.5}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ASINH(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ATAN() {
    JsHelper.assertDeep(0.0, MathTrig.ATAN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ATAN(new Object[] {Errors.NA}));
    JsHelper.assertClose(0.7853981633974483, MathTrig.ATAN(new Object[] {1.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ATAN(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ATAN2() {
    JsHelper.assertDeep(0.0, MathTrig.ATAN2(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ATAN2(new Object[] {Errors.NA}));
    JsHelper.assertClose(0.7853981633974483, MathTrig.ATAN2(new Object[] {1.0, 1.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ATAN2(new Object[] {1.0, "invalid"}));
  }

  @Test
  void math_Trig_ATANH() {
    JsHelper.assertDeep(0.0, MathTrig.ATANH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ATANH(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Double.POSITIVE_INFINITY, MathTrig.ATANH(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ATANH(new Object[] {"invalid"}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.ATANH(new Object[] {100.0}));
  }

  @Test
  void math_Trig_BASE() {
    JsHelper.assertDeep(Errors.NUM, MathTrig.BASE(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.BASE(new Object[] {7.0, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.BASE(new Object[] {7.0, null}));
    JsHelper.assertDeep("0", MathTrig.BASE(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.BASE(new Object[] {Errors.NA, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.BASE(new Object[] {2.0, Errors.NA}));
    JsHelper.assertDeep("111", MathTrig.BASE(new Object[] {7.0, 2.0}));
    JsHelper.assertDeep("0000000400", MathTrig.BASE(new Object[] {400.0, 10.0, 10.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.BASE(new Object[] {"invalid", 10.0, 10.0}));
  }

  @Test
  void math_Trig_CEILING() {
    JsHelper.assertDeep(0.0, MathTrig.CEILING(new Object[0]));
    JsHelper.assertDeep(0.0, MathTrig.CEILING(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.CEILING(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.CEILING(new Object[] {1.0, Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.CEILING(new Object[] {Errors.NA, Errors.NA}));
    JsHelper.assertDeep(0.0, MathTrig.CEILING(new Object[] {4.1}));
    JsHelper.assertDeep(5.0, MathTrig.CEILING(new Object[] {4.1, 1.0}));
    JsHelper.assertDeep(-4.0, MathTrig.CEILING(new Object[] {-4.1, 1.0}));
    JsHelper.assertDeep(0.0, MathTrig.CEILING(new Object[] {4.1, 0.0}));
    JsHelper.assertDeep(5.0, MathTrig.CEILING(new Object[] {4.1, 1.0}));
    JsHelper.assertDeep(6.0, MathTrig.CEILING(new Object[] {4.1, 2.0}));
    JsHelper.assertDeep(-4.0, MathTrig.CEILING(new Object[] {-4.1, 2.0}));
    JsHelper.assertDeep(-6.0, MathTrig.CEILING(new Object[] {-4.1, -2.0}));
    JsHelper.assertDeep(1005.0, MathTrig.CEILING(new Object[] {1000.0, 15.0}));
    JsHelper.assertDeep(1008.0, MathTrig.CEILING(new Object[] {1000.0, 10.5}));
    JsHelper.assertDeep(7.92, MathTrig.CEILING(new Object[] {7.7, 0.24}));
    JsHelper.assertClose(1.3, MathTrig.CEILING(new Object[] {1.234, 0.1}), 1e-9);
    JsHelper.assertClose(-1.2, MathTrig.CEILING(new Object[] {-1.234, 0.1}), 1e-9);
    JsHelper.assertClose(-1.3, MathTrig.CEILING(new Object[] {-1.234, -0.1}), 1e-9);
    JsHelper.assertClose(-1.24, MathTrig.CEILING(new Object[] {-1.234, -0.01}), 1e-9);
    JsHelper.assertClose(-1.234, MathTrig.CEILING(new Object[] {-1.234, -0.001}), 1e-9);
  }

  @Test
  void math_Trig_CEILING_MATH() {
    JsHelper.assertDeep(0.0, MathTrig.CEILING_MATH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.CEILING_MATH(new Object[] {Errors.NA}));
    JsHelper.assertDeep(25.0, MathTrig.CEILING_MATH(new Object[] {24.3, 5.0}));
    JsHelper.assertDeep(7.0, MathTrig.CEILING_MATH(new Object[] {6.7}));
    JsHelper.assertDeep(7.0, MathTrig.CEILING_MATH(new Object[] {6.7, 1.0}));
    JsHelper.assertDeep(-8.0, MathTrig.CEILING_MATH(new Object[] {-8.1, 2.0}));
    JsHelper.assertDeep(-6.0, MathTrig.CEILING_MATH(new Object[] {-5.5, 2.0, -1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.CEILING_MATH(new Object[] {-5.5, 2.0, "invalid"}));
    JsHelper.assertDeep(-4.0, MathTrig.CEILING_MATH(new Object[] {-4.1, 2.0, 0.0}));
    JsHelper.assertDeep(-6.0, MathTrig.CEILING_MATH(new Object[] {-4.1, 2.0, -1.0}));
    JsHelper.assertDeep(-4.0, MathTrig.CEILING_MATH(new Object[] {-4.1, -2.0, 0.0}));
    JsHelper.assertDeep(-6.0, MathTrig.CEILING_MATH(new Object[] {-4.1, -2.0, -1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.CEILING_MATH(new Object[] {-4.1, -2.0, "invalid"}));
    JsHelper.assertDeep(1005.0, MathTrig.CEILING_MATH(new Object[] {1000.0, 15.0}));
    JsHelper.assertDeep(1008.0, MathTrig.CEILING_MATH(new Object[] {1000.0, 10.5}));
    JsHelper.assertDeep(7.92, MathTrig.CEILING_MATH(new Object[] {7.7, 0.24}));
    JsHelper.assertDeep(-6.0, MathTrig.CEILING_MATH(new Object[] {-5.5, 2.0, 1.0}));
    JsHelper.assertDeep(211.0, MathTrig.CEILING_MATH(new Object[] {210.67}));
    JsHelper.assertDeep(-6.0, MathTrig.CEILING_MATH(new Object[] {-5.5, 2.0, 1.0}));
    JsHelper.assertDeep(-5.94, MathTrig.CEILING_MATH(new Object[] {-5.5, 0.66, -1.0}));
    JsHelper.assertDeep(-5.61, MathTrig.CEILING_MATH(new Object[] {-5.5, 0.33, 1.0}));
  }

  @Test
  void math_Trig_CEILING_PRECISE() {
    JsHelper.assertDeep(0.0, MathTrig.CEILING_PRECISE(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.CEILING_PRECISE(new Object[] {Errors.NA}));
    JsHelper.assertDeep(5.0, MathTrig.CEILING_PRECISE(new Object[] {4.3}));
    JsHelper.assertDeep(5.0, MathTrig.CEILING_PRECISE(new Object[] {4.3, 1.0}));
    JsHelper.assertDeep(-4.0, MathTrig.CEILING_PRECISE(new Object[] {-4.3, 1.0}));
    JsHelper.assertDeep(6.0, MathTrig.CEILING_PRECISE(new Object[] {4.3, 2.0}));
    JsHelper.assertDeep(6.0, MathTrig.CEILING_PRECISE(new Object[] {4.3, -2.0}));
    JsHelper.assertDeep(-4.0, MathTrig.CEILING_PRECISE(new Object[] {-4.3, 2.0}));
    JsHelper.assertDeep(-4.0, MathTrig.CEILING_PRECISE(new Object[] {-4.3, -2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.CEILING_PRECISE(new Object[] {-4.3, "invalid"}));
  }

  @Test
  void math_Trig_COMBIN() {
    JsHelper.assertDeep(1.0, MathTrig.COMBIN(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(1.0, MathTrig.COMBIN(new Object[] {10.0, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.COMBIN(new Object[] {Undefined.VALUE, 10.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.COMBIN(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.COMBIN(new Object[] {5.0, 10.0}));
    JsHelper.assertDeep(1.0, MathTrig.COMBIN(new Object[] {0.0, 0.0}));
    JsHelper.assertDeep(1.0, MathTrig.COMBIN(new Object[] {1.0, 0.0}));
    JsHelper.assertDeep(1.0, MathTrig.COMBIN(new Object[] {1.0, 1.0}));
    JsHelper.assertDeep(2.0, MathTrig.COMBIN(new Object[] {2.0, 1.0}));
    JsHelper.assertDeep(1.0, MathTrig.COMBIN(new Object[] {2.0, 2.0}));
    JsHelper.assertDeep(3.0, MathTrig.COMBIN(new Object[] {3.0, 1.0}));
    JsHelper.assertDeep(3.0, MathTrig.COMBIN(new Object[] {3.0, 2.0}));
    JsHelper.assertDeep(1.0, MathTrig.COMBIN(new Object[] {3.0, 3.0}));
    JsHelper.assertDeep(120.0, MathTrig.COMBIN(new Object[] {10.0, 3.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.COMBIN(new Object[] {10.0, "invalid"}));
  }

  @Test
  void math_Trig_COMBINA() {
    JsHelper.assertDeep(1.0, MathTrig.COMBINA(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(1.0, MathTrig.COMBINA(new Object[] {10.0, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.COMBINA(new Object[] {Undefined.VALUE, 10.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.COMBINA(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, MathTrig.COMBINA(new Object[] {0.0, 0.0}));
    JsHelper.assertDeep(1.0, MathTrig.COMBINA(new Object[] {1.0, 0.0}));
    JsHelper.assertDeep(1.0, MathTrig.COMBINA(new Object[] {1.0, 1.0}));
    JsHelper.assertDeep(2.0, MathTrig.COMBINA(new Object[] {2.0, 1.0}));
    JsHelper.assertDeep(3.0, MathTrig.COMBINA(new Object[] {2.0, 2.0}));
    JsHelper.assertDeep(3.0, MathTrig.COMBINA(new Object[] {3.0, 1.0}));
    JsHelper.assertDeep(6.0, MathTrig.COMBINA(new Object[] {3.0, 2.0}));
    JsHelper.assertDeep(10.0, MathTrig.COMBINA(new Object[] {3.0, 3.0}));
    JsHelper.assertDeep(220.0, MathTrig.COMBINA(new Object[] {10.0, 3.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.COMBINA(new Object[] {10.0, "invalid"}));
  }

  @Test
  void math_Trig_COS() {
    JsHelper.assertDeep(1.0, MathTrig.COS(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.COS(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, MathTrig.COS(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.COS(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_COSH() {
    JsHelper.assertDeep(1.0, MathTrig.COSH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.COSH(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, MathTrig.COSH(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.COSH(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_COT() {
    JsHelper.assertDeep(Errors.DIV0, MathTrig.COT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.DIV0, MathTrig.COT(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.COT(new Object[] {Errors.NA}));
    JsHelper.assertClose(0.6420926159343306, MathTrig.COT(new Object[] {1.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.COT(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_COTH() {
    JsHelper.assertDeep(Errors.DIV0, MathTrig.COTH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.DIV0, MathTrig.COTH(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.COTH(new Object[] {Errors.NA}));
    JsHelper.assertClose(1.3130352854993312, MathTrig.COTH(new Object[] {1.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.COTH(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_CSC() {
    JsHelper.assertDeep(Errors.DIV0, MathTrig.CSC(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.DIV0, MathTrig.CSC(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.CSC(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.CSC(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_CSCH() {
    JsHelper.assertDeep(Errors.DIV0, MathTrig.CSCH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.DIV0, MathTrig.CSCH(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.CSCH(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.CSCH(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_DECIMAL() {
    JsHelper.assertDeep(Errors.NUM, MathTrig.DECIMAL(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.DECIMAL(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.DECIMAL(new Object[] {2.0, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.DECIMAL(new Object[] {Errors.NA, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.DECIMAL(new Object[] {"0", 2.0}));
    JsHelper.assertDeep(1.0, MathTrig.DECIMAL(new Object[] {"1", 2.0}));
    JsHelper.assertDeep(2.0, MathTrig.DECIMAL(new Object[] {"10", 2.0}));
    JsHelper.assertDeep(10.0, MathTrig.DECIMAL(new Object[] {"10", 10.0}));
    JsHelper.assertDeep(255.0, MathTrig.DECIMAL(new Object[] {"FF", 16.0}));
    JsHelper.assertDeep(1295.0, MathTrig.DECIMAL(new Object[] {"ZZ", 36.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.DECIMAL(new Object[] {"invalid"}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.DECIMAL(new Object[] {"invalid", 2.0}));
  }

  @Test
  void math_Trig_DEGREES() {
    JsHelper.assertDeep(0.0, MathTrig.DEGREES(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.DEGREES(new Object[] {Errors.NA}));
    JsHelper.assertDeep(180.0, MathTrig.DEGREES(new Object[] {Math.PI}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.DEGREES(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_EVEN() {
    JsHelper.assertDeep(0.0, MathTrig.EVEN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.EVEN(new Object[] {Errors.NA}));
    JsHelper.assertDeep(4.0, MathTrig.EVEN(new Object[] {3.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.EVEN(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_EXP() {
    JsHelper.assertDeep(Errors.NA, MathTrig.EXP(new Object[0]));
    JsHelper.assertDeep(1.0, MathTrig.EXP(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(1.0, MathTrig.EXP(new Object[] {null}));
    JsHelper.assertDeep(Errors.NA, MathTrig.EXP(new Object[] {Errors.NA}));
    JsHelper.assertDeep(2.718281828459045, MathTrig.EXP(new Object[] {"1"}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.EXP(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.ERROR, MathTrig.EXP(new Object[] {1.0, 1.0}));
    JsHelper.assertDeep(2.718281828459045, MathTrig.EXP(new Object[] {1.0}));
  }

  @Test
  void math_Trig_FACT() {
    JsHelper.assertDeep(1.0, MathTrig.FACT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.FACT(new Object[] {Errors.NA}));
    JsHelper.assertDeep(720.0, MathTrig.FACT(new Object[] {6.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.FACT(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_FACTDOUBLE() {
    JsHelper.assertDeep(1.0, MathTrig.FACTDOUBLE(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.FACTDOUBLE(new Object[] {Errors.NA}));
    JsHelper.assertDeep(3840.0, MathTrig.FACTDOUBLE(new Object[] {10.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.FACTDOUBLE(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_FLOOR() {
    JsHelper.assertDeep(Errors.DIV0, MathTrig.FLOOR(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.FLOOR(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.FLOOR(new Object[] {Errors.NA}));
    JsHelper.assertDeep(2.0, MathTrig.FLOOR(new Object[] {3.7, 2.0}));
    JsHelper.assertDeep(-2.0, MathTrig.FLOOR(new Object[] {-2.5, -2.0}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.FLOOR(new Object[] {2.5, -2.0}));
    JsHelper.assertClose(1.5, MathTrig.FLOOR(new Object[] {1.58, 0.1}), 1e-9);
    JsHelper.assertClose(0.23, MathTrig.FLOOR(new Object[] {0.234, 0.01}), 1e-9);
    JsHelper.assertDeep(Errors.DIV0, MathTrig.FLOOR(new Object[] {0.234, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.FLOOR(new Object[] {"invalid", 0.0}));
    JsHelper.assertDeep(990.0, MathTrig.FLOOR(new Object[] {1000.0, 15.0}));
    JsHelper.assertDeep(997.5, MathTrig.FLOOR(new Object[] {1000.0, 10.5}));
    JsHelper.assertDeep(7.68, MathTrig.FLOOR(new Object[] {7.7, 0.24}));
    JsHelper.assertDeep(-2.0, MathTrig.FLOOR(new Object[] {-2.5, -2.0}));
  }

  @Test
  void math_Trig_FLOOR_PRECISE() {
    JsHelper.assertDeep(0.0, MathTrig.FLOOR_PRECISE(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(2.0, MathTrig.FLOOR_PRECISE(new Object[] {2.0, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.FLOOR_PRECISE(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.FLOOR_PRECISE(new Object[] {Errors.NA}));
    JsHelper.assertDeep(2014.4, MathTrig.FLOOR_PRECISE(new Object[] {2014.6, 0.2}));
    JsHelper.assertDeep(-4.0, MathTrig.FLOOR_PRECISE(new Object[] {-3.2, -1.0}));
    JsHelper.assertDeep(3.0, MathTrig.FLOOR_PRECISE(new Object[] {3.2, 1.0}));
    JsHelper.assertDeep(-4.0, MathTrig.FLOOR_PRECISE(new Object[] {-3.2, 1.0}));
    JsHelper.assertDeep(3.0, MathTrig.FLOOR_PRECISE(new Object[] {3.2, -1.0}));
    JsHelper.assertDeep(3.0, MathTrig.FLOOR_PRECISE(new Object[] {3.2}));
  }

  @Test
  void math_Trig_FLOOR_MATH() {
    JsHelper.assertDeep(0.0, MathTrig.FLOOR_MATH(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(2.0, MathTrig.FLOOR_MATH(new Object[] {2.0, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.FLOOR_MATH(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.FLOOR_MATH(new Object[] {Errors.NA}));
    JsHelper.assertDeep(20.0, MathTrig.FLOOR_MATH(new Object[] {24.3, 5.0}));
    JsHelper.assertDeep(6.0, MathTrig.FLOOR_MATH(new Object[] {6.7}));
    JsHelper.assertDeep(-10.0, MathTrig.FLOOR_MATH(new Object[] {-8.1, 2.0}));
    JsHelper.assertDeep(0.0, MathTrig.FLOOR_MATH(new Object[] {-8.1, 0.0}));
    JsHelper.assertDeep(-4.0, MathTrig.FLOOR_MATH(new Object[] {-5.5, 2.0, -1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.FLOOR_MATH(new Object[] {"invalid", 0.0}));
    JsHelper.assertDeep(-4.0, MathTrig.FLOOR_MATH(new Object[] {-3.2, -1.0}));
    JsHelper.assertDeep(3.0, MathTrig.FLOOR_MATH(new Object[] {3.2, 1.0}));
    JsHelper.assertDeep(-4.0, MathTrig.FLOOR_MATH(new Object[] {-3.2, 1.0}));
    JsHelper.assertDeep(3.0, MathTrig.FLOOR_MATH(new Object[] {3.2, -1.0}));
    JsHelper.assertDeep(3.0, MathTrig.FLOOR_MATH(new Object[] {3.2}));
    JsHelper.assertDeep(0.0, MathTrig.FLOOR_MATH(new Object[] {3.2, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.FLOOR_MATH(new Object[] {3.2, "invalid"}));
    JsHelper.assertDeep(-4.0, MathTrig.FLOOR_MATH(new Object[] {-2.5, -2.0}));
    JsHelper.assertDeep(-2.0, MathTrig.FLOOR_MATH(new Object[] {-2.5, -2.0, 1.0}));
  }

  @Test
  void math_Trig_GCD() {
    JsHelper.assertDeep(0.0, MathTrig.GCD(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(2.0, MathTrig.GCD(new Object[] {2.0, Undefined.VALUE}));
    JsHelper.assertDeep(1.0, MathTrig.GCD(new Object[] {Undefined.VALUE, 1.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.GCD(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, MathTrig.GCD(new Object[] {5.0, 2.0}));
    JsHelper.assertDeep(12.0, MathTrig.GCD(new Object[] {24.0, 36.0}));
    JsHelper.assertDeep(1.0, MathTrig.GCD(new Object[] {7.0, 1.0}));
    JsHelper.assertDeep(5.0, MathTrig.GCD(new Object[] {5.0, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.GCD(new Object[] {5.0, "invalid"}));
  }

  @Test
  void math_Trig_INT() {
    JsHelper.assertDeep(0.0, MathTrig.INT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.INT(new Object[] {Errors.NA}));
    JsHelper.assertDeep(5.0, MathTrig.INT(new Object[] {5.5}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.INT(new Object[] {"invalid"}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.INT(new Object[] {""}));
    JsHelper.assertDeep(1.0, MathTrig.INT(new Object[] {Boolean.TRUE}));
  }

  @Test
  void math_Trig_ISO_CEILING() {
    JsHelper.assertDeep(0.0, MathTrig.ISO_CEILING(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ISO_CEILING(new Object[] {Errors.NA}));
    JsHelper.assertDeep(0.0, MathTrig.ISO_CEILING(new Object[] {4.3}));
    JsHelper.assertDeep(5.0, MathTrig.ISO_CEILING(new Object[] {4.3, 1.0}));
    JsHelper.assertDeep(-4.0, MathTrig.ISO_CEILING(new Object[] {-4.3, 1.0}));
    JsHelper.assertDeep(6.0, MathTrig.ISO_CEILING(new Object[] {4.3, 2.0}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.ISO_CEILING(new Object[] {4.3, -2.0}));
    JsHelper.assertDeep(-4.0, MathTrig.ISO_CEILING(new Object[] {-4.3, 2.0}));
    JsHelper.assertDeep(-6.0, MathTrig.ISO_CEILING(new Object[] {-4.3, -2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ISO_CEILING(new Object[] {-4.3, "invalid"}));
  }

  @Test
  void math_Trig_LCM() {
    JsHelper.assertDeep(0.0, MathTrig.LCM(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.LCM(new Object[] {Errors.NA, 36.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.LCM(new Object[] {24.0, Errors.NA}));
    JsHelper.assertDeep(0.0, MathTrig.LCM(new Object[] {5.0, Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(0.0, MathTrig.LCM(new Object[] {5.0, 0.0, 2.0}));
    JsHelper.assertDeep(10.0, MathTrig.LCM(new Object[] {5.0, 1.0, 2.0}));
    JsHelper.assertDeep(72.0, MathTrig.LCM(new Object[] {24.0, 36.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.LCM(new Object[] {24.0, "invalid"}));
  }

  @Test
  void math_Trig_LN() {
    JsHelper.assertDeep(Errors.NUM, MathTrig.LN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.LN(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.LN(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, MathTrig.LN(new Object[] {Math.E}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.LN(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_LOG() {
    JsHelper.assertDeep(Errors.NUM, MathTrig.LOG(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.LOG(new Object[] {1.0, Undefined.VALUE}));
    JsHelper.assertDeep(1.0, MathTrig.LOG(new Object[] {10.0, null}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.LOG(new Object[] {Undefined.VALUE, 1.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.LOG(new Object[] {1.0, Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.LOG(new Object[] {Errors.NA, 1.0}));
    JsHelper.assertDeep(1.0, MathTrig.LOG(new Object[] {10.0, 10.0}));
    JsHelper.assertDeep(1.0, MathTrig.LOG(new Object[] {10.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.LOG(new Object[] {10.0, "invalid"}));
  }

  @Test
  void math_Trig_LOG10() {
    JsHelper.assertDeep(Errors.NUM, MathTrig.LOG10(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.LOG10(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, MathTrig.LOG10(new Object[] {10.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.LOG10(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_MMULT_should_return_the_matrix_product_of_two_arrays() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(4.0, 5.0, 6.0), JsArray.of(8.0, 10.0, 12.0), JsArray.of(12.0, 15.0, 18.0)), MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), JsArray.of(JsArray.of(4.0, 5.0, 6.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(4.0, 5.0), JsArray.of(8.0, 10.0), JsArray.of(12.0, 15.0)), MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), JsArray.of(JsArray.of(4.0, 5.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(32.0)), MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0)), JsArray.of(JsArray.of(4.0), JsArray.of(5.0), JsArray.of(6.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(50.0), JsArray.of(122.0)), MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0)), JsArray.of(JsArray.of(7.0), JsArray.of(8.0), JsArray.of(9.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(32.0, 50.0), JsArray.of(77.0, 122.0)), MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0)), JsArray.of(JsArray.of(4.0, 7.0), JsArray.of(5.0, 8.0), JsArray.of(6.0, 9.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(47.0, 52.0, 57.0), JsArray.of(64.0, 71.0, 78.0), JsArray.of(81.0, 90.0, 99.0)), MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0, 4.0), JsArray.of(2.0, 5.0), JsArray.of(3.0, 6.0)), JsArray.of(JsArray.of(7.0, 8.0, 9.0), JsArray.of(10.0, 11.0, 12.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(47.0, 52.0, 57.0), JsArray.of(64.0, 71.0, 78.0)), MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0, 4.0), JsArray.of(2.0, 5.0)), JsArray.of(JsArray.of(7.0, 8.0, 9.0), JsArray.of(10.0, 11.0, 12.0))}));
  }

  @Test
  void math_Trig_MMULT_should_return_error_if_array1_or_array_2_are_not_arrays() {
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[0]));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {1.0, 2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {1.0, JsArray.of(2.0, 3.0)}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {Boolean.TRUE, Boolean.FALSE}));
  }

  @Test
  void math_Trig_MMULT_should_return_error_if_both_arrays_do_not_contain_only_numbers() {
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(Boolean.TRUE), JsArray.of(3.0)), JsArray.of(JsArray.of(4.0, 5.0, 6.0))}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(null), JsArray.of(3.0)), JsArray.of(JsArray.of(4.0, 5.0, 6.0))}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(Undefined.VALUE), JsArray.of(3.0)), JsArray.of(JsArray.of(4.0, 5.0, 6.0))}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of("a"), JsArray.of(3.0)), JsArray.of(JsArray.of(4.0, 5.0, 6.0))}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), JsArray.of(JsArray.of(4.0, "a", 6.0))}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(JsArray.of(1.0, 2.0)), JsArray.of(3.0)), JsArray.of(JsArray.of(4.0, 5.0, 6.0))}));
  }

  @Test
  void math_Trig_MMULT_should_return_error_if_number_of_columns_in_array1_is_not_same_as_the_number_of_rows_in_array2() {
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0, 4.0), JsArray.of(2.0, 5.0), JsArray.of(3.0, 6.0)), JsArray.of(JsArray.of(7.0, 8.0, 9.0), new JsArray())}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MMULT(new Object[] {JsArray.of(JsArray.of(1.0, 4.0), JsArray.of(2.0, 5.0), JsArray.of(3.0, 6.0)), JsArray.of(JsArray.of(7.0, 8.0, 9.0), JsArray.of(10.0, 11.0, 12.0), new JsArray())}));
  }

  @Test
  void math_Trig_MOD() {
    JsHelper.assertDeep(Errors.DIV0, MathTrig.MOD(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.DIV0, MathTrig.MOD(new Object[] {1.0, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.MOD(new Object[] {Undefined.VALUE, 1.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.MOD(new Object[] {1.0, Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.MOD(new Object[] {Errors.NA, 1.0}));
    JsHelper.assertDeep(1.0, MathTrig.MOD(new Object[] {3.0, 2.0}));
    JsHelper.assertDeep(1.0, MathTrig.MOD(new Object[] {-3.0, 2.0}));
    JsHelper.assertDeep(-1.0, MathTrig.MOD(new Object[] {3.0, -2.0}));
    JsHelper.assertDeep(270.0, MathTrig.MOD(new Object[] {-90.0, 360.0}));
    JsHelper.assertDeep(Errors.DIV0, MathTrig.MOD(new Object[] {3.0, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MOD(new Object[] {3.0, "invalid"}));
  }

  @Test
  void math_Trig_MROUND() {
    JsHelper.assertDeep(0.0, MathTrig.MROUND(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.MROUND(new Object[] {1.0, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.MROUND(new Object[] {Undefined.VALUE, 1.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.MROUND(new Object[] {1.0, Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.MROUND(new Object[] {Errors.NA, 1.0}));
    JsHelper.assertDeep(9.0, MathTrig.MROUND(new Object[] {10.0, 3.0}));
    JsHelper.assertDeep(-9.0, MathTrig.MROUND(new Object[] {-10.0, -3.0}));
    JsHelper.assertClose(1.4000000000000001, MathTrig.MROUND(new Object[] {1.3, 0.2}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, MathTrig.MROUND(new Object[] {5.0, -2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MROUND(new Object[] {5.0, "invalid"}));
  }

  @Test
  void math_Trig_MULTINOMIAL() {
    JsHelper.assertDeep(1.0, MathTrig.MULTINOMIAL(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.MULTINOMIAL(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1260.0, MathTrig.MULTINOMIAL(new Object[] {2.0, 3.0, 4.0}));
    JsHelper.assertDeep(1260.0, MathTrig.MULTINOMIAL(new Object[] {JsArray.of(2.0, 3.0, 4.0)}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MULTINOMIAL(new Object[] {JsArray.of(2.0, "invalid", 4.0)}));
  }

  @Test
  void math_Trig_MUNIT_should_return_the_unit_matrix_for_the_specified_dimension() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0)), MathTrig.MUNIT(new Object[] {1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 0.0), JsArray.of(0.0, 1.0)), MathTrig.MUNIT(new Object[] {2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 0.0), JsArray.of(0.0, 1.0)), MathTrig.MUNIT(new Object[] {2.345}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 0.0, 0.0), JsArray.of(0.0, 1.0, 0.0), JsArray.of(0.0, 0.0, 1.0)), MathTrig.MUNIT(new Object[] {"3"}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 0.0, 0.0), JsArray.of(0.0, 1.0, 0.0), JsArray.of(0.0, 0.0, 1.0)), MathTrig.MUNIT(new Object[] {"3.99"}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 0.0, 0.0, 0.0), JsArray.of(0.0, 1.0, 0.0, 0.0), JsArray.of(0.0, 0.0, 1.0, 0.0), JsArray.of(0.0, 0.0, 0.0, 1.0)), MathTrig.MUNIT(new Object[] {4.0}));
  }

  @Test
  void math_Trig_MUNIT_should_return_error_if_more_than_one_argument_is_used() {
    JsHelper.assertDeep(Errors.NA, MathTrig.MUNIT(new Object[] {1.0, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.MUNIT(new Object[] {1.0, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.MUNIT(new Object[] {1.0, ""}));
  }

  @Test
  void math_Trig_MUNIT_should_return_error_if_dimension_is_null_undefined_or_equal_to_or_smaller_than_zero() {
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MUNIT(new Object[0]));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MUNIT(new Object[] {null}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MUNIT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MUNIT(new Object[] {-1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MUNIT(new Object[] {"-1"}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.MUNIT(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.MUNIT(new Object[] {1.0, 2.0}));
  }

  @Test
  void math_Trig_ODD() {
    JsHelper.assertDeep(1.0, MathTrig.ODD(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ODD(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, MathTrig.ODD(new Object[] {0.0}));
    JsHelper.assertDeep(3.0, MathTrig.ODD(new Object[] {3.0}));
    JsHelper.assertDeep(3.0, MathTrig.ODD(new Object[] {2.0}));
    JsHelper.assertDeep(-1.0, MathTrig.ODD(new Object[] {-1.0}));
    JsHelper.assertDeep(-3.0, MathTrig.ODD(new Object[] {-2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ODD(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_PI() {
    JsHelper.assertDeep(Math.PI, MathTrig.PI(new Object[0]));
  }

  @Test
  void math_Trig_POWER() {
    JsHelper.assertDeep(Errors.NUM, MathTrig.POWER(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.POWER(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(1.0, MathTrig.POWER(new Object[] {5.0, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.POWER(new Object[] {Errors.NA, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.POWER(new Object[] {5.0, Errors.NA}));
    JsHelper.assertDeep(25.0, MathTrig.POWER(new Object[] {5.0, 2.0}));
    JsHelper.assertClose(2401077.2220695773, MathTrig.POWER(new Object[] {98.6, 3.2}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, MathTrig.POWER(new Object[] {-1.0, 0.5}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.POWER(new Object[] {-1.0, "invalid"}));
    JsHelper.assertDeep(1.0, MathTrig.POWER(new Object[] {Boolean.TRUE, Boolean.FALSE}));
  }

  @Test
  void math_Trig_PRODUCT() {
    JsHelper.assertDeep(0.0, MathTrig.PRODUCT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(1.0, MathTrig.PRODUCT(new Object[] {Undefined.VALUE, 1.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.PRODUCT(new Object[] {1.0, 2.0, Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.PRODUCT(new Object[] {JsArray.of(1.0), JsArray.of(2.0), JsArray.of(Errors.NA)}));
    JsHelper.assertDeep(2250.0, MathTrig.PRODUCT(new Object[] {JsArray.of(5.0, 15.0, 30.0)}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.PRODUCT(new Object[] {JsArray.of(5.0, "invalid", 30.0)}));
  }

  @Test
  void math_Trig_QUOTIENT() {
    JsHelper.assertDeep(2.0, MathTrig.QUOTIENT(new Object[] {5.0, 2.0}));
    JsHelper.assertDeep(1.0, MathTrig.QUOTIENT(new Object[] {4.5, 3.1}));
    JsHelper.assertDeep(-3.0, MathTrig.QUOTIENT(new Object[] {-10.0, 3.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.QUOTIENT(new Object[] {-10.0, "invalid"}));
  }

  @Test
  void math_Trig_RADIANS() {
    JsHelper.assertDeep(Math.PI, MathTrig.RADIANS(new Object[] {180.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.RADIANS(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ROMAN() {
    JsHelper.assertDeep("X", MathTrig.ROMAN(new Object[] {10.0}));
    JsHelper.assertDeep("CIII", MathTrig.ROMAN(new Object[] {103.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ROMAN(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_ROUND() {
    JsHelper.assertDeep(0.0, MathTrig.ROUND(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(2.0, MathTrig.ROUND(new Object[] {2.0, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.ROUND(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ROUND(new Object[] {Errors.NA}));
    JsHelper.assertClose(2.2, MathTrig.ROUND(new Object[] {2.15, 1.0}), 1e-9);
    JsHelper.assertClose(2.1, MathTrig.ROUND(new Object[] {2.149, 1.0}), 1e-9);
    JsHelper.assertClose(600.43, MathTrig.ROUND(new Object[] {600.425, 2.0}), 1e-9);
    JsHelper.assertClose(600.44, MathTrig.ROUND(new Object[] {600.435, 2.0}), 1e-9);
    JsHelper.assertClose(-1.48, MathTrig.ROUND(new Object[] {-1.475, 2.0}), 1e-9);
    JsHelper.assertClose(0.045, MathTrig.ROUND(new Object[] {0.04485, 3.0}), 1e-9);
    JsHelper.assertClose(2.68, MathTrig.ROUND(new Object[] {2.675, 2.0}), 1e-9);
    JsHelper.assertDeep(-11.0, MathTrig.ROUND(new Object[] {-10.5, 0.0}));
    JsHelper.assertDeep(-3.0, MathTrig.ROUND(new Object[] {-2.5, 0.0}));
    JsHelper.assertDeep(20.0, MathTrig.ROUND(new Object[] {21.5, -1.0}));
    JsHelper.assertDeep(1000.0, MathTrig.ROUND(new Object[] {626.3, -3.0}));
    JsHelper.assertDeep(0.0, MathTrig.ROUND(new Object[] {1.98, -1.0}));
    JsHelper.assertDeep(-100.0, MathTrig.ROUND(new Object[] {-50.55, -2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ROUND(new Object[] {-50.55, "invalid"}));
  }

  @Test
  void math_Trig_ROUNDDOWN() {
    JsHelper.assertDeep(0.0, MathTrig.ROUNDDOWN(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(2.0, MathTrig.ROUNDDOWN(new Object[] {2.0, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.ROUNDDOWN(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ROUNDDOWN(new Object[] {Errors.NA}));
    JsHelper.assertDeep(3.0, MathTrig.ROUNDDOWN(new Object[] {3.2, 0.0}));
    JsHelper.assertDeep(76.0, MathTrig.ROUNDDOWN(new Object[] {76.9, 0.0}));
    JsHelper.assertClose(3.141, MathTrig.ROUNDDOWN(new Object[] {3.14159, 3.0}), 1e-9);
    JsHelper.assertClose(-3.1, MathTrig.ROUNDDOWN(new Object[] {-3.14159, 1.0}), 1e-9);
    JsHelper.assertDeep(31400.0, MathTrig.ROUNDDOWN(new Object[] {31415.92654, -2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ROUNDDOWN(new Object[] {31415.92654, "invalid"}));
  }

  @Test
  void math_Trig_ROUNDUP() {
    JsHelper.assertDeep(0.0, MathTrig.ROUNDUP(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(2.0, MathTrig.ROUNDUP(new Object[] {2.0, Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.ROUNDUP(new Object[] {Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.ROUNDUP(new Object[] {Errors.NA}));
    JsHelper.assertDeep(4.0, MathTrig.ROUNDUP(new Object[] {3.2, 0.0}));
    JsHelper.assertDeep(77.0, MathTrig.ROUNDUP(new Object[] {76.9, 0.0}));
    JsHelper.assertClose(3.142, MathTrig.ROUNDUP(new Object[] {3.14159, 3.0}), 1e-9);
    JsHelper.assertClose(-3.2, MathTrig.ROUNDUP(new Object[] {-3.14159, 1.0}), 1e-9);
    JsHelper.assertDeep(31500.0, MathTrig.ROUNDUP(new Object[] {31415.92654, -2.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.ROUNDUP(new Object[] {31415.92654, "invalid"}));
  }

  @Test
  void math_Trig_SEC() {
    JsHelper.assertDeep(1.0, MathTrig.SEC(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SEC(new Object[] {Errors.NA}));
    JsHelper.assertClose(1.9035944074044246, MathTrig.SEC(new Object[] {45.0}), 1e-9);
    JsHelper.assertClose(6.482921234962678, MathTrig.SEC(new Object[] {30.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SEC(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_SECH() {
    JsHelper.assertDeep(1.0, MathTrig.SECH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SECH(new Object[] {Errors.NA}));
    JsHelper.assertClose(5.725037161098787e-20, MathTrig.SECH(new Object[] {45.0}), 1e-9);
    JsHelper.assertClose(1.8715245937680347e-13, MathTrig.SECH(new Object[] {30.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SECH(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_SERIESSUM() {
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SERIESSUM(new Object[] {1.0, 2.0, 3.0, "invalid"}));
  }

  @Test
  void math_Trig_SIGN() {
    JsHelper.assertDeep(0.0, MathTrig.SIGN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SIGN(new Object[] {Errors.NA}));
    JsHelper.assertDeep(0.0, MathTrig.SIGN(new Object[] {0.0}));
    JsHelper.assertDeep(-1.0, MathTrig.SIGN(new Object[] {-5.0}));
    JsHelper.assertDeep(1.0, MathTrig.SIGN(new Object[] {5.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SIGN(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_SIN() {
    JsHelper.assertDeep(0.0, MathTrig.SIN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SIN(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SIN(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_SINH() {
    JsHelper.assertDeep(0.0, MathTrig.SINH(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SINH(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SINH(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_SQRT() {
    JsHelper.assertDeep(0.0, MathTrig.SQRT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SQRT(new Object[] {Errors.NA}));
    JsHelper.assertDeep(2.0, MathTrig.SQRT(new Object[] {4.0}));
    JsHelper.assertDeep(Errors.NUM, MathTrig.SQRT(new Object[] {-1.0}));
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SQRT(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_SQRTPI() {
    JsHelper.assertDeep(0.0, MathTrig.SQRTPI(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SQRTPI(new Object[] {Errors.NA}));
    JsHelper.assertClose(3.0699801238394655, MathTrig.SQRTPI(new Object[] {3.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SQRTPI(new Object[] {"invalid"}));
  }

  @Test
  void math_Trig_SUBTOTAL() {
    JsHelper.assertDeep(2.0, MathTrig.SUBTOTAL(new Object[] {1.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(3.0, MathTrig.SUBTOTAL(new Object[] {2.0, JsArray.of(1.0, 2.0, 3.0, "does not count")}));
    JsHelper.assertDeep(4.0, MathTrig.SUBTOTAL(new Object[] {3.0, JsArray.of(1.0, 2.0, 3.0, "counts")}));
    JsHelper.assertDeep(3.0, MathTrig.SUBTOTAL(new Object[] {4.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.SUBTOTAL(new Object[] {5.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(6.0, MathTrig.SUBTOTAL(new Object[] {6.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.SUBTOTAL(new Object[] {7.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertClose(0.816496580927726, MathTrig.SUBTOTAL(new Object[] {8.0, JsArray.of(1.0, 2.0, 3.0)}), 1e-9);
    JsHelper.assertDeep(6.0, MathTrig.SUBTOTAL(new Object[] {9.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.SUBTOTAL(new Object[] {10.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertClose(0.6666666666666666, MathTrig.SUBTOTAL(new Object[] {11.0, JsArray.of(1.0, 2.0, 3.0)}), 1e-9);
    JsHelper.assertDeep(2.0, MathTrig.SUBTOTAL(new Object[] {101.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(3.0, MathTrig.SUBTOTAL(new Object[] {102.0, JsArray.of(1.0, 2.0, 3.0, "does not count")}));
    JsHelper.assertDeep(4.0, MathTrig.SUBTOTAL(new Object[] {103.0, JsArray.of(1.0, 2.0, 3.0, "counts")}));
    JsHelper.assertDeep(3.0, MathTrig.SUBTOTAL(new Object[] {104.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.SUBTOTAL(new Object[] {105.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(6.0, MathTrig.SUBTOTAL(new Object[] {106.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.SUBTOTAL(new Object[] {107.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertClose(0.816496580927726, MathTrig.SUBTOTAL(new Object[] {108.0, JsArray.of(1.0, 2.0, 3.0)}), 1e-9);
    JsHelper.assertDeep(6.0, MathTrig.SUBTOTAL(new Object[] {109.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(1.0, MathTrig.SUBTOTAL(new Object[] {110.0, JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertClose(0.6666666666666666, MathTrig.SUBTOTAL(new Object[] {111.0, JsArray.of(1.0, 2.0, 3.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, MathTrig.SUBTOTAL(new Object[] {"invalid", JsArray.of(1.0, 2.0, 3.0)}));
  }

  @Test
  void math_Trig_SUM() {
    JsHelper.assertDeep(1.0, MathTrig.SUM(new Object[] {Undefined.VALUE, 1.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {1.0, 2.0, Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {1.0, Errors.NA, 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {1.0, JsArray.of(Errors.NA), 2.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {JsArray.of(1.0), JsArray.of(2.0), JsArray.of(Errors.NA)}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {JsArray.of(1.0), JsArray.of(Errors.NA), JsArray.of(2.0)}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {JsArray.of(1.0), Errors.NA, JsArray.of(2.0)}));
    JsHelper.assertDeep(6.0, MathTrig.SUM(new Object[] {1.0, 2.0, 3.0}));
    JsHelper.assertDeep(6.0, MathTrig.SUM(new Object[] {JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(9.0, MathTrig.SUM(new Object[] {JsArray.of(1.0, 2.0, 3.0), 1.0, 2.0}));
    JsHelper.assertDeep(9.0, MathTrig.SUM(new Object[] {JsArray.of(1.0, 2.0, 3.0), JsArray.of(1.0, 2.0)}));
    JsHelper.assertDeep(12.0, MathTrig.SUM(new Object[] {JsArray.of(JsArray.of(1.0, 1.0), JsArray.of(2.0, 2.0), JsArray.of(3.0, 3.0))}));
    JsHelper.assertDeep(15.0, MathTrig.SUM(new Object[] {JsArray.of(JsArray.of(1.0, 1.0), JsArray.of(2.0, 2.0), JsArray.of(3.0, 3.0)), 1.0, 2.0}));
    JsHelper.assertDeep(15.0, MathTrig.SUM(new Object[] {JsArray.of(JsArray.of(1.0, 1.0), JsArray.of(2.0, 2.0), JsArray.of(3.0, 3.0)), 1.0, 2.0}));
    JsHelper.assertDeep(24.0, MathTrig.SUM(new Object[] {JsArray.of(JsArray.of(1.0, 1.0), JsArray.of(2.0, 2.0), JsArray.of(3.0, 3.0)), JsArray.of(JsArray.of(1.0, 1.0), JsArray.of(2.0, 2.0), JsArray.of(3.0, 3.0))}));
    JsHelper.assertDeep(1.0, MathTrig.SUM(new Object[] {1.0, "invalid"}));
    JsHelper.assertDeep(0.0, MathTrig.SUM(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(1.0, MathTrig.SUM(new Object[] {Undefined.VALUE, 1.0}));
    JsHelper.assertDeep(0.0, MathTrig.SUM(new Object[] {null}));
    JsHelper.assertDeep(1.0, MathTrig.SUM(new Object[] {null, 1.0}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {Undefined.VALUE, Errors.NA}));
    JsHelper.assertDeep(Errors.NA, MathTrig.SUM(new Object[] {Errors.NA, 1.0}));
  }

  @Test
  void math_Trig_SUMIF() {
    JsHelper.assertDeep(0.0, MathTrig.SUMIF(new Object[] {JsArray.of(Undefined.VALUE), Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, 2.0, 3.0), Undefined.VALUE}));
    JsHelper.assertDeep(0.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, 2.0, 3.0), Errors.NA}));
    JsHelper.assertDeep(0.0, MathTrig.SUMIF(new Object[] {JsArray.of(Undefined.VALUE), ">2"}));
    JsHelper.assertDeep(0.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, 2.0, Errors.NA), Errors.NA}));
    JsHelper.assertDeep(2.0, MathTrig.SUMIF(new Object[] {JsArray.of(2.0, Errors.NA), ">1"}));
    JsHelper.assertDeep(0.0, MathTrig.SUMIF(new Object[] {JsArray.of(Errors.NA), ">1"}));
    JsHelper.assertDeep(0.0, MathTrig.SUMIF(new Object[] {JsArray.of(Errors.NA), ">1", JsArray.of(Errors.NA)}));
    JsHelper.assertDeep(3.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, 2.0, 3.0), ">2"}));
    JsHelper.assertDeep(6.0, MathTrig.SUMIF(new Object[] {JsArray.of(JsArray.of(1.0, 1.0), JsArray.of(2.0, 2.0), JsArray.of(3.0, 3.0)), ">2"}));
    JsHelper.assertDeep(6.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, 2.0, 3.0), "*"}));
    JsHelper.assertDeep(12.0, MathTrig.SUMIF(new Object[] {JsArray.of(JsArray.of(1.0, 1.0), JsArray.of(2.0, 2.0), JsArray.of(3.0, 3.0)), "*"}));
    JsHelper.assertDeep(3.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, "invalid", 3.0), ">2"}));
    JsHelper.assertDeep(4.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, 2.0, 3.0), "<>2"}));
    JsHelper.assertDeep(6.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, 2.0, 3.0, 3.0, 4.0, 5.0), "=3"}));
    JsHelper.assertDeep(6.0, MathTrig.SUMIF(new Object[] {JsArray.of(1.0, "b", "c", "b", "d"), "=b", JsArray.of(1.0, 2.0, 3.0, 4.0, 5.0)}));
    JsHelper.assertDeep(6.0, MathTrig.SUMIF(new Object[] {JsArray.of("a", "b", "c", "d", "d"), "<>d", JsArray.of(1.0, 2.0, 3.0, 4.0, 5.0)}));
  }

  @Test
  void math_Trig_SUMIFS() {
    JsHelper.assertDeep(2.0, MathTrig.SUMIFS(new Object[] {JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), ">4", JsArray.of(7.0, 8.0, 9.0), "<9"}));
    JsHelper.assertDeep(5.0, MathTrig.SUMIFS(new Object[] {JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), ">4", JsArray.of(7.0, 8.0, 9.0), "*"}));
    JsHelper.assertDeep(3.0, MathTrig.SUMIFS(new Object[] {JsArray.of(1.0, "invalid", 3.0), JsArray.of(4.0, 5.0, 6.0), ">4"}));
    JsHelper.assertDeep(10852.0, MathTrig.SUMIFS(new Object[] {JsArray.of("Achieved Value", 10852.0, 2500.0), JsArray.of("UID", "C001048", "C002032"), "C001048"}));
    JsHelper.assertDeep(10852.0, MathTrig.SUMIFS(new Object[] {JsArray.of("", 10852.0, 2500.0), JsArray.of("C001048", "C001048", "C002032"), "C001048"}));
    JsHelper.assertDeep(0.0, MathTrig.SUMIFS(new Object[] {JsArray.of("Header", ""), JsArray.of(1.0, 1.0), 1.0}));
    JsHelper.assertDeep(3.0, MathTrig.SUMIFS(new Object[] {JsArray.of(Undefined.VALUE, null, 3.0), JsArray.of(1.0, 1.0, 1.0), 1.0}));
    JsHelper.assertDeep(2.0, MathTrig.SUMIFS(new Object[] {JsArray.of("", 2.0, "ignored", 4.0), JsArray.of("A", "A", "A", "A"), "A", JsArray.of(0.0, 1.0, 1.0, 0.0), 1.0}));
    JsHelper.assertDeep(30.0, MathTrig.SUMIFS(new Object[] {JsArray.of(JsArray.of("Header", 10.0), JsArray.of(20.0, "")), JsArray.of(JsArray.of(0.0, 1.0), JsArray.of(1.0, 1.0)), 1.0}));
  }

}