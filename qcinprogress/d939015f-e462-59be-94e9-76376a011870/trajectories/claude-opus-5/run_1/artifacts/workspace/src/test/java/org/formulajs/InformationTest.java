package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class InformationTest {
  @Test
  void ERROR_TYPE() {
    assertValue(num(1.0), call("ERROR.TYPE", Errors.NIL));
    assertValue(num(2.0), call("ERROR.TYPE", Errors.DIV0));
    assertValue(num(3.0), call("ERROR.TYPE", Errors.VALUE));
    assertValue(num(4.0), call("ERROR.TYPE", Errors.REF));
    assertValue(num(5.0), call("ERROR.TYPE", Errors.NAME));
    assertValue(num(6.0), call("ERROR.TYPE", Errors.NUM));
    assertValue(num(7.0), call("ERROR.TYPE", Errors.NA));
    assertValue(num(8.0), call("ERROR.TYPE", Errors.DATA));
    assertValue(Errors.NA, call("ERROR.TYPE", num(1.0)));
  }

  @Test
  void ISBLANK() {
    assertValue(Boolean.TRUE, call("ISBLANK", (Object) null));
    assertValue(Boolean.FALSE, call("ISBLANK", num(1.0)));
  }

  @Test
  void ISERR() {
    assertValue(Boolean.FALSE, call("ISERR", num(1.0)));
    assertValue(Boolean.FALSE, call("ISERR", Errors.NA));
    assertValue(Boolean.TRUE, call("ISERR", Errors.VALUE));
    assertValue(Boolean.TRUE, call("ISERR", num(Double.NaN)));
  }

  @Test
  void ISERROR() {
    assertValue(Boolean.FALSE, call("ISERROR", num(1.0)));
    assertValue(Boolean.TRUE, call("ISERROR", Errors.NA));
    assertValue(Boolean.TRUE, call("ISERROR", Errors.VALUE));
  }

  @Test
  void ISEVEN() {
    assertValue(Boolean.FALSE, call("ISEVEN", num(-1.0)));
    assertValue(Boolean.TRUE, call("ISEVEN", num(2.5)));
    assertValue(Boolean.FALSE, call("ISEVEN", num(5.0)));
    assertValue(Boolean.TRUE, call("ISEVEN", num(0.0)));
    assertValue(Boolean.TRUE, call("ISEVEN", (Object) null));
  }

  @Test
  void ISLOGICAL() {
    assertValue(Boolean.TRUE, call("ISLOGICAL", Boolean.TRUE));
    assertValue(Boolean.TRUE, call("ISLOGICAL", Boolean.FALSE));
    assertValue(Boolean.FALSE, call("ISLOGICAL", num(1.0)));
    assertValue(Boolean.FALSE, call("ISLOGICAL", "true"));
    assertValue(Boolean.FALSE, call("ISLOGICAL", (Object) null));
  }

  @Test
  void ISNA() {
    assertValue(Boolean.TRUE, call("ISNA", Errors.NA));
    assertValue(Boolean.FALSE, call("ISNA", num(1.0)));
  }

  @Test
  void ISNONTEXT() {
    assertValue(Boolean.TRUE, call("ISNONTEXT", num(1.0)));
    assertValue(Boolean.TRUE, call("ISNONTEXT", Boolean.TRUE));
    assertValue(Boolean.FALSE, call("ISNONTEXT", "a"));
  }

  @Test
  void ISNUMBER() {
    assertValue(Boolean.TRUE, call("ISNUMBER", num(1.0)));
    assertValue(Boolean.FALSE, call("ISNUMBER", "1"));
  }

  @Test
  void ISODD() {
    assertValue(Boolean.TRUE, call("ISODD", num(-1.0)));
    assertValue(Boolean.TRUE, call("ISODD", num(5.0)));
    assertValue(Boolean.FALSE, call("ISODD", num(2.5)));
    assertValue(Boolean.FALSE, call("ISODD", (Object) null));
  }

  @Test
  void ISTEXT() {
    assertValue(Boolean.TRUE, call("ISTEXT", "a"));
    assertValue(Boolean.FALSE, call("ISTEXT", num(1.0)));
    assertValue(Boolean.FALSE, call("ISTEXT", Boolean.TRUE));
    assertValue(Boolean.FALSE, call("ISTEXT"));
  }

  @Test
  void N() {
    assertValue(num(1.0), call("N", num(1.0)));
    assertValue(num(1.0), call("N", Boolean.TRUE));
    assertValue(num(0.0), call("N", Boolean.FALSE));
    assertValue(Errors.NA, call("N", Errors.NA));
    assertValue(num(0.0), call("N", "a"));
  }

  @Test
  void NA() {
    assertValue(Errors.NA, call("NA"));
  }

  @Test
  void TYPE() {
    assertValue(num(1.0), call("TYPE", num(1.0)));
    assertValue(num(2.0), call("TYPE", "a"));
    assertValue(num(4.0), call("TYPE", Boolean.TRUE));
    assertValue(num(16.0), call("TYPE", Errors.NA));
    assertValue(num(64.0), call("TYPE", array(num(1.0))));
  }

}
