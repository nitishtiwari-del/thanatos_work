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

/** The tests ported from information.js. */
final class InformationTest {

  @Test
  void information_ERROR_TYPE() {
    JsHelper.assertDeep(1.0, Information.ERROR_TYPE(new Object[] {Errors.NIL}));
    JsHelper.assertDeep(2.0, Information.ERROR_TYPE(new Object[] {Errors.DIV0}));
    JsHelper.assertDeep(3.0, Information.ERROR_TYPE(new Object[] {Errors.VALUE}));
    JsHelper.assertDeep(4.0, Information.ERROR_TYPE(new Object[] {Errors.REF}));
    JsHelper.assertDeep(5.0, Information.ERROR_TYPE(new Object[] {Errors.NAME}));
    JsHelper.assertDeep(6.0, Information.ERROR_TYPE(new Object[] {Errors.NUM}));
    JsHelper.assertDeep(7.0, Information.ERROR_TYPE(new Object[] {Errors.NA}));
    JsHelper.assertDeep(8.0, Information.ERROR_TYPE(new Object[] {Errors.DATA}));
    JsHelper.assertDeep(Errors.NA, Information.ERROR_TYPE(new Object[] {1.0}));
  }

  @Test
  void information_ISBLANK() {
    JsHelper.assertDeep(Boolean.TRUE, Information.ISBLANK(new Object[] {null}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISBLANK(new Object[] {1.0}));
  }

  @Test
  void information_ISERR() {
    JsHelper.assertDeep(Boolean.FALSE, Information.ISERR(new Object[] {1.0}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISERR(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISERR(new Object[] {Errors.VALUE}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISERR(new Object[] {Double.NaN}));
  }

  @Test
  void information_ISERROR() {
    JsHelper.assertDeep(Boolean.FALSE, Information.ISERROR(new Object[] {1.0}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISERROR(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISERROR(new Object[] {Errors.VALUE}));
  }

  @Test
  void information_ISEVEN() {
    JsHelper.assertDeep(Boolean.FALSE, Information.ISEVEN(new Object[] {-1.0}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISEVEN(new Object[] {2.5}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISEVEN(new Object[] {5.0}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISEVEN(new Object[] {0.0}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISEVEN(new Object[] {null}));
  }

  @Test
  void information_ISLOGICAL() {
    JsHelper.assertDeep(Boolean.TRUE, Information.ISLOGICAL(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISLOGICAL(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISLOGICAL(new Object[] {1.0}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISLOGICAL(new Object[] {"true"}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISLOGICAL(new Object[] {null}));
  }

  @Test
  void information_ISNA() {
    JsHelper.assertDeep(Boolean.TRUE, Information.ISNA(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISNA(new Object[] {1.0}));
  }

  @Test
  void information_ISNONTEXT() {
    JsHelper.assertDeep(Boolean.TRUE, Information.ISNONTEXT(new Object[] {1.0}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISNONTEXT(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISNONTEXT(new Object[] {"a"}));
  }

  @Test
  void information_ISNUMBER() {
    JsHelper.assertDeep(Boolean.TRUE, Information.ISNUMBER(new Object[] {1.0}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISNUMBER(new Object[] {"1"}));
  }

  @Test
  void information_ISODD() {
    JsHelper.assertDeep(Boolean.TRUE, Information.ISODD(new Object[] {-1.0}));
    JsHelper.assertDeep(Boolean.TRUE, Information.ISODD(new Object[] {5.0}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISODD(new Object[] {2.5}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISODD(new Object[] {null}));
  }

  @Test
  void information_ISTEXT() {
    JsHelper.assertDeep(Boolean.TRUE, Information.ISTEXT(new Object[] {"a"}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISTEXT(new Object[] {1.0}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISTEXT(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.FALSE, Information.ISTEXT(new Object[0]));
  }

  @Test
  void information_N() {
    JsHelper.assertDeep(1.0, Information.N(new Object[] {1.0}));
    JsHelper.assertDeep(1.0, Information.N(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(0.0, Information.N(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep(Errors.NA, Information.N(new Object[] {Errors.NA}));
    JsHelper.assertDeep(0.0, Information.N(new Object[] {"a"}));
  }

  @Test
  void information_NA() {
    JsHelper.assertDeep(Errors.NA, Information.NA(new Object[0]));
  }

  @Test
  void information_TYPE() {
    JsHelper.assertDeep(1.0, Information.TYPE(new Object[] {1.0}));
    JsHelper.assertDeep(2.0, Information.TYPE(new Object[] {"a"}));
    JsHelper.assertDeep(4.0, Information.TYPE(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(16.0, Information.TYPE(new Object[] {Errors.NA}));
    JsHelper.assertDeep(64.0, Information.TYPE(new Object[] {JsArray.of(1.0)}));
  }

}