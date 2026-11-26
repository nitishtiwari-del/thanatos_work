package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class LogicalTest {
  @Test
  void AND() {
    assertValue(Errors.VALUE, call("AND", UNDEFINED, UNDEFINED));
    assertValue(Errors.VALUE, call("AND", "", UNDEFINED));
    assertValue(Errors.VALUE, call("AND", "text", UNDEFINED));
    assertValue(Boolean.TRUE, call("AND", UNDEFINED, Boolean.TRUE));
    assertValue(Boolean.TRUE, call("AND", Boolean.TRUE, UNDEFINED));
    assertValue(Boolean.FALSE, call("AND", UNDEFINED, Boolean.FALSE));
    assertValue(Boolean.FALSE, call("AND", Boolean.FALSE, UNDEFINED));
    assertValue(Errors.NA, call("AND", Errors.NA, Boolean.TRUE));
    assertValue(Boolean.TRUE, call("AND", Boolean.TRUE, Boolean.TRUE));
    assertValue(Boolean.FALSE, call("AND", Boolean.TRUE, Boolean.FALSE));
    assertValue(Boolean.FALSE, call("AND", Boolean.FALSE, Boolean.TRUE));
    assertValue(Boolean.TRUE, call("AND", num(42.0), Boolean.TRUE));
    assertValue(Boolean.FALSE, call("AND", num(0.0), Boolean.TRUE));
  }

  @Test
  void FALSE() {
    assertValue(Boolean.FALSE, call("FALSE"));
  }

  @Test
  void IF() {
    assertValue(num(0.0), call("IF", UNDEFINED, UNDEFINED, UNDEFINED));
    assertValue(num(2.0), call("IF", UNDEFINED, num(1.0), num(2.0)));
    assertValue(Errors.NA, call("IF", Errors.NA, UNDEFINED));
    assertValue(Errors.NA, call("IF", Boolean.TRUE, Errors.NA));
    assertValue(num(1.0), call("IF", Boolean.TRUE, num(1.0), num(2.0)));
    assertValue(num(2.0), call("IF", Boolean.FALSE, num(1.0), num(2.0)));
    assertValue(Boolean.TRUE, call("IF", Boolean.TRUE));
    assertValue(Boolean.FALSE, call("IF", Boolean.FALSE));
    assertValue(num(1.0), call("IF", Boolean.TRUE, num(1.0)));
    assertValue(Boolean.FALSE, call("IF", Boolean.FALSE, num(1.0)));
  }

  @Test
  void IFS() {
    assertValue(num(1.0), call("IFS", Boolean.TRUE, num(1.0)));
    assertValue(num(2.0), call("IFS", Boolean.FALSE, num(1.0), Boolean.TRUE, num(2.0)));
    assertValue(Errors.NA, call("IFS", Boolean.FALSE, num(1.0), Boolean.FALSE, num(2.0)));
    assertValue(num(2.0), call("IFS", num(0.0), num(1.0), Boolean.TRUE, num(2.0)));
  }

  @Test
  void IFERROR() {
    assertValue(num(1.0), call("IFERROR", num(1.0), num(2.0)));
    assertValue(num(2.0), call("IFERROR", Errors.VALUE, num(2.0)));
  }

  @Test
  void IFNA() {
    assertValue(num(1.0), call("IFNA", num(1.0), num(2.0)));
    assertValue(num(2.0), call("IFNA", Errors.NA, num(2.0)));
  }

  @Test
  void NOT() {
    assertValue(Boolean.FALSE, call("NOT", Boolean.TRUE));
    assertValue(Boolean.TRUE, call("NOT", Boolean.FALSE));
    assertValue(Errors.VALUE, call("NOT", "text"));
    assertValue(Errors.NA, call("NOT", Errors.NA));
  }

  @Test
  void OR() {
    assertValue(Errors.VALUE, call("OR", UNDEFINED, UNDEFINED));
    assertValue(Errors.VALUE, call("OR", "", UNDEFINED));
    assertValue(Errors.VALUE, call("OR", "text", UNDEFINED));
    assertValue(Boolean.FALSE, call("OR", UNDEFINED, Boolean.FALSE));
    assertValue(Boolean.FALSE, call("OR", Boolean.FALSE, UNDEFINED));
    assertValue(Boolean.TRUE, call("OR", UNDEFINED, Boolean.TRUE));
    assertValue(Boolean.TRUE, call("OR", Boolean.TRUE, UNDEFINED));
    assertValue(Errors.NA, call("OR", Errors.NA, Boolean.FALSE));
    assertValue(Boolean.TRUE, call("OR", Boolean.TRUE));
    assertValue(Boolean.FALSE, call("OR", Boolean.FALSE));
    assertValue(Boolean.TRUE, call("OR", Boolean.TRUE, Boolean.FALSE));
    assertValue(Boolean.TRUE, call("OR", num(1.0)));
    assertValue(Boolean.FALSE, call("OR", num(0.0), Boolean.FALSE));
  }

  @Test
  void TRUE() {
    assertValue(Boolean.TRUE, call("TRUE"));
  }

  @Test
  void XOR() {
    assertValue(Errors.VALUE, call("XOR", UNDEFINED, UNDEFINED));
    assertValue(Errors.VALUE, call("XOR", "", UNDEFINED));
    assertValue(Errors.VALUE, call("XOR", "text", UNDEFINED));
    assertValue(Boolean.FALSE, call("XOR", UNDEFINED, Boolean.FALSE));
    assertValue(Boolean.FALSE, call("XOR", Boolean.FALSE, UNDEFINED));
    assertValue(Boolean.TRUE, call("XOR", UNDEFINED, Boolean.TRUE));
    assertValue(Boolean.TRUE, call("XOR", Boolean.TRUE, UNDEFINED));
    assertValue(Errors.NA, call("XOR", Errors.NA, Boolean.FALSE));
    assertValue(Boolean.TRUE, call("XOR", Boolean.TRUE));
    assertValue(Boolean.FALSE, call("XOR", Boolean.FALSE));
    assertValue(Boolean.FALSE, call("XOR", Boolean.FALSE, Boolean.FALSE));
    assertValue(Boolean.TRUE, call("XOR", Boolean.FALSE, Boolean.TRUE));
    assertValue(Boolean.TRUE, call("XOR", Boolean.TRUE, Boolean.FALSE));
    assertValue(Boolean.FALSE, call("XOR", Boolean.TRUE, Boolean.TRUE));
    assertValue(Boolean.TRUE, call("XOR", num(1.0)));
    assertValue(Boolean.FALSE, call("XOR", num(0.0), Boolean.FALSE));
    assertValue(Boolean.TRUE, call("XOR", num(2.0), Boolean.FALSE));
  }

  @Test
  void SWITCH() {
    assertValue(Errors.VALUE, call("SWITCH"));
    assertValue(Errors.NA, call("SWITCH", num(7.0)));
    assertValue("Default Expression", call("SWITCH", num(7.0), "Default Expression"));
    assertValue("Seven", call("SWITCH", num(7.0), num(9.0), "Nine", num(7.0), "Seven"));
    assertValue("Eight", call("SWITCH", num(8.0), num(9.0), "Nine", num(7.0), "Seven", "Eight"));
    assertValue(Errors.NA, call("SWITCH", num(10.0), num(9.0), "Nine", num(7.0), "Seven", num(8.0), "Eight"));
    assertValue(Errors.NA, call("SWITCH", num(7.0), num(9.0), "Nine"));
  }

}
