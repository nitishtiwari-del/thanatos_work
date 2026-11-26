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

/** The tests ported from logical.js. */
final class LogicalTest {

  @Test
  void logical_AND() {
    JsHelper.assertDeep(Errors.VALUE, Logical.AND(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.VALUE, Logical.AND(new Object[] {"", Undefined.VALUE}));
    JsHelper.assertDeep(Errors.VALUE, Logical.AND(new Object[] {"text", Undefined.VALUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.AND(new Object[] {Undefined.VALUE, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.AND(new Object[] {Boolean.TRUE, Undefined.VALUE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.AND(new Object[] {Undefined.VALUE, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.AND(new Object[] {Boolean.FALSE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Logical.AND(new Object[] {Errors.NA, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.AND(new Object[] {Boolean.TRUE, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.AND(new Object[] {Boolean.TRUE, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.AND(new Object[] {Boolean.FALSE, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.AND(new Object[] {42.0, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.AND(new Object[] {0.0, Boolean.TRUE}));
  }

  @Test
  void logical_FALSE() {
    JsHelper.assertDeep(Boolean.FALSE, Logical.FALSE(new Object[0]));
  }

  @Test
  void logical_IF() {
    JsHelper.assertDeep(0.0, Logical.IF(new Object[] {Undefined.VALUE, Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(2.0, Logical.IF(new Object[] {Undefined.VALUE, 1.0, 2.0}));
    JsHelper.assertDeep(Errors.NA, Logical.IF(new Object[] {Errors.NA, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Logical.IF(new Object[] {Boolean.TRUE, Errors.NA}));
    JsHelper.assertDeep(1.0, Logical.IF(new Object[] {Boolean.TRUE, 1.0, 2.0}));
    JsHelper.assertDeep(2.0, Logical.IF(new Object[] {Boolean.FALSE, 1.0, 2.0}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.IF(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.IF(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep(1.0, Logical.IF(new Object[] {Boolean.TRUE, 1.0}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.IF(new Object[] {Boolean.FALSE, 1.0}));
  }

  @Test
  void logical_IFS() {
    JsHelper.assertDeep(1.0, Logical.IFS(new Object[] {Boolean.TRUE, 1.0}));
    JsHelper.assertDeep(2.0, Logical.IFS(new Object[] {Boolean.FALSE, 1.0, Boolean.TRUE, 2.0}));
    JsHelper.assertDeep(Errors.NA, Logical.IFS(new Object[] {Boolean.FALSE, 1.0, Boolean.FALSE, 2.0}));
    JsHelper.assertDeep(2.0, Logical.IFS(new Object[] {0.0, 1.0, Boolean.TRUE, 2.0}));
  }

  @Test
  void logical_IFERROR() {
    JsHelper.assertDeep(1.0, Logical.IFERROR(new Object[] {1.0, 2.0}));
    JsHelper.assertDeep(2.0, Logical.IFERROR(new Object[] {Errors.VALUE, 2.0}));
  }

  @Test
  void logical_IFNA() {
    JsHelper.assertDeep(1.0, Logical.IFNA(new Object[] {1.0, 2.0}));
    JsHelper.assertDeep(2.0, Logical.IFNA(new Object[] {Errors.NA, 2.0}));
  }

  @Test
  void logical_NOT() {
    JsHelper.assertDeep(Boolean.FALSE, Logical.NOT(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.NOT(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep(Errors.VALUE, Logical.NOT(new Object[] {"text"}));
    JsHelper.assertDeep(Errors.NA, Logical.NOT(new Object[] {Errors.NA}));
  }

  @Test
  void logical_OR() {
    JsHelper.assertDeep(Errors.VALUE, Logical.OR(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.VALUE, Logical.OR(new Object[] {"", Undefined.VALUE}));
    JsHelper.assertDeep(Errors.VALUE, Logical.OR(new Object[] {"text", Undefined.VALUE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.OR(new Object[] {Undefined.VALUE, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.OR(new Object[] {Boolean.FALSE, Undefined.VALUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.OR(new Object[] {Undefined.VALUE, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.OR(new Object[] {Boolean.TRUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Logical.OR(new Object[] {Errors.NA, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.OR(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.OR(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.OR(new Object[] {Boolean.TRUE, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.OR(new Object[] {1.0}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.OR(new Object[] {0.0, Boolean.FALSE}));
  }

  @Test
  void logical_TRUE() {
    JsHelper.assertDeep(Boolean.TRUE, Logical.TRUE(new Object[0]));
  }

  @Test
  void logical_XOR() {
    JsHelper.assertDeep(Errors.VALUE, Logical.XOR(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.VALUE, Logical.XOR(new Object[] {"", Undefined.VALUE}));
    JsHelper.assertDeep(Errors.VALUE, Logical.XOR(new Object[] {"text", Undefined.VALUE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.XOR(new Object[] {Undefined.VALUE, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.XOR(new Object[] {Boolean.FALSE, Undefined.VALUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.XOR(new Object[] {Undefined.VALUE, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.XOR(new Object[] {Boolean.TRUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Logical.XOR(new Object[] {Errors.NA, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.XOR(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.XOR(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.XOR(new Object[] {Boolean.FALSE, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.XOR(new Object[] {Boolean.FALSE, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.XOR(new Object[] {Boolean.TRUE, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.XOR(new Object[] {Boolean.TRUE, Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.XOR(new Object[] {1.0}));
    JsHelper.assertDeep(Boolean.FALSE, Logical.XOR(new Object[] {0.0, Boolean.FALSE}));
    JsHelper.assertDeep(Boolean.TRUE, Logical.XOR(new Object[] {2.0, Boolean.FALSE}));
  }

  @Test
  void logical_SWITCH() {
    JsHelper.assertDeep(Errors.VALUE, Logical.SWITCH(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Logical.SWITCH(new Object[] {7.0}));
    JsHelper.assertDeep("Default Expression", Logical.SWITCH(new Object[] {7.0, "Default Expression"}));
    JsHelper.assertDeep("Seven", Logical.SWITCH(new Object[] {7.0, 9.0, "Nine", 7.0, "Seven"}));
    JsHelper.assertDeep("Eight", Logical.SWITCH(new Object[] {8.0, 9.0, "Nine", 7.0, "Seven", "Eight"}));
    JsHelper.assertDeep(Errors.NA, Logical.SWITCH(new Object[] {10.0, 9.0, "Nine", 7.0, "Seven", 8.0, "Eight"}));
    JsHelper.assertDeep(Errors.NA, Logical.SWITCH(new Object[] {7.0, 9.0, "Nine"}));
  }

}