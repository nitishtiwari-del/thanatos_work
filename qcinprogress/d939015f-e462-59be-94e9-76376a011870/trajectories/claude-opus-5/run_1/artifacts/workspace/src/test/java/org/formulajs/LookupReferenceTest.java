package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class LookupReferenceTest {
  @Test
  void CHOOSE() {
    assertValue(Errors.NA, call("CHOOSE"));
    assertValue(Errors.NA, call("CHOOSE", num(1.0)));
    assertValue("jima", call("CHOOSE", num(1.0), "jima"));
    assertValue("jimc", call("CHOOSE", num(3.0), "jima", "jimb", "jimc"));
    assertValue(Errors.VALUE, call("CHOOSE", num(2.0), "jima"));
    assertValue(Errors.VALUE, call("CHOOSE", num(255.0), "jima"));
  }

  @Test
  void COLUMN() {
    assertValue(Errors.NA, call("COLUMN"));
    assertValue(Errors.VALUE, call("COLUMN", "hello", num(1.0)));
  }

  @Test
  void COLUMNS() {
    assertValue(Errors.NA, call("COLUMNS"));
    assertValue(Errors.VALUE, call("COLUMNS", num(1.0)));
    assertValue(num(2.0), call("COLUMNS", array(array(num(1.0), num(2.0)))));
    assertValue(num(1.0), call("COLUMNS", array(num(1.0), num(2.0))));
  }

  @Test
  void should_throw_an_error_in_case_of_missing_arguments() {
    assertValue(Errors.NA, call("MATCH"));
    assertValue(Errors.NA, call("MATCH", num(1.0)));
    assertValue(Errors.NA, call("MATCH", null, num(1.0)));
  }

  @Test
  void should_return_the_following_values() {
    assertValue(num(3.0), call("MATCH", num(0.0), array(num(7.0), num(1.0), num(0.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(0.0)));
    assertValue(num(2.0), call("MATCH", num(1.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0))));
    assertValue(num(2.0), call("MATCH", num(1.0), array(array(num(0.0)), array(num(1.0)), array(num(2.0)), array(num(3.0)), array(num(4.0)))));
    assertValue(num(5.0), call("MATCH", num(4.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(1.0)));
    assertValue(num(5.0), call("MATCH", num(4.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(0.0)));
    assertValue(num(5.0), call("MATCH", num(4.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(-1.0)));
    assertValue(num(5.0), call("MATCH", num(5.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(1.0)));
    assertValue(Errors.NA, call("MATCH", num(5.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(0.0)));
    assertValue(num(7.0), call("MATCH", num(5.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(-1.0)));
    assertValue(Errors.NA, call("MATCH", num(4.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(2.0)));
    assertValue(Errors.NA, call("MATCH", num(4.0), array(num(0.0), num(1.0), num(2.0), num(3.0), num(4.0), num(100.0), num(7.0)), num(-2.0)));
    assertValue(num(2.0), call("MATCH", "j*b", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(Errors.NA, call("MATCH", "j?b", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(2.0), call("MATCH", "j??b", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(Errors.NA, call("MATCH", "j???b", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(1.0), call("MATCH", "j???", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(3.0), call("MATCH", "jimc", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(3.0), call("MATCH", "jimc", array("jima", "jimb", "jimd", "bernie"), num(-1.0)));
    assertValue(num(2.0), call("MATCH", "jimc", array("jima", "jimb", "jimd", "bernie"), num(1.0)));
    assertValue(num(1.0), call("MATCH", "ji**", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(3.0), call("MATCH", "*mc", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(4.0), call("MATCH", "*er*", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(1.0), call("MATCH", "jima~.", array("jima.", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(1.0), call("MATCH", "j~$ma", array("j$ma", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(3.0), call("MATCH", "*?c", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(Errors.NA, call("MATCH", "*$c", array("jima", "jimb", "jimc", "bernie"), num(0.0)));
    assertValue(num(3.0), call("MATCH", "selected", array("not_selected", "not_selected", "selected", "not_selected"), num(0.0)));
  }

  @Test
  void should_match_with_string_containing_ignored_regex_symbols() {
    assertValue(num(1.0), call("MATCH", "Under (200)", array(array("Under (200)"), array("200-350")), num(0.0)));
    assertValue(num(1.0), call("MATCH", "Under [200]", array(array("Under [200]"), array("200-350")), num(0.0)));
    assertValue(num(4.0), call("MATCH", "500+", array(array("Under 200"), array("200-349"), array("350-500"), array("500+")), num(0.0)));
    assertValue(num(3.0), call("MATCH", "5*3", array(array("Under 200"), array("200-349"), array("5*3"), array("500+")), num(0.0)));
  }

  @Test
  void should_work_with_mixed_type_elements_in_the_lookup_array() {
    assertValue(num(5.0), call("MATCH", "jimc", array("jima", num(4.0), null, UNDEFINED, "jimc", "bernie"), num(0.0)));
  }

  @Test
  void should_work_with_a_single_value_lookup_array() {
    assertValue(num(1.0), call("MATCH", "test", "test"));
    assertValue(num(1.0), call("MATCH", "test", "test", num(0.0)));
  }

  @Test
  void ROWS() {
    assertValue(Errors.NA, call("ROWS"));
    assertValue(Errors.VALUE, call("ROWS", num(1.0)));
    assertValue(num(1.0), call("ROWS", array(array(num(1.0), num(2.0)))));
    assertValue(num(2.0), call("ROWS", array(num(1.0), num(2.0))));
  }

  @Test
  void TRANSPOSE() {
    assertValue(Errors.NA, call("TRANSPOSE"));
  }

  @Test
  void UNIQUE() {
    assertValue(array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0)), call("UNIQUE", num(1.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0), num(6.0), num(3.0)));
    assertValue(array("jima", "jimb", "jimc"), call("UNIQUE", "jima", "jimb", "jima", "jimc"));
  }

  @Test
  void VLOOKUP() {
    assertValue(Errors.NA, call("VLOOKUP"));
    assertValue(Errors.NA, call("VLOOKUP", num(1.0)));
    assertValue(Errors.NA, call("VLOOKUP", num(1.0), array(array(num(1.0), num(2.0)))));
    assertValue(num(2.0), call("VLOOKUP", num(1.0), array(array(num(1.0), num(2.0))), num(2.0)));
    assertValue(num(2.0), call("VLOOKUP", num(1.0), array(array(num(1.0), num(2.0))), num(2.0), Boolean.FALSE));
    assertValue(num(2.0), call("VLOOKUP", num(1.0), array(array(num(1.0), num(2.0))), num(2.0), Boolean.TRUE));
  }

  @Test
  void HLOOKUP() {
    assertValue(Errors.NA, call("HLOOKUP"));
    assertValue(Errors.NA, call("HLOOKUP", num(1.0)));
    assertValue(Errors.NA, call("HLOOKUP", num(1.0), array(array(num(1.0), num(2.0)))));
    assertValue(num(2.0), call("HLOOKUP", num(1.0), array(array(num(1.0)), array(num(2.0))), num(2.0)));
    assertValue(Errors.REF, call("HLOOKUP", num(1.0), array(array(num(1.0)), array(num(2.0))), num(3.0)));
    assertValue(num(2.0), call("HLOOKUP", num(1.0), array(array(num(1.0)), array(num(2.0))), num(2.0), Boolean.TRUE));
    assertValue(Errors.REF, call("HLOOKUP", num(1.0), array(array(num(1.0)), array(num(2.0))), num(3.0), Boolean.TRUE));
  }

  @Test
  void should_return_the_nearest_value() {
    assertValue(num(0.2), call("LOOKUP", num(0.21), array(array(num(0.1), num(0.2), num(0.3), num(0.2)))));
  }

  @Test
  void should_return_the_value() {
    assertValue("8", call("INDEX", array("1", "2", "3", "5", "8"), num(1.0), num(5.0)));
  }

  @Test
  void should_throw_an_error_in_case_of_error_or_empty_inputs() {
    assertValue(Errors.VALUE, call("INDEX", UNDEFINED, num(2.0), num(4.0)));
    assertValue(Errors.REF, call("INDEX", Errors.REF, num(2.0), num(4.0)));
  }

  @Test
  void should_return_the_correct_value() {
    assertValue("Apple", call("INDEX", array(array("Banana"), array("Apple")), num(2.0)));
  }

}
