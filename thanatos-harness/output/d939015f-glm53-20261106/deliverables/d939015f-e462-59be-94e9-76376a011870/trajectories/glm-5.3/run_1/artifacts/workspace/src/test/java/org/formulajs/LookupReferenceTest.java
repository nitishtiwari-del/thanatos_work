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

/** The tests ported from lookup-reference.js. */
final class LookupReferenceTest {

  @Test
  void lookup_Reference_CHOOSE() {
    JsHelper.assertDeep(Errors.NA, LookupReference.CHOOSE(new Object[0]));
    JsHelper.assertDeep(Errors.NA, LookupReference.CHOOSE(new Object[] {1.0}));
    JsHelper.assertDeep("jima", LookupReference.CHOOSE(new Object[] {1.0, "jima"}));
    JsHelper.assertDeep("jimc", LookupReference.CHOOSE(new Object[] {3.0, "jima", "jimb", "jimc"}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSE(new Object[] {2.0, "jima"}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSE(new Object[] {255.0, "jima"}));
  }

  @Test
  void lookup_Reference_CHOOSECOLS_args_array_col_num1_col_nums__Should_select_column_s_from_array_by_index_es_1_based__single_col_num_provided() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_2"), JsArray.of("ITEM_6"), JsArray.of("ITEM_10")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 2.0}));
  }

  @Test
  void lookup_Reference_CHOOSECOLS_args_array_col_num1_col_nums__Should_select_column_s_from_array_by_index_es_1_based__many_col_nums_provided_selection_should_follow_col_nums_provided_order() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_2", "ITEM_4", "ITEM_1"), JsArray.of("ITEM_6", "ITEM_8", "ITEM_5"), JsArray.of("ITEM_10", "ITEM_12", "ITEM_9")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 2.0, 4.0, 1.0}));
  }

  @Test
  void lookup_Reference_CHOOSECOLS_args_array_col_num1_col_nums__Should_select_column_s_from_array_by_index_es_1_based__many_col_nums_provided_at_least_twice() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_3", "ITEM_5", "ITEM_2", "ITEM_5", "ITEM_3"), JsArray.of("ITEM_8", "ITEM_10", "ITEM_7", "ITEM_10", "ITEM_8"), JsArray.of("ITEM_13", "ITEM_15", "ITEM_12", "ITEM_15", "ITEM_13"), JsArray.of("ITEM_18", "ITEM_20", "ITEM_17", "ITEM_20", "ITEM_18")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4", "ITEM_5"), JsArray.of("ITEM_6", "ITEM_7", "ITEM_8", "ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", "ITEM_12", "ITEM_13", "ITEM_14", "ITEM_15"), JsArray.of("ITEM_16", "ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), 3.0, 5.0, 2.0, 5.0, 3.0}));
  }

  @Test
  void lookup_Reference_CHOOSECOLS_args_array_col_num1_col_nums__Should_select_column_s_from_array_by_index_es_1_based__for_column_with_empty_cell_values_will_be_replaced_by_0() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_4", "ITEM_1", "ITEM_2", "ITEM_5"), JsArray.of("ITEM_9", "ITEM_6", "ITEM_7", "ITEM_10"), JsArray.of("ITEM_14", "ITEM_11", 0.0, 0.0), JsArray.of(0.0, 0.0, "ITEM_17", "ITEM_20")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4", "ITEM_5"), JsArray.of("ITEM_6", "ITEM_7", Undefined.VALUE, "ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", Undefined.VALUE, "ITEM_13", "ITEM_14", null), JsArray.of(null, "ITEM_17", "ITEM_18", null, "ITEM_20")), 4.0, 1.0, 2.0, 5.0}));
  }

  @Test
  void lookup_Reference_CHOOSECOLS_args_array_col_num1_col_nums__Should_select_column_s_from_array_by_index_es_1_based__can_provide_col_num_s_as_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_2"), JsArray.of("ITEM_7"), JsArray.of("ITEM_12"), JsArray.of("ITEM_17")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4", "ITEM_5"), JsArray.of("ITEM_6", "ITEM_7", "ITEM_8", "ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", "ITEM_12", "ITEM_13", "ITEM_14", "ITEM_15"), JsArray.of("ITEM_16", "ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), JsArray.of(2.0)}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_3", "ITEM_2", "ITEM_5", "ITEM_3", "ITEM_4", "ITEM_1"), JsArray.of("ITEM_8", "ITEM_7", "ITEM_10", "ITEM_8", "ITEM_9", "ITEM_6"), JsArray.of("ITEM_13", "ITEM_12", "ITEM_15", "ITEM_13", "ITEM_14", "ITEM_11"), JsArray.of("ITEM_18", "ITEM_17", "ITEM_20", "ITEM_18", "ITEM_19", "ITEM_16")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4", "ITEM_5"), JsArray.of("ITEM_6", "ITEM_7", "ITEM_8", "ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", "ITEM_12", "ITEM_13", "ITEM_14", "ITEM_15"), JsArray.of("ITEM_16", "ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), 3.0, JsArray.of(2.0, 5.0), JsArray.of(3.0, 4.0, 1.0)}));
  }

  @Test
  void lookup_Reference_CHOOSECOLS_args_array_col_num1_col_nums__Should_select_column_s_from_array_by_index_es_1_based__when_negative_col_num_s_provided_select_back_from_the_end_of_array_column() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_4"), JsArray.of("ITEM_9"), JsArray.of("ITEM_14"), JsArray.of("ITEM_19")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4", "ITEM_5"), JsArray.of("ITEM_6", "ITEM_7", "ITEM_8", "ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", "ITEM_12", "ITEM_13", "ITEM_14", "ITEM_15"), JsArray.of("ITEM_16", "ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_4", "ITEM_4"), JsArray.of("ITEM_9", "ITEM_9"), JsArray.of("ITEM_14", "ITEM_14"), JsArray.of("ITEM_19", "ITEM_19")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4", "ITEM_5"), JsArray.of("ITEM_6", "ITEM_7", "ITEM_8", "ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", "ITEM_12", "ITEM_13", "ITEM_14", "ITEM_15"), JsArray.of("ITEM_16", "ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), -2.0, 4.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, "ITEM_4", "ITEM_3", 0.0, "ITEM_1", "ITEM_1", 0.0, "ITEM_3", "ITEM_4", 0.0), JsArray.of("ITEM_10", "ITEM_9", "ITEM_8", "ITEM_7", 0.0, 0.0, "ITEM_7", "ITEM_8", "ITEM_9", "ITEM_10"), JsArray.of("ITEM_15", 0.0, "ITEM_13", "ITEM_12", "ITEM_11", "ITEM_11", "ITEM_12", "ITEM_13", 0.0, "ITEM_15"), JsArray.of("ITEM_20", 0.0, "ITEM_18", "ITEM_17", "ITEM_16", "ITEM_16", "ITEM_17", "ITEM_18", 0.0, "ITEM_20")), LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", Undefined.VALUE, "ITEM_3", "ITEM_4", null), JsArray.of(null, "ITEM_7", "ITEM_8", "ITEM_9", "ITEM_10"), JsArray.of("ITEM_11", "ITEM_12", "ITEM_13", Undefined.VALUE, "ITEM_15"), JsArray.of("ITEM_16", "ITEM_17", "ITEM_18", Undefined.VALUE, "ITEM_20")), JsArray.of(-1.0, -2.0), JsArray.of(-3.0), JsArray.of(-4.0, -5.0, 1.0, 2.0), 3.0, 4.0, 5.0}));
  }

  @Test
  void lookup_Reference_CHOOSECOLS_args_array_col_num1_col_nums__Error_cases_when_0s_provided_on_any_col_nums_args() {
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), 0.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), 1.0, JsArray.of(0.0, 2.0)}));
  }

  @Test
  void lookup_Reference_CHOOSECOLS_args_array_col_num1_col_nums__Error_cases_when_any_col_nums_args_exceed_col_length() {
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), 5.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), -5.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSECOLS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), -3.0, JsArray.of(3.0, 10.0)}));
  }

  @Test
  void lookup_Reference_CHOOSEROWS_Error_cases_when_0_provided_on_any_row_nums_args() {
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), 0.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), 1.0, JsArray.of(0.0, 2.0)}));
  }

  @Test
  void lookup_Reference_CHOOSEROWS_Error_cases_when_any_row_nums_args_exceed_row_length() {
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), 3.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), -3.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), JsArray.of(2.0, -3.0)}));
  }

  @Test
  void lookup_Reference_CHOOSEROWS_Should_select_row_s_by_index_es_1_based__single_row_num_provided() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 2.0}));
  }

  @Test
  void lookup_Reference_CHOOSEROWS_Should_select_row_s_by_index_es_1_based__many_row_nums_provided_selection_should_follow_row_nums_provided_order() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4")), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 2.0, 1.0}));
  }

  @Test
  void lookup_Reference_CHOOSEROWS_Should_select_row_s_by_index_es_1_based__many_row_nums_provided_at_least_twice() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 2.0, 1.0, 2.0, 3.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_13", "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_13", "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12"), JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4")), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12"), JsArray.of("ITEM_13", "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), 4.0, 2.0, 4.0, 3.0, 1.0}));
  }

  @Test
  void lookup_Reference_CHOOSEROWS_Should_select_row_s_by_index_es_1_based__for_line_with_empty_cell_values_will_be_replaced_by_0() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, "ITEM_6", "ITEM_7", 0.0)), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of(Undefined.VALUE, "ITEM_6", "ITEM_7", null)), 2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of(0.0, "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_9", "ITEM_10", 0.0, "ITEM_12"), JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4")), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", null, "ITEM_12"), JsArray.of(Undefined.VALUE, "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), 4.0, 2.0, 4.0, 3.0, 1.0}));
  }

  @Test
  void lookup_Reference_CHOOSEROWS_Should_select_row_s_by_index_es_1_based__can_provide_num_row_s_as_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, "ITEM_6", "ITEM_7", 0.0)), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of(Undefined.VALUE, "ITEM_6", "ITEM_7", null)), JsArray.of(2.0)}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of(0.0, "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_9", "ITEM_10", 0.0, "ITEM_12"), JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4")), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", null, "ITEM_12"), JsArray.of(Undefined.VALUE, "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), JsArray.of(4.0, 2.0), 4.0, JsArray.of(3.0, 1.0)}));
  }

  @Test
  void lookup_Reference_CHOOSEROWS_Should_select_row_s_by_index_es_1_based__when_negative_num_row_s_provided_select_back_from_the_end_of_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), LookupReference.CHOOSEROWS(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12"), JsArray.of("ITEM_13", "ITEM_14", "ITEM_15", "ITEM_16"), JsArray.of("ITEM_17", "ITEM_18", "ITEM_19", "ITEM_20")), -3.0, JsArray.of(2.0, -4.0), -1.0}));
  }

  @Test
  void lookup_Reference_COLUMN() {
    JsHelper.assertDeep(Errors.NA, LookupReference.COLUMN(new Object[0]));
    JsHelper.assertDeep(Errors.NA, LookupReference.COLUMN(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0))}));
    JsHelper.assertDeep(Errors.NUM, LookupReference.COLUMN(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0)), -1.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.COLUMN(new Object[] {"hello", 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(2.0)), LookupReference.COLUMN(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0)), 0.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(4.0)), LookupReference.COLUMN(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0)), 1.0}));
  }

  @Test
  void lookup_Reference_COLUMNS() {
    JsHelper.assertDeep(Errors.NA, LookupReference.COLUMNS(new Object[0]));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.COLUMNS(new Object[] {1.0}));
    JsHelper.assertDeep(0.0, LookupReference.COLUMNS(new Object[] {new JsArray()}));
    JsHelper.assertDeep(2.0, LookupReference.COLUMNS(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0))}));
    JsHelper.assertDeep(2.0, LookupReference.COLUMNS(new Object[] {JsArray.of(JsArray.of(1.0, 2.0))}));
    JsHelper.assertDeep(1.0, LookupReference.COLUMNS(new Object[] {JsArray.of(1.0, 2.0)}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Only_rows_provided_when_rows_args_0_explicitely_equals_to_provided_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 0.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Only_rows_provided_when_positive_rows_arg_1_rows_length_drops_from_start_of_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 1.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Only_rows_provided_when_negative_rows_arg_length_rows_1_drops_from_end_of_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -1.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Only_columns_provided_when_columns_args_0_explicitely_equals_to_provided_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 0.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Only_columns_provided_when_positive_columns_arg_1_columns_length_drops_from_start_of_row_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_3"), JsArray.of("ITEM_6"), JsArray.of("ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), Undefined.VALUE, 2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_2", "ITEM_3"), JsArray.of("ITEM_5", "ITEM_6"), JsArray.of("ITEM_8", "ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), null, 1.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Only_columns_provided_when_negative_columns_arg_length_columns_1_drops_from_end_of_row_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1"), JsArray.of("ITEM_4"), JsArray.of("ITEM_7")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), Undefined.VALUE, -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2"), JsArray.of("ITEM_4", "ITEM_5"), JsArray.of("ITEM_7", "ITEM_8")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), null, -1.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Rows_and_columns_provided_when_args_0_explicitely_equals_to_provided_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 0.0, 0.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Rows_and_columns_provided_with_positive_args_drops_from_start_of_rows_then_start_of_columns() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_6"), JsArray.of("ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 1.0, 2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_8", "ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 2.0, 1.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Rows_and_columns_provided_with_negative_args_drops_from_end_of_rows_then_end_of_columns() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1"), JsArray.of("ITEM_4")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -1.0, -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -2.0, -1.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Rows_and_columns_provided_can_mix_positive_and_negative_args() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_4"), JsArray.of("ITEM_7")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 1.0, -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_2", "ITEM_3")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -2.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 2.0, 2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -2.0, -2.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__should_drop_rows_columns_from_array_Empty_cells_on_array_should_be_replaced_by_0s_on_drop() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_5", 0.0), JsArray.of(0.0, "ITEM_9")), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", Undefined.VALUE), JsArray.of("ITEM_7", null, "ITEM_9")), 1.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_3"), JsArray.of(0.0)), LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", Undefined.VALUE), JsArray.of("ITEM_7", null, "ITEM_9")), -1.0, 2.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__throw_error_CALC__when_rows_positive_or_negative_arg_exceed_rows_length() {
    JsHelper.assertDeep(Errors.CALC, LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 4.0}));
    JsHelper.assertDeep(Errors.CALC, LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -4.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__throw_error_CALC__when_columns_positive_or_negative_arg_exceed_columns_length() {
    JsHelper.assertDeep(Errors.CALC, LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 0.0, 4.0}));
    JsHelper.assertDeep(Errors.CALC, LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 0.0, -4.0}));
  }

  @Test
  void lookup_Reference_DROP_args_array_rows_columns__throw_error_CALC__when_at_least_rows_columns_args_exceed_array_rows_columns_size() {
    JsHelper.assertDeep(Errors.CALC, LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -5.0, 2.0}));
    JsHelper.assertDeep(Errors.CALC, LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 5.0, -2.0}));
    JsHelper.assertDeep(Errors.CALC, LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 2.0, -5.0}));
    JsHelper.assertDeep(Errors.CALC, LookupReference.DROP(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -2.0, 5.0}));
  }

  @Test
  void lookup_Reference_EXPAND_args_array_rows_columns_pad_with__should_expands_given_array_to_specified_row_and_column_dimensions_examples_from_Microsoft_docs() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, Errors.NA), JsArray.of(3.0, 4.0, Errors.NA), JsArray.of(Errors.NA, Errors.NA, Errors.NA)), LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 3.0, 3.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, "-"), JsArray.of(3.0, 4.0, "-"), JsArray.of("-", "-", "-")), LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 3.0, 3.0, "-"}));
  }

  @Test
  void lookup_Reference_EXPAND_args_array_rows_columns_pad_with__should_expands_given_array_to_specified_row_and_column_dimensions_when_neither_rows_nor_columns_provided_returns_input_array_shallow_copy() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"))}));
  }

  @Test
  void lookup_Reference_EXPAND_args_array_rows_columns_pad_with__should_expands_given_array_to_specified_row_and_column_dimensions_when_rows_and_or_columns_provided_with_pad_with_init_new_matrix_and_fill_cells_from_top_left_from_given_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("PAD_WITH_VALUE", "PAD_WITH_VALUE", "PAD_WITH_VALUE")), LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), 3.0, Undefined.VALUE, "PAD_WITH_VALUE"}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "PAD_WITH_VALUE", "PAD_WITH_VALUE"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6", "PAD_WITH_VALUE", "PAD_WITH_VALUE")), LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), Undefined.VALUE, 5.0, "PAD_WITH_VALUE"}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "PAD_WITH_VALUE"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6", "PAD_WITH_VALUE"), JsArray.of("PAD_WITH_VALUE", "PAD_WITH_VALUE", "PAD_WITH_VALUE", "PAD_WITH_VALUE")), LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), 3.0, 4.0, "PAD_WITH_VALUE"}));
  }

  @Test
  void lookup_Reference_EXPAND_args_array_rows_columns_pad_with__should_expands_given_array_to_specified_row_and_column_dimensions_empty_cell_from_input_array_will_be_replaced_by_0s() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", 0.0, "ITEM_3", "PAD_WITH_VALUE"), JsArray.of(0.0, "ITEM_5", 0.0, "PAD_WITH_VALUE"), JsArray.of("PAD_WITH_VALUE", "PAD_WITH_VALUE", "PAD_WITH_VALUE", "PAD_WITH_VALUE")), LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", Undefined.VALUE, "ITEM_3"), JsArray.of(null, "ITEM_5", Undefined.VALUE)), 3.0, 4.0, "PAD_WITH_VALUE"}));
  }

  @Test
  void lookup_Reference_EXPAND_args_array_rows_columns_pad_with__throws_error_when_defined_rows_and_or_columns_less_than_given_array_size_VALUE_() {
    JsHelper.assertDeep(Errors.VALUE, LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), 1.0, 2.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), 3.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), 1.0, 4.0}));
  }

  @Test
  void lookup_Reference_EXPAND_args_array_rows_columns_pad_with__throws_error_when_no_pad_with_provided_N_A_will_replace_empty_cell_after_expand() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", Errors.NA), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6", Errors.NA), JsArray.of(Errors.NA, Errors.NA, Errors.NA, Errors.NA)), LookupReference.EXPAND(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), 3.0, 4.0}));
  }

  @Test
  void lookup_Reference_MATCH_should_throw_an_error_in_case_of_missing_arguments() {
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[0]));
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[] {null, 1.0}));
  }

  @Test
  void lookup_Reference_MATCH_should_return_the_following_values() {
    JsHelper.assertDeep(3.0, LookupReference.MATCH(new Object[] {0.0, JsArray.of(7.0, 1.0, 0.0, 3.0, 4.0, 100.0, 7.0), 0.0}));
    JsHelper.assertDeep(2.0, LookupReference.MATCH(new Object[] {1.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0)}));
    JsHelper.assertDeep(2.0, LookupReference.MATCH(new Object[] {1.0, JsArray.of(JsArray.of(0.0), JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0), JsArray.of(4.0))}));
    JsHelper.assertDeep(5.0, LookupReference.MATCH(new Object[] {4.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0), 1.0}));
    JsHelper.assertDeep(5.0, LookupReference.MATCH(new Object[] {4.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0), 0.0}));
    JsHelper.assertDeep(5.0, LookupReference.MATCH(new Object[] {4.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0), -1.0}));
    JsHelper.assertDeep(5.0, LookupReference.MATCH(new Object[] {5.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0), 1.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[] {5.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0), 0.0}));
    JsHelper.assertDeep(7.0, LookupReference.MATCH(new Object[] {5.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0), -1.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[] {4.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0), 2.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[] {4.0, JsArray.of(0.0, 1.0, 2.0, 3.0, 4.0, 100.0, 7.0), -2.0}));
    JsHelper.assertDeep(2.0, LookupReference.MATCH(new Object[] {"j*b", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[] {"j?b", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(2.0, LookupReference.MATCH(new Object[] {"j??b", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[] {"j???b", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(1.0, LookupReference.MATCH(new Object[] {"j???", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(3.0, LookupReference.MATCH(new Object[] {"jimc", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(3.0, LookupReference.MATCH(new Object[] {"jimc", JsArray.of("jima", "jimb", "jimd", "bernie"), -1.0}));
    JsHelper.assertDeep(2.0, LookupReference.MATCH(new Object[] {"jimc", JsArray.of("jima", "jimb", "jimd", "bernie"), 1.0}));
    JsHelper.assertDeep(1.0, LookupReference.MATCH(new Object[] {"ji**", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(3.0, LookupReference.MATCH(new Object[] {"*mc", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(4.0, LookupReference.MATCH(new Object[] {"*er*", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(1.0, LookupReference.MATCH(new Object[] {"jima~.", JsArray.of("jima.", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(1.0, LookupReference.MATCH(new Object[] {"j~$ma", JsArray.of("j$ma", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(3.0, LookupReference.MATCH(new Object[] {"*?c", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.MATCH(new Object[] {"*$c", JsArray.of("jima", "jimb", "jimc", "bernie"), 0.0}));
    JsHelper.assertDeep(3.0, LookupReference.MATCH(new Object[] {"selected", JsArray.of("not_selected", "not_selected", "selected", "not_selected"), 0.0}));
  }

  @Test
  void lookup_Reference_MATCH_should_match_with_string_containing_ignored_regex_symbols() {
    JsHelper.assertDeep(1.0, LookupReference.MATCH(new Object[] {"Under (200)", JsArray.of(JsArray.of("Under (200)"), JsArray.of("200-350")), 0.0}));
    JsHelper.assertDeep(1.0, LookupReference.MATCH(new Object[] {"Under [200]", JsArray.of(JsArray.of("Under [200]"), JsArray.of("200-350")), 0.0}));
    JsHelper.assertDeep(4.0, LookupReference.MATCH(new Object[] {"500+", JsArray.of(JsArray.of("Under 200"), JsArray.of("200-349"), JsArray.of("350-500"), JsArray.of("500+")), 0.0}));
    JsHelper.assertDeep(3.0, LookupReference.MATCH(new Object[] {"5*3", JsArray.of(JsArray.of("Under 200"), JsArray.of("200-349"), JsArray.of("5*3"), JsArray.of("500+")), 0.0}));
  }

  @Test
  void lookup_Reference_MATCH_should_work_with_mixed_type_elements_in_the_lookup_array() {
    JsHelper.assertDeep(5.0, LookupReference.MATCH(new Object[] {"jimc", JsArray.of("jima", 4.0, null, Undefined.VALUE, "jimc", "bernie"), 0.0}));
  }

  @Test
  void lookup_Reference_MATCH_should_work_with_a_single_value_lookup_array() {
    JsHelper.assertDeep(1.0, LookupReference.MATCH(new Object[] {"test", "test"}));
    JsHelper.assertDeep(1.0, LookupReference.MATCH(new Object[] {"test", "test", 0.0}));
  }

  @Test
  void lookup_Reference_ROWS() {
    JsHelper.assertDeep(Errors.NA, LookupReference.ROWS(new Object[0]));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.ROWS(new Object[] {1.0}));
    JsHelper.assertDeep(0.0, LookupReference.ROWS(new Object[] {new JsArray()}));
    JsHelper.assertDeep(3.0, LookupReference.ROWS(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0))}));
    JsHelper.assertDeep(1.0, LookupReference.ROWS(new Object[] {JsArray.of(JsArray.of(1.0, 2.0))}));
    JsHelper.assertDeep(2.0, LookupReference.ROWS(new Object[] {JsArray.of(1.0, 2.0)}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_numbers_by_column_in_ascending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of(6.0, 5.0, 4.0), JsArray.of(9.0, 8.0, 7.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, 1.0), JsArray.of(5.0, 6.0, 4.0), JsArray.of(8.0, 9.0, 7.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0, 2.0, 1.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, 1.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(1.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0)), 1.0, 1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_strings_by_column_in_ascending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c", "b", "a"), JsArray.of("f", "e", "d"), JsArray.of("i", "h", "g")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b", "c", "a"), JsArray.of("e", "f", "d"), JsArray.of("h", "i", "g")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c", "b", "a")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b", "c", "a")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b"), JsArray.of("c"), JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b"), JsArray.of("c"), JsArray.of("a")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a")), 1.0, 1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_numbers_and_strings_by_column_in_ascending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("d", "e", "f"), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("d", "e", "f"), JsArray.of(7.0, 8.0, 9.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, 3.0, "a"), JsArray.of("e", "f", 6.0), JsArray.of(8.0, 9.0, 7.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 3.0), JsArray.of(6.0, "e", "f"), JsArray.of(7.0, 8.0, 9.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, 3.0, "a"), JsArray.of(5.0, 6.0, "d"), JsArray.of(8.0, 9.0, "g")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 3.0), JsArray.of("d", 5.0, 6.0), JsArray.of("g", 8.0, 9.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, 3.0, "a"), JsArray.of(5.0, 6.0, "d"), JsArray.of(8.0, 9.0, "g")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, "a"), JsArray.of(5.0, 6.0, "d"), JsArray.of(8.0, 9.0, "g")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, 3.0, "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, "a")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, 3.0, "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 3.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of(2.0), JsArray.of(3.0)), 1.0, 1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_numbers_by_column_in_descending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of(6.0, 5.0, 4.0), JsArray.of(9.0, 8.0, 7.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of(6.0, 5.0, 4.0), JsArray.of(9.0, 8.0, 7.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of(6.0, 5.0, 4.0), JsArray.of(9.0, 8.0, 7.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of(6.0, 5.0, 4.0), JsArray.of(9.0, 8.0, 7.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, 1.0), JsArray.of(5.0, 6.0, 4.0), JsArray.of(8.0, 9.0, 7.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0, 2.0, 1.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, 1.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(1.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0)), 1.0, -1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_strings_by_column_in_descending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("c", "b", "a"), JsArray.of("f", "e", "d"), JsArray.of("i", "h", "g")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c", "b", "a"), JsArray.of("f", "e", "d"), JsArray.of("i", "h", "g")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c", "b", "a"), JsArray.of("f", "e", "d"), JsArray.of("i", "h", "g")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c", "b", "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c", "b", "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c", "b", "a")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c", "b", "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b", "c", "a")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b"), JsArray.of("c"), JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b"), JsArray.of("c"), JsArray.of("a")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a")), 1.0, -1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_numbers_and_strings_by_column_in_descending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of("f", "e", "d"), JsArray.of(9.0, 8.0, 7.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("d", "e", "f"), JsArray.of(7.0, 8.0, 9.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", 3.0, 2.0), JsArray.of(6.0, "f", "e"), JsArray.of(7.0, 9.0, 8.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 3.0), JsArray.of(6.0, "e", "f"), JsArray.of(7.0, 8.0, 9.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", 3.0, 2.0), JsArray.of("d", 6.0, 5.0), JsArray.of("g", 9.0, 8.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 3.0), JsArray.of("d", 5.0, 6.0), JsArray.of("g", 8.0, 9.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", 3.0, 2.0), JsArray.of("d", 6.0, 5.0), JsArray.of("g", 9.0, 8.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, "a"), JsArray.of(5.0, 6.0, "d"), JsArray.of(8.0, 9.0, "g")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", 3.0, 2.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, "a")), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", 3.0, 2.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 3.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of(2.0), JsArray.of(3.0)), 1.0, -1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_by_column_with_varying_sort_index() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), 2.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of(6.0, 5.0, 4.0), JsArray.of(9.0, 8.0, 7.0)), 3.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of(6.0, 5.0, 4.0), JsArray.of(9.0, 8.0, 7.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, 1.0), JsArray.of(5.0, 6.0, 4.0), JsArray.of(8.0, 9.0, 7.0)), 3.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, "a"), JsArray.of("f", "e", 6.0), JsArray.of(9.0, 8.0, 7.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 3.0), JsArray.of(6.0, "e", "f"), JsArray.of(7.0, 8.0, 9.0)), 3.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, 3.0, "a"), JsArray.of(5.0, 6.0, "d"), JsArray.of(8.0, 9.0, "g")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 3.0), JsArray.of("d", 5.0, 6.0), JsArray.of("g", 8.0, 9.0)), 2.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c", "b", "a"), JsArray.of("f", "e", "d"), JsArray.of("i", "h", "g")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), 2.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), 3.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), 2.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), 2.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(1.0)), 3.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of(2.0), JsArray.of(3.0)), 2.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of(2.0), JsArray.of(3.0)), 3.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), 2.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), 3.0, 1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_numbers_by_row_in_ascending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), 1.0, 1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(7.0, 8.0, 9.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(1.0, 2.0, 3.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0), JsArray.of(1.0, 2.0, 3.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0, 2.0, 1.0)), 1.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, 3.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, 1.0)), 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), 1.0, 1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(1.0)), 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0)), 1.0, 1.0, Boolean.FALSE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_strings_by_row_in_ascending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), 1.0, 1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("g", "h", "i"), JsArray.of("d", "e", "f"), JsArray.of("a", "b", "c"))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i"), JsArray.of("a", "b", "c"))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c", "b", "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c", "b", "a")), 1.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b", "c", "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b", "c", "a")), 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), 1.0, 1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a"))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b"), JsArray.of("c"), JsArray.of("a")), 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a")), 1.0, 1.0, Boolean.FALSE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_numbers_and_strings_by_row_in_ascending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("a", "b", "c"), JsArray.of(4.0, 5.0, 6.0)), 1.0, 1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of(4.0, 5.0, 6.0), JsArray.of(1.0, 2.0, 3.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(4.0, 5.0, 6.0), JsArray.of("a", "b", "c"), JsArray.of(1.0, 2.0, 3.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, "a", 2.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, "a", 2.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, "a", 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, "a", 1.0)), 1.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", 2.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 2.0, 1.0)), 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, "a"), JsArray.of(2.0, "b"), JsArray.of(3.0, "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, "a"), JsArray.of(2.0, "b"), JsArray.of(3.0, "c")), 1.0, 1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of("a"), JsArray.of("b")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of(1.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0), JsArray.of("a"), JsArray.of("b")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0), JsArray.of("b"), JsArray.of("a")), 1.0}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_numbers_by_row_in_descending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(7.0, 8.0, 9.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(7.0, 8.0, 9.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(7.0, 8.0, 9.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(1.0, 2.0, 3.0)), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(7.0, 8.0, 9.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0), JsArray.of(1.0, 2.0, 3.0)), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0)), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0, 2.0, 1.0)), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(2.0, 3.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0, 3.0, 1.0)), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0), JsArray.of(2.0), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(2.0), JsArray.of(3.0), JsArray.of(1.0)), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0)), 1.0, -1.0}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_strings_by_row_in_descending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("g", "h", "i"), JsArray.of("d", "e", "f"), JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("g", "h", "i"), JsArray.of("d", "e", "f"), JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("g", "h", "i"), JsArray.of("d", "e", "f"), JsArray.of("a", "b", "c")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("g", "h", "i"), JsArray.of("d", "e", "f"), JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i"), JsArray.of("a", "b", "c")), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c", "b", "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c", "b", "a")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b", "c", "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b", "c", "a")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of("c")), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("c"), JsArray.of("b"), JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b"), JsArray.of("c"), JsArray.of("a")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a")), 1.0, -1.0}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_numbers_and_strings_by_row_in_descending_order_with_sort_index_of_1() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(7.0, "c", 9.0), JsArray.of(4.0, "b", 6.0), JsArray.of(1.0, "a", 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, "a", 3.0), JsArray.of(4.0, "b", 6.0), JsArray.of(7.0, "c", 9.0)), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(7.0, "c", 9.0), JsArray.of(4.0, "b", 6.0), JsArray.of(1.0, "a", 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(7.0, "c", 9.0), JsArray.of(4.0, "b", 6.0), JsArray.of(1.0, "a", 3.0)), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(7.0, "c", 9.0), JsArray.of(4.0, "b", 6.0), JsArray.of(1.0, "a", 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(4.0, "b", 6.0), JsArray.of(7.0, "c", 9.0), JsArray.of(1.0, "a", 3.0)), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", 1.0, "c"), JsArray.of("a", "b", "c"), JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", 1.0, "c"), JsArray.of("a", "b", "c"), JsArray.of(1.0, 2.0, 3.0)), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", 1.0, "c"), JsArray.of("a", "b", "c"), JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("a", 1.0, "c"), JsArray.of("a", "b", "c")), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", 1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", 1.0)), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, "b", "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, "b", "a")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b", 1.0, "a")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b", 1.0, "a")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b"), JsArray.of("a"), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a"), JsArray.of("b"), JsArray.of(1.0)), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b"), JsArray.of("a"), JsArray.of(1.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of("b"), JsArray.of("a")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("b")), 1.0, -1.0}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_by_row_with_varying_sort_index() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), 2.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("g", "h", "i"), JsArray.of("d", "e", "f"), JsArray.of("a", "b", "c")), 3.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("g", "h", "i"), JsArray.of("d", "e", "f"), JsArray.of("a", "b", "c")), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "e", "f"), JsArray.of("g", "h", "i")), 3.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, "a", 3.0), JsArray.of(4.0, "b", 6.0), JsArray.of(7.0, "c", 9.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, "a", 3.0), JsArray.of(4.0, "b", 6.0), JsArray.of(7.0, "c", 9.0)), 2.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(4.0, 6.0, "b"), JsArray.of(7.0, "c", 9.0), JsArray.of(1.0, "a", 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(7.0, "c", 9.0), JsArray.of(4.0, 6.0, "b"), JsArray.of(1.0, "a", 3.0)), 3.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(4.0, 5.0, 6.0), JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0)), 3.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0)), 2.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0)), 2.0, 1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0)), 3.0, 1.0}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_array_containing_empty_cells() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("d", 0.0, "f"), JsArray.of("a", "b", "c"), JsArray.of(0.0, 0.0, 0.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "", "f"), JsArray.of("", "", "")), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", 0.0, "f"), JsArray.of(0.0, 0.0, 0.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("a", "b", "c"), JsArray.of("d", "", "f"), JsArray.of("", "", "")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("b"), JsArray.of("a"), JsArray.of(1.0), JsArray.of(0.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(""), JsArray.of("a"), JsArray.of("b"), JsArray.of(1.0)), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, 0.0, 0.0), JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), new JsArray(), JsArray.of(4.0, 5.0, 6.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(0.0, 0.0, 0.0), JsArray.of(4.0, 5.0, 6.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), new JsArray(), JsArray.of(4.0, 5.0, 6.0)), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0), JsArray.of(0.0, 0.0, 0.0), JsArray.of(6.0, 5.0, 4.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), new JsArray(), JsArray.of(4.0, 5.0, 6.0)), 1.0, -1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("a", 0.0, 0.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("a")), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, 0.0, 0.0), JsArray.of(0.0, 0.0, 0.0), JsArray.of(0.0, 0.0, 0.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("", "", ""), JsArray.of("", "", ""), JsArray.of("", "", "")), 1.0, -1.0, Boolean.FALSE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, 0.0, 0.0), JsArray.of(0.0, 0.0, 0.0), JsArray.of(0.0, 0.0, 0.0)), LookupReference.SORT(new Object[] {JsArray.of(JsArray.of("", "", ""), JsArray.of("", "", ""), JsArray.of("", "", "")), 3.0, 1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_sort_one_dimensional_arrays() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(3.0, 2.0, 1.0)}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(1.0, 2.0, 3.0), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(3.0, 2.0, 1.0), 1.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 3.0)), LookupReference.SORT(new Object[] {JsArray.of(1.0, 2.0, 3.0), 1.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(3.0, 2.0, 1.0)), LookupReference.SORT(new Object[] {JsArray.of(1.0, 2.0, 3.0), 1.0, -1.0, Boolean.TRUE}));
  }

  @Test
  void lookup_Reference_SORT_should_return_error_with_invalid_inputs() {
    JsHelper.assertDeep(Errors.VALUE, LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0)), 2.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0)), 0.0, 1.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("a", "b", "c")), 1.0, 100.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.NAME, LookupReference.SORT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of("a", "b", "c")), 1.0, 1.0, "FALSEEE"}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Only_rows_provided_when_positive_rows_arg_takes_from_start_of_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 1.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Only_rows_provided_when_negative_rows_arg_takes_from_end_of_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -1.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Only_rows_provided_when_positive_negative_rows_arg_exceed_array_row_size_takes_all_rows() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 4.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -5.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Only_columns_provided_when_positive_columns_arg_takes_from_start_of_column_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2"), JsArray.of("ITEM_5", "ITEM_6"), JsArray.of("ITEM_9", "ITEM_10")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), Undefined.VALUE, 2.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Only_columns_provided_when_negative_columns_arg_takes_from_end_of_column_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_3", "ITEM_4"), JsArray.of("ITEM_7", "ITEM_8"), JsArray.of("ITEM_11", "ITEM_12")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), Undefined.VALUE, -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_3"), JsArray.of("ITEM_6"), JsArray.of("ITEM_9")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), null, -1.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Only_columns_provided_when_positive_negative_columns_arg_exceed_array_col_size_takes_all_columns() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), Undefined.VALUE, 5.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), Undefined.VALUE, -4.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Rows_and_columns_provided_with_positive_args_takes_from_start_of_rows_and_columns() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2"), JsArray.of("ITEM_5", "ITEM_6")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 2.0, 2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 1.0, 1.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Rows_and_columns_provided_with_negative_args_takes_from_end_of_rows_and_columns() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_7", "ITEM_8"), JsArray.of("ITEM_11", "ITEM_12")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), -2.0, -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_9")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -1.0, -1.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Rows_and_columns_provided_can_mix_positive_and_negative_args() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_4"), JsArray.of("ITEM_8")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"), JsArray.of("ITEM_9", "ITEM_10", "ITEM_11", "ITEM_12")), 2.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_7", "ITEM_8")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), -1.0, 2.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Rows_and_columns_provided_with_at_least_rows_or_columns_exceeding_array_row_col_size_takes_all_rows_columns() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_3"), JsArray.of("ITEM_6"), JsArray.of("ITEM_9")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 5.0, -1.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 2.0, -4.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 4.0, -10.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__should_take_rows_columns_from_array_Empty_cells_on_array_should_be_replaced_by_0s_on_take() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0, "ITEM_6"), JsArray.of("ITEM_8", "ITEM_9")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", Undefined.VALUE, "ITEM_6"), JsArray.of(null, "ITEM_8", "ITEM_9")), -2.0, -2.0}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(0.0), JsArray.of("ITEM_4")), LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of(null, "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", Undefined.VALUE, "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8", "ITEM_9")), 2.0, 1.0}));
  }

  @Test
  void lookup_Reference_TAKE_args_array_rows_columns__throw_error_CALC__when_at_least_rows_columns_args_is_0() {
    JsHelper.assertDeep(Errors.CALC, LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), 0.0}));
    JsHelper.assertDeep(Errors.CALC, LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), 0.0, 2.0}));
    JsHelper.assertDeep(Errors.CALC, LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), Undefined.VALUE, 0.0}));
    JsHelper.assertDeep(Errors.CALC, LookupReference.TAKE(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), -2.0, 0.0}));
  }

  @Test
  void lookup_Reference_TRANSPOSE() {
    JsHelper.assertDeep(Errors.NA, LookupReference.TRANSPOSE(new Object[0]));
    JsHelper.assertDeep(new JsArray(), LookupReference.TRANSPOSE(new Object[] {new JsArray()}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.TRANSPOSE(new Object[] {JsArray.of(1.0, 2.0, 3.0)}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0), JsArray.of(2.0), JsArray.of(3.0)), LookupReference.TRANSPOSE(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 3.0, 5.0), JsArray.of(2.0, 4.0, 6.0)), LookupReference.TRANSPOSE(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0), JsArray.of(5.0, 6.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 4.0), JsArray.of(2.0, 5.0), JsArray.of(3.0, 6.0)), LookupReference.TRANSPOSE(new Object[] {JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 4.0), JsArray.of(0.0, 5.0), JsArray.of(3.0, 0.0)), LookupReference.TRANSPOSE(new Object[] {JsArray.of(JsArray.of(1.0, null, 3.0), JsArray.of(4.0, 5.0, Undefined.VALUE))}));
  }

  @Test
  void lookup_Reference_UNIQUE() {
    JsHelper.assertDeep(JsArray.of(1.0, 2.0, 3.0, 4.0, 5.0, 6.0), LookupReference.UNIQUE(new Object[] {1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 6.0, 3.0}));
    JsHelper.assertDeep(JsArray.of("jima", "jimb", "jimc"), LookupReference.UNIQUE(new Object[] {"jima", "jimb", "jima", "jimc"}));
    JsHelper.assertDeep(new JsArray(), LookupReference.UNIQUE(new Object[0]));
    JsHelper.assertDeep(JsArray.of(new JsArray()), LookupReference.UNIQUE(new Object[] {new JsArray()}));
  }

  @Test
  void lookup_Reference_VLOOKUP() {
    JsHelper.assertDeep(Errors.NA, LookupReference.VLOOKUP(new Object[0]));
    JsHelper.assertDeep(Errors.NA, LookupReference.VLOOKUP(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.VLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0, 2.0))}));
    JsHelper.assertDeep(2.0, LookupReference.VLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0, 2.0)), 2.0}));
    JsHelper.assertDeep(2.0, LookupReference.VLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0, 2.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(2.0, LookupReference.VLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0, 2.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep("2", LookupReference.VLOOKUP(new Object[] {3.0, JsArray.of(JsArray.of(1.0, "1"), JsArray.of(2.0, "2")), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.NA, LookupReference.VLOOKUP(new Object[] {5.0, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {5.0, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0}));
    JsHelper.assertDeep("B", LookupReference.VLOOKUP(new Object[] {2.0, JsArray.of(JsArray.of(1.0, "A"), JsArray.of(2.0, "B"), JsArray.of(3.0, "C"), JsArray.of(4.0, "D"), JsArray.of(2.0, "E")), 2.0}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {5.0, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(2.0, LookupReference.VLOOKUP(new Object[] {1.1, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.NA, LookupReference.VLOOKUP(new Object[] {0.0, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {"ji", JsArray.of(JsArray.of("hector", 2.0), JsArray.of("jam", 4.0)), 2.0}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {"Ji", JsArray.of(JsArray.of("hector", 2.0), JsArray.of("jam", 4.0)), 2.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.VLOOKUP(new Object[] {"ji", JsArray.of(JsArray.of("hector", 2.0), JsArray.of("jam", 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(Errors.NA, LookupReference.VLOOKUP(new Object[] {"Ji", JsArray.of(JsArray.of("hector", 2.0), JsArray.of("jam", 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {"jam", JsArray.of(JsArray.of("hector", 2.0), JsArray.of("jam", 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {"JaM", JsArray.of(JsArray.of("hector", 2.0), JsArray.of("jam", 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(0.0, LookupReference.VLOOKUP(new Object[] {"jam", JsArray.of(JsArray.of("hector", -1.0), JsArray.of("jam", 0.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(0.0, LookupReference.VLOOKUP(new Object[] {"jAm", JsArray.of(JsArray.of("hector", -1.0), JsArray.of("jam", 0.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(2.0, LookupReference.VLOOKUP(new Object[] {"james", JsArray.of(JsArray.of("jam", 2.0), JsArray.of("jim", 4.0)), 2.0}));
    JsHelper.assertDeep(2.0, LookupReference.VLOOKUP(new Object[] {"jAMes", JsArray.of(JsArray.of("jam", 2.0), JsArray.of("jim", 4.0)), 2.0}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {"jim", JsArray.of(JsArray.of("jam", 2.0), JsArray.of("jim", 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {"jIm", JsArray.of(JsArray.of("jam", 2.0), JsArray.of("jim", 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {"john", JsArray.of(JsArray.of("john", 4.0), JsArray.of("jam", 2.0)), 2.0}));
    JsHelper.assertDeep(4.0, LookupReference.VLOOKUP(new Object[] {"JOHN", JsArray.of(JsArray.of("john", 4.0), JsArray.of("jam", 2.0)), 2.0}));
    JsHelper.assertDeep(Errors.REF, LookupReference.VLOOKUP(new Object[] {"ji", JsArray.of(JsArray.of("jim", 2.0), JsArray.of("jam", 4.0)), 3.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.REF, LookupReference.VLOOKUP(new Object[] {"JI", JsArray.of(JsArray.of("jim", 2.0), JsArray.of("jam", 4.0)), 3.0, Boolean.TRUE}));
    JsHelper.assertDeep("John", LookupReference.VLOOKUP(new Object[] {0.0, JsArray.of(JsArray.of(1.0, "Jim"), JsArray.of(0.0, "John")), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep("John", LookupReference.VLOOKUP(new Object[] {0.0, JsArray.of(JsArray.of(1.0, "Jim"), JsArray.of(0.0, "John"), JsArray.of(2.0, "Jack")), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep("B", LookupReference.VLOOKUP(new Object[] {1.1, JsArray.of(JsArray.of(0.0, "A"), JsArray.of(1.0, "B"), JsArray.of(2.0, "C"), JsArray.of(1.0, "D")), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep("B", LookupReference.VLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(0.0, "A"), JsArray.of(1.0, "B"), JsArray.of(2.0, "C"), JsArray.of(1.0, "D")), 2.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.VLOOKUP(new Object[] {1.1, JsArray.of(JsArray.of(0.0, "A"), JsArray.of(1.0, "B"), JsArray.of(2.0, "C"), JsArray.of(1.0, "D")), 2.0, Boolean.FALSE}));
  }

  @Test
  void lookup_Reference_HLOOKUP() {
    JsHelper.assertDeep(Errors.NA, LookupReference.HLOOKUP(new Object[0]));
    JsHelper.assertDeep(Errors.NA, LookupReference.HLOOKUP(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.HLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0, 2.0))}));
    JsHelper.assertDeep(2.0, LookupReference.HLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0), JsArray.of(2.0)), 2.0}));
    JsHelper.assertDeep(Errors.REF, LookupReference.HLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0), JsArray.of(2.0)), 3.0}));
    JsHelper.assertDeep(3.0, LookupReference.HLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0}));
    JsHelper.assertDeep(4.0, LookupReference.HLOOKUP(new Object[] {2.0, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0}));
    JsHelper.assertDeep(2.0, LookupReference.HLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0), JsArray.of(2.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.REF, LookupReference.HLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0), JsArray.of(2.0)), 3.0, Boolean.TRUE}));
    JsHelper.assertDeep(3.0, LookupReference.HLOOKUP(new Object[] {1.0, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(4.0, LookupReference.HLOOKUP(new Object[] {2.0, JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.NA, LookupReference.HLOOKUP(new Object[] {"ji", JsArray.of(JsArray.of("jim", "jam"), JsArray.of(1.0, 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(Errors.NA, LookupReference.HLOOKUP(new Object[] {"JI", JsArray.of(JsArray.of("jim", "jam"), JsArray.of(1.0, 4.0)), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep(1.0, LookupReference.HLOOKUP(new Object[] {"jb", JsArray.of(JsArray.of("jam", "jim"), JsArray.of(1.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(1.0, LookupReference.HLOOKUP(new Object[] {"jB", JsArray.of(JsArray.of("jam", "jim"), JsArray.of(1.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(4.0, LookupReference.HLOOKUP(new Object[] {"li", JsArray.of(JsArray.of("hector", "jim"), JsArray.of(1.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(4.0, LookupReference.HLOOKUP(new Object[] {"Li", JsArray.of(JsArray.of("hector", "jim"), JsArray.of(1.0, 4.0)), 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.REF, LookupReference.HLOOKUP(new Object[] {"ji", JsArray.of(JsArray.of("hector", "jam"), JsArray.of(1.0, 4.0)), 3.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.REF, LookupReference.HLOOKUP(new Object[] {"jI", JsArray.of(JsArray.of("hector", "jam"), JsArray.of(1.0, 4.0)), 3.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.NA, LookupReference.HLOOKUP(new Object[] {"ji", JsArray.of(JsArray.of("jim", "jam"), JsArray.of(1.0, 4.0)), 3.0, Boolean.FALSE}));
    JsHelper.assertDeep(Errors.NA, LookupReference.HLOOKUP(new Object[] {"jI", JsArray.of(JsArray.of("jim", "jam"), JsArray.of(1.0, 4.0)), 3.0, Boolean.FALSE}));
    JsHelper.assertDeep("jam", LookupReference.HLOOKUP(new Object[] {0.0, JsArray.of(JsArray.of(1.0, 0.0), JsArray.of("jim", "jam")), 2.0, Boolean.FALSE}));
    JsHelper.assertDeep("jim", LookupReference.HLOOKUP(new Object[] {0.0, JsArray.of(JsArray.of(0.0, 1.0), JsArray.of("jim", "jam")), 2.0}));
    JsHelper.assertDeep("B", LookupReference.HLOOKUP(new Object[] {1.4, JsArray.of(JsArray.of(0.0, 1.0, 2.0, 1.0), JsArray.of("A", "B", "C", "D")), 2.0}));
    JsHelper.assertDeep(Errors.NA, LookupReference.HLOOKUP(new Object[] {1.4, JsArray.of(JsArray.of(0.0, 1.0, 2.0, 1.0), JsArray.of("A", "B", "C", "D")), 2.0, Boolean.FALSE}));
  }

  @Test
  void lookup_Reference_LOOKUP_without_a_resultArray_should_return_the_nearest_value() {
    JsHelper.assertDeep(0.2, LookupReference.LOOKUP(new Object[] {0.21, JsArray.of(JsArray.of(0.1, 0.2, 0.3, 0.2))}));
  }

  @Test
  void lookup_Reference_INDEX_Array_form_and_a_one_dimension_Range_should_return_the_value() {
    JsHelper.assertDeep("8", LookupReference.INDEX(new Object[] {JsArray.of("1", "2", "3", "5", "8"), 1.0, 5.0}));
  }

  @Test
  void lookup_Reference_INDEX_Array_form_and_a_one_dimension_Range_should_return_the_correct_value_in_case_second_parameter_is_omitted() {
  }

  @Test
  void lookup_Reference_INDEX_Array_form_and_a_one_dimension_Range_should_throw_an_error_if_row_or_column_number_is_out_of_range() {
  }

  @Test
  void lookup_Reference_INDEX_Array_form_and_a_one_dimension_Range_should_throw_an_error_in_case_of_error_or_empty_inputs() {
    JsHelper.assertDeep(Errors.VALUE, LookupReference.INDEX(new Object[] {Undefined.VALUE, 2.0, 4.0}));
    JsHelper.assertDeep(Errors.REF, LookupReference.INDEX(new Object[] {Errors.REF, 2.0, 4.0}));
  }

  @Test
  void lookup_Reference_INDEX_Array_form_and_two_dimensions_Range_should_return_the_correct_value() {
    JsHelper.assertDeep("Apple", LookupReference.INDEX(new Object[] {JsArray.of(JsArray.of("Banana"), JsArray.of("Apple")), 2.0}));
  }

  @Test
  void lookup_Reference_INDEX_Array_form_and_two_dimensions_Range_should_throw_an_error_if_row_or_column_number_is_out_of_range() {
  }

  @Test
  void lookup_Reference_HSTACK_args_array_otherArrays__should_append_horizontally_array_s_in_order_single_array_provided_should_return_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2"), JsArray.of("ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8")), LookupReference.HSTACK(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2"), JsArray.of("ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6"), JsArray.of("ITEM_7", "ITEM_8"))}));
  }

  @Test
  void lookup_Reference_HSTACK_args_array_otherArrays__should_append_horizontally_array_s_in_order_many_arrays_provided_with_same_row_size() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", 1.0, 2.0, 3.0, 4.0), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6", 5.0, 6.0, 7.0, 8.0)), LookupReference.HSTACK(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), JsArray.of(JsArray.of(1.0, 2.0, 3.0, 4.0), JsArray.of(5.0, 6.0, 7.0, 8.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, "A", "B", "ITEM_1"), JsArray.of(3.0, 4.0, "C", "D", "ITEM_2"), JsArray.of(5.0, 6.0, "E", "F", "ITEM_3")), LookupReference.HSTACK(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0), JsArray.of(5.0, 6.0)), JsArray.of(JsArray.of("A", "B"), JsArray.of("C", "D"), JsArray.of("E", "F")), JsArray.of(JsArray.of("ITEM_1"), JsArray.of("ITEM_2"), JsArray.of("ITEM_3"))}));
  }

  @Test
  void lookup_Reference_HSTACK_args_array_otherArrays__should_append_horizontally_array_s_in_order_empty_cells_are_replaced_by_0s() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, 0.0, "ITEM_1", "A", "B", "X"), JsArray.of(3.0, 0.0, "ITEM_2", 0.0, 0.0, "D", "Y"), JsArray.of(5.0, 6.0, "ITEM_3", 0.0, "E", "F", "Z")), LookupReference.HSTACK(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, null), JsArray.of(5.0, 6.0)), JsArray.of(JsArray.of(Undefined.VALUE, "ITEM_1"), JsArray.of("ITEM_2", null), JsArray.of("ITEM_3", null)), JsArray.of(JsArray.of("A", "B"), JsArray.of(Undefined.VALUE, "D"), JsArray.of("E", "F")), JsArray.of(JsArray.of("X"), JsArray.of("Y"), JsArray.of("Z"))}));
  }

  @Test
  void lookup_Reference_HSTACK_args_array_otherArrays__Error_handler_when_many_arrays_provided_with_non_same_row_size_pad_with_N_A_on_bottom() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, "A", "B", "C", Errors.VALUE), JsArray.of(3.0, 4.0, "D", "E", "F", Errors.NA), JsArray.of(5.0, 6.0, Errors.NA, Errors.NA, Errors.NA, Errors.NA)), LookupReference.HSTACK(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0), JsArray.of(5.0, 6.0)), JsArray.of(JsArray.of("A", "B", "C"), JsArray.of("D", "E", "F")), JsArray.of(JsArray.of(Errors.VALUE))}));
  }

  @Test
  void lookup_Reference_VSTACK_args_array_otherArrays__should_append_vertically_array_s_in_order_single_array_provided_should_return_array() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8")), LookupReference.VSTACK(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3", "ITEM_4"), JsArray.of("ITEM_5", "ITEM_6", "ITEM_7", "ITEM_8"))}));
  }

  @Test
  void lookup_Reference_VSTACK_args_array_otherArrays__should_append_vertically_array_s_in_order_many_arrays_provided_with_same_column_size() {
    JsHelper.assertDeep(JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6"), JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0)), LookupReference.VSTACK(new Object[] {JsArray.of(JsArray.of("ITEM_1", "ITEM_2", "ITEM_3"), JsArray.of("ITEM_4", "ITEM_5", "ITEM_6")), JsArray.of(JsArray.of(1.0, 2.0, 3.0), JsArray.of(4.0, 5.0, 6.0), JsArray.of(7.0, 8.0, 9.0))}));
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0), JsArray.of(5.0, 6.0), JsArray.of("A", "B"), JsArray.of("C", "D"), JsArray.of("X", "Y")), LookupReference.VSTACK(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0), JsArray.of(5.0, 6.0)), JsArray.of(JsArray.of("A", "B"), JsArray.of("C", "D")), JsArray.of(JsArray.of("X", "Y"))}));
  }

  @Test
  void lookup_Reference_VSTACK_args_array_otherArrays__should_append_vertically_array_s_in_order_empty_cells_are_replaced_by_0s() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 0.0), JsArray.of(5.0, 6.0), JsArray.of(0.0, "ITEM_1"), JsArray.of("ITEM_2", 0.0), JsArray.of("A", "B"), JsArray.of(0.0, "D"), JsArray.of("X", "Y")), LookupReference.VSTACK(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, null), JsArray.of(5.0, 6.0)), JsArray.of(JsArray.of(Undefined.VALUE, "ITEM_1"), JsArray.of("ITEM_2", null)), JsArray.of(JsArray.of("A", "B"), JsArray.of(Undefined.VALUE, "D")), JsArray.of(JsArray.of("X", "Y"))}));
  }

  @Test
  void lookup_Reference_VSTACK_args_array_otherArrays__Error_handler_when_many_arrays_provided_with_non_same_column_size_pad_with_N_A_on_right() {
    JsHelper.assertDeep(JsArray.of(JsArray.of(1.0, 2.0, Errors.NA), JsArray.of(3.0, 4.0, Errors.NA), JsArray.of(5.0, 6.0, Errors.NA), JsArray.of("A", "B", "C"), JsArray.of("D", "E", "F"), JsArray.of(Errors.VALUE, Errors.NA, Errors.NA)), LookupReference.VSTACK(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0), JsArray.of(5.0, 6.0)), JsArray.of(JsArray.of("A", "B", "C"), JsArray.of("D", "E", "F")), JsArray.of(JsArray.of(Errors.VALUE))}));
  }

}