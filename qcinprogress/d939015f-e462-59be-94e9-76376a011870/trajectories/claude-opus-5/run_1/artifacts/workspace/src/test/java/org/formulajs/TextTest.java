package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class TextTest {
  @Test
  void CHAR() {
    assertValue("A", call("CHAR", num(65.0)));
    assertValue("ÿ", call("CHAR", num(255.0)));
    assertValue("Ϩ", call("CHAR", num(1000.0)));
    assertValue(Errors.VALUE, call("CHAR", UNDEFINED));
    assertValue(Errors.NA, call("CHAR", Errors.NA));
    assertValue(Errors.VALUE, call("CHAR", "invalid"));
  }

  @Test
  void CLEAN() {
    assertValue("", call("CLEAN", UNDEFINED));
    assertValue(Errors.NA, call("CLEAN", Errors.NA));
    assertValue("Monthly Report", call("CLEAN", "Monthly Report"));
  }

  @Test
  void CODE() {
    assertValue(Errors.VALUE, call("CODE"));
    assertValue(Errors.VALUE, call("CODE", UNDEFINED));
    assertValue(Errors.NA, call("CODE", Errors.NA));
    assertValue(num(65.0), call("CODE", "A"));
    assertValue(num(1000.0), call("CODE", "Ϩ"));
  }

  @Test
  void CONCATENATE() {
    assertValue("ab", call("CONCATENATE", "a", UNDEFINED, "b"));
    assertValue(Errors.NA, call("CONCATENATE", "a", Errors.NA, "b"));
    assertValue("hello world", call("CONCATENATE", "hello", " ", "world"));
    assertValue("hello my world", call("CONCATENATE", array("hello", " my ", "world")));
    assertValue("1one", call("CONCATENATE", num(1.0), "one"));
    assertValue("TRUEyes", call("CONCATENATE", Boolean.TRUE, "yes"));
    assertValue("FALSEno", call("CONCATENATE", Boolean.FALSE, "no"));
  }

  @Test
  void CONCAT() {
    assertValue("ab", call("CONCAT", "a", UNDEFINED, "b"));
    assertValue(Errors.NA, call("CONCAT", "a", Errors.NA, "b"));
    assertValue("hello world", call("CONCAT", "hello", " ", "world"));
    assertValue("hello my world", call("CONCAT", array("hello", " my ", "world")));
    assertValue("1one", call("CONCAT", num(1.0), "one"));
    assertValue("TRUEyes", call("CONCAT", Boolean.TRUE, "yes"));
    assertValue("FALSEno", call("CONCAT", Boolean.FALSE, "no"));
  }

  @Test
  void DOLLAR() {
    assertValue("$1,234.57", call("DOLLAR", num(1234.567)));
    assertValue("$1,200", call("DOLLAR", num(1234.567), num(-2.0)));
    assertValue("$(1,200)", call("DOLLAR", num(-1234.567), num(-2.0)));
    assertValue("$(0.1230)", call("DOLLAR", num(-0.123), num(4.0)));
    assertValue("$(99.89)", call("DOLLAR", num(-99.888)));
    assertValue(Errors.VALUE, call("DOLLAR", "invalid"));
    assertValue("$255.00", call("DOLLAR", num(255.0)));
    assertValue("$367.46", call("DOLLAR", num(367.456), num(2.0)));
  }

  @Test
  void EXACT() {
    assertValue(Boolean.TRUE, call("EXACT", UNDEFINED, UNDEFINED));
    assertValue(Boolean.TRUE, call("EXACT", UNDEFINED, null));
    assertValue(Boolean.TRUE, call("EXACT", UNDEFINED, ""));
    assertValue(Errors.NA, call("EXACT", Errors.NA, Errors.NA));
    assertValue(Boolean.TRUE, call("EXACT", "yes", "yes"));
    assertValue(Boolean.FALSE, call("EXACT", "yes", "no"));
    assertValue(Errors.NA, call("EXACT", "yes", "yes", "yes"));
    assertValue(Errors.NA, call("EXACT"));
    assertValue(Boolean.TRUE, call("EXACT", "true", Boolean.TRUE));
    assertValue(Boolean.TRUE, call("EXACT", "12", num(12.0)));
    assertValue(Boolean.FALSE, call("EXACT", "Word", "0"));
  }

  @Test
  void FIND() {
    assertValue(num(1.0), call("FIND", UNDEFINED, UNDEFINED));
    assertValue(Errors.VALUE, call("FIND", "M", UNDEFINED));
    assertValue(Errors.NA, call("FIND", "M"));
    assertValue(Errors.NA, call("FIND"));
    assertValue(num(3.0), call("FIND", Boolean.TRUE, "12true"));
    assertValue(num(2.0), call("FIND", num(12.0), "312"));
    assertValue(num(2.0), call("FIND", num(12.0), num(312.0)));
  }

  @Test
  void FIXED() {
    assertValue("1,234.6", call("FIXED", num(1234.567), num(1.0)));
    assertValue("1,230", call("FIXED", num(1234.567), num(-1.0)));
    assertValue("-1230", call("FIXED", num(-1234.567), num(-1.0), Boolean.TRUE));
    assertValue("44.33", call("FIXED", num(44.332)));
    assertValue(Errors.VALUE, call("FIXED", "invalid"));
    assertValue("1,234,567.890", call("FIXED", num(1234567.89), num(3.0)));
    assertValue("123456.79", call("FIXED", num(123456.789), UNDEFINED, Boolean.TRUE));
    assertValue("12,300", call("FIXED", num(12345.6789), num(-2.0)));
    assertValue("12135000", call("FIXED", num(12134567.89), num(-3.0), num(1.0)));
    assertValue("1,234.56789", call("FIXED", num(1234.56789), num(5.0)));
    assertValue("1,234.56790", call("FIXED", num(1234.567899), num(5.0)));
    assertValue("1,234.50000", call("FIXED", num(1234.5), num(5.0)));
    assertValue("123,456.9000", call("FIXED", num(123456.9), num(4.0)));
  }

  @Test
  void LEFT() {
    assertValue(Errors.NA, call("LEFT", Errors.NA, num(2.0)));
    assertValue(Errors.NA, call("LEFT", "text", Errors.NA));
    assertValue("", call("LEFT", UNDEFINED, UNDEFINED));
    assertValue("", call("LEFT", UNDEFINED, num(3.0)));
    assertValue("Sale", call("LEFT", "Sale Price", num(4.0)));
    assertValue("S", call("LEFT", "Sweeden"));
    assertValue("4", call("LEFT", num(42.0)));
    assertValue("t", call("LEFT", Boolean.TRUE));
  }

  @Test
  void LEN() {
    assertValue(num(0.0), call("LEN", UNDEFINED));
    assertValue(Errors.NA, call("LEN", Errors.NA));
    assertValue(num(4.0), call("LEN", Boolean.TRUE));
    assertValue(num(4.0), call("LEN", "four"));
    assertValue(Errors.VALUE, call("LEN", array(num(1.0), num(2.0), num(3.0), num(4.0), num(5.0))));
    assertValue(Errors.ERROR, call("LEN"));
    assertValue(num(0.0), call("LEN", (Object) null));
    assertValue(Errors.VALUE, call("LEN", array()));
    assertValue(num(3.0), call("LEN", num(123.0)));
  }

  @Test
  void LOWER() {
    assertValue("", call("LOWER", UNDEFINED));
    assertValue(Errors.NA, call("LOWER", Errors.NA));
    assertValue("abcd", call("LOWER", "abcd"));
    assertValue("abcd", call("LOWER", "ABcd"));
    assertValue("abcd", call("LOWER", "ABCD"));
    assertValue("", call("LOWER", ""));
    assertValue("true", call("LOWER", Boolean.TRUE));
    assertValue("1", call("LOWER", num(1.0)));
    assertValue(Errors.VALUE, call("LOWER"));
  }

  @Test
  void when_non_defined_text_provided_return_empty_text() {
    assertValue("", call("MID", UNDEFINED, num(20.0), num(3.0)));
    assertValue("", call("MID", null, num(52.0), num(8.0)));
  }

  @Test
  void when_text_defined_and_not_string_typed_treated_as_string() {
    assertValue("-16", call("MID", num(-162.0), num(1.0), num(3.0)));
    assertValue("2.1789", call("MID", num(162.178925), num(3.0), num(6.0)));
    assertValue("ue", call("MID", Boolean.TRUE, num(3.0), num(2.0)));
    assertValue("alse", call("MID", Boolean.FALSE, num(2.0), num(6.0)));
  }

  @Test
  void when_start_num_or_num_chars_are_not_strictly_positive_1() {
    assertValue(Errors.VALUE, call("MID", "", num(-3.0), num(3.0)));
    assertValue(Errors.VALUE, call("MID", "", num(3.0), num(-3.0)));
    assertValue(Errors.VALUE, call("MID", "", num(-3.0), num(-3.0)));
  }

  @Test
  void should_parse_text_value() {
    assertValue(num(2500.27), call("NUMBERVALUE", "2.500,27", ",", "."));
    assertValue(num(250.0), call("NUMBERVALUE", "250", ",", "."));
    assertValue(num(0.0), call("NUMBERVALUE", "", ",", "."));
  }

  @Test
  void should_work_with_empty_inputs() {
    assertValue(num(0.0), call("NUMBERVALUE", null, ",", "."));
    assertValue(num(0.0), call("NUMBERVALUE", UNDEFINED, ",", "."));
  }

  @Test
  void should_work_with_number_input() {
    assertValue(num(3.0), call("NUMBERVALUE", num(3.0)));
  }

  @Test
  void should_throw_an_error_in_case_of_text_input_different_from_string() {
    assertValue(Errors.NA, call("NUMBERVALUE", Boolean.TRUE));
  }

  @Test
  void PROPER() {
    assertValue("", call("PROPER", UNDEFINED));
    assertValue("", call("PROPER", (Object) null));
    assertValue(Errors.NA, call("PROPER", Errors.NA));
    assertValue("A Title Case", call("PROPER", "a title case"));
    assertValue("True", call("PROPER", Boolean.TRUE));
    assertValue("False", call("PROPER", Boolean.FALSE));
    assertValue("90", call("PROPER", num(90.0)));
    assertValue(Errors.VALUE, call("PROPER", num(Double.NaN)));
    assertValue("", call("PROPER"));
  }

  @Test
  void REPLACE() {
    assertValue("abcde*k", call("REPLACE", "abcdefghijk", num(6.0), num(5.0), "*"));
    assertValue("2010", call("REPLACE", "2009", num(3.0), num(2.0), "10"));
    assertValue("@456", call("REPLACE", "123456", num(1.0), num(3.0), "@"));
    assertValue(Errors.VALUE, call("REPLACE"));
  }

  @Test
  void REPT() {
    assertValue("", call("REPT", UNDEFINED, UNDEFINED));
    assertValue("", call("REPT", "text", UNDEFINED));
    assertValue("", call("REPT", UNDEFINED, num(3.0)));
    assertValue(Errors.NA, call("REPT", Errors.NA, num(3.0)));
    assertValue("multiple multiple multiple ", call("REPT", "multiple ", num(3.0)));
    assertValue("", call("REPT", "m"));
    assertValue("", call("REPT"));
    assertValue("truetrue", call("REPT", Boolean.TRUE, num(2.0)));
    assertValue("1212", call("REPT", num(12.0), num(2.0)));
  }

  @Test
  void RIGHT() {
    assertValue(Errors.NA, call("RIGHT", Errors.NA, num(2.0)));
    assertValue(Errors.NA, call("RIGHT", "text", Errors.NA));
    assertValue("", call("RIGHT", UNDEFINED, UNDEFINED));
    assertValue("", call("RIGHT", UNDEFINED, num(3.0)));
    assertValue("Price", call("RIGHT", "Sale Price", num(5.0)));
    assertValue("r", call("RIGHT", "Stock Number"));
    assertValue(Errors.VALUE, call("RIGHT", "something", "invalid"));
    assertValue("", call("RIGHT"));
    assertValue("2", call("RIGHT", num(42.0)));
    assertValue("e", call("RIGHT", Boolean.TRUE));
  }

  @Test
  void SEARCH() {
    assertValue(num(7.0), call("SEARCH", "e", "Statements", num(6.0)));
    assertValue(num(8.0), call("SEARCH", "margin", "Profit Margin"));
    assertValue(Errors.VALUE, call("SEARCH", Boolean.TRUE, "bool"));
    assertValue(Errors.VALUE, call("SEARCH", "foo", "bar"));
    assertValue(num(1.0), call("SEARCH", "ba", "bar"));
  }

  @Test
  void should_substitute_all_occurrences_of_a_string_for_another_string() {
    assertValue("James Alateras", call("SUBSTITUTE", "Jim Alateras", "Jim", "James"));
    assertValue("James Alateras", call("SUBSTITUTE", "Jim Alateras", "im", "ames"));
    assertValue("Jim Alateras", call("SUBSTITUTE", "Jim Alateras", "", "ames"));
    assertValue("Jim Alateras", call("SUBSTITUTE", "Jim Alateras", UNDEFINED, "ames"));
    assertValue("Jim Alateras Sr.", call("SUBSTITUTE", "Jim, Alateras, Sr.", ",", ""));
    assertValue("", call("SUBSTITUTE", "", "im", "ames"));
  }

  @Test
  void should_substitute_regex_meta_characters_without_interpretation() {
    assertValue("James Alateras", call("SUBSTITUTE", "J. Alateras", ".", "ames"));
  }

  @Test
  void should_return_an_N_A_error_if_not_enough_inputs() {
    assertValue(Errors.NA, call("SUBSTITUTE", "Jim Alateras"));
    assertValue(Errors.NA, call("SUBSTITUTE"));
  }

  @Test
  void should_substitute_the_nth_occurrence_of_a_string_for_another_string() {
    assertValue("a-a-a", call("SUBSTITUTE", "a-a-a", ":", "", num(1.0)));
    assertValue("a-a:a", call("SUBSTITUTE", "a-a-a", "-", ":", "2"));
    assertValue("a-a:a", call("SUBSTITUTE", "a-a-a", "-", ":", "2.5"));
    assertValue("a-a-a", call("SUBSTITUTE", "a-a-a", "-", ":", "3"));
    assertValue("a-a:a", call("SUBSTITUTE", "a-a-a", "-", ":", num(2.0)));
    assertValue("a-a:a", call("SUBSTITUTE", "a-a-a", "-", ":", num(2.5)));
    assertValue("a-a-a", call("SUBSTITUTE", "a-a-a", "-", ":", num(3.0)));
  }

  @Test
  void should_return_a_VALUE_error_if_occurrence_is_not_a_number_greater_than_or_equal_to_1() {
    assertValue(Errors.VALUE, call("SUBSTITUTE", "a-a-a", "-", ":", ""));
    assertValue(Errors.VALUE, call("SUBSTITUTE", "a-a-a", "-", ":", "x"));
    assertValue(Errors.VALUE, call("SUBSTITUTE", "a-a-a", "-", ":", "-1"));
    assertValue(Errors.VALUE, call("SUBSTITUTE", "a-a-a", "-", ":", "-0.5"));
    assertValue(Errors.VALUE, call("SUBSTITUTE", "a-a-a", "-", ":", num(-1.0)));
    assertValue(Errors.VALUE, call("SUBSTITUTE", "a-a-a", "-", ":", num(0.0)));
    assertValue(Errors.VALUE, call("SUBSTITUTE", "a-a-a", "-", ":", num(0.5)));
  }

  @Test
  void T() {
    assertValue("", call("T", UNDEFINED));
    assertValue(Errors.NA, call("T", Errors.NA));
    assertValue("Rainfall", call("T", "Rainfall"));
    assertValue("", call("T", num(19.0)));
    assertValue("", call("T", Boolean.TRUE));
  }

  @Test
  void should_use_fixed_number_of_decimals_and_include_commas_if_specified() {
    assertValue("1234.6", call("TEXT", num(1234.59), "###0.0"));
    assertValue("1235", call("TEXT", num(1234.59), "0"));
    assertValue("1234.5", call("TEXT", num(1234.52), "###0.0"));
    assertValue("1234.56", call("TEXT", num(1234.56), "###0.00"));
    assertValue("1234.0000", call("TEXT", num(1234.0), "###0.0000"));
    assertValue("123,456.9000", call("TEXT", num(123456.9), "#,##0.0000"));
    assertValue(Errors.NA, call("TEXT"));
  }

  @Test
  void should_format_numbers_with_sign() {
    assertValue("$1,234,567.89", call("TEXT", num(1234567.89), "$#,##0.00"));
    assertValue("$1,234.59", call("TEXT", num(1234.59), "$#,##0.00"));
    assertValue("-$1,234,567.89", call("TEXT", num(-1234567.89), "$#,##0.00"));
    assertValue("-$1,234.59", call("TEXT", num(-1234.59), "$#,##0.00"));
    assertValue("$0.00", call("TEXT", num(0.0), "$#,##0.00"));
  }

  @Test
  void should_format_percentages() {
    assertValue("89.00%", call("TEXT", num(0.89), "0.00%"));
    assertValue("12.34%", call("TEXT", num(0.1234), "0.00%"));
    assertValue("100.00%", call("TEXT", num(1.0), "0.00%"));
  }

  @Test
  void should_handle_errors() {
    assertValue(Errors.NA, call("TEXT", Errors.VALUE, "0.00%"));
    assertValue(Errors.NA, call("TEXT", num(0.89), Errors.NA));
    assertValue(Errors.NA, call("TEXT", Errors.VALUE, Errors.NA));
    assertValue("", call("TEXT", num(123.0), UNDEFINED));
    assertValue("", call("TEXT", num(123.0), null));
    assertValue("111", call("TEXT", num(123.0), num(111.0)));
    assertValue(Errors.VALUE, call("TEXT", num(123.0), Boolean.TRUE));
  }

  @Test
  void should_return_ISO_formatted_Date() {
    assertValue("2023-04-11", call("TEXT", date(num(2023.0), num(3.0), num(11.0), num(12.0)), "DD MMMM, YYYY"));
  }

  @Test
  void TEXTJOIN() {
    assertValue(Errors.NA, call("TEXTJOIN", " ", Boolean.TRUE));
  }

  @Test
  void TRIM() {
    assertValue("", call("TRIM", UNDEFINED));
    assertValue(Errors.NA, call("TRIM", Errors.NA));
    assertValue("more spaces", call("TRIM", " more  spaces "));
    assertValue("true", call("TRIM", Boolean.TRUE));
    assertValue("10", call("TRIM", num(10.0)));
    assertValue("spaces, tabs, and new lines", call("TRIM", "  spaces,\t\t\ttabs, and\nnew lines"));
  }

  @Test
  void UNICHAR() {
    assertValue(Errors.VALUE, call("UNICHAR", UNDEFINED));
    assertValue(Errors.NA, call("UNICHAR", Errors.NA));
    assertValue("A", call("UNICHAR", num(65.0)));
    assertValue("ÿ", call("UNICHAR", num(255.0)));
    assertValue("Ϩ", call("UNICHAR", num(1000.0)));
  }

  @Test
  void UNICODE() {
    assertValue(Errors.VALUE, call("UNICODE", UNDEFINED));
    assertValue(Errors.NA, call("UNICODE", Errors.NA));
    assertValue(num(65.0), call("UNICODE", "A"));
    assertValue(num(1000.0), call("UNICODE", "Ϩ"));
  }

  @Test
  void UPPER() {
    assertValue("", call("UPPER", UNDEFINED));
    assertValue(Errors.NA, call("UPPER", Errors.NA));
    assertValue("TO UPPER CASE PLEASE", call("UPPER", "to upper case please"));
    assertValue("TRUE", call("UPPER", Boolean.TRUE));
    assertValue("1", call("UPPER", num(1.0)));
  }

  @Test
  void should_thrown_an_error_in_case_of_error_input() {
    assertValue(Errors.NA, call("VALUE", Errors.NA));
  }

  @Test
  void should_return_the_input_in_case_of_number_input() {
    assertValue(num(3.0), call("VALUE", num(3.0)));
  }

  @Test
  void should_return_0_in_case_of_null_empty_input() {
    assertValue(num(0.0), call("VALUE", ""));
    assertValue(num(0.0), call("VALUE"));
    assertValue(num(0.0), call("VALUE", (Object) null));
  }

  @Test
  void should_thrown_an_error_in_case_of_boolean_input() {
    assertValue(Errors.VALUE, call("VALUE", Boolean.TRUE));
  }

  @Test
  void should_thrown_an_error_in_case_of_malformed_input() {
    assertValue(Errors.VALUE, call("VALUE", "SOMETEXT"));
    assertValue(Errors.VALUE, call("VALUE", "2+2"));
    assertValue(Errors.VALUE, call("VALUE", "3%22"));
    assertValue(Errors.VALUE, call("VALUE", "3D22"));
    assertValue(Errors.VALUE, call("VALUE", "SOMETEXT 42"));
  }

  @Test
  void should_parse_scientific_notation_string() {
    assertValue(num(10000.0), call("VALUE", "10E3"));
  }

  @Test
  void should_parse_percentage_string() {
    assertValue(num(0.12), call("VALUE", "%12"));
    assertValue(num(0.12), call("VALUE", "12%"));
  }

  @Test
  void should_allow_numeric_input() {
    assertValue(num(12.0), call("VALUE", num(12.0)));
  }

  @Test
  void should_parse_a_number_as_string() {
    assertValue(num(123.45), call("VALUE", "123.45"));
    assertValue(num(10000.0), call("VALUE", "10,000"));
    assertValue(num(1210000.0), call("VALUE", "1,210,000"));
    assertValue(num(11000.0), call("VALUE", "11 000"));
    assertValue(num(-3.14), call("VALUE", "-3.14"));
  }

  @Test
  void should_parse_dollar_monetary_string() {
    assertValue(num(1000.0), call("VALUE", "$1000"));
    assertValue(num(11000.0), call("VALUE", "$11,000"));
  }

  @Test
  void could_be_less_permissive() {
    assertValue(num(1000.0), call("VALUE", "EUR1000"));
  }

}
