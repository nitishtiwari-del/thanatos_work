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

/** The tests ported from utils/common.js. */
final class UtilsCommonTest {

  @Test
  void utils_Common_Arrays_arrayValuesToNumbers() {
    JsHelper.assertDeep(JsArray.of(1.4), Common.arrayValuesToNumbers(JsArray.of("1.4")));
    JsHelper.assertDeep(JsArray.of(0.0), Common.arrayValuesToNumbers(JsArray.of("not convertible")));
  }

  @Test
  void utils_Common_Arrays_initial() {
    JsHelper.assertDeep(Boolean.TRUE, Common.initial(Boolean.TRUE, 1.0));
  }

  @Test
  void utils_Common_Arrays_isFlat() {
    JsHelper.assertDeep(Boolean.FALSE, Common.isFlat(JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0))));
    JsHelper.assertDeep(Boolean.TRUE, Common.isFlat(JsArray.of(1.0, 2.0, 3.0)));
    JsHelper.assertDeep(Boolean.FALSE, Common.isFlat());
  }

  @Test
  void utils_Common_Arrays_rest() {
    JsHelper.assertDeep(Boolean.TRUE, Common.rest(Boolean.TRUE, 2.0));
  }

  @Test
  void utils_Common_Arrays_transpose() {
    JsHelper.assertDeep(Errors.VALUE, Common.transpose());
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0)), Common.transpose(JsArray.of(JsArray.of(1.0), JsArray.of(2.0))));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 5.0, 9.0), JsArray.of(2.0, 6.0, 10.0), JsArray.of(3.0, 7.0, 11.0), JsArray.of(4.0, 8.0, 12.0)), Common.transpose(JsArray.of(JsArray.of(1.0, 2.0, 3.0, 4.0), JsArray.of(5.0, 6.0, 7.0, 8.0), JsArray.of(9.0, 10.0, 11.0, 12.0))));
  }

  @Test
  void utils_Common_Arrays_getMatrixSize_args_array_rowSize_columnSize__should_return_matrix_size_for_regular_matrix() {
    JsHelper.assertDeep(JsArray.of(3.0, 5.0), Common.getMatrixSize(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4", "ITEM_5"), JsArray.of("ITEM_6", "ITEM_7", "ITEM_8", "ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", "ITEM_12", "ITEM_13", "ITEM_14", "ITEM_15"))));
    JsHelper.assertDeep(JsArray.of(6.0, 3.0), Common.getMatrixSize(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9"), JsArray.of("ITEM_10", "ITEM_11", "ITEM_12"), JsArray.of("ITEM_13", "ITEM_14", "ITEM_15"), JsArray.of("ITEM_16", "ITEM_17", "ITEM_18"))));
  }

  @Test
  void utils_Common_Arrays_getMatrixSize_args_array_rowSize_columnSize__for_unregular_matrix_rows_with_different_column_size_should_return_max_size_column() {
    JsHelper.assertDeep(JsArray.of(4.0, 5.0), Common.getMatrixSize(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", "ITEM_12", "ITEM_13", "ITEM_14"))));
    JsHelper.assertDeep(JsArray.of(6.0, 3.0), Common.getMatrixSize(JsArray.of(JsArray.of("ITEM_1"), JsArray.of("ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5"), JsArray.of("ITEM_6", "ITEM_7"), JsArray.of("ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11"))));
  }

  @Test
  void utils_Common_Arrays_createMatrix_args_rowSize_columnSize__should_create_empty_matrix_with_dimension_rowSize_x_columnSize() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE), JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE), JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE)), Common.createMatrix(3.0, 3.0));
    JsHelper.assertDeep(JsArray.of(JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE, Undefined.VALUE, Undefined.VALUE), JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE, Undefined.VALUE, Undefined.VALUE)), Common.createMatrix(2.0, 5.0));
    JsHelper.assertDeep(JsArray.of(JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE), JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE), JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE), JsArray.of(Undefined.VALUE, Undefined.VALUE, Undefined.VALUE)), Common.createMatrix(4.0, 3.0));
  }

  @Test
  void utils_Common_Arrays_createMatrix_args_rowSize_columnSize__should_throw_error_N_A_when_row_and_or_col_size_not_defined() {
    JsHelper.assertDeep(Errors.NA, Common.createMatrix(Undefined.VALUE, Undefined.VALUE));
    JsHelper.assertDeep(Errors.NA, Common.createMatrix(Undefined.VALUE, 3.0));
    JsHelper.assertDeep(Errors.NA, Common.createMatrix(5.0, Undefined.VALUE));
  }

  @Test
  void utils_Common_Arrays_createMatrix_args_rowSize_columnSize__should_throw_error_VALUE_when_row_and_or_col_size_not_strictly_positive() {
    JsHelper.assertDeep(Errors.VALUE, Common.createMatrix(-5.0, -2.0));
    JsHelper.assertDeep(Errors.VALUE, Common.createMatrix(3.0, 0.0));
    JsHelper.assertDeep(Errors.VALUE, Common.createMatrix(-1.0, 10.0));
  }

  @Test
  void utils_Common_Arrays_fillMatrix_should_fill_empty_null_undefined_values_in_a_matrix_with_0s() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, 0.0, 0.0), JsArray.of(0.0, 0.0, 0.0), JsArray.of(0.0, 0.0, 0.0)), Common.fillMatrix(JsArray.of(JsArray.of("", "", ""), JsArray.of("", "", ""), JsArray.of("", "", ""))));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 0.0), JsArray.of(4.0, 0.0, 6.0), JsArray.of(0.0, 8.0, 9.0)), Common.fillMatrix(JsArray.of(JsArray.of(1.0, 2.0, ""), JsArray.of(4.0, "", 6.0), JsArray.of("", 8.0, 9.0))));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 0.0), JsArray.of(4.0, 0.0, 6.0), JsArray.of(8.0, 9.0, 0.0)), Common.fillMatrix(JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(4.0, "", 6.0), JsArray.of(8.0, 9.0))));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 0.0), JsArray.of(4.0, 0.0, 6.0), JsArray.of(0.0, 8.0, 9.0)), Common.fillMatrix(JsArray.of(JsArray.of(1.0, 2.0, null), JsArray.of(4.0, Undefined.VALUE, 6.0), JsArray.of("", 8.0, 9.0))));
  }

  @Test
  void utils_Common_Arrays_flatten_with_direct_arguments_should_merge_and_flatten_arguments() {
    JsHelper.assertDeep(JsArray.of(1.0, 2.0, 3.0, 4.0), Common.flatten(JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0))));
    JsHelper.assertDeep(JsArray.of(1.0, 2.0, 3.0, 4.0, 5.0, 6.0), Common.flatten(JsArray.of(1.0, 2.0, JsArray.of(3.0, 4.0), JsArray.of(JsArray.of(5.0, 6.0)))));
    JsHelper.assertDeep(JsArray.of(1.0, 2.0, 3.0, 4.0, 5.0, 6.0), Common.flatten(JsArray.of(JsArray.of(1.0)), 2.0, JsArray.of(3.0, 4.0), JsArray.of(JsArray.of(5.0, 6.0))));
    JsHelper.assertDeep(JsArray.of("test"), Common.flatten(JsArray.of("test")));
    JsHelper.assertDeep(JsArray.of(12.0), Common.flatten(JsArray.of(JsArray.of(12.0))));
    JsHelper.assertDeep(JsArray.of(null), Common.flatten(null));
  }

  @Test
  void utils_Common_Arrays_flatten_with_direct_arguments_should_force_array_type_return() {
    JsHelper.assertDeep(JsArray.of("test"), Common.flatten("test"));
    JsHelper.assertDeep(JsArray.of(12.0), Common.flatten(12.0));
  }

  @Test
  void utils_Common_Arrays_flatten_with_direct_arguments_should_return_an_empty_array() {
    JsHelper.assertDeep(new JsArray(), Common.flatten());
  }

  @Test
  void utils_Common_Arrays_flattenShallow_should_flatten_an_array() {
    JsHelper.assertDeep(JsArray.of(1.0, 2.0, 3.0, 4.0), Common.flattenShallow(JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0))));
  }

  @Test
  void utils_Common_Arrays_flattenShallow_should_force_an_array_in_case_of_single_value() {
    JsHelper.assertDeep(JsArray.of("not array"), Common.flattenShallow("not array"));
  }

  @Test
  void utils_Common_Databases_findField() {
    JsHelper.assertDeep(3.0, Common.findField(JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 8.0), JsArray.of("Age", 20.0, 12.0, 14.0, 15.0, 8.0, 9.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "Yield"));
    JsHelper.assertDeep(Errors.VALUE, Common.findField(JsArray.of(JsArray.of("Tree", "Apple", "Pear", "Cherry", "Apple", "Pear", "Apple"), JsArray.of("Height", 18.0, 12.0, 13.0, 14.0, 9.0, 8.0), JsArray.of("Age", 20.0, 12.0, 14.0, 15.0, 8.0, 9.0), JsArray.of("Yield", 14.0, 10.0, 9.0, 10.0, 8.0, 6.0)), "invalid"));
  }

  @Test
  void utils_Common_Errors_anyError() {
    JsHelper.assertUndefined(Common.anyError());
    JsHelper.assertUndefined(Common.anyError(Undefined.VALUE, null, 1.0, "", "text"));
    JsHelper.assertStrict(Errors.NA, Common.anyError(Errors.NA));
    JsHelper.assertStrict(Errors.NA, Common.anyError(1.0, Errors.NA));
    JsHelper.assertStrict(Errors.VALUE, Common.anyError(Errors.VALUE, Errors.NA));
  }

  @Test
  void utils_Common_Errors_anyIsError() {
    JsHelper.assertFalse(Common.anyIsError());
    JsHelper.assertFalse(Common.anyIsError(Undefined.VALUE, null, 1.0, "", "text"));
    JsHelper.assertTrue(Common.anyIsError(Errors.NA));
    JsHelper.assertTrue(Common.anyIsError(1.0, Errors.NA));
    JsHelper.assertTrue(Common.anyIsError(Errors.VALUE, Errors.NA));
  }

  @Test
  void utils_Common_Numbers_cleanFloat() {
    JsHelper.assertDeep(3.1, Common.cleanFloat(3.0999999999999996));
  }

  @Test
  void utils_Common_Parsers_parseBool() {
    JsHelper.assertDeep(Boolean.TRUE, Common.parseBool(Boolean.TRUE));
    JsHelper.assertDeep(Boolean.FALSE, Common.parseBool(0.0));
    JsHelper.assertDeep(Boolean.TRUE, Common.parseBool(1.0));
    JsHelper.assertDeep(Boolean.TRUE, Common.parseBool("TRUE"));
    JsHelper.assertDeep(Boolean.FALSE, Common.parseBool("FALSE"));
    JsHelper.assertDeep(Boolean.TRUE, Common.parseBool(new JsDate(System.currentTimeMillis())));
    JsHelper.assertDeep(Boolean.TRUE, Common.parseBool(Double.NaN));
  }

  @Test
  void utils_Common_Parsers_parseDate_should_thrown_an_error_in_case_of_malformed_input() {
    JsHelper.assertDeep(Errors.VALUE, Common.parseDate("a"));
    JsHelper.assertDeep(Errors.VALUE, Common.parseDate("2009 -07-01"));
    JsHelper.assertDeep(Errors.VALUE, Common.parseDate("31/12/2009"));
    JsHelper.assertDeep(Errors.VALUE, Common.parseDate("2009-31-12"));
  }

  @Test
  void utils_Common_Parsers_parseDate_should_thrown_an_error_in_case_of_out_of_range_input() {
    JsHelper.assertDeep(Errors.NUM, Common.parseDate(-1.0));
    JsHelper.assertDeep(Errors.NUM, Common.parseDate(2958466.0));
  }

  @Test
  void utils_Common_Parsers_parseDate_should_parse_date_from_serial_number() {
  }

  @Test
  void utils_Common_Parsers_parseDate_should_parse_non_iso_formatted_string() {
  }

  @Test
  void utils_Common_Parsers_parseDate_should_parse_date_from_string() {
  }

  @Test
  void utils_Common_Parsers_parseDate_should_parse_date_with_time_from_string() {
  }

  @Test
  void utils_Common_Parsers_parseDate_should_parse_date_from_Date() {
  }

  @Test
  void utils_Common_Parsers_parseDate_should_parse_date_when_day_start_with_zero() {
  }

  @Test
  void utils_Common_Parsers_parseDateArray() {
    JsHelper.assertDeep(Errors.VALUE, Common.parseDateArray(JsArray.of("01/jan/2009", "invalid")));
  }

  @Test
  void utils_Common_Parsers_parseMatrix() {
    JsHelper.assertDeep(Errors.VALUE, Common.parseMatrix());
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0)), Common.parseMatrix(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0))));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0)), Common.parseMatrix(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("4", 5.0, 6.0))));
    JsHelper.assertDeep(Errors.VALUE, Common.parseMatrix(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("foo", 5.0, 6.0))));
  }

  @Test
  void utils_Common_Parsers_parseNumber() {
    JsHelper.assertDeep(0.0, Common.parseNumber());
    JsHelper.assertDeep(0.0, Common.parseNumber(null));
    JsHelper.assertDeep(Errors.VALUE, Common.parseNumber(""));
    JsHelper.assertDeep(2.0, Common.parseNumber(2.0));
    JsHelper.assertDeep(Errors.NA, Common.parseNumber(Errors.NA));
    JsHelper.assertDeep(Errors.VALUE, Common.parseNumber("text"));
  }

  @Test
  void utils_Common_Parsers_parseNumberArray() {
  }

  @Test
  void utils_Common_Parsers_parseString() {
  }

  @Test
  void utils_Common_Strings_anyIsString() {
  }

  @Test
  void utils_Common_numbers_should_filter_out_number_inputs() {
    JsHelper.assertDeep(JsArray.of(1.0, 2.0), Common.numbers(JsArray.of(1.0, "string", 2.0)));
    JsHelper.assertDeep(JsArray.of(1.0, 2.0), Common.numbers(JsArray.of(1.0, Errors.DIV0, 2.0)));
  }

}