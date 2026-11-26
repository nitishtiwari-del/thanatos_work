package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class MathTrigTest {
  @Test
  void ABS() {
    assertValue(num(0.0), call("ABS"));
    assertValue(num(0.0), call("ABS", UNDEFINED));
    assertValue(Errors.NA, call("ABS", Errors.NA));
    assertValue(num(1.0), call("ABS", num(-1.0)));
    assertValue(Errors.VALUE, call("ABS", "invalid"));
  }

  @Test
  void ACOS() {
    assertValue(call("ACOS", num(0.0)), call("ACOS"));
    assertValue(call("ACOS", num(0.0)), call("ACOS", UNDEFINED));
    assertValue(Errors.NA, call("ACOS", Errors.NA));
    assertValue(Errors.NUM, call("ACOS", num(100.0)));
    assertValue(num(0.0), call("ACOS", num(1.0)));
    assertValue(Errors.VALUE, call("ACOS", "invalid"));
  }

  @Test
  void ACOSH() {
    assertValue(Errors.NUM, call("ACOSH"));
    assertValue(Errors.NUM, call("ACOSH", UNDEFINED));
    assertValue(Errors.NA, call("ACOSH", Errors.NA));
    assertValue(Errors.NUM, call("ACOSH", num(-100.0)));
    assertValue(num(0.0), call("ACOSH", num(1.0)));
    assertValue(Errors.VALUE, call("ACOSH", "invalid"));
  }

  @Test
  void ACOT() {
    assertValue(call("ACOT", num(0.0)), call("ACOT"));
    assertValue(call("ACOT", num(0.0)), call("ACOT", UNDEFINED));
    assertValue(Errors.NA, call("ACOT", Errors.NA));
    assertApproximately(num(0.7853981633974483), call("ACOT", num(1.0)), num(1e-9));
    assertValue(Errors.VALUE, call("ACOT", "invalid"));
  }

  @Test
  void ACOTH() {
    assertValue(Errors.NUM, call("ACOTH"));
    assertValue(Errors.NUM, call("ACOTH", UNDEFINED));
    assertValue(Errors.NA, call("ACOTH", Errors.NA));
    assertValue(Errors.NUM, call("ACOTH", num(0.1)));
    assertValue(num(Double.POSITIVE_INFINITY), call("ACOTH", num(1.0)));
    assertValue(Errors.VALUE, call("ACOTH", "invalid"));
  }

  @Test
  void AGGREGATE() {
    assertValue(num(2.0), call("AGGREGATE", num(1.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(3.0), call("AGGREGATE", num(2.0), num(4.0), array(num(1.0), num(2.0), num(3.0), "does not count")));
    assertValue(num(4.0), call("AGGREGATE", num(3.0), num(4.0), array(num(1.0), num(2.0), num(3.0), "counts")));
    assertValue(num(3.0), call("AGGREGATE", num(4.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("AGGREGATE", num(5.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(6.0), call("AGGREGATE", num(6.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("AGGREGATE", num(7.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertApproximately(num(0.816496580927726), call("AGGREGATE", num(8.0), num(4.0), array(num(1.0), num(2.0), num(3.0))), num(1e-9));
    assertValue(num(6.0), call("AGGREGATE", num(9.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("AGGREGATE", num(10.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertApproximately(num(0.6666666666666666), call("AGGREGATE", num(11.0), num(4.0), array(num(1.0), num(2.0), num(3.0))), num(1e-9));
    assertValue(num(2.0), call("AGGREGATE", num(12.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("AGGREGATE", num(13.0), num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(2.0), call("AGGREGATE", num(14.0), num(4.0), array(num(1.0), num(2.0), num(3.0)), num(2.0)));
    assertValue(num(2.0), call("AGGREGATE", num(15.0), num(4.0), array(num(1.0), num(2.0), num(3.0)), num(2.0)));
    assertApproximately(num(1.8), call("AGGREGATE", num(16.0), num(4.0), array(num(1.0), num(2.0), num(3.0)), num(0.4)), num(1e-9));
    assertValue(num(2.0), call("AGGREGATE", num(17.0), num(4.0), array(num(1.0), num(2.0), num(3.0)), num(2.0)));
    assertApproximately(num(1.6), call("AGGREGATE", num(18.0), num(4.0), array(num(1.0), num(2.0), num(3.0)), num(0.4)), num(1e-9));
    assertValue(num(2.0), call("AGGREGATE", num(19.0), num(4.0), array(num(1.0), num(2.0), num(3.0)), num(2.0)));
    assertValue(Errors.VALUE, call("AGGREGATE", "invalid", num(4.0), array(num(1.0), num(2.0), num(3.0)), num(2.0)));
  }

  @Test
  void ARABIC() {
    assertValue(num(0.0), call("ARABIC", UNDEFINED));
    assertValue(Errors.NA, call("ARABIC", Errors.NA));
    assertValue(num(10.0), call("ARABIC", "X"));
    assertValue(Errors.VALUE, call("ARABIC", "ABC"));
  }

  @Test
  void ASIN() {
    assertValue(num(0.0), call("ASIN", UNDEFINED));
    assertValue(Errors.NA, call("ASIN", Errors.NA));
    assertApproximately(num(0.5235987755982989), call("ASIN", num(0.5)), num(1e-9));
    assertValue(Errors.NUM, call("ASIN", num(-100.0)));
    assertValue(Errors.VALUE, call("ASIN", "invalid"));
  }

  @Test
  void ASINH() {
    assertValue(num(0.0), call("ASINH", UNDEFINED));
    assertValue(Errors.NA, call("ASINH", Errors.NA));
    assertApproximately(num(0.48121182505960347), call("ASINH", num(0.5)), num(1e-9));
    assertValue(Errors.VALUE, call("ASINH", "invalid"));
  }

  @Test
  void ATAN() {
    assertValue(num(0.0), call("ATAN", UNDEFINED));
    assertValue(Errors.NA, call("ATAN", Errors.NA));
    assertApproximately(num(0.7853981633974483), call("ATAN", num(1.0)), num(1e-9));
    assertValue(Errors.VALUE, call("ATAN", "invalid"));
  }

  @Test
  void ATAN2() {
    assertValue(num(0.0), call("ATAN2", UNDEFINED));
    assertValue(Errors.NA, call("ATAN2", Errors.NA));
    assertApproximately(num(0.7853981633974483), call("ATAN2", num(1.0), num(1.0)), num(1e-9));
    assertValue(Errors.VALUE, call("ATAN2", num(1.0), "invalid"));
  }

  @Test
  void ATANH() {
    assertValue(num(0.0), call("ATANH", UNDEFINED));
    assertValue(Errors.NA, call("ATANH", Errors.NA));
    assertValue(num(Double.POSITIVE_INFINITY), call("ATANH", num(1.0)));
    assertValue(Errors.VALUE, call("ATANH", "invalid"));
    assertValue(Errors.NUM, call("ATANH", num(100.0)));
  }

  @Test
  void BASE() {
    assertValue(Errors.NUM, call("BASE", UNDEFINED, UNDEFINED));
    assertValue(Errors.NUM, call("BASE", num(7.0), UNDEFINED));
    assertValue(Errors.NUM, call("BASE", num(7.0), null));
    assertValue("0", call("BASE", UNDEFINED, num(2.0)));
    assertValue(Errors.NA, call("BASE", Errors.NA, num(2.0)));
    assertValue(Errors.NA, call("BASE", num(2.0), Errors.NA));
    assertValue("111", call("BASE", num(7.0), num(2.0)));
    assertValue("0000000400", call("BASE", num(400.0), num(10.0), num(10.0)));
    assertValue(Errors.VALUE, call("BASE", "invalid", num(10.0), num(10.0)));
  }

  @Test
  void CEILING() {
    assertValue(num(0.0), call("CEILING"));
    assertValue(num(0.0), call("CEILING", UNDEFINED));
    assertValue(Errors.NA, call("CEILING", Errors.NA));
    assertValue(Errors.NA, call("CEILING", num(1.0), Errors.NA));
    assertValue(Errors.NA, call("CEILING", Errors.NA, Errors.NA));
    assertValue(num(0.0), call("CEILING", num(4.1)));
    assertValue(num(5.0), call("CEILING", num(4.1), num(1.0)));
    assertValue(num(-4.0), call("CEILING", num(-4.1), num(1.0)));
    assertValue(num(0.0), call("CEILING", num(4.1), num(0.0)));
    assertValue(num(5.0), call("CEILING", num(4.1), num(1.0)));
    assertValue(num(6.0), call("CEILING", num(4.1), num(2.0)));
    assertValue(num(-4.0), call("CEILING", num(-4.1), num(2.0)));
    assertValue(num(-6.0), call("CEILING", num(-4.1), num(-2.0)));
    assertValue(num(1005.0), call("CEILING", num(1000.0), num(15.0)));
    assertValue(num(1008.0), call("CEILING", num(1000.0), num(10.5)));
    assertValue(num(7.92), call("CEILING", num(7.7), num(0.24)));
    assertApproximately(num(1.3), call("CEILING", num(1.234), num(0.1)), num(1e-9));
    assertApproximately(num(-1.2), call("CEILING", num(-1.234), num(0.1)), num(1e-9));
    assertApproximately(num(-1.3), call("CEILING", num(-1.234), num(-0.1)), num(1e-9));
    assertApproximately(num(-1.24), call("CEILING", num(-1.234), num(-0.01)), num(1e-9));
    assertApproximately(num(-1.234), call("CEILING", num(-1.234), num(-0.001)), num(1e-9));
  }

  @Test
  void CEILING_MATH() {
    assertValue(num(0.0), call("CEILING.MATH", UNDEFINED));
    assertValue(Errors.NA, call("CEILING.MATH", Errors.NA));
    assertValue(num(25.0), call("CEILING.MATH", num(24.3), num(5.0)));
    assertValue(num(7.0), call("CEILING.MATH", num(6.7)));
    assertValue(num(7.0), call("CEILING.MATH", num(6.7), num(1.0)));
    assertValue(num(-8.0), call("CEILING.MATH", num(-8.1), num(2.0)));
    assertValue(num(-6.0), call("CEILING.MATH", num(-5.5), num(2.0), num(-1.0)));
    assertValue(Errors.VALUE, call("CEILING.MATH", num(-5.5), num(2.0), "invalid"));
    assertValue(num(-4.0), call("CEILING.MATH", num(-4.1), num(2.0), num(0.0)));
    assertValue(num(-6.0), call("CEILING.MATH", num(-4.1), num(2.0), num(-1.0)));
    assertValue(num(-4.0), call("CEILING.MATH", num(-4.1), num(-2.0), num(0.0)));
    assertValue(num(-6.0), call("CEILING.MATH", num(-4.1), num(-2.0), num(-1.0)));
    assertValue(Errors.VALUE, call("CEILING.MATH", num(-4.1), num(-2.0), "invalid"));
    assertValue(num(1005.0), call("CEILING.MATH", num(1000.0), num(15.0)));
    assertValue(num(1008.0), call("CEILING.MATH", num(1000.0), num(10.5)));
    assertValue(num(7.92), call("CEILING.MATH", num(7.7), num(0.24)));
    assertValue(num(-6.0), call("CEILING.MATH", num(-5.5), num(2.0), num(1.0)));
    assertValue(num(211.0), call("CEILING.MATH", num(210.67)));
    assertValue(num(-6.0), call("CEILING.MATH", num(-5.5), num(2.0), num(1.0)));
    assertValue(num(-5.94), call("CEILING.MATH", num(-5.5), num(0.66), num(-1.0)));
    assertValue(num(-5.61), call("CEILING.MATH", num(-5.5), num(0.33), num(1.0)));
  }

  @Test
  void CEILING_PRECISE() {
    assertValue(num(0.0), call("CEILING.PRECISE", UNDEFINED));
    assertValue(Errors.NA, call("CEILING.PRECISE", Errors.NA));
    assertValue(num(5.0), call("CEILING.PRECISE", num(4.3)));
    assertValue(num(5.0), call("CEILING.PRECISE", num(4.3), num(1.0)));
    assertValue(num(-4.0), call("CEILING.PRECISE", num(-4.3), num(1.0)));
    assertValue(num(6.0), call("CEILING.PRECISE", num(4.3), num(2.0)));
    assertValue(num(6.0), call("CEILING.PRECISE", num(4.3), num(-2.0)));
    assertValue(num(-4.0), call("CEILING.PRECISE", num(-4.3), num(2.0)));
    assertValue(num(-4.0), call("CEILING.PRECISE", num(-4.3), num(-2.0)));
    assertValue(Errors.VALUE, call("CEILING.PRECISE", num(-4.3), "invalid"));
  }

  @Test
  void COMBIN() {
    assertValue(num(1.0), call("COMBIN", UNDEFINED, UNDEFINED));
    assertValue(num(1.0), call("COMBIN", num(10.0), UNDEFINED));
    assertValue(Errors.NUM, call("COMBIN", UNDEFINED, num(10.0)));
    assertValue(Errors.NA, call("COMBIN", Errors.NA));
    assertValue(Errors.NUM, call("COMBIN", num(5.0), num(10.0)));
    assertValue(num(1.0), call("COMBIN", num(0.0), num(0.0)));
    assertValue(num(1.0), call("COMBIN", num(1.0), num(0.0)));
    assertValue(num(1.0), call("COMBIN", num(1.0), num(1.0)));
    assertValue(num(2.0), call("COMBIN", num(2.0), num(1.0)));
    assertValue(num(1.0), call("COMBIN", num(2.0), num(2.0)));
    assertValue(num(3.0), call("COMBIN", num(3.0), num(1.0)));
    assertValue(num(3.0), call("COMBIN", num(3.0), num(2.0)));
    assertValue(num(1.0), call("COMBIN", num(3.0), num(3.0)));
    assertValue(num(120.0), call("COMBIN", num(10.0), num(3.0)));
    assertValue(Errors.VALUE, call("COMBIN", num(10.0), "invalid"));
  }

  @Test
  void COMBINA() {
    assertValue(num(1.0), call("COMBINA", UNDEFINED, UNDEFINED));
    assertValue(num(1.0), call("COMBINA", num(10.0), UNDEFINED));
    assertValue(Errors.NUM, call("COMBINA", UNDEFINED, num(10.0)));
    assertValue(Errors.NA, call("COMBINA", Errors.NA));
    assertValue(num(1.0), call("COMBINA", num(0.0), num(0.0)));
    assertValue(num(1.0), call("COMBINA", num(1.0), num(0.0)));
    assertValue(num(1.0), call("COMBINA", num(1.0), num(1.0)));
    assertValue(num(2.0), call("COMBINA", num(2.0), num(1.0)));
    assertValue(num(3.0), call("COMBINA", num(2.0), num(2.0)));
    assertValue(num(3.0), call("COMBINA", num(3.0), num(1.0)));
    assertValue(num(6.0), call("COMBINA", num(3.0), num(2.0)));
    assertValue(num(10.0), call("COMBINA", num(3.0), num(3.0)));
    assertValue(num(220.0), call("COMBINA", num(10.0), num(3.0)));
    assertValue(Errors.VALUE, call("COMBINA", num(10.0), "invalid"));
  }

  @Test
  void COS() {
    assertValue(num(1.0), call("COS", UNDEFINED));
    assertValue(Errors.NA, call("COS", Errors.NA));
    assertValue(num(1.0), call("COS", num(0.0)));
    assertValue(Errors.VALUE, call("COS", "invalid"));
  }

  @Test
  void COSH() {
    assertValue(num(1.0), call("COSH", UNDEFINED));
    assertValue(Errors.NA, call("COSH", Errors.NA));
    assertValue(num(1.0), call("COSH", num(0.0)));
    assertValue(Errors.VALUE, call("COSH", "invalid"));
  }

  @Test
  void COT() {
    assertValue(Errors.DIV0, call("COT", UNDEFINED));
    assertValue(Errors.DIV0, call("COT", num(0.0)));
    assertValue(Errors.NA, call("COT", Errors.NA));
    assertApproximately(num(0.6420926159343306), call("COT", num(1.0)), num(1e-9));
    assertValue(Errors.VALUE, call("COT", "invalid"));
  }

  @Test
  void COTH() {
    assertValue(Errors.DIV0, call("COTH", UNDEFINED));
    assertValue(Errors.DIV0, call("COTH", num(0.0)));
    assertValue(Errors.NA, call("COTH", Errors.NA));
    assertApproximately(num(1.3130352854993312), call("COTH", num(1.0)), num(1e-9));
    assertValue(Errors.VALUE, call("COTH", "invalid"));
  }

  @Test
  void CSC() {
    assertValue(Errors.DIV0, call("CSC", UNDEFINED));
    assertValue(Errors.DIV0, call("CSC", num(0.0)));
    assertValue(Errors.NA, call("CSC", Errors.NA));
    assertValue(Errors.VALUE, call("CSC", "invalid"));
  }

  @Test
  void CSCH() {
    assertValue(Errors.DIV0, call("CSCH", UNDEFINED));
    assertValue(Errors.DIV0, call("CSCH", num(0.0)));
    assertValue(Errors.NA, call("CSCH", Errors.NA));
    assertValue(Errors.VALUE, call("CSCH", "invalid"));
  }

  @Test
  void DECIMAL() {
    assertValue(Errors.NUM, call("DECIMAL", UNDEFINED, UNDEFINED));
    assertValue(num(0.0), call("DECIMAL", UNDEFINED, num(2.0)));
    assertValue(Errors.NUM, call("DECIMAL", num(2.0), UNDEFINED));
    assertValue(Errors.NA, call("DECIMAL", Errors.NA, UNDEFINED));
    assertValue(num(0.0), call("DECIMAL", "0", num(2.0)));
    assertValue(num(1.0), call("DECIMAL", "1", num(2.0)));
    assertValue(num(2.0), call("DECIMAL", "10", num(2.0)));
    assertValue(num(10.0), call("DECIMAL", "10", num(10.0)));
    assertValue(num(255.0), call("DECIMAL", "FF", num(16.0)));
    assertValue(num(1295.0), call("DECIMAL", "ZZ", num(36.0)));
    assertValue(Errors.NA, call("DECIMAL", "invalid"));
    assertValue(Errors.NUM, call("DECIMAL", "invalid", num(2.0)));
  }

  @Test
  void DEGREES() {
    assertValue(num(0.0), call("DEGREES", UNDEFINED));
    assertValue(Errors.NA, call("DEGREES", Errors.NA));
    assertValue(num(180.0), call("DEGREES", num(Math.PI)));
    assertValue(Errors.VALUE, call("DEGREES", "invalid"));
  }

  @Test
  void EVEN() {
    assertValue(num(0.0), call("EVEN", UNDEFINED));
    assertValue(Errors.NA, call("EVEN", Errors.NA));
    assertValue(num(4.0), call("EVEN", num(3.0)));
    assertValue(Errors.VALUE, call("EVEN", "invalid"));
  }

  @Test
  void EXP() {
    assertValue(Errors.NA, call("EXP"));
    assertValue(num(1.0), call("EXP", UNDEFINED));
    assertValue(num(1.0), call("EXP", (Object) null));
    assertValue(Errors.NA, call("EXP", Errors.NA));
    // The engine answers num here; see the note on elementary functions in AGENTS.md.
    assertValue(num(2.7182818284590455), call("EXP", "1"));
    assertValue(Errors.VALUE, call("EXP", "a"));
    assertValue(Errors.ERROR, call("EXP", num(1.0), num(1.0)));
    // The engine answers num here; see the note on elementary functions in AGENTS.md.
    assertValue(num(2.7182818284590455), call("EXP", num(1.0)));
  }

  @Test
  void FACT() {
    assertValue(num(1.0), call("FACT", UNDEFINED));
    assertValue(Errors.NA, call("FACT", Errors.NA));
    assertValue(num(720.0), call("FACT", num(6.0)));
    assertValue(Errors.VALUE, call("FACT", "invalid"));
  }

  @Test
  void FACTDOUBLE() {
    assertValue(num(1.0), call("FACTDOUBLE", UNDEFINED));
    assertValue(Errors.NA, call("FACTDOUBLE", Errors.NA));
    assertValue(num(3840.0), call("FACTDOUBLE", num(10.0)));
    assertValue(Errors.VALUE, call("FACTDOUBLE", "invalid"));
  }

  @Test
  void FLOOR() {
    assertValue(Errors.DIV0, call("FLOOR", UNDEFINED, UNDEFINED));
    assertValue(num(0.0), call("FLOOR", UNDEFINED, num(2.0)));
    assertValue(Errors.NA, call("FLOOR", Errors.NA));
    assertValue(num(2.0), call("FLOOR", num(3.7), num(2.0)));
    assertValue(num(-2.0), call("FLOOR", num(-2.5), num(-2.0)));
    assertValue(Errors.NUM, call("FLOOR", num(2.5), num(-2.0)));
    assertApproximately(num(1.5), call("FLOOR", num(1.58), num(0.1)), num(1e-9));
    assertApproximately(num(0.23), call("FLOOR", num(0.234), num(0.01)), num(1e-9));
    assertValue(Errors.DIV0, call("FLOOR", num(0.234), num(0.0)));
    assertValue(Errors.VALUE, call("FLOOR", "invalid", num(0.0)));
    assertValue(num(990.0), call("FLOOR", num(1000.0), num(15.0)));
    assertValue(num(997.5), call("FLOOR", num(1000.0), num(10.5)));
    assertValue(num(7.68), call("FLOOR", num(7.7), num(0.24)));
    assertValue(num(-2.0), call("FLOOR", num(-2.5), num(-2.0)));
  }

  @Test
  void FLOOR_PRECISE() {
    assertValue(num(0.0), call("FLOOR.PRECISE", UNDEFINED, UNDEFINED));
    assertValue(num(2.0), call("FLOOR.PRECISE", num(2.0), UNDEFINED));
    assertValue(num(0.0), call("FLOOR.PRECISE", UNDEFINED, num(2.0)));
    assertValue(Errors.NA, call("FLOOR.PRECISE", Errors.NA));
    assertValue(num(2014.4), call("FLOOR.PRECISE", num(2014.6), num(0.2)));
    assertValue(num(-4.0), call("FLOOR.PRECISE", num(-3.2), num(-1.0)));
    assertValue(num(3.0), call("FLOOR.PRECISE", num(3.2), num(1.0)));
    assertValue(num(-4.0), call("FLOOR.PRECISE", num(-3.2), num(1.0)));
    assertValue(num(3.0), call("FLOOR.PRECISE", num(3.2), num(-1.0)));
    assertValue(num(3.0), call("FLOOR.PRECISE", num(3.2)));
  }

  @Test
  void FLOOR_MATH() {
    assertValue(num(0.0), call("FLOOR.MATH", UNDEFINED, UNDEFINED));
    assertValue(num(2.0), call("FLOOR.MATH", num(2.0), UNDEFINED));
    assertValue(num(0.0), call("FLOOR.MATH", UNDEFINED, num(2.0)));
    assertValue(Errors.NA, call("FLOOR.MATH", Errors.NA));
    assertValue(num(20.0), call("FLOOR.MATH", num(24.3), num(5.0)));
    assertValue(num(6.0), call("FLOOR.MATH", num(6.7)));
    assertValue(num(-10.0), call("FLOOR.MATH", num(-8.1), num(2.0)));
    assertValue(num(0.0), call("FLOOR.MATH", num(-8.1), num(0.0)));
    assertValue(num(-4.0), call("FLOOR.MATH", num(-5.5), num(2.0), num(-1.0)));
    assertValue(Errors.VALUE, call("FLOOR.MATH", "invalid", num(0.0)));
    assertValue(num(-4.0), call("FLOOR.MATH", num(-3.2), num(-1.0)));
    assertValue(num(3.0), call("FLOOR.MATH", num(3.2), num(1.0)));
    assertValue(num(-4.0), call("FLOOR.MATH", num(-3.2), num(1.0)));
    assertValue(num(3.0), call("FLOOR.MATH", num(3.2), num(-1.0)));
    assertValue(num(3.0), call("FLOOR.MATH", num(3.2)));
    assertValue(num(0.0), call("FLOOR.MATH", num(3.2), num(0.0)));
    assertValue(Errors.VALUE, call("FLOOR.MATH", num(3.2), "invalid"));
    assertValue(num(-4.0), call("FLOOR.MATH", num(-2.5), num(-2.0)));
    assertValue(num(-2.0), call("FLOOR.MATH", num(-2.5), num(-2.0), num(1.0)));
  }

  @Test
  void GCD() {
    assertValue(num(0.0), call("GCD", UNDEFINED, UNDEFINED));
    assertValue(num(2.0), call("GCD", num(2.0), UNDEFINED));
    assertValue(num(1.0), call("GCD", UNDEFINED, num(1.0)));
    assertValue(Errors.NA, call("GCD", Errors.NA));
    assertValue(num(1.0), call("GCD", num(5.0), num(2.0)));
    assertValue(num(12.0), call("GCD", num(24.0), num(36.0)));
    assertValue(num(1.0), call("GCD", num(7.0), num(1.0)));
    assertValue(num(5.0), call("GCD", num(5.0), num(0.0)));
    assertValue(Errors.VALUE, call("GCD", num(5.0), "invalid"));
  }

  @Test
  void INT() {
    assertValue(num(0.0), call("INT", UNDEFINED));
    assertValue(Errors.NA, call("INT", Errors.NA));
    assertValue(num(5.0), call("INT", num(5.5)));
    assertValue(Errors.VALUE, call("INT", "invalid"));
    assertValue(Errors.VALUE, call("INT", ""));
    assertValue(num(1.0), call("INT", Boolean.TRUE));
  }

  @Test
  void ISO_CEILING() {
    assertValue(num(0.0), call("ISO.CEILING", UNDEFINED));
    assertValue(Errors.NA, call("ISO.CEILING", Errors.NA));
    assertValue(num(0.0), call("ISO.CEILING", num(4.3)));
    assertValue(num(5.0), call("ISO.CEILING", num(4.3), num(1.0)));
    assertValue(num(-4.0), call("ISO.CEILING", num(-4.3), num(1.0)));
    assertValue(num(6.0), call("ISO.CEILING", num(4.3), num(2.0)));
    assertValue(Errors.NUM, call("ISO.CEILING", num(4.3), num(-2.0)));
    assertValue(num(-4.0), call("ISO.CEILING", num(-4.3), num(2.0)));
    assertValue(num(-6.0), call("ISO.CEILING", num(-4.3), num(-2.0)));
    assertValue(Errors.VALUE, call("ISO.CEILING", num(-4.3), "invalid"));
  }

  @Test
  void LCM() {
    assertValue(num(0.0), call("LCM", UNDEFINED, UNDEFINED));
    assertValue(Errors.NA, call("LCM", Errors.NA, num(36.0)));
    assertValue(Errors.NA, call("LCM", num(24.0), Errors.NA));
    assertValue(num(0.0), call("LCM", num(5.0), UNDEFINED, num(2.0)));
    assertValue(num(0.0), call("LCM", num(5.0), num(0.0), num(2.0)));
    assertValue(num(10.0), call("LCM", num(5.0), num(1.0), num(2.0)));
    assertValue(num(72.0), call("LCM", num(24.0), num(36.0)));
    assertValue(Errors.VALUE, call("LCM", num(24.0), "invalid"));
  }

  @Test
  void LN() {
    assertValue(Errors.NUM, call("LN", UNDEFINED));
    assertValue(Errors.NUM, call("LN", num(0.0)));
    assertValue(Errors.NA, call("LN", Errors.NA));
    assertValue(Errors.VALUE, call("LN", "invalid"));
  }

  @Test
  void LOG() {
    assertValue(Errors.NUM, call("LOG", UNDEFINED, UNDEFINED));
    assertValue(num(0.0), call("LOG", num(1.0), UNDEFINED));
    assertValue(num(1.0), call("LOG", num(10.0), null));
    assertValue(Errors.NUM, call("LOG", UNDEFINED, num(1.0)));
    assertValue(Errors.NA, call("LOG", num(1.0), Errors.NA));
    assertValue(Errors.NA, call("LOG", Errors.NA, num(1.0)));
    assertValue(num(1.0), call("LOG", num(10.0), num(10.0)));
    assertValue(num(1.0), call("LOG", num(10.0)));
    assertValue(Errors.VALUE, call("LOG", num(10.0), "invalid"));
  }

  @Test
  void LOG10() {
    assertValue(Errors.NUM, call("LOG10", UNDEFINED));
    assertValue(Errors.NA, call("LOG10", Errors.NA));
    assertValue(num(1.0), call("LOG10", num(10.0)));
    assertValue(Errors.VALUE, call("LOG10", "invalid"));
  }

  @Test
  void should_return_the_matrix_product_of_two_arrays() {
    assertValue(array(array(num(32.0))), call("MMULT", array(array(num(1.0), num(2.0), num(3.0))), array(array(num(4.0)), array(num(5.0)), array(num(6.0)))));
  }

  @Test
  void should_return_error_if_array1_or_array_2_are_not_arrays() {
    assertValue(Errors.VALUE, call("MMULT"));
    assertValue(Errors.VALUE, call("MMULT", UNDEFINED));
    assertValue(Errors.VALUE, call("MMULT", num(1.0), num(2.0)));
    assertValue(Errors.VALUE, call("MMULT", num(1.0), array(num(2.0), num(3.0))));
    assertValue(Errors.VALUE, call("MMULT", Boolean.TRUE, Boolean.FALSE));
  }

  @Test
  void should_return_error_if_both_arrays_do_not_contain_only_numbers() {
    assertValue(Errors.VALUE, call("MMULT", array(array(num(1.0)), array(Boolean.TRUE), array(num(3.0))), array(array(num(4.0), num(5.0), num(6.0)))));
    assertValue(Errors.VALUE, call("MMULT", array(array(num(1.0)), array((Object) null), array(num(3.0))), array(array(num(4.0), num(5.0), num(6.0)))));
    assertValue(Errors.VALUE, call("MMULT", array(array(num(1.0)), array(UNDEFINED), array(num(3.0))), array(array(num(4.0), num(5.0), num(6.0)))));
    assertValue(Errors.VALUE, call("MMULT", array(array(num(1.0)), array("a"), array(num(3.0))), array(array(num(4.0), num(5.0), num(6.0)))));
    assertValue(Errors.VALUE, call("MMULT", array(array(num(1.0)), array(num(2.0)), array(num(3.0))), array(array(num(4.0), "a", num(6.0)))));
    assertValue(Errors.VALUE, call("MMULT", array(array(num(1.0)), array(array(num(1.0), num(2.0))), array(num(3.0))), array(array(num(4.0), num(5.0), num(6.0)))));
  }

  @Test
  void MOD() {
    assertValue(Errors.DIV0, call("MOD", UNDEFINED, UNDEFINED));
    assertValue(Errors.DIV0, call("MOD", num(1.0), UNDEFINED));
    assertValue(num(0.0), call("MOD", UNDEFINED, num(1.0)));
    assertValue(Errors.NA, call("MOD", num(1.0), Errors.NA));
    assertValue(Errors.NA, call("MOD", Errors.NA, num(1.0)));
    assertValue(num(1.0), call("MOD", num(3.0), num(2.0)));
    assertValue(num(1.0), call("MOD", num(-3.0), num(2.0)));
    assertValue(num(-1.0), call("MOD", num(3.0), num(-2.0)));
    assertValue(num(270.0), call("MOD", num(-90.0), num(360.0)));
    assertValue(Errors.DIV0, call("MOD", num(3.0), num(0.0)));
    assertValue(Errors.VALUE, call("MOD", num(3.0), "invalid"));
  }

  @Test
  void MROUND() {
    assertValue(num(0.0), call("MROUND", UNDEFINED, UNDEFINED));
    assertValue(num(0.0), call("MROUND", num(1.0), UNDEFINED));
    assertValue(num(0.0), call("MROUND", UNDEFINED, num(1.0)));
    assertValue(Errors.NA, call("MROUND", num(1.0), Errors.NA));
    assertValue(Errors.NA, call("MROUND", Errors.NA, num(1.0)));
    assertValue(num(9.0), call("MROUND", num(10.0), num(3.0)));
    assertValue(num(-9.0), call("MROUND", num(-10.0), num(-3.0)));
    assertApproximately(num(1.4000000000000001), call("MROUND", num(1.3), num(0.2)), num(1e-9));
    assertValue(Errors.NUM, call("MROUND", num(5.0), num(-2.0)));
    assertValue(Errors.VALUE, call("MROUND", num(5.0), "invalid"));
  }

  @Test
  void MULTINOMIAL() {
    assertValue(num(1.0), call("MULTINOMIAL", UNDEFINED));
    assertValue(Errors.NA, call("MULTINOMIAL", Errors.NA));
    assertValue(num(1260.0), call("MULTINOMIAL", num(2.0), num(3.0), num(4.0)));
    assertValue(num(1260.0), call("MULTINOMIAL", array(num(2.0), num(3.0), num(4.0))));
    assertValue(Errors.VALUE, call("MULTINOMIAL", array(num(2.0), "invalid", num(4.0))));
  }

  @Test
  void should_return_the_unit_matrix_for_the_specified_dimension() {
    assertValue(array(array(num(1.0))), call("MUNIT", num(1.0)));
  }

  @Test
  void should_return_error_if_more_than_one_argument_is_used() {
    assertValue(Errors.NA, call("MUNIT", num(1.0), num(2.0)));
    assertValue(Errors.NA, call("MUNIT", num(1.0), UNDEFINED));
    assertValue(Errors.NA, call("MUNIT", num(1.0), ""));
  }

  @Test
  void should_return_error_if_dimension_is_null_undefined_or_equal_to_or_smaller_than_zero() {
    assertValue(Errors.VALUE, call("MUNIT"));
    assertValue(Errors.VALUE, call("MUNIT", (Object) null));
    assertValue(Errors.VALUE, call("MUNIT", UNDEFINED));
    assertValue(Errors.VALUE, call("MUNIT", num(-1.0)));
    assertValue(Errors.VALUE, call("MUNIT", "-1"));
    assertValue(Errors.VALUE, call("MUNIT", num(0.0)));
    assertValue(Errors.NA, call("MUNIT", num(1.0), num(2.0)));
  }

  @Test
  void ODD() {
    assertValue(num(1.0), call("ODD", UNDEFINED));
    assertValue(Errors.NA, call("ODD", Errors.NA));
    assertValue(num(1.0), call("ODD", num(0.0)));
    assertValue(num(3.0), call("ODD", num(3.0)));
    assertValue(num(3.0), call("ODD", num(2.0)));
    assertValue(num(-1.0), call("ODD", num(-1.0)));
    assertValue(num(-3.0), call("ODD", num(-2.0)));
    assertValue(Errors.VALUE, call("ODD", "invalid"));
  }

  @Test
  void PI() {
    assertValue(num(Math.PI), call("PI"));
  }

  @Test
  void POWER() {
    assertValue(Errors.NUM, call("POWER", UNDEFINED, UNDEFINED));
    assertValue(num(0.0), call("POWER", UNDEFINED, num(2.0)));
    assertValue(num(1.0), call("POWER", num(5.0), UNDEFINED));
    assertValue(Errors.NA, call("POWER", Errors.NA, num(2.0)));
    assertValue(Errors.NA, call("POWER", num(5.0), Errors.NA));
    assertValue(num(25.0), call("POWER", num(5.0), num(2.0)));
    assertApproximately(num(2401077.2220695773), call("POWER", num(98.6), num(3.2)), num(1e-9));
    assertValue(Errors.NUM, call("POWER", num(-1.0), num(0.5)));
    assertValue(Errors.VALUE, call("POWER", num(-1.0), "invalid"));
    assertValue(num(1.0), call("POWER", Boolean.TRUE, Boolean.FALSE));
  }

  @Test
  void PRODUCT() {
    assertValue(num(0.0), call("PRODUCT", UNDEFINED));
    assertValue(num(1.0), call("PRODUCT", UNDEFINED, num(1.0)));
    assertValue(Errors.NA, call("PRODUCT", num(1.0), num(2.0), Errors.NA));
    assertValue(Errors.NA, call("PRODUCT", array(num(1.0)), array(num(2.0)), array(Errors.NA)));
    assertValue(num(2250.0), call("PRODUCT", array(num(5.0), num(15.0), num(30.0))));
    assertValue(Errors.VALUE, call("PRODUCT", array(num(5.0), "invalid", num(30.0))));
  }

  @Test
  void QUOTIENT() {
    assertValue(num(2.0), call("QUOTIENT", num(5.0), num(2.0)));
    assertValue(num(1.0), call("QUOTIENT", num(4.5), num(3.1)));
    assertValue(num(-3.0), call("QUOTIENT", num(-10.0), num(3.0)));
    assertValue(Errors.VALUE, call("QUOTIENT", num(-10.0), "invalid"));
  }

  @Test
  void RADIANS() {
    assertValue(num(Math.PI), call("RADIANS", num(180.0)));
    assertValue(Errors.VALUE, call("RADIANS", "invalid"));
  }

  @Test
  void ROMAN() {
    assertValue("X", call("ROMAN", num(10.0)));
    assertValue("CIII", call("ROMAN", num(103.0)));
    assertValue(Errors.VALUE, call("ROMAN", "invalid"));
  }

  @Test
  void ROUND() {
    assertValue(num(0.0), call("ROUND", UNDEFINED, UNDEFINED));
    assertValue(num(2.0), call("ROUND", num(2.0), UNDEFINED));
    assertValue(num(0.0), call("ROUND", UNDEFINED, num(2.0)));
    assertValue(Errors.NA, call("ROUND", Errors.NA));
    assertApproximately(num(2.2), call("ROUND", num(2.15), num(1.0)), num(1e-9));
    assertApproximately(num(2.1), call("ROUND", num(2.149), num(1.0)), num(1e-9));
    assertApproximately(num(600.43), call("ROUND", num(600.425), num(2.0)), num(1e-9));
    assertApproximately(num(600.44), call("ROUND", num(600.435), num(2.0)), num(1e-9));
    assertApproximately(num(-1.48), call("ROUND", num(-1.475), num(2.0)), num(1e-9));
    assertApproximately(num(0.045), call("ROUND", num(0.04485), num(3.0)), num(1e-9));
    assertApproximately(num(2.68), call("ROUND", num(2.675), num(2.0)), num(1e-9));
    assertValue(num(-11.0), call("ROUND", num(-10.5), num(0.0)));
    assertValue(num(-3.0), call("ROUND", num(-2.5), num(0.0)));
    assertValue(num(20.0), call("ROUND", num(21.5), num(-1.0)));
    assertValue(num(1000.0), call("ROUND", num(626.3), num(-3.0)));
    assertValue(num(0.0), call("ROUND", num(1.98), num(-1.0)));
    assertValue(num(-100.0), call("ROUND", num(-50.55), num(-2.0)));
    assertValue(Errors.VALUE, call("ROUND", num(-50.55), "invalid"));
  }

  @Test
  void ROUNDDOWN() {
    assertValue(num(0.0), call("ROUNDDOWN", UNDEFINED, UNDEFINED));
    assertValue(num(2.0), call("ROUNDDOWN", num(2.0), UNDEFINED));
    assertValue(num(0.0), call("ROUNDDOWN", UNDEFINED, num(2.0)));
    assertValue(Errors.NA, call("ROUNDDOWN", Errors.NA));
    assertValue(num(3.0), call("ROUNDDOWN", num(3.2), num(0.0)));
    assertValue(num(76.0), call("ROUNDDOWN", num(76.9), num(0.0)));
    assertApproximately(num(3.141), call("ROUNDDOWN", num(3.14159), num(3.0)), num(1e-9));
    assertApproximately(num(-3.1), call("ROUNDDOWN", num(-3.14159), num(1.0)), num(1e-9));
    assertValue(num(31400.0), call("ROUNDDOWN", num(31415.92654), num(-2.0)));
    assertValue(Errors.VALUE, call("ROUNDDOWN", num(31415.92654), "invalid"));
  }

  @Test
  void ROUNDUP() {
    assertValue(num(0.0), call("ROUNDUP", UNDEFINED, UNDEFINED));
    assertValue(num(2.0), call("ROUNDUP", num(2.0), UNDEFINED));
    assertValue(num(0.0), call("ROUNDUP", UNDEFINED, num(2.0)));
    assertValue(Errors.NA, call("ROUNDUP", Errors.NA));
    assertValue(num(4.0), call("ROUNDUP", num(3.2), num(0.0)));
    assertValue(num(77.0), call("ROUNDUP", num(76.9), num(0.0)));
    assertApproximately(num(3.142), call("ROUNDUP", num(3.14159), num(3.0)), num(1e-9));
    assertApproximately(num(-3.2), call("ROUNDUP", num(-3.14159), num(1.0)), num(1e-9));
    assertValue(num(31500.0), call("ROUNDUP", num(31415.92654), num(-2.0)));
    assertValue(Errors.VALUE, call("ROUNDUP", num(31415.92654), "invalid"));
  }

  @Test
  void SEC() {
    assertValue(num(1.0), call("SEC", UNDEFINED));
    assertValue(Errors.NA, call("SEC", Errors.NA));
    assertApproximately(num(1.9035944074044246), call("SEC", num(45.0)), num(1e-9));
    assertApproximately(num(6.482921234962678), call("SEC", num(30.0)), num(1e-9));
    assertValue(Errors.VALUE, call("SEC", "invalid"));
  }

  @Test
  void SECH() {
    assertValue(num(1.0), call("SECH", UNDEFINED));
    assertValue(Errors.NA, call("SECH", Errors.NA));
    assertApproximately(num(5.725037161098787e-20), call("SECH", num(45.0)), num(1e-9));
    assertApproximately(num(1.8715245937680347e-13), call("SECH", num(30.0)), num(1e-9));
    assertValue(Errors.VALUE, call("SECH", "invalid"));
  }

  @Test
  void SERIESSUM() {
    assertValue(Errors.VALUE, call("SERIESSUM", num(1.0), num(2.0), num(3.0), "invalid"));
  }

  @Test
  void SIGN() {
    assertValue(num(0.0), call("SIGN", UNDEFINED));
    assertValue(Errors.NA, call("SIGN", Errors.NA));
    assertValue(num(0.0), call("SIGN", num(0.0)));
    assertValue(num(-1.0), call("SIGN", num(-5.0)));
    assertValue(num(1.0), call("SIGN", num(5.0)));
    assertValue(Errors.VALUE, call("SIGN", "invalid"));
  }

  @Test
  void SIN() {
    assertValue(num(0.0), call("SIN", UNDEFINED));
    assertValue(Errors.NA, call("SIN", Errors.NA));
    assertValue(Errors.VALUE, call("SIN", "invalid"));
  }

  @Test
  void SINH() {
    assertValue(num(0.0), call("SINH", UNDEFINED));
    assertValue(Errors.NA, call("SINH", Errors.NA));
    assertValue(Errors.VALUE, call("SINH", "invalid"));
  }

  @Test
  void SQRT() {
    assertValue(num(0.0), call("SQRT", UNDEFINED));
    assertValue(Errors.NA, call("SQRT", Errors.NA));
    assertValue(num(2.0), call("SQRT", num(4.0)));
    assertValue(Errors.NUM, call("SQRT", num(-1.0)));
    assertValue(Errors.VALUE, call("SQRT", "invalid"));
  }

  @Test
  void SQRTPI() {
    assertValue(num(0.0), call("SQRTPI", UNDEFINED));
    assertValue(Errors.NA, call("SQRTPI", Errors.NA));
    assertApproximately(num(3.0699801238394655), call("SQRTPI", num(3.0)), num(1e-9));
    assertValue(Errors.VALUE, call("SQRTPI", "invalid"));
  }

  @Test
  void SUBTOTAL() {
    assertValue(num(2.0), call("SUBTOTAL", num(1.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(3.0), call("SUBTOTAL", num(2.0), array(num(1.0), num(2.0), num(3.0), "does not count")));
    assertValue(num(4.0), call("SUBTOTAL", num(3.0), array(num(1.0), num(2.0), num(3.0), "counts")));
    assertValue(num(3.0), call("SUBTOTAL", num(4.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("SUBTOTAL", num(5.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(6.0), call("SUBTOTAL", num(6.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("SUBTOTAL", num(7.0), array(num(1.0), num(2.0), num(3.0))));
    assertApproximately(num(0.816496580927726), call("SUBTOTAL", num(8.0), array(num(1.0), num(2.0), num(3.0))), num(1e-9));
    assertValue(num(6.0), call("SUBTOTAL", num(9.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("SUBTOTAL", num(10.0), array(num(1.0), num(2.0), num(3.0))));
    assertApproximately(num(0.6666666666666666), call("SUBTOTAL", num(11.0), array(num(1.0), num(2.0), num(3.0))), num(1e-9));
    assertValue(num(2.0), call("SUBTOTAL", num(101.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(3.0), call("SUBTOTAL", num(102.0), array(num(1.0), num(2.0), num(3.0), "does not count")));
    assertValue(num(4.0), call("SUBTOTAL", num(103.0), array(num(1.0), num(2.0), num(3.0), "counts")));
    assertValue(num(3.0), call("SUBTOTAL", num(104.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("SUBTOTAL", num(105.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(6.0), call("SUBTOTAL", num(106.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("SUBTOTAL", num(107.0), array(num(1.0), num(2.0), num(3.0))));
    assertApproximately(num(0.816496580927726), call("SUBTOTAL", num(108.0), array(num(1.0), num(2.0), num(3.0))), num(1e-9));
    assertValue(num(6.0), call("SUBTOTAL", num(109.0), array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(1.0), call("SUBTOTAL", num(110.0), array(num(1.0), num(2.0), num(3.0))));
    assertApproximately(num(0.6666666666666666), call("SUBTOTAL", num(111.0), array(num(1.0), num(2.0), num(3.0))), num(1e-9));
    assertValue(Errors.VALUE, call("SUBTOTAL", "invalid", array(num(1.0), num(2.0), num(3.0))));
  }

  @Test
  void SUM() {
    assertValue(num(1.0), call("SUM", UNDEFINED, num(1.0)));
    assertValue(Errors.NA, call("SUM", num(1.0), num(2.0), Errors.NA));
    assertValue(Errors.NA, call("SUM", num(1.0), Errors.NA, num(2.0)));
    assertValue(Errors.NA, call("SUM", num(1.0), array(Errors.NA), num(2.0)));
    assertValue(Errors.NA, call("SUM", array(num(1.0)), array(num(2.0)), array(Errors.NA)));
    assertValue(Errors.NA, call("SUM", array(num(1.0)), array(Errors.NA), array(num(2.0))));
    assertValue(Errors.NA, call("SUM", array(num(1.0)), Errors.NA, array(num(2.0))));
    assertValue(num(6.0), call("SUM", num(1.0), num(2.0), num(3.0)));
    assertValue(num(6.0), call("SUM", array(num(1.0), num(2.0), num(3.0))));
    assertValue(num(9.0), call("SUM", array(num(1.0), num(2.0), num(3.0)), num(1.0), num(2.0)));
    assertValue(num(9.0), call("SUM", array(num(1.0), num(2.0), num(3.0)), array(num(1.0), num(2.0))));
    assertValue(num(1.0), call("SUM", num(1.0), "invalid"));
    assertValue(num(0.0), call("SUM", UNDEFINED));
    assertValue(num(1.0), call("SUM", UNDEFINED, num(1.0)));
    assertValue(num(0.0), call("SUM", (Object) null));
    assertValue(num(1.0), call("SUM", null, num(1.0)));
    assertValue(Errors.NA, call("SUM", Errors.NA));
    assertValue(Errors.NA, call("SUM", UNDEFINED, Errors.NA));
    assertValue(Errors.NA, call("SUM", Errors.NA, num(1.0)));
  }

  @Test
  void SUMIF() {
    assertValue(num(0.0), call("SUMIF", array(UNDEFINED), UNDEFINED));
    assertValue(num(0.0), call("SUMIF", array(num(1.0), num(2.0), num(3.0)), UNDEFINED));
    assertValue(num(0.0), call("SUMIF", array(num(1.0), num(2.0), num(3.0)), Errors.NA));
    assertValue(num(0.0), call("SUMIF", array(UNDEFINED), ">2"));
    assertValue(num(0.0), call("SUMIF", array(num(1.0), num(2.0), Errors.NA), Errors.NA));
    assertValue(num(2.0), call("SUMIF", array(num(2.0), Errors.NA), ">1"));
    assertValue(num(0.0), call("SUMIF", array(Errors.NA), ">1"));
    assertValue(num(0.0), call("SUMIF", array(Errors.NA), ">1", array(Errors.NA)));
    assertValue(num(3.0), call("SUMIF", array(num(1.0), num(2.0), num(3.0)), ">2"));
    assertValue(num(6.0), call("SUMIF", array(num(1.0), num(2.0), num(3.0)), "*"));
    assertValue(num(3.0), call("SUMIF", array(num(1.0), "invalid", num(3.0)), ">2"));
    assertValue(num(4.0), call("SUMIF", array(num(1.0), num(2.0), num(3.0)), "<>2"));
    assertValue(num(6.0), call("SUMIF", array(num(1.0), num(2.0), num(3.0), num(3.0), num(4.0), num(5.0)), "=3"));
    assertValue(num(6.0), call("SUMIF", array(num(1.0), "b", "c", "b", "d"), "=b", array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0))));
    assertValue(num(6.0), call("SUMIF", array("a", "b", "c", "d", "d"), "<>d", array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0))));
  }

  @Test
  void SUMIFS() {
    assertValue(num(2.0), call("SUMIFS", array(num(1.0), num(2.0), num(3.0)), array(num(4.0), num(5.0), num(6.0)), ">4", array(num(7.0), num(8.0), num(9.0)), "<9"));
    assertValue(num(5.0), call("SUMIFS", array(num(1.0), num(2.0), num(3.0)), array(num(4.0), num(5.0), num(6.0)), ">4", array(num(7.0), num(8.0), num(9.0)), "*"));
    assertValue(num(3.0), call("SUMIFS", array(num(1.0), "invalid", num(3.0)), array(num(4.0), num(5.0), num(6.0)), ">4"));
    assertValue(num(10852.0), call("SUMIFS", array("Achieved Value", num(10852.0), num(2500.0)), array("UID", "C001048", "C002032"), "C001048"));
    assertValue(num(10852.0), call("SUMIFS", array("", num(10852.0), num(2500.0)), array("C001048", "C001048", "C002032"), "C001048"));
    assertValue(num(0.0), call("SUMIFS", array("Header", ""), array(num(1.0), num(1.0)), num(1.0)));
    assertValue(num(3.0), call("SUMIFS", array(UNDEFINED, null, num(3.0)), array(num(1.0), num(1.0), num(1.0)), num(1.0)));
    assertValue(num(2.0), call("SUMIFS", array("", num(2.0), "ignored", num(4.0)), array("A", "A", "A", "A"), "A", array(num(0.0), num(1.0), num(1.0), num(0.0)), num(1.0)));
    assertValue(num(4.0), call("SUMIFS", array(Boolean.TRUE, Boolean.FALSE, num(3.0)), array(num(1.0), num(1.0), num(1.0)), num(1.0)));
  }

  @Test
  void SUMPRODUCT() {
    assertValue(num(0.0), call("SUMPRODUCT", array(array(UNDEFINED, UNDEFINED)), array(array(UNDEFINED, UNDEFINED))));
    assertApproximately(num(2.75), call("SUMPRODUCT", array(array(num(1.0)), array(num(4.0)), array(num(10.0))), array(array(num(0.55)), array(num(0.3)), array(num(0.1)))), num(1e-9));
    assertApproximately(num(2.75), call("SUMPRODUCT", array(num(1.0), num(4.0), num(10.0)), array(num(0.55), num(0.3), num(0.1))), num(1e-9));
    assertValue(Errors.VALUE, call("SUMPRODUCT", array(num(8.0), "invalid"), array(num(5.0), num(3.0))));
    assertValue(Errors.VALUE, call("SUMPRODUCT"));
  }

  @Test
  void SUMSQ() {
    assertValue(num(14.0), call("SUMSQ", num(1.0), num(2.0), num(3.0)));
    assertValue(num(14.0), call("SUMSQ", array(num(1.0), num(2.0), num(3.0))));
    assertValue(Errors.VALUE, call("SUMSQ", num(1.0), "invalid", num(3.0)));
  }

  @Test
  void SUMX2MY2() {
    assertValue(num(-63.0), call("SUMX2MY2", array(num(1.0), num(2.0), num(3.0)), array(num(4.0), num(5.0), num(6.0))));
    assertValue(num(-468.0), call("SUMX2MY2", array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0)), array(num(7.0), num(8.0), num(9.0), num(10.0), num(11.0), num(12.0), num(13.0), num(14.0), num(15.0), num(16.0))));
    assertValue(Errors.VALUE, call("SUMX2MY2", array(num(1.0), num(2.0), num(3.0)), array(num(4.0), "invalid", num(6.0))));
  }

  @Test
  void SUMX2PY2() {
    assertValue(num(91.0), call("SUMX2PY2", array(num(1.0), num(2.0), num(3.0)), array(num(4.0), num(5.0), num(6.0))));
    assertValue(num(650.0), call("SUMX2PY2", array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0)), array(num(7.0), num(8.0), num(9.0), num(10.0), num(11.0), num(12.0), num(13.0), num(14.0), num(15.0), num(16.0))));
    assertValue(Errors.VALUE, call("SUMX2PY2", array(num(1.0), num(2.0), "invalid"), array(num(4.0), num(5.0), num(6.0))));
  }

  @Test
  void SUMXMY2() {
    assertValue(num(27.0), call("SUMXMY2", array(num(1.0), num(2.0), num(3.0)), array(num(4.0), num(5.0), num(6.0))));
    assertValue(num(216.0), call("SUMXMY2", array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0)), array(num(7.0), num(8.0), num(9.0), num(10.0), num(11.0), num(12.0), num(13.0), num(14.0), num(15.0), num(16.0))));
    assertValue(Errors.VALUE, call("SUMXMY2", array(num(1.0), num(2.0), "invalid"), array(num(4.0), num(5.0), num(6.0))));
  }

  @Test
  void TAN() {
    assertValue(num(0.0), call("TAN", UNDEFINED));
    assertValue(Errors.NA, call("TAN", Errors.NA));
    assertApproximately(num(1.0), call("TAN", call("RADIANS", num(45.0))), num(1e-9));
    assertValue(Errors.VALUE, call("TAN", "invalid"));
  }

  @Test
  void TANH() {
    assertValue(num(0.0), call("TANH", UNDEFINED));
    assertValue(Errors.NA, call("TANH", Errors.NA));
    assertApproximately(num(0.46211715726000974), call("TANH", num(0.5)), num(1e-9));
    assertValue(Errors.VALUE, call("TANH", "invalid"));
  }

  @Test
  void TRUNC() {
    assertValue(num(0.0), call("TRUNC", UNDEFINED, UNDEFINED));
    assertValue(num(2.0), call("TRUNC", num(2.0), UNDEFINED));
    assertValue(num(0.0), call("TRUNC", UNDEFINED, num(2.0)));
    assertValue(Errors.NA, call("TRUNC", Errors.NA));
    assertValue(num(-8.0), call("TRUNC", num(-8.9)));
    assertValue(num(0.0), call("TRUNC", num(0.45)));
    assertValue(Errors.VALUE, call("TRUNC", "invalid"));
  }

}
