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

/** The tests ported from text.js. */
final class TextTest {

  @Test
  void text_CHAR() {
    JsHelper.assertDeep("A", Text.CHAR(new Object[] {65.0}));
    JsHelper.assertDeep("\u00ff", Text.CHAR(new Object[] {255.0}));
    JsHelper.assertDeep("\u03e8", Text.CHAR(new Object[] {1000.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.CHAR(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.CHAR(new Object[] {Errors.NA}));
    JsHelper.assertDeep(Errors.VALUE, Text.CHAR(new Object[] {"invalid"}));
  }

  @Test
  void text_CLEAN() {
    JsHelper.assertDeep("", Text.CLEAN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.CLEAN(new Object[] {Errors.NA}));
    JsHelper.assertDeep("Monthly Report", Text.CLEAN(new Object[] {"Monthly Report"}));
  }

  @Test
  void text_CODE() {
    JsHelper.assertDeep(Errors.VALUE, Text.CODE(new Object[0]));
    JsHelper.assertDeep(Errors.VALUE, Text.CODE(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.CODE(new Object[] {Errors.NA}));
    JsHelper.assertDeep(65.0, Text.CODE(new Object[] {"A"}));
    JsHelper.assertDeep(1000.0, Text.CODE(new Object[] {"\u03e8"}));
  }

  @Test
  void text_CONCATENATE() {
    JsHelper.assertDeep("ab", Text.CONCATENATE(new Object[] {"a", Undefined.VALUE, "b"}));
    JsHelper.assertDeep(Errors.NA, Text.CONCATENATE(new Object[] {"a", Errors.NA, "b"}));
    JsHelper.assertDeep("hello world", Text.CONCATENATE(new Object[] {"hello", " ", "world"}));
    JsHelper.assertDeep("hello my world", Text.CONCATENATE(new Object[] {JsArray.of("hello", " my ", "world")}));
    JsHelper.assertDeep("1one", Text.CONCATENATE(new Object[] {1.0, "one"}));
    JsHelper.assertDeep("TRUEyes", Text.CONCATENATE(new Object[] {Boolean.TRUE, "yes"}));
    JsHelper.assertDeep("FALSEno", Text.CONCATENATE(new Object[] {Boolean.FALSE, "no"}));
  }

  @Test
  void text_CONCAT() {
    JsHelper.assertDeep("ab", Text.CONCATENATE(new Object[] {"a", Undefined.VALUE, "b"}));
    JsHelper.assertDeep(Errors.NA, Text.CONCATENATE(new Object[] {"a", Errors.NA, "b"}));
    JsHelper.assertDeep("hello world", Text.CONCATENATE(new Object[] {"hello", " ", "world"}));
    JsHelper.assertDeep("hello my world", Text.CONCATENATE(new Object[] {JsArray.of("hello", " my ", "world")}));
    JsHelper.assertDeep("1one", Text.CONCATENATE(new Object[] {1.0, "one"}));
    JsHelper.assertDeep("TRUEyes", Text.CONCATENATE(new Object[] {Boolean.TRUE, "yes"}));
    JsHelper.assertDeep("FALSEno", Text.CONCATENATE(new Object[] {Boolean.FALSE, "no"}));
  }

  @Test
  void text_DOLLAR() {
    JsHelper.assertDeep("$1,234.57", Text.DOLLAR(new Object[] {1234.567}));
    JsHelper.assertDeep("$1,200", Text.DOLLAR(new Object[] {1234.567, -2.0}));
    JsHelper.assertDeep("$(1,200)", Text.DOLLAR(new Object[] {-1234.567, -2.0}));
    JsHelper.assertDeep("$(0.1230)", Text.DOLLAR(new Object[] {-0.123, 4.0}));
    JsHelper.assertDeep("$(99.89)", Text.DOLLAR(new Object[] {-99.888}));
    JsHelper.assertDeep(Errors.VALUE, Text.DOLLAR(new Object[] {"invalid"}));
    JsHelper.assertDeep("$255.00", Text.DOLLAR(new Object[] {255.0}));
    JsHelper.assertDeep("$367.46", Text.DOLLAR(new Object[] {367.456, 2.0}));
  }

  @Test
  void text_EXACT() {
    JsHelper.assertDeep(Boolean.TRUE, Text.EXACT(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Boolean.TRUE, Text.EXACT(new Object[] {Undefined.VALUE, null}));
    JsHelper.assertDeep(Boolean.TRUE, Text.EXACT(new Object[] {Undefined.VALUE, ""}));
    JsHelper.assertDeep(Errors.NA, Text.EXACT(new Object[] {Errors.NA, Errors.NA}));
    JsHelper.assertDeep(Boolean.TRUE, Text.EXACT(new Object[] {"yes", "yes"}));
    JsHelper.assertDeep(Boolean.FALSE, Text.EXACT(new Object[] {"yes", "no"}));
    JsHelper.assertDeep(Errors.NA, Text.EXACT(new Object[] {"yes", "yes", "yes"}));
    JsHelper.assertDeep(Errors.NA, Text.EXACT(new Object[0]));
    JsHelper.assertDeep(Boolean.TRUE, Text.EXACT(new Object[] {"true", Boolean.TRUE}));
    JsHelper.assertDeep(Boolean.TRUE, Text.EXACT(new Object[] {"12", 12.0}));
    JsHelper.assertDeep(Boolean.FALSE, Text.EXACT(new Object[] {"Word", "0"}));
  }

  @Test
  void text_FIND() {
    Object data = "Miriam\u00a0McGovern";
    JsHelper.assertDeep(1.0, Text.FIND(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(1.0, Text.FIND(new Object[] {"M", data}));
    JsHelper.assertDeep(6.0, Text.FIND(new Object[] {"m", data}));
    JsHelper.assertDeep(8.0, Text.FIND(new Object[] {"M", data, 3.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.FIND(new Object[] {"M", Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.FIND(new Object[] {"M"}));
    JsHelper.assertDeep(Errors.NA, Text.FIND(new Object[0]));
    JsHelper.assertDeep(3.0, Text.FIND(new Object[] {Boolean.TRUE, "12true"}));
    JsHelper.assertDeep(2.0, Text.FIND(new Object[] {12.0, "312"}));
    JsHelper.assertDeep(2.0, Text.FIND(new Object[] {12.0, 312.0}));
  }

  @Test
  void text_FIXED() {
    JsHelper.assertDeep("1,234.6", Text.FIXED(new Object[] {1234.567, 1.0}));
    JsHelper.assertDeep("1,230", Text.FIXED(new Object[] {1234.567, -1.0}));
    JsHelper.assertDeep("-1230", Text.FIXED(new Object[] {-1234.567, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep("44.33", Text.FIXED(new Object[] {44.332}));
    JsHelper.assertDeep(Errors.VALUE, Text.FIXED(new Object[] {"invalid"}));
    JsHelper.assertDeep("1,234,567.890", Text.FIXED(new Object[] {1234567.89, 3.0}));
    JsHelper.assertDeep("123456.79", Text.FIXED(new Object[] {123456.789, Undefined.VALUE, Boolean.TRUE}));
    JsHelper.assertDeep("12,300", Text.FIXED(new Object[] {12345.6789, -2.0}));
    JsHelper.assertDeep("12135000", Text.FIXED(new Object[] {12134567.89, -3.0, 1.0}));
    JsHelper.assertDeep("1,234.56789", Text.FIXED(new Object[] {1234.56789, 5.0}));
    JsHelper.assertDeep("1,234.56790", Text.FIXED(new Object[] {1234.567899, 5.0}));
    JsHelper.assertDeep("1,234.50000", Text.FIXED(new Object[] {1234.5, 5.0}));
    JsHelper.assertDeep("123,456.9000", Text.FIXED(new Object[] {123456.9, 4.0}));
  }

  @Test
  void text_LEFT() {
    JsHelper.assertDeep(Errors.NA, Text.LEFT(new Object[] {Errors.NA, 2.0}));
    JsHelper.assertDeep(Errors.NA, Text.LEFT(new Object[] {"text", Errors.NA}));
    JsHelper.assertDeep("", Text.LEFT(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep("", Text.LEFT(new Object[] {Undefined.VALUE, 3.0}));
    JsHelper.assertDeep("Sale", Text.LEFT(new Object[] {"Sale Price", 4.0}));
    JsHelper.assertDeep("S", Text.LEFT(new Object[] {"Sweeden"}));
    JsHelper.assertDeep("4", Text.LEFT(new Object[] {42.0}));
    JsHelper.assertDeep("t", Text.LEFT(new Object[] {Boolean.TRUE}));
  }

  @Test
  void text_LEN() {
    JsHelper.assertDeep(0.0, Text.LEN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.LEN(new Object[] {Errors.NA}));
    JsHelper.assertDeep(4.0, Text.LEN(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(4.0, Text.LEN(new Object[] {"four"}));
    JsHelper.assertDeep(Errors.VALUE, Text.LEN(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0, 5.0)}));
    JsHelper.assertDeep(Errors.ERROR, Text.LEN(new Object[0]));
    JsHelper.assertDeep(0.0, Text.LEN(new Object[] {null}));
    JsHelper.assertDeep(Errors.VALUE, Text.LEN(new Object[] {new JsArray()}));
    JsHelper.assertDeep(3.0, Text.LEN(new Object[] {123.0}));
  }

  @Test
  void text_LOWER() {
    JsHelper.assertDeep("", Text.LOWER(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.LOWER(new Object[] {Errors.NA}));
    JsHelper.assertDeep("abcd", Text.LOWER(new Object[] {"abcd"}));
    JsHelper.assertDeep("abcd", Text.LOWER(new Object[] {"ABcd"}));
    JsHelper.assertDeep("abcd", Text.LOWER(new Object[] {"ABCD"}));
    JsHelper.assertDeep("", Text.LOWER(new Object[] {""}));
    JsHelper.assertDeep("true", Text.LOWER(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep("1", Text.LOWER(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.LOWER(new Object[0]));
  }

  @Test
  void text_MID_args_text_start_num_num_chars__should_extract_numbers_of_characters_num_chars_from_text_starting_from_start_num_1_based_index__examples_from_Microsoft_docs() {
    Object data = "Fluid Flow";
    JsHelper.assertDeep("Fluid", Text.MID(new Object[] {data, 1.0, 5.0}));
    JsHelper.assertDeep("Flow", Text.MID(new Object[] {data, 7.0, 20.0}));
    JsHelper.assertDeep("", Text.MID(new Object[] {data, 20.0, 5.0}));
  }

  @Test
  void text_MID_args_text_start_num_num_chars__should_extract_numbers_of_characters_num_chars_from_text_starting_from_start_num_1_based_index__when_start_num_num_chars_less_than_or_equal_text_length_simple_substring() {
  }

  @Test
  void text_MID_args_text_start_num_num_chars__should_extract_numbers_of_characters_num_chars_from_text_starting_from_start_num_1_based_index__when_start_num_num_chars_greater_than_text_length_substring_until_end() {
  }

  @Test
  void text_MID_args_text_start_num_num_chars__should_extract_numbers_of_characters_num_chars_from_text_starting_from_start_num_1_based_index__when_start_num_greater_than_text_length_returns_empty_text() {
  }

  @Test
  void text_MID_args_text_start_num_num_chars__should_extract_numbers_of_characters_num_chars_from_text_starting_from_start_num_1_based_index__when_non_defined_text_provided_return_empty_text() {
    JsHelper.assertDeep("", Text.MID(new Object[] {Undefined.VALUE, 20.0, 3.0}));
    JsHelper.assertDeep("", Text.MID(new Object[] {null, 52.0, 8.0}));
  }

  @Test
  void text_MID_args_text_start_num_num_chars__should_extract_numbers_of_characters_num_chars_from_text_starting_from_start_num_1_based_index__when_text_defined_and_not_string_typed_treated_as_string() {
    JsHelper.assertDeep("-16", Text.MID(new Object[] {-162.0, 1.0, 3.0}));
    JsHelper.assertDeep("2.1789", Text.MID(new Object[] {162.178925, 3.0, 6.0}));
    JsHelper.assertDeep("ue", Text.MID(new Object[] {Boolean.TRUE, 3.0, 2.0}));
    JsHelper.assertDeep("alse", Text.MID(new Object[] {Boolean.FALSE, 2.0, 6.0}));
  }

  @Test
  void text_MID_args_text_start_num_num_chars__should_throw_error_VALUE__when_start_num_or_num_chars_are_not_strictly_positive_1_() {
    JsHelper.assertDeep(Errors.VALUE, Text.MID(new Object[] {"", -3.0, 3.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.MID(new Object[] {"", 3.0, -3.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.MID(new Object[] {"", -3.0, -3.0}));
  }

  @Test
  void text_NUMBERVALUE_should_parse_text_value() {
    JsHelper.assertDeep(2500.27, Text.NUMBERVALUE(new Object[] {"2.500,27", ",", "."}));
    JsHelper.assertDeep(250.0, Text.NUMBERVALUE(new Object[] {"250", ",", "."}));
    JsHelper.assertDeep(0.0, Text.NUMBERVALUE(new Object[] {"", ",", "."}));
  }

  @Test
  void text_NUMBERVALUE_should_work_with_empty_inputs() {
    JsHelper.assertDeep(0.0, Text.NUMBERVALUE(new Object[] {null, ",", "."}));
    JsHelper.assertDeep(0.0, Text.NUMBERVALUE(new Object[] {Undefined.VALUE, ",", "."}));
  }

  @Test
  void text_NUMBERVALUE_should_work_with_number_input() {
    JsHelper.assertDeep(3.0, Text.NUMBERVALUE(new Object[] {3.0}));
  }

  @Test
  void text_NUMBERVALUE_should_throw_an_error_in_case_of_text_input_different_from_string() {
    JsHelper.assertDeep(Errors.NA, Text.NUMBERVALUE(new Object[] {Boolean.TRUE}));
  }

  @Test
  void text_PROPER() {
    JsHelper.assertDeep("", Text.PROPER(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep("", Text.PROPER(new Object[] {null}));
    JsHelper.assertDeep(Errors.NA, Text.PROPER(new Object[] {Errors.NA}));
    JsHelper.assertDeep("A Title Case", Text.PROPER(new Object[] {"a title case"}));
    JsHelper.assertDeep("True", Text.PROPER(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep("False", Text.PROPER(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep("90", Text.PROPER(new Object[] {90.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.PROPER(new Object[] {Double.NaN}));
    JsHelper.assertDeep("", Text.PROPER(new Object[0]));
  }

  @Test
  void text_REPLACE() {
    JsHelper.assertDeep("abcde*k", Text.REPLACE(new Object[] {"abcdefghijk", 6.0, 5.0, "*"}));
    JsHelper.assertDeep("2010", Text.REPLACE(new Object[] {"2009", 3.0, 2.0, "10"}));
    JsHelper.assertDeep("@456", Text.REPLACE(new Object[] {"123456", 1.0, 3.0, "@"}));
    JsHelper.assertDeep(Errors.VALUE, Text.REPLACE(new Object[0]));
  }

  @Test
  void text_REPT() {
    JsHelper.assertDeep("", Text.REPT(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep("", Text.REPT(new Object[] {"text", Undefined.VALUE}));
    JsHelper.assertDeep("", Text.REPT(new Object[] {Undefined.VALUE, 3.0}));
    JsHelper.assertDeep(Errors.NA, Text.REPT(new Object[] {Errors.NA, 3.0}));
    JsHelper.assertDeep("multiple multiple multiple ", Text.REPT(new Object[] {"multiple ", 3.0}));
    JsHelper.assertDeep("", Text.REPT(new Object[] {"m"}));
    JsHelper.assertDeep("", Text.REPT(new Object[0]));
    JsHelper.assertDeep("truetrue", Text.REPT(new Object[] {Boolean.TRUE, 2.0}));
    JsHelper.assertDeep("1212", Text.REPT(new Object[] {12.0, 2.0}));
  }

  @Test
  void text_RIGHT() {
    JsHelper.assertDeep(Errors.NA, Text.RIGHT(new Object[] {Errors.NA, 2.0}));
    JsHelper.assertDeep(Errors.NA, Text.RIGHT(new Object[] {"text", Errors.NA}));
    JsHelper.assertDeep("", Text.RIGHT(new Object[] {Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep("", Text.RIGHT(new Object[] {Undefined.VALUE, 3.0}));
    JsHelper.assertDeep("Price", Text.RIGHT(new Object[] {"Sale Price", 5.0}));
    JsHelper.assertDeep("r", Text.RIGHT(new Object[] {"Stock Number"}));
    JsHelper.assertDeep(Errors.VALUE, Text.RIGHT(new Object[] {"something", "invalid"}));
    JsHelper.assertDeep("", Text.RIGHT(new Object[0]));
    JsHelper.assertDeep("2", Text.RIGHT(new Object[] {42.0}));
    JsHelper.assertDeep("e", Text.RIGHT(new Object[] {Boolean.TRUE}));
  }

  @Test
  void text_SEARCH() {
    JsHelper.assertDeep(7.0, Text.SEARCH(new Object[] {"e", "Statements", 6.0}));
    JsHelper.assertDeep(8.0, Text.SEARCH(new Object[] {"margin", "Profit Margin"}));
    JsHelper.assertDeep(Errors.VALUE, Text.SEARCH(new Object[] {Boolean.TRUE, "bool"}));
    JsHelper.assertDeep(Errors.VALUE, Text.SEARCH(new Object[] {"foo", "bar"}));
    JsHelper.assertDeep(1.0, Text.SEARCH(new Object[] {"ba", "bar"}));
  }

  @Test
  void text_SUBSTITUTE_should_substitute_all_occurrences_of_a_string_for_another_string() {
    JsHelper.assertDeep("James Alateras", Text.SUBSTITUTE(new Object[] {"Jim Alateras", "Jim", "James"}));
    JsHelper.assertDeep("James Alateras", Text.SUBSTITUTE(new Object[] {"Jim Alateras", "im", "ames"}));
    JsHelper.assertDeep("Jim Alateras", Text.SUBSTITUTE(new Object[] {"Jim Alateras", "", "ames"}));
    JsHelper.assertDeep("Jim Alateras", Text.SUBSTITUTE(new Object[] {"Jim Alateras", Undefined.VALUE, "ames"}));
    JsHelper.assertDeep("Jim Alateras Sr.", Text.SUBSTITUTE(new Object[] {"Jim, Alateras, Sr.", ",", ""}));
    JsHelper.assertDeep("", Text.SUBSTITUTE(new Object[] {"", "im", "ames"}));
  }

  @Test
  void text_SUBSTITUTE_should_substitute_regex_meta_characters_without_interpretation() {
    JsHelper.assertDeep("James Alateras", Text.SUBSTITUTE(new Object[] {"J. Alateras", ".", "ames"}));
  }

  @Test
  void text_SUBSTITUTE_should_return_an_N_A_error_if_not_enough_inputs() {
    JsHelper.assertDeep(Errors.NA, Text.SUBSTITUTE(new Object[] {"Jim Alateras"}));
    JsHelper.assertDeep(Errors.NA, Text.SUBSTITUTE(new Object[0]));
  }

  @Test
  void text_SUBSTITUTE_should_substitute_the_nth_occurrence_of_a_string_for_another_string() {
    JsHelper.assertDeep("a-a-a", Text.SUBSTITUTE(new Object[] {"a-a-a", ":", "", 1.0}));
    JsHelper.assertDeep("a-a:a", Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", "2"}));
    JsHelper.assertDeep("a-a:a", Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", "2.5"}));
    JsHelper.assertDeep("a-a-a", Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", "3"}));
    JsHelper.assertDeep("a-a:a", Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", 2.0}));
    JsHelper.assertDeep("a-a:a", Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", 2.5}));
    JsHelper.assertDeep("a-a-a", Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", 3.0}));
  }

  @Test
  void text_SUBSTITUTE_should_return_a_VALUE_error_if_occurrence_is_not_a_number_greater_than_or_equal_to_1() {
    JsHelper.assertDeep(Errors.VALUE, Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", ""}));
    JsHelper.assertDeep(Errors.VALUE, Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", "x"}));
    JsHelper.assertDeep(Errors.VALUE, Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", "-1"}));
    JsHelper.assertDeep(Errors.VALUE, Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", "-0.5"}));
    JsHelper.assertDeep(Errors.VALUE, Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", -1.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", 0.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.SUBSTITUTE(new Object[] {"a-a-a", "-", ":", 0.5}));
  }

  @Test
  void text_T() {
    JsHelper.assertDeep("", Text.T(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.T(new Object[] {Errors.NA}));
    JsHelper.assertDeep("Rainfall", Text.T(new Object[] {"Rainfall"}));
    JsHelper.assertDeep("", Text.T(new Object[] {19.0}));
    JsHelper.assertDeep("", Text.T(new Object[] {Boolean.TRUE}));
  }

  @Test
  void text_TEXT_should_use_fixed_number_of_decimals_and_include_commas_if_specified() {
    JsHelper.assertDeep("1234.6", Text.TEXT(new Object[] {1234.59, "###0.0"}));
    JsHelper.assertDeep("1235", Text.TEXT(new Object[] {1234.59, "0"}));
    JsHelper.assertDeep("1234.5", Text.TEXT(new Object[] {1234.52, "###0.0"}));
    JsHelper.assertDeep("1234.56", Text.TEXT(new Object[] {1234.56, "###0.00"}));
    JsHelper.assertDeep("1234.0000", Text.TEXT(new Object[] {1234.0, "###0.0000"}));
    JsHelper.assertDeep("123,456.9000", Text.TEXT(new Object[] {123456.9, "#,##0.0000"}));
    JsHelper.assertDeep(Errors.NA, Text.TEXT(new Object[0]));
  }

  @Test
  void text_TEXT_should_format_numbers_with_sign() {
    JsHelper.assertDeep("$1,234,567.89", Text.TEXT(new Object[] {1234567.89, "$#,##0.00"}));
    JsHelper.assertDeep("$1,234.59", Text.TEXT(new Object[] {1234.59, "$#,##0.00"}));
    JsHelper.assertDeep("-$1,234,567.89", Text.TEXT(new Object[] {-1234567.89, "$#,##0.00"}));
    JsHelper.assertDeep("-$1,234.59", Text.TEXT(new Object[] {-1234.59, "$#,##0.00"}));
    JsHelper.assertDeep("$0.00", Text.TEXT(new Object[] {0.0, "$#,##0.00"}));
  }

  @Test
  void text_TEXT_should_format_percentages() {
    JsHelper.assertDeep("89.00%", Text.TEXT(new Object[] {0.89, "0.00%"}));
    JsHelper.assertDeep("12.34%", Text.TEXT(new Object[] {0.1234, "0.00%"}));
    JsHelper.assertDeep("100.00%", Text.TEXT(new Object[] {1.0, "0.00%"}));
  }

  @Test
  void text_TEXT_should_handle_errors() {
    JsHelper.assertDeep(Errors.NA, Text.TEXT(new Object[] {Errors.VALUE, "0.00%"}));
    JsHelper.assertDeep(Errors.NA, Text.TEXT(new Object[] {0.89, Errors.NA}));
    JsHelper.assertDeep(Errors.NA, Text.TEXT(new Object[] {Errors.VALUE, Errors.NA}));
    JsHelper.assertDeep("", Text.TEXT(new Object[] {123.0, Undefined.VALUE}));
    JsHelper.assertDeep("", Text.TEXT(new Object[] {123.0, null}));
    JsHelper.assertDeep("111", Text.TEXT(new Object[] {123.0, 111.0}));
    JsHelper.assertDeep(Errors.VALUE, Text.TEXT(new Object[] {123.0, Boolean.TRUE}));
  }

  @Test
  void text_TEXT_does_not_support_date_formatting_but_should_not_crash_should_return_ISO_formatted_Date() {
    JsHelper.assertDeep("2023-04-11", Text.TEXT(new Object[] {new JsDate(JsDate.create(2023.0, 3.0, 11.0, 12.0, 0.0, 0.0, 0.0)), "DD MMMM, YYYY"}));
  }

  @Test
  void text_TEXTJOIN() {
    JsHelper.assertDeep("The sun will come up tomorrow.", Text.TEXTJOIN(new Object[] {" ", Boolean.TRUE, "The", "", "sun", "will", "come", "up", "tomorrow."}));
    JsHelper.assertDeep("The sun will come up tomorrow.", Text.TEXTJOIN(new Object[] {" ", "TRUE", "The", "", "sun", "will", "come", "up", "tomorrow."}));
    JsHelper.assertDeep("The  sun will come up tomorrow.", Text.TEXTJOIN(new Object[] {" ", Boolean.FALSE, "The", "", "sun", "will", "come", "up", "tomorrow."}));
    JsHelper.assertDeep("The  sun will come up tomorrow.", Text.TEXTJOIN(new Object[] {" ", "FALSE", "The", "", "sun", "will", "come", "up", "tomorrow."}));
    JsHelper.assertDeep("The_sun>will_come>up_tomorrow.", Text.TEXTJOIN(new Object[] {JsArray.of("_", ">"), Boolean.TRUE, "The", "sun", "will", "come", "up", "tomorrow."}));
    JsHelper.assertDeep("The sun will come up tomorrow.", Text.TEXTJOIN(new Object[] {" ", Boolean.TRUE, JsArray.of("The", "sun", "will"), "come", JsArray.of("up", "tomorrow.")}));
    JsHelper.assertDeep("Thetruesuntruewilltruecometrueuptruetomorrow.", Text.TEXTJOIN(new Object[] {Boolean.TRUE, Boolean.TRUE, JsArray.of("The", "sun", "will"), "come", JsArray.of("up", "tomorrow.")}));
    JsHelper.assertDeep("Thesunwillcomeuptomorrow.", Text.TEXTJOIN(new Object[] {Undefined.VALUE, Undefined.VALUE, "The", "sun", "will", "come", "up", "tomorrow."}));
    JsHelper.assertDeep(Errors.NA, Text.TEXTJOIN(new Object[] {" ", Boolean.TRUE}));
  }

  @Test
  void text_TRIM() {
    JsHelper.assertDeep("", Text.TRIM(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.TRIM(new Object[] {Errors.NA}));
    JsHelper.assertDeep("more spaces", Text.TRIM(new Object[] {" more  spaces "}));
    JsHelper.assertDeep("true", Text.TRIM(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep("10", Text.TRIM(new Object[] {10.0}));
    JsHelper.assertDeep("spaces, tabs, and new lines", Text.TRIM(new Object[] {"  spaces,      tabs, and\n      new lines"}));
    JsHelper.assertDeep("spaces, tabs, and new lines", Text.TRIM(new Object[] {"  spaces,\t\t\ttabs, and\nnew lines"}));
  }

  @Test
  void text_UNICHAR() {
    JsHelper.assertDeep(Errors.VALUE, Text.UNICHAR(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.UNICHAR(new Object[] {Errors.NA}));
    JsHelper.assertDeep("A", Text.UNICHAR(new Object[] {65.0}));
    JsHelper.assertDeep("\u00ff", Text.UNICHAR(new Object[] {255.0}));
    JsHelper.assertDeep("\u03e8", Text.UNICHAR(new Object[] {1000.0}));
  }

  @Test
  void text_UNICODE() {
    JsHelper.assertDeep(Errors.VALUE, Text.UNICODE(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.UNICODE(new Object[] {Errors.NA}));
    JsHelper.assertDeep(65.0, Text.UNICODE(new Object[] {"A"}));
    JsHelper.assertDeep(1000.0, Text.UNICODE(new Object[] {"\u03e8"}));
  }

  @Test
  void text_UPPER() {
    JsHelper.assertDeep("", Text.UPPER(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Text.UPPER(new Object[] {Errors.NA}));
    JsHelper.assertDeep("TO UPPER CASE PLEASE", Text.UPPER(new Object[] {"to upper case please"}));
    JsHelper.assertDeep("TRUE", Text.UPPER(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep("1", Text.UPPER(new Object[] {1.0}));
  }

  @Test
  void text_VALUE_should_thrown_an_error_in_case_of_error_input() {
    JsHelper.assertDeep(Errors.NA, Text.VALUE(new Object[] {Errors.NA}));
  }

  @Test
  void text_VALUE_should_return_the_input_in_case_of_number_input() {
    JsHelper.assertDeep(3.0, Text.VALUE(new Object[] {3.0}));
  }

  @Test
  void text_VALUE_should_return_0_in_case_of_null_empty_input() {
    JsHelper.assertDeep(0.0, Text.VALUE(new Object[] {""}));
    JsHelper.assertDeep(0.0, Text.VALUE(new Object[0]));
    JsHelper.assertDeep(0.0, Text.VALUE(new Object[] {null}));
  }

  @Test
  void text_VALUE_should_thrown_an_error_in_case_of_boolean_input() {
    JsHelper.assertDeep(Errors.VALUE, Text.VALUE(new Object[] {Boolean.TRUE}));
  }

  @Test
  void text_VALUE_should_thrown_an_error_in_case_of_malformed_input() {
    JsHelper.assertDeep(Errors.VALUE, Text.VALUE(new Object[] {"SOMETEXT"}));
    JsHelper.assertDeep(Errors.VALUE, Text.VALUE(new Object[] {"2+2"}));
    JsHelper.assertDeep(Errors.VALUE, Text.VALUE(new Object[] {"3%22"}));
    JsHelper.assertDeep(Errors.VALUE, Text.VALUE(new Object[] {"3D22"}));
    JsHelper.assertDeep(Errors.VALUE, Text.VALUE(new Object[] {"SOMETEXT 42"}));
  }

  @Test
  void text_VALUE_should_parse_scientific_notation_string() {
    JsHelper.assertDeep(10000.0, Text.VALUE(new Object[] {"10E3"}));
  }

  @Test
  void text_VALUE_should_parse_percentage_string() {
    JsHelper.assertDeep(0.12, Text.VALUE(new Object[] {"%12"}));
    JsHelper.assertDeep(0.12, Text.VALUE(new Object[] {"12%"}));
  }

  @Test
  void text_VALUE_should_allow_numeric_input() {
    JsHelper.assertDeep(12.0, Text.VALUE(new Object[] {12.0}));
  }

  @Test
  void text_VALUE_should_parse_a_number_as_string() {
    JsHelper.assertDeep(123.45, Text.VALUE(new Object[] {"123.45"}));
    JsHelper.assertDeep(10000.0, Text.VALUE(new Object[] {"10,000"}));
    JsHelper.assertDeep(1210000.0, Text.VALUE(new Object[] {"1,210,000"}));
    JsHelper.assertDeep(11000.0, Text.VALUE(new Object[] {"11 000"}));
    JsHelper.assertDeep(-3.14, Text.VALUE(new Object[] {"-3.14"}));
  }

  @Test
  void text_VALUE_should_parse_dollar_monetary_string() {
    JsHelper.assertDeep(1000.0, Text.VALUE(new Object[] {"$1000"}));
    JsHelper.assertDeep(11000.0, Text.VALUE(new Object[] {"$11,000"}));
  }

  @Test
  void text_VALUE_could_be_less_permissive() {
    JsHelper.assertDeep(1000.0, Text.VALUE(new Object[] {"EUR1000"}));
  }

}