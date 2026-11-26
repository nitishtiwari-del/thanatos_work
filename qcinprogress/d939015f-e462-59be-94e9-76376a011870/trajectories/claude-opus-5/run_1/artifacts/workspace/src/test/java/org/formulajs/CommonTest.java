package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Common;
import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class CommonTest {
  @Test
  void arrayValuesToNumbers() {
    assertValue(array(num(1.4)), Common.arrayValuesToNumbers(array("1.4")));
    assertValue(array(num(0.0)), Common.arrayValuesToNumbers(array("not convertible")));
  }

  @Test
  void initial() {
    assertValue(Boolean.TRUE, Common.initial(Boolean.TRUE, num(1.0)));
  }

  @Test
  void isFlat() {
    assertValue(Boolean.TRUE, Common.isFlat(array(num(1.0), num(2.0), num(3.0))));
    assertValue(Boolean.FALSE, Common.isFlat(UNDEFINED));
  }

  @Test
  void rest() {
    assertValue(Boolean.TRUE, Common.rest(Boolean.TRUE, num(2.0)));
  }

  @Test
  void transpose() {
    assertValue(Errors.VALUE, Common.transpose(UNDEFINED));
    assertValue(array(array(num(1.0), num(2.0))), Common.transpose(array(array(num(1.0)), array(num(2.0)))));
  }

  @Test
  void should_throw_error_N_A_when_row_and_or_col_size_not_defined() {
    assertValue(Errors.NA, Common.createMatrix(UNDEFINED, UNDEFINED));
    assertValue(Errors.NA, Common.createMatrix(UNDEFINED, num(3.0)));
    assertValue(Errors.NA, Common.createMatrix(num(5.0), UNDEFINED));
  }

  @Test
  void should_throw_error_VALUE_when_row_and_or_col_size_not_strictly_positive() {
    assertValue(Errors.VALUE, Common.createMatrix(num(-5.0), num(-2.0)));
    assertValue(Errors.VALUE, Common.createMatrix(num(3.0), num(0.0)));
    assertValue(Errors.VALUE, Common.createMatrix(num(-1.0), num(10.0)));
  }

  @Test
  void should_merge_and_flatten_arguments() {
    assertValue(array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0)), Common.flatten(array(num(1.0), num(2.0), array(num(3.0), num(4.0)), array(array(num(5.0), num(6.0))))));
    assertValue(array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0)), Common.flattenMany(array(array(num(1.0))), num(2.0), array(num(3.0), num(4.0)), array(array(num(5.0), num(6.0)))));
    assertValue(array("test"), Common.flatten(array("test")));
    assertValue(array(num(12.0)), Common.flatten(array(array(num(12.0)))));
    assertValue(array((Object) null), Common.flatten(null));
  }

  @Test
  void should_force_array_type_return() {
    assertValue(array("test"), Common.flatten("test"));
    assertValue(array(num(12.0)), Common.flatten(num(12.0)));
  }

  @Test
  void should_return_an_empty_array() {
    assertValue(array(), Common.flattenMany());
  }

  @Test
  void should_force_an_array_in_case_of_single_value() {
    assertValue(array("not array"), Common.flattenShallow("not array"));
  }

  @Test
  void anyError() {
    assertValue(UNDEFINED, Common.anyError());
    assertValue(UNDEFINED, Common.anyError(UNDEFINED, null, num(1.0), "", "text"));
  }

  @Test
  void anyIsError() {
    assertValue(Boolean.FALSE, Common.anyIsError());
    assertValue(Boolean.FALSE, Common.anyIsError(UNDEFINED, null, num(1.0), "", "text"));
    assertValue(Boolean.TRUE, Common.anyIsError(Errors.NA));
    assertValue(Boolean.TRUE, Common.anyIsError(num(1.0), Errors.NA));
    assertValue(Boolean.TRUE, Common.anyIsError(Errors.VALUE, Errors.NA));
  }

  @Test
  void cleanFloat() {
    assertValue(num(3.1), Common.cleanFloat(num(3.0999999999999996)));
  }

  @Test
  void parseBool() {
    assertValue(Boolean.TRUE, Common.parseBool(Boolean.TRUE));
    assertValue(Boolean.FALSE, Common.parseBool(num(0.0)));
    assertValue(Boolean.TRUE, Common.parseBool(num(1.0)));
    assertValue(Boolean.TRUE, Common.parseBool("TRUE"));
    assertValue(Boolean.FALSE, Common.parseBool("FALSE"));
    assertValue(Boolean.TRUE, Common.parseBool(date()));
    assertValue(Boolean.TRUE, Common.parseBool(num(Double.NaN)));
  }

  @Test
  void should_thrown_an_error_in_case_of_malformed_input() {
    assertValue(Errors.VALUE, Common.parseDate("a"));
    assertValue(Errors.VALUE, Common.parseDate("2009 -07-01"));
    assertValue(Errors.VALUE, Common.parseDate("31/12/2009"));
    assertValue(Errors.VALUE, Common.parseDate("2009-31-12"));
  }

  @Test
  void should_thrown_an_error_in_case_of_out_of_range_input() {
    assertValue(Errors.NUM, Common.parseDate(num(-1.0)));
    assertValue(Errors.NUM, Common.parseDate(num(2958466.0)));
  }

  @Test
  void parseDateArray() {
    assertValue(Errors.VALUE, Common.parseDateArray(array("01/jan/2009", "invalid")));
  }

  @Test
  void parseMatrix() {
    assertValue(Errors.VALUE, Common.parseMatrix(UNDEFINED));
  }

  @Test
  void parseNumber() {
    assertValue(num(0.0), Common.parseNumber(UNDEFINED));
    assertValue(num(0.0), Common.parseNumber(null));
    assertValue(Errors.VALUE, Common.parseNumber(""));
    assertValue(num(2.0), Common.parseNumber(num(2.0)));
    assertValue(Errors.NA, Common.parseNumber(Errors.NA));
    assertValue(Errors.VALUE, Common.parseNumber("text"));
  }

  @Test
  void parseNumberArray() {
    assertValue(Errors.VALUE, Common.parseNumberArray(UNDEFINED));
    assertValue(Errors.NA, Common.parseNumberArray(array(num(2.0), "a", num(1.0), Errors.NA)));
    assertValue(Errors.VALUE, Common.parseNumberArray(array(num(2.0), "a", num(1.0))));
  }

  @Test
  void parseString() {
    assertValue("", Common.parseString(UNDEFINED));
    assertValue("", Common.parseString(null));
    assertValue("", Common.parseString(""));
    assertValue("text", Common.parseString("text"));
    assertValue("2", Common.parseString(num(2.0)));
    assertValue(Errors.NA, Common.parseString(Errors.NA));
  }

  @Test
  void anyIsString() {
    assertValue(Boolean.FALSE, Common.anyIsString(UNDEFINED));
    assertValue(Boolean.FALSE, Common.anyIsString(UNDEFINED, null, num(1.0), num(2.5)));
    assertValue(Boolean.TRUE, Common.anyIsString(num(1.0), ""));
    assertValue(Boolean.TRUE, Common.anyIsString(num(1.0), "text"));
  }

  @Test
  void should_filter_out_number_inputs() {
    assertValue(array(num(1.0), num(2.0)), Common.numbers(array(num(1.0), "string", num(2.0))));
    assertValue(array(num(1.0), num(2.0)), Common.numbers(array(num(1.0), Errors.DIV0, num(2.0))));
  }

}
