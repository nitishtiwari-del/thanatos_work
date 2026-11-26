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

/** The tests ported from utils/criteria-eval.js. */
final class UtilsCriteriaEvalTest {

  @Test
  void utils_criteria_eval_parse() {
    JsHelper.assertDeep(new JsArray(), CriteriaEval.parse(""));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken("test", "literal")), CriteriaEval.parse("test"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken(10.0, "literal")), CriteriaEval.parse("10"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken(10.0, "literal")), CriteriaEval.parse("=10"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("<", "operator"), CriteriaEval.createToken(10.0, "literal")), CriteriaEval.parse("<10"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("<=", "operator"), CriteriaEval.createToken(10.0, "literal")), CriteriaEval.parse("<=10"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("<>", "operator"), CriteriaEval.createToken(10.0, "literal")), CriteriaEval.parse("<>10"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken(">", "operator"), CriteriaEval.createToken(10.0, "literal")), CriteriaEval.parse(">10"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken(">=", "operator"), CriteriaEval.createToken(10.0, "literal")), CriteriaEval.parse(">=10"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken("==10", "literal")), CriteriaEval.parse("==10"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken("==10>", "literal")), CriteriaEval.parse("==10>"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken(">", "operator"), CriteriaEval.createToken("test", "literal")), CriteriaEval.parse(">test"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken(">=", "operator"), CriteriaEval.createToken("test", "literal")), CriteriaEval.parse(">=test"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("<=", "operator"), CriteriaEval.createToken("test", "literal")), CriteriaEval.parse("<=test"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken("==test", "literal")), CriteriaEval.parse("==test"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken("`", "literal")), CriteriaEval.parse("`"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken("!@#$%^&*()_+", "literal")), CriteriaEval.parse("!@#$%^&*()_+"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken(">", "operator"), CriteriaEval.createToken("!@#$%^&*()_+", "literal")), CriteriaEval.parse(">!@#$%^&*()_+"));
    JsHelper.assertDeep(JsArray.of(CriteriaEval.createToken(">=", "operator"), CriteriaEval.createToken("!@#$%^&*()_+", "literal")), CriteriaEval.parse(">=!@#$%^&*()_+"));
  }

  @Test
  void utils_criteria_eval_parse_() {
    JsHelper.assertDeep(CriteriaEval.createToken("test", "operator"), CriteriaEval.createToken("test", "operator"));
    JsHelper.assertDeep(CriteriaEval.createToken("test", "literal"), CriteriaEval.createToken("test", "literal"));
  }

  @Test
  void utils_criteria_eval_compute() {
    JsHelper.assertDeep(Boolean.FALSE, CriteriaEval.compute(JsArray.of(CriteriaEval.createToken("1", "literal"), CriteriaEval.createToken(">", "operator"), CriteriaEval.createToken("1", "literal"))));
    JsHelper.assertDeep(Boolean.TRUE, CriteriaEval.compute(JsArray.of(CriteriaEval.createToken("1", "literal"), CriteriaEval.createToken(">=", "operator"), CriteriaEval.createToken("1", "literal"))));
    JsHelper.assertDeep(Boolean.FALSE, CriteriaEval.compute(JsArray.of(CriteriaEval.createToken("3", "literal"), CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken("1", "literal"))));
    JsHelper.assertDeep(Boolean.TRUE, CriteriaEval.compute(JsArray.of(CriteriaEval.createToken("test", "literal"), CriteriaEval.createToken("=", "operator"), CriteriaEval.createToken("test", "literal"))));
    JsHelper.assertDeep(Boolean.FALSE, CriteriaEval.compute(JsArray.of(CriteriaEval.createToken("a", "literal"), CriteriaEval.createToken(">", "operator"), CriteriaEval.createToken("b", "literal"))));
    JsHelper.assertDeep(Boolean.TRUE, CriteriaEval.compute(JsArray.of(CriteriaEval.createToken("z", "literal"), CriteriaEval.createToken(">", "operator"), CriteriaEval.createToken("b", "literal"))));
  }

}