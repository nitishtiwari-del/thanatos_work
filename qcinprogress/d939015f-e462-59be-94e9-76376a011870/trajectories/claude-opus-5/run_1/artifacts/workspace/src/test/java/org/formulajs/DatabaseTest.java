package org.formulajs;

import static org.formulajs.Values.UNDEFINED;
import static org.formulajs.Values.array;
import static org.formulajs.Values.assertApproximately;
import static org.formulajs.Values.assertValue;
import static org.formulajs.Values.call;
import static org.formulajs.Values.num;

import static org.junit.jupiter.api.Assertions.assertThrows;

import org.formulajs.js.JSArray;
import org.formulajs.js.JSException;
import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The database functions, with the orchard of the upstream tests. */
class DatabaseTest {
  private static JSArray orchard() {
    return array(
        array("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"),
        array("Height", num(18), num(12), num(13), num(14), num(9), num(8)),
        array("Age", num(20), num(12), num(14), num(15), num(8), num(9)),
        array("Yield", num(14), num(10), num(9), num(10), num(8), num(6)),
        array("Profit", num(105), num(96), num(105), num(75), num(76.8), num(45)));
  }

  private static JSArray tallAndOld() {
    return array(array("Height", ">10"), array("Age", ">14"));
  }

  @Test
  void dAverage() {
    assertValue(num(12), call("DAVERAGE", orchard(), "Yield", tallAndOld()));
    assertValue(num(10.75), call("DAVERAGE", orchard(), "Yield",
        array(array("Height", ">10", ">9"), array("Age", ">14"))));
    assertValue(Errors.VALUE, call("DAVERAGE", orchard(), UNDEFINED, tallAndOld()));
    // A field that is not in the database reads an undefined row.
    assertThrows(JSException.class, () -> call("DAVERAGE", orchard(), "Nope", tallAndOld()));
  }

  @Test
  void dCountAndDCounta() {
    assertValue(num(2), call("DCOUNT", orchard(), "Yield", tallAndOld()));
    assertValue(num(2), call("DCOUNTA", orchard(), "Yield", tallAndOld()));
    assertValue(num(2), call("DCOUNT", orchard(), num(3), tallAndOld()));
  }

  @Test
  void dGetAnswersTheOnlyMatchingRecord() {
    assertValue(Errors.NUM, call("DGET", orchard(), "Yield", tallAndOld()));
    assertValue(Errors.NUM, call("DGET", orchard(), "Yield", array(array("Height", ">1"))));
    assertValue(Errors.VALUE, call("DGET", orchard(), "Yield", array(array("Height", ">100"))));
  }

  @Test
  void dMaxAndDMin() {
    assertValue(num(14), call("DMAX", orchard(), "Yield", array(array("Tree", "Apple"))));
    assertValue(num(6), call("DMIN", orchard(), "Yield", array(array("Tree", "Apple"))));
    assertValue(num(105), call("DMAX", orchard(), "Profit", array(array("Tree", "=Apple"))));
  }

  @Test
  void dProductAndDSum() {
    assertValue(num(12600),
        call("DPRODUCT", orchard(), "Yield", array(array("Tree", "Apple"), array("Height", ">10"))));
    assertValue(num(57), call("DSUM", orchard(), "Yield", array(array("Tree", "Apple"))));
  }

  @Test
  void dDeviationsAndVariances() {
    assertApproximately(num(2.6645825188948455),
        call("DSTDEV", orchard(), "Yield", array(array("Tree", "Apple"))), num(1e-9));
    assertApproximately(num(2.4324199198877374),
        call("DSTDEVP", orchard(), "Yield", array(array("Tree", "Apple"))), num(1e-9));
    assertApproximately(num(7.1), call("DVAR", orchard(), "Yield", array(array("Tree", "Apple"))), num(1e-9));
    assertApproximately(num(5.916666666666667),
        call("DVARP", orchard(), "Yield", array(array("Tree", "Apple"))), num(1e-9));
  }
}
