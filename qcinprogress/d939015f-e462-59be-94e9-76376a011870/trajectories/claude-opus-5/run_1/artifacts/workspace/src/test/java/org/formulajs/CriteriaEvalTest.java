package org.formulajs;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.JSArray;
import org.formulajs.lib.CriteriaEval;
import org.junit.jupiter.api.Test;

/** The small expression language of the criteria arguments. */
class CriteriaEvalTest {
  /** The tokens of an expression, as "type:value" pairs, so that they read as the upstream tests do. */
  private static List<String> tokens(String expression) {
    List<String> out = new ArrayList<>();
    for (Object token : CriteriaEval.parse(expression)) {
      CriteriaEval.Token one = (CriteriaEval.Token) token;
      out.add(one.type() + ":" + Values.show(one.value()));
    }
    return out;
  }

  private static boolean compute(Object value, String criteria) {
    JSArray all = JSArray.of(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL))
        .concat(CriteriaEval.parse(criteria));
    return CriteriaEval.compute(all);
  }

  @Test
  void anExpressionIsTokenised() {
    assertEquals(List.of(), tokens(""));
    assertEquals(List.of("operator:\"=\"", "literal:\"test\""), tokens("test"));
    assertEquals(List.of("operator:\"=\"", "literal:10"), tokens("10"));
    assertEquals(List.of("operator:\"=\"", "literal:10"), tokens("=10"));
    assertEquals(List.of("operator:\"<\"", "literal:10"), tokens("<10"));
    assertEquals(List.of("operator:\"<=\"", "literal:10"), tokens("<=10"));
    assertEquals(List.of("operator:\"<>\"", "literal:10"), tokens("<>10"));
    assertEquals(List.of("operator:\">\"", "literal:10"), tokens(">10"));
    assertEquals(List.of("operator:\">=\"", "literal:10"), tokens(">=10"));
    assertEquals(List.of("operator:\"=\"", "literal:10.5"), tokens("10.5"));
    assertEquals(List.of("operator:\"=\"", "literal:\"10.5.5\""), tokens("10.5.5"));
    assertEquals(List.of("operator:\"=\"", "literal:\"a>b\""), tokens("a>b"));
  }

  @Test
  void anExpressionIsEvaluated() {
    assertTrue(compute(Double.valueOf(10), "10"));
    assertTrue(compute(Double.valueOf(10), "=10"));
    assertFalse(compute(Double.valueOf(10), "<10"));
    assertTrue(compute(Double.valueOf(10), "<=10"));
    assertTrue(compute(Double.valueOf(10), ">=10"));
    assertFalse(compute(Double.valueOf(10), ">10"));
    assertTrue(compute(Double.valueOf(10), "<>11"));
    assertTrue(compute("10", "10"));
    assertTrue(compute("test", "test"));
    assertFalse(compute("test", "other"));
    assertTrue(compute("b", ">a"));
    assertFalse(compute(Values.UNDEFINED, "=10"));
    // A boolean does not equal the text of a boolean.
    assertFalse(compute(Boolean.TRUE, "=true"));
  }
}
