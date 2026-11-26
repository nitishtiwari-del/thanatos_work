package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class SymbolsTest {
  @Test
  void ADD() {
    assertValue(num(14.0), call("utils.symbols.ADD", num(10.0), num(4.0)));
    assertValue(num(5.2), call("utils.symbols.ADD", num(1.2), num(4.0)));
    assertValue(Errors.VALUE, call("utils.symbols.ADD", num(1.0), "string"));
    assertValue(Errors.NA, call("utils.symbols.ADD"));
    assertValue(num(0.0), call("utils.symbols.ADD", UNDEFINED, UNDEFINED));
    assertValue(num(1.0), call("utils.symbols.ADD", num(1.0), UNDEFINED));
    assertValue(num(1.0), call("utils.symbols.ADD", UNDEFINED, num(1.0)));
    assertValue(num(0.0), call("utils.symbols.ADD", null, UNDEFINED));
    assertValue(num(0.0), call("utils.symbols.ADD", UNDEFINED, null));
    assertValue(num(0.0), call("utils.symbols.ADD", null, null));
    assertValue(num(1.0), call("utils.symbols.ADD", null, num(1.0)));
    assertValue(Errors.NA, call("utils.symbols.ADD", Errors.NA, UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.ADD", Errors.NA, null));
    assertValue(Errors.NA, call("utils.symbols.ADD", Errors.NA, num(1.0)));
    assertValue(num(1.0), call("utils.symbols.ADD", Boolean.TRUE, Boolean.FALSE));
  }

  @Test
  void DIVIDE() {
    assertValue(num(2.5), call("utils.symbols.DIVIDE", num(10.0), num(4.0)));
    assertValue(num(-2.0), call("utils.symbols.DIVIDE", num(12.0), num(-6.0)));
    assertValue(Errors.DIV0, call("utils.symbols.DIVIDE", num(0.0), num(0.0)));
    assertValue(Errors.DIV0, call("utils.symbols.DIVIDE", num(1.0), num(0.0)));
    assertValue(num(0.0), call("utils.symbols.DIVIDE", num(0.0), num(1.0)));
    assertValue(Errors.VALUE, call("utils.symbols.DIVIDE", num(1.0), "string"));
    assertValue(Errors.NA, call("utils.symbols.DIVIDE"));
    assertValue(Errors.DIV0, call("utils.symbols.DIVIDE", UNDEFINED, UNDEFINED));
    assertValue(Errors.DIV0, call("utils.symbols.DIVIDE", num(1.0), UNDEFINED));
    assertValue(num(0.0), call("utils.symbols.DIVIDE", UNDEFINED, num(1.0)));
    assertValue(Errors.DIV0, call("utils.symbols.DIVIDE", null, UNDEFINED));
    assertValue(Errors.DIV0, call("utils.symbols.DIVIDE", UNDEFINED, null));
    assertValue(Errors.DIV0, call("utils.symbols.DIVIDE", null, null));
    assertValue(num(0.0), call("utils.symbols.DIVIDE", null, num(1.0)));
    assertValue(Errors.NA, call("utils.symbols.DIVIDE", Errors.NA, UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.DIVIDE", Errors.NA, null));
    assertValue(Errors.NA, call("utils.symbols.DIVIDE", Errors.NA, num(1.0)));
    assertValue(num(0.0), call("utils.symbols.DIVIDE", Boolean.FALSE, Boolean.TRUE));
  }

  @Test
  void EQ() {
    assertValue(Boolean.TRUE, call("utils.symbols.EQ", num(10.0), num(10.0)));
    assertValue(Boolean.TRUE, call("utils.symbols.EQ", num(1.2), num(1.2)));
    assertValue(Boolean.FALSE, call("utils.symbols.EQ", "hello", "jim"));
    assertValue(Boolean.TRUE, call("utils.symbols.EQ", "hello", "hello"));
    assertValue(Boolean.FALSE, call("utils.symbols.EQ", num(123.0), "hello"));
    assertValue(Boolean.TRUE, call("utils.symbols.EQ", Boolean.TRUE, Boolean.TRUE));
    assertValue(Boolean.TRUE, call("utils.symbols.EQ", Boolean.FALSE, Boolean.FALSE));
    assertValue(Boolean.FALSE, call("utils.symbols.EQ", Boolean.FALSE, num(0.0)));
    assertValue(Errors.NA, call("utils.symbols.EQ"));
    assertValue(Boolean.TRUE, call("utils.symbols.EQ", UNDEFINED, UNDEFINED));
    assertValue(Boolean.TRUE, call("utils.symbols.EQ", null, null));
    assertValue(Boolean.TRUE, call("utils.symbols.EQ", UNDEFINED, null));
    assertValue(Errors.NA, call("utils.symbols.EQ", Errors.NA));
    assertValue(Boolean.FALSE, call("utils.symbols.EQ", num(1.0), UNDEFINED));
    assertValue(Boolean.FALSE, call("utils.symbols.EQ", num(1.0), "string"));
  }

  @Test
  void GT() {
    assertValue(Boolean.TRUE, call("utils.symbols.GT", num(10.0), num(4.0)));
    assertValue(Boolean.FALSE, call("utils.symbols.GT", num(10.0), num(10.0)));
    assertValue(Boolean.FALSE, call("utils.symbols.GT", num(10.0), num(12.0)));
    assertValue(Errors.NA, call("utils.symbols.GT"));
    assertValue(Boolean.FALSE, call("utils.symbols.GT", UNDEFINED, UNDEFINED));
    assertValue(Boolean.TRUE, call("utils.symbols.GT", num(1.0), UNDEFINED));
    assertValue(Boolean.FALSE, call("utils.symbols.GT", num(0.0), UNDEFINED));
    assertValue(Boolean.FALSE, call("utils.symbols.GT", num(-1.0), UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.GT", Errors.NA));
    assertValue(Boolean.FALSE, call("utils.symbols.GT", num(1.0), "string"));
    assertValue(Boolean.TRUE, call("utils.symbols.GT", "string", num(2.0)));
    assertValue(Boolean.FALSE, call("utils.symbols.GT", "a", "a"));
    assertValue(Boolean.FALSE, call("utils.symbols.GT", "a", "ab"));
    assertValue(Boolean.TRUE, call("utils.symbols.GT", "ab", "a"));
  }

  @Test
  void GTE() {
    assertValue(Boolean.TRUE, call("utils.symbols.GTE", num(10.0), num(4.0)));
    assertValue(Boolean.TRUE, call("utils.symbols.GTE", num(10.0), num(10.0)));
    assertValue(Boolean.FALSE, call("utils.symbols.GTE", num(10.0), num(12.0)));
    assertValue(Errors.NA, call("utils.symbols.GTE"));
    assertValue(Boolean.TRUE, call("utils.symbols.GTE", UNDEFINED, UNDEFINED));
    assertValue(Boolean.TRUE, call("utils.symbols.GTE", num(1.0), UNDEFINED));
    assertValue(Boolean.TRUE, call("utils.symbols.GTE", num(0.0), UNDEFINED));
    assertValue(Boolean.FALSE, call("utils.symbols.GTE", num(-1.0), UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.GTE", Errors.NA));
    assertValue(Boolean.FALSE, call("utils.symbols.GTE", num(1.0), "string"));
    assertValue(Boolean.TRUE, call("utils.symbols.GTE", "string", num(2.0)));
    assertValue(Boolean.TRUE, call("utils.symbols.GTE", "a", "a"));
    assertValue(Boolean.FALSE, call("utils.symbols.GTE", "a", "ab"));
    assertValue(Boolean.TRUE, call("utils.symbols.GTE", "ab", "a"));
  }

  @Test
  void LT() {
    assertValue(Boolean.FALSE, call("utils.symbols.LT", num(10.0), num(4.0)));
    assertValue(Boolean.FALSE, call("utils.symbols.LT", num(10.0), num(10.0)));
    assertValue(Boolean.TRUE, call("utils.symbols.LT", num(10.0), num(12.0)));
    assertValue(Errors.NA, call("utils.symbols.LT"));
    assertValue(Boolean.FALSE, call("utils.symbols.LT", UNDEFINED, UNDEFINED));
    assertValue(Boolean.FALSE, call("utils.symbols.LT", num(1.0), UNDEFINED));
    assertValue(Boolean.FALSE, call("utils.symbols.LT", num(0.0), UNDEFINED));
    assertValue(Boolean.TRUE, call("utils.symbols.LT", num(-1.0), UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.LT", Errors.NA));
    assertValue(Boolean.TRUE, call("utils.symbols.LT", num(1.0), "string"));
    assertValue(Boolean.FALSE, call("utils.symbols.LT", "string", num(2.0)));
    assertValue(Boolean.FALSE, call("utils.symbols.LT", "a", "a"));
    assertValue(Boolean.TRUE, call("utils.symbols.LT", "a", "ab"));
    assertValue(Boolean.FALSE, call("utils.symbols.LT", "ab", "a"));
  }

  @Test
  void LTE() {
    assertValue(Boolean.FALSE, call("utils.symbols.LTE", num(10.0), num(4.0)));
    assertValue(Boolean.TRUE, call("utils.symbols.LTE", num(10.0), num(10.0)));
    assertValue(Boolean.TRUE, call("utils.symbols.LTE", num(10.0), num(12.0)));
    assertValue(Errors.NA, call("utils.symbols.LTE"));
    assertValue(Boolean.TRUE, call("utils.symbols.LTE", UNDEFINED, UNDEFINED));
    assertValue(Boolean.FALSE, call("utils.symbols.LTE", num(1.0), UNDEFINED));
    assertValue(Boolean.TRUE, call("utils.symbols.LTE", num(0.0), UNDEFINED));
    assertValue(Boolean.TRUE, call("utils.symbols.LTE", num(-1.0), UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.LTE", Errors.NA));
    assertValue(Boolean.TRUE, call("utils.symbols.LTE", num(1.0), "string"));
    assertValue(Boolean.FALSE, call("utils.symbols.LTE", "string", num(2.0)));
    assertValue(Boolean.TRUE, call("utils.symbols.LTE", "a", "a"));
    assertValue(Boolean.TRUE, call("utils.symbols.LTE", "a", "ab"));
    assertValue(Boolean.FALSE, call("utils.symbols.LTE", "ab", "a"));
  }

  @Test
  void MINUS() {
    assertValue(num(6.0), call("utils.symbols.MINUS", num(10.0), num(4.0)));
    assertValue(num(-2.8), call("utils.symbols.MINUS", num(1.2), num(4.0)));
    assertValue(Errors.VALUE, call("utils.symbols.MINUS", num(1.0), "string"));
    assertValue(Errors.NA, call("utils.symbols.MINUS"));
    assertValue(num(0.0), call("utils.symbols.MINUS", UNDEFINED, UNDEFINED));
    assertValue(num(1.0), call("utils.symbols.MINUS", num(1.0), UNDEFINED));
    assertValue(num(-1.0), call("utils.symbols.MINUS", UNDEFINED, num(1.0)));
    assertValue(num(0.0), call("utils.symbols.MINUS", null, UNDEFINED));
    assertValue(num(0.0), call("utils.symbols.MINUS", UNDEFINED, null));
    assertValue(num(0.0), call("utils.symbols.MINUS", null, null));
    assertValue(num(-1.0), call("utils.symbols.MINUS", null, num(1.0)));
    assertValue(Errors.NA, call("utils.symbols.MINUS", Errors.NA, UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.MINUS", Errors.NA, null));
    assertValue(Errors.NA, call("utils.symbols.MINUS", Errors.NA, num(1.0)));
    assertValue(num(-1.0), call("utils.symbols.MINUS", Boolean.FALSE, Boolean.TRUE));
  }

  @Test
  void MULTIPLY() {
    assertValue(num(40.0), call("utils.symbols.MULTIPLY", num(10.0), num(4.0)));
    assertValue(num(-72.0), call("utils.symbols.MULTIPLY", num(12.0), num(-6.0)));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", num(0.0), num(0.0)));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", num(1.0), num(0.0)));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", num(0.0), num(1.0)));
    assertValue(Errors.VALUE, call("utils.symbols.MULTIPLY", num(1.0), "string"));
    assertValue(Errors.NA, call("utils.symbols.MULTIPLY"));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", UNDEFINED, UNDEFINED));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", num(1.0), UNDEFINED));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", UNDEFINED, num(1.0)));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", null, UNDEFINED));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", UNDEFINED, null));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", null, null));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", null, num(1.0)));
    assertValue(Errors.NA, call("utils.symbols.MULTIPLY", Errors.NA, UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.MULTIPLY", Errors.NA, null));
    assertValue(Errors.NA, call("utils.symbols.MULTIPLY", Errors.NA, num(1.0)));
    assertValue(num(0.0), call("utils.symbols.MULTIPLY", Boolean.TRUE, Boolean.FALSE));
  }

  @Test
  void NE() {
    assertValue(Boolean.FALSE, call("utils.symbols.NE", num(10.0), num(10.0)));
    assertValue(Boolean.FALSE, call("utils.symbols.NE", num(1.2), num(1.2)));
    assertValue(Boolean.TRUE, call("utils.symbols.NE", "hello", "jim"));
    assertValue(Boolean.FALSE, call("utils.symbols.NE", "hello", "hello"));
    assertValue(Boolean.TRUE, call("utils.symbols.NE", num(123.0), "hello"));
    assertValue(Boolean.FALSE, call("utils.symbols.NE", Boolean.TRUE, Boolean.TRUE));
    assertValue(Boolean.FALSE, call("utils.symbols.NE", Boolean.FALSE, Boolean.FALSE));
    assertValue(Boolean.TRUE, call("utils.symbols.NE", Boolean.FALSE, num(0.0)));
    assertValue(Errors.NA, call("utils.symbols.NE"));
    assertValue(Boolean.FALSE, call("utils.symbols.NE", UNDEFINED, UNDEFINED));
    assertValue(Boolean.FALSE, call("utils.symbols.NE", null, null));
    assertValue(Boolean.FALSE, call("utils.symbols.NE", UNDEFINED, null));
    assertValue(Errors.NA, call("utils.symbols.NE", Errors.NA));
    assertValue(Boolean.TRUE, call("utils.symbols.NE", num(1.0), UNDEFINED));
    assertValue(Boolean.TRUE, call("utils.symbols.NE", num(1.0), "string"));
  }

  @Test
  void POW() {
    assertValue(Errors.NUM, call("utils.symbols.POW", UNDEFINED, UNDEFINED));
    assertValue(num(0.0), call("utils.symbols.POW", UNDEFINED, num(2.0)));
    assertValue(num(1.0), call("utils.symbols.POW", num(5.0), UNDEFINED));
    assertValue(Errors.NA, call("utils.symbols.POW", Errors.NA, num(2.0)));
    assertValue(Errors.NA, call("utils.symbols.POW", num(5.0), Errors.NA));
    assertValue(Errors.NA, call("utils.symbols.POW", num(5.0)));
    assertValue(num(25.0), call("utils.symbols.POW", num(5.0), num(2.0)));
    assertApproximately(num(2401077.2220695773), call("utils.symbols.POW", num(98.6), num(3.2)), num(1e-9));
    assertValue(Errors.NUM, call("utils.symbols.POW", num(-1.0), num(0.5)));
    assertValue(Errors.VALUE, call("utils.symbols.POW", num(-1.0), "invalid"));
  }

}
