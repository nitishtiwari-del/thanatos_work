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

/** The tests ported from statistical.js. */
final class StatisticalTest {

  @Test
  void statistical_AVEDEV() {
    JsHelper.assertDeep(Errors.NUM, Statistical.AVEDEV(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(0.0, Statistical.AVEDEV(new Object[] {2.0, Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Statistical.AVEDEV(new Object[] {Errors.NA}));
    JsHelper.assertClose(4.5, Statistical.AVEDEV(new Object[] {2.0, 4.0, 8.0, 16.0}), 1e-9);
    JsHelper.assertClose(4.5, Statistical.AVEDEV(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0)}), 1e-9);
    JsHelper.assertClose(4.5, Statistical.AVEDEV(new Object[] {JsArray.of(2.0, 4.0), JsArray.of(8.0, 16.0)}), 1e-9);
    JsHelper.assertClose(4.5, Statistical.AVEDEV(new Object[] {JsArray.of(JsArray.of(2.0, 4.0), JsArray.of(8.0, 16.0))}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.AVEDEV(new Object[] {JsArray.of(2.0, "invalid"), JsArray.of(8.0, 16.0)}));
  }

  @Test
  void statistical_AVERAGE() {
    JsHelper.assertDeep(Errors.DIV0, Statistical.AVERAGE(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(2.0, Statistical.AVERAGE(new Object[] {2.0, Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Statistical.AVERAGE(new Object[] {Errors.NA}));
    JsHelper.assertClose(7.5, Statistical.AVERAGE(new Object[] {2.0, 4.0, 8.0, 16.0}), 1e-9);
    JsHelper.assertClose(7.5, Statistical.AVERAGE(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0)}), 1e-9);
    JsHelper.assertClose(7.5, Statistical.AVERAGE(new Object[] {JsArray.of(2.0, 4.0), JsArray.of(8.0, 16.0)}), 1e-9);
    JsHelper.assertClose(7.5, Statistical.AVERAGE(new Object[] {JsArray.of(JsArray.of(2.0, 4.0), JsArray.of(8.0, 16.0))}), 1e-9);
    JsHelper.assertClose(7.5, Statistical.AVERAGE(new Object[] {JsArray.of(JsArray.of(2.0, 4.0), JsArray.of(8.0, 16.0), JsArray.of(Boolean.TRUE, Boolean.FALSE))}), 1e-9);
  }

  @Test
  void statistical_AVERAGEA() {
    JsHelper.assertDeep(Errors.DIV0, Statistical.AVERAGEA(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(2.0, Statistical.AVERAGEA(new Object[] {2.0, Undefined.VALUE, Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Statistical.AVERAGEA(new Object[] {Errors.NA}));
    JsHelper.assertClose(7.5, Statistical.AVERAGEA(new Object[] {2.0, 4.0, 8.0, 16.0}), 1e-9);
    JsHelper.assertClose(7.5, Statistical.AVERAGEA(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0)}), 1e-9);
    JsHelper.assertClose(7.5, Statistical.AVERAGEA(new Object[] {JsArray.of(2.0, 4.0), JsArray.of(8.0, 16.0)}), 1e-9);
    JsHelper.assertClose(3.5, Statistical.AVERAGEA(new Object[] {JsArray.of(2.0, 4.0), JsArray.of(6.0, 8.0), JsArray.of(Boolean.TRUE, Boolean.FALSE)}), 1e-9);
    JsHelper.assertClose(2.625, Statistical.AVERAGEA(new Object[] {JsArray.of(2.0, 4.0), JsArray.of(6.0, 8.0), JsArray.of(Boolean.TRUE, Boolean.FALSE), JsArray.of("a", "b")}), 1e-9);
  }

  @Test
  void statistical_AVERAGEIF() {
    JsHelper.assertDeep(12.0, Statistical.AVERAGEIF(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), ">5"}));
    JsHelper.assertDeep(7.5, Statistical.AVERAGEIF(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), "*"}));
    JsHelper.assertClose(3.5, Statistical.AVERAGEIF(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), ">5", JsArray.of(1.0, 2.0, 3.0, 4.0)}), 1e-9);
    JsHelper.assertClose(3.5, Statistical.AVERAGEIF(new Object[] {JsArray.of(JsArray.of(2.0, 4.0), JsArray.of(8.0, 16.0)), ">5", JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0))}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.AVERAGEIF(new Object[] {JsArray.of(2.0, 4.0, "invalid", 16.0), ">5"}));
    JsHelper.assertDeep(Errors.NA, Statistical.AVERAGEIF(new Object[0]));
  }

  @Test
  void statistical_AVERAGEIFS() {
    JsHelper.assertDeep(12.0, Statistical.AVERAGEIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), ">2"}));
    JsHelper.assertDeep(7.5, Statistical.AVERAGEIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), "*"}));
    JsHelper.assertDeep(12.0, Statistical.AVERAGEIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), ">2", JsArray.of(1.0, 2.0, 3.0, 4.0), ">2"}));
    JsHelper.assertDeep(0.0, Statistical.AVERAGEIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), ">2", JsArray.of(1.0, 1.0, 1.0, 1.0), ">2"}));
    JsHelper.assertDeep(12.0, Statistical.AVERAGEIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), ">2", JsArray.of(1.0, 1.0, 1.0, 1.0), "*"}));
  }

  @Test
  void statistical_BETA_DIST() {
    JsHelper.assertClose(0.6854705810117458, Statistical.BETA_DIST(new Object[] {2.0, 8.0, 10.0, Boolean.TRUE, 1.0, 3.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.BETA_DIST(new Object[] {2.0, 8.0, 10.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.BETA_DIST(new Object[] {2.0, 8.0, "invalid", 1.0, 3.0}));
  }

  @Test
  void statistical_BETA_INV() {
    JsHelper.assertClose(1.9999999999999998, Statistical.BETA_INV(new Object[] {0.6854705810117458, 8.0, 10.0, 1.0, 3.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.BETA_INV(new Object[] {0.6854705810117458, "invalid", 10.0, 1.0, 3.0}));
  }

  @Test
  void statistical_BINOM_DIST() {
    JsHelper.assertClose(0.205078125, Statistical.BINOM_DIST(new Object[] {6.0, 10.0, 0.5, Boolean.FALSE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.BINOM_DIST(new Object[] {6.0, "invalid", 0.5, Boolean.FALSE}));
  }

  @Test
  void statistical_BINOM_DIST_RANGE() {
    JsHelper.assertClose(0.08397496742904752, Statistical.BINOM_DIST_RANGE(new Object[] {60.0, 0.75, 48.0}), 1e-9);
    JsHelper.assertClose(0.5236297934718873, Statistical.BINOM_DIST_RANGE(new Object[] {60.0, 0.75, 45.0, 50.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.BINOM_DIST_RANGE(new Object[] {60.0, 0.75, "invalid", 50.0}));
  }

  @Test
  void statistical_BINOM_INV() {
    JsHelper.assertDeep(4.0, Statistical.BINOM_INV(new Object[] {6.0, 0.5, 0.75}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.BINOM_INV(new Object[] {6.0, "invalid", 0.75}));
  }

  @Test
  void statistical_CHISQ_DIST() {
    JsHelper.assertClose(0.5204998778130242, Statistical.CHISQ_DIST(new Object[] {0.5, 1.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.CHISQ_DIST(new Object[] {0.5, "invalid", Boolean.TRUE}));
  }

  @Test
  void statistical_CHISQ_DIST_RT() {
    JsHelper.assertDeep(Errors.NA, Statistical.CHISQ_DIST_RT(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.CHISQ_DIST_RT(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.CHISQ_DIST_RT(new Object[] {-3.0, 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.CHISQ_DIST_RT(new Object[] {"hello", 4.0}));
    JsHelper.assertClose(0.5578254, Statistical.CHISQ_DIST_RT(new Object[] {3.0, 4.0}), 1e-6);
  }

  @Test
  void statistical_CHISQ_INV() {
    JsHelper.assertClose(3.283020286473263, Statistical.CHISQ_INV(new Object[] {0.93, 1.0}), 1e-9);
    JsHelper.assertClose(1.83258146374831, Statistical.CHISQ_INV(new Object[] {0.6, 2.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.CHISQ_INV(new Object[] {0.6, "invalid"}));
  }

  @Test
  void statistical_CHISQ_INV_RT() {
    JsHelper.assertDeep(Errors.NA, Statistical.CHISQ_INV_RT(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.CHISQ_INV_RT(new Object[] {0.5}));
    JsHelper.assertDeep(Errors.NUM, Statistical.CHISQ_INV_RT(new Object[] {-1.0, 2.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.CHISQ_INV_RT(new Object[] {0.4, 0.5}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.CHISQ_INV_RT(new Object[] {0.5, "hello"}));
    JsHelper.assertClose(6.210757195, Statistical.CHISQ_INV_RT(new Object[] {0.4, 6.0}), 1e-9);
  }

  @Test
  void statistical_CHISQ_TEST() {
    JsHelper.assertDeep(Errors.NA, Statistical.CHISQ_TEST(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.CHISQ_TEST(new Object[] {JsArray.of(58.0, 11.0, 10.0, 35.0, 25.0, 23.0)}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.CHISQ_TEST(new Object[] {JsArray.of(58.0, 11.0, 10.0, 35.0, 25.0, 23.0), "a"}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.CHISQ_TEST(new Object[] {JsArray.of(58.0, 11.0, 10.0, 35.0, 25.0, 23.0), JsArray.of(45.35, 17.56, 16.09, 47.65, 18.44)}));
    JsHelper.assertDeep(0.006376, Statistical.CHISQ_TEST(new Object[] {JsArray.of(58.0, 11.0, 10.0, 35.0, 25.0, 23.0), JsArray.of(45.35, 17.56, 16.09, 47.65, 18.44, 16.91)}));
    JsHelper.assertDeep(0.000308, Statistical.CHISQ_TEST(new Object[] {JsArray.of(JsArray.of(58.0, 35.0), JsArray.of(11.0, 25.0), JsArray.of(10.0, 23.0)), JsArray.of(JsArray.of(45.35, 47.65), JsArray.of(17.56, 18.44), JsArray.of(16.09, 16.91))}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.CHISQ_TEST(new Object[] {JsArray.of(JsArray.of(58.0, 35.0), JsArray.of(11.0, 25.0), JsArray.of(10.0, 23.0)), JsArray.of(JsArray.of(45.35), JsArray.of(17.56, 18.44), JsArray.of(16.09, 16.91))}));
  }

  @Test
  void statistical_CONFIDENCE_NORM() {
    JsHelper.assertClose(0.6929519121748391, Statistical.CONFIDENCE_NORM(new Object[] {0.05, 2.5, 50.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.CONFIDENCE_NORM(new Object[] {0.05, "invalid", 50.0}));
  }

  @Test
  void statistical_CONFIDENCE_T() {
    JsHelper.assertClose(0.28419685015290463, Statistical.CONFIDENCE_T(new Object[] {0.05, 1.0, 50.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.CONFIDENCE_T(new Object[] {0.05, 1.0, "invalid"}));
  }

  @Test
  void statistical_CORREL() {
    JsHelper.assertClose(0.9970544855015815, Statistical.CORREL(new Object[] {JsArray.of(3.0, 2.0, 4.0, 5.0, 6.0), JsArray.of(9.0, 7.0, 12.0, 15.0, 17.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.CORREL(new Object[] {JsArray.of(3.0, 2.0, 4.0, 5.0, 6.0), JsArray.of(9.0, 7.0, 12.0, "invalid", 17.0)}));
  }

  @Test
  void statistical_COUNT() {
    JsHelper.assertDeep(0.0, Statistical.COUNT(new Object[0]));
    JsHelper.assertDeep(0.0, Statistical.COUNT(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(0.0, Statistical.COUNT(new Object[] {Errors.NA}));
    JsHelper.assertDeep(4.0, Statistical.COUNT(new Object[] {1.0, 2.0, 3.0, 4.0}));
    JsHelper.assertDeep(3.0, Statistical.COUNT(new Object[] {1.0, 2.0, Errors.DIV0, 4.0}));
    JsHelper.assertDeep(4.0, Statistical.COUNT(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0)}));
    JsHelper.assertDeep(4.0, Statistical.COUNT(new Object[] {JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0)}));
    JsHelper.assertDeep(4.0, Statistical.COUNT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 4.0))}));
    JsHelper.assertDeep(4.0, Statistical.COUNT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(3.0, 2.0), JsArray.of(null, null))}));
    JsHelper.assertDeep(2.0, Statistical.COUNT(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of("a", "b"), JsArray.of(null, null))}));
  }

  @Test
  void statistical_COUNTA() {
    JsHelper.assertDeep(0.0, Statistical.COUNTA(new Object[0]));
    JsHelper.assertDeep(0.0, Statistical.COUNTA(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(1.0, Statistical.COUNTA(new Object[] {Errors.NA}));
    JsHelper.assertDeep(3.0, Statistical.COUNTA(new Object[] {1.0, 2.0, Errors.DIV0}));
    JsHelper.assertDeep(4.0, Statistical.COUNTA(new Object[] {1.0, null, 3.0, "a", "", "c"}));
    JsHelper.assertDeep(4.0, Statistical.COUNTA(new Object[] {JsArray.of(1.0, null, 3.0, "a", "", "c")}));
    JsHelper.assertDeep(4.0, Statistical.COUNTA(new Object[] {JsArray.of(1.0, null, 3.0), JsArray.of("a", "", "c")}));
    JsHelper.assertDeep(4.0, Statistical.COUNTA(new Object[] {JsArray.of(JsArray.of(1.0, null, 3.0), JsArray.of("a", "", "c"))}));
  }

  @Test
  void statistical_COUNTBLANK() {
    JsHelper.assertDeep(0.0, Statistical.COUNTBLANK(new Object[0]));
    JsHelper.assertDeep(1.0, Statistical.COUNTBLANK(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(0.0, Statistical.COUNTBLANK(new Object[] {Errors.NA}));
    JsHelper.assertDeep(0.0, Statistical.COUNTBLANK(new Object[] {1.0, 2.0, Errors.DIV0}));
    JsHelper.assertDeep(2.0, Statistical.COUNTBLANK(new Object[] {1.0, null, 3.0, "a", "", "c"}));
    JsHelper.assertDeep(2.0, Statistical.COUNTBLANK(new Object[] {JsArray.of(1.0, null, 3.0, "a", "", "c")}));
    JsHelper.assertDeep(2.0, Statistical.COUNTBLANK(new Object[] {JsArray.of(1.0, null, 3.0), JsArray.of("a", "", "c")}));
    JsHelper.assertDeep(2.0, Statistical.COUNTBLANK(new Object[] {JsArray.of(JsArray.of(1.0, null, 3.0), JsArray.of("a", "", "c"))}));
  }

  @Test
  void statistical_COUNTIF() {
    JsHelper.assertDeep(1.0, Statistical.COUNTIF(new Object[] {JsArray.of(Boolean.TRUE, Boolean.FALSE), "=1"}));
    JsHelper.assertDeep(0.0, Statistical.COUNTIF(new Object[] {JsArray.of(Undefined.VALUE), ">1"}));
    JsHelper.assertDeep(0.0, Statistical.COUNTIF(new Object[] {JsArray.of(Errors.NA), ">1"}));
    JsHelper.assertDeep(1.0, Statistical.COUNTIF(new Object[] {JsArray.of(1.0, null, 3.0, "a", ""), ">1"}));
    JsHelper.assertDeep(0.0, Statistical.COUNTIF(new Object[] {JsArray.of(1.0, null, "c", "a", ""), ">1"}));
    JsHelper.assertDeep(2.0, Statistical.COUNTIF(new Object[] {JsArray.of(JsArray.of(1.0, null, 3.0), JsArray.of("a", 4.0, "c")), ">1"}));
    JsHelper.assertDeep(2.0, Statistical.COUNTIF(new Object[] {JsArray.of(JsArray.of(1.0, null, "a"), JsArray.of("a", 4.0, "c")), "a"}));
    JsHelper.assertDeep(6.0, Statistical.COUNTIF(new Object[] {JsArray.of(JsArray.of(1.0, null, "a"), JsArray.of("a", 4.0, "c")), "*"}));
  }

  @Test
  void statistical_COUNTIFS() {
    JsHelper.assertDeep(0.0, Statistical.COUNTIFS(new Object[] {JsArray.of(Undefined.VALUE), ">1"}));
    JsHelper.assertDeep(0.0, Statistical.COUNTIFS(new Object[] {JsArray.of(Errors.NA), ">1"}));
    JsHelper.assertDeep(1.0, Statistical.COUNTIFS(new Object[] {JsArray.of(1.0, null, 3.0, "a", ""), ">1"}));
    JsHelper.assertDeep(0.0, Statistical.COUNTIFS(new Object[] {JsArray.of(1.0, null, "c", "a", ""), ">1"}));
    JsHelper.assertDeep(2.0, Statistical.COUNTIFS(new Object[] {JsArray.of(JsArray.of(1.0, null, 3.0), JsArray.of("a", 4.0, "c")), ">1"}));
    JsHelper.assertDeep(2.0, Statistical.COUNTIFS(new Object[] {JsArray.of(JsArray.of(1.0, null, "a"), JsArray.of("a", 4.0, "c")), "a"}));
    JsHelper.assertDeep(1.0, Statistical.COUNTIFS(new Object[] {JsArray.of(1.0, null), "1", JsArray.of(2.0, null), "2"}));
    JsHelper.assertDeep(0.0, Statistical.COUNTIFS(new Object[] {JsArray.of(1.0, null), "1", JsArray.of(null, 2.0), "2"}));
    JsHelper.assertDeep(1.0, Statistical.COUNTIFS(new Object[] {JsArray.of(1.0, null), "1", JsArray.of(null, 2.0), "*"}));
    JsHelper.assertDeep(2.0, Statistical.COUNTIFS(new Object[] {JsArray.of(1.0, null), "*", JsArray.of(null, 2.0), "*"}));
    JsHelper.assertDeep(1.0, Statistical.COUNTIFS(new Object[] {JsArray.of(JsArray.of(1.0), JsArray.of(null)), "1", JsArray.of(JsArray.of(2.0), JsArray.of(1.0)), "2"}));
  }

  @Test
  void statistical_COVARIANCE_P() {
    JsHelper.assertClose(5.2, Statistical.COVARIANCE_P(new Object[] {JsArray.of(3.0, 2.0, 4.0, 5.0, 6.0), JsArray.of(9.0, 7.0, 12.0, 15.0, 17.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.COVARIANCE_P(new Object[] {JsArray.of(3.0, 2.0, 4.0, 5.0, 6.0), JsArray.of(9.0, "invalid", 12.0, 15.0, 17.0)}));
  }

  @Test
  void statistical_COVARIANCE_S() {
    JsHelper.assertClose(9.666666666666668, Statistical.COVARIANCE_S(new Object[] {JsArray.of(2.0, 4.0, 8.0), JsArray.of(5.0, 11.0, 12.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.COVARIANCE_S(new Object[] {JsArray.of(2.0, 4.0, 8.0), JsArray.of(5.0, "invalid", 12.0)}));
  }

  @Test
  void statistical_DEVSQ() {
    JsHelper.assertDeep(48.0, Statistical.DEVSQ(new Object[] {JsArray.of(4.0, 5.0, 8.0, 7.0, 11.0, 4.0, 3.0)}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.DEVSQ(new Object[] {JsArray.of(4.0, 5.0, 8.0, 7.0, "invalid", 4.0, 3.0)}));
  }

  @Test
  void statistical_EXPON_DIST() {
    JsHelper.assertClose(0.8646647167633873, Statistical.EXPON_DIST(new Object[] {0.2, 10.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(1.353352832366127, Statistical.EXPON_DIST(new Object[] {0.2, 10.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.EXPON_DIST(new Object[] {0.2, "invalid", Boolean.FALSE}));
  }

  @Test
  void statistical_F_DIST() {
    JsHelper.assertClose(0.0012237995987608916, Statistical.F_DIST(new Object[] {15.20686486, 6.0, 4.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(0.9899999999985833, Statistical.F_DIST(new Object[] {15.20686486, 6.0, 4.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.F_DIST(new Object[] {15.20686486, 6.0, "invalid", Boolean.FALSE}));
  }

  @Test
  void statistical_F_DIST_RT() {
    JsHelper.assertDeep(Errors.NA, Statistical.F_DIST_RT(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.F_DIST_RT(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.F_DIST_RT(new Object[] {-3.0, 6.0, 4.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.F_DIST_RT(new Object[] {4.0, -5.0, 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.F_DIST_RT(new Object[] {"hello", 6.0, 4.0}));
    JsHelper.assertClose(0.01, Statistical.F_DIST_RT(new Object[] {15.20686486, 6.0, 4.0}), 1e-3);
  }

  @Test
  void statistical_F_INV() {
    JsHelper.assertClose(0.10930991412457851, Statistical.F_INV(new Object[] {0.01, 6.0, 4.0}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, Statistical.F_INV(new Object[] {0.0, 6.0, 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.F_INV(new Object[] {0.0, "invalid", 4.0}));
  }

  @Test
  void statistical_F_INV_RT() {
    JsHelper.assertDeep(Errors.NA, Statistical.F_INV_RT(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.F_INV_RT(new Object[] {1.0, 2.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.F_INV_RT(new Object[] {-1.0, 6.0, 4.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.F_INV_RT(new Object[] {1.2, -5.0, 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.F_INV_RT(new Object[] {0.5, "hello", 4.0}));
    JsHelper.assertClose(15.20686486, Statistical.F_INV_RT(new Object[] {0.01, 6.0, 4.0}), 1e-8);
  }

  @Test
  void statistical_F_TEST() {
    JsHelper.assertDeep(Errors.NA, Statistical.F_TEST(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.F_TEST(new Object[] {"invalid", 100.0}));
    JsHelper.assertDeep(Errors.NA, Statistical.F_TEST(new Object[] {JsArray.of(1.0, 3.0, 5.0, 7.0, 9.0)}));
    JsHelper.assertDeep(Errors.DIV0, Statistical.F_TEST(new Object[] {JsArray.of(1.0, 3.0, 5.0, 7.0, 9.0), new JsArray()}));
    JsHelper.assertDeep(Errors.DIV0, Statistical.F_TEST(new Object[] {JsArray.of(1.0, 3.0, 5.0, 7.0, 9.0), JsArray.of(1.0)}));
    JsHelper.assertDeep(Errors.DIV0, Statistical.F_TEST(new Object[] {JsArray.of(1.0), JsArray.of(1.0, 3.0, 5.0, 7.0, 9.0)}));
    JsHelper.assertDeep(Errors.DIV0, Statistical.F_TEST(new Object[] {JsArray.of(1.0), JsArray.of(1.0)}));
    JsHelper.assertClose(1.282, Statistical.F_TEST(new Object[] {JsArray.of(1.0, 3.0, 5.0, 7.0, 9.0), JsArray.of(5.0, 9.0, 3.0, 8.0, 3.0)}), 1e-3);
    JsHelper.assertClose(0.1497, Statistical.F_TEST(new Object[] {JsArray.of(4.0, 2.0, 5.0, 1.0, 3.0), JsArray.of(8.0, 3.0, 9.0, 0.0, 1.0)}), 1e-4);
  }

  @Test
  void statistical_FISHER() {
    JsHelper.assertClose(0.9729550745276566, Statistical.FISHER(new Object[] {0.75}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.FISHER(new Object[] {"invalid"}));
  }

  @Test
  void statistical_FISHERINV() {
    JsHelper.assertClose(0.75, Statistical.FISHERINV(new Object[] {0.9729550745276566}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.FISHERINV(new Object[] {"invalid"}));
  }

  @Test
  void statistical_FORECAST() {
    JsHelper.assertClose(10.607253086419755, Statistical.FORECAST(new Object[] {30.0, JsArray.of(6.0, 7.0, 9.0, 15.0, 21.0), JsArray.of(20.0, 28.0, 31.0, 38.0, 40.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.FORECAST(new Object[] {30.0, JsArray.of(6.0, 7.0, "invalid", 15.0, 21.0), JsArray.of(20.0, 28.0, 31.0, 38.0, 40.0)}));
  }

  @Test
  void statistical_FREQUENCY() {
    JsHelper.assertDeep(JsArray.of(1.0, 2.0, 4.0, 2.0), Statistical.FREQUENCY(new Object[] {JsArray.of(79.0, 85.0, 78.0, 85.0, 50.0, 81.0, 95.0, 88.0, 97.0), JsArray.of(70.0, 79.0, 89.0)}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.FREQUENCY(new Object[] {JsArray.of(79.0, 85.0, 78.0, 85.0, 50.0, 81.0, "invalid", 88.0, 97.0), JsArray.of(70.0, 79.0, 89.0)}));
  }

  @Test
  void statistical_GAMMA() {
    JsHelper.assertClose(1.3293403919101043, Statistical.GAMMA(new Object[] {2.5}), 1e-9);
    JsHelper.assertClose(0.26786611734776916, Statistical.GAMMA(new Object[] {-3.75}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, Statistical.GAMMA(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.GAMMA(new Object[] {-2.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMA(new Object[] {"invalid"}));
  }

  @Test
  void statistical_GAMMA_DIST() {
    JsHelper.assertDeep(Errors.NA, Statistical.GAMMA_DIST(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NA, Statistical.GAMMA_DIST(new Object[] {1.0, 9.0, 2.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMA_DIST(new Object[] {-1.0, 9.0, 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMA_DIST(new Object[] {1.0, -9.0, 2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMA_DIST(new Object[] {1.0, 9.0, -2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMA_DIST(new Object[] {"invalid", 9.0, -2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMA_DIST(new Object[] {1.0, "invalid", -2.0, Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMA_DIST(new Object[] {1.0, 9.0, "invalid", Boolean.TRUE}));
    JsHelper.assertClose(0.068094, Statistical.GAMMA_DIST(new Object[] {10.00001131, 9.0, 2.0, Boolean.TRUE}), 1e-6);
    JsHelper.assertClose(0.03263913, Statistical.GAMMA_DIST(new Object[] {10.00001131, 9.0, 2.0, Boolean.FALSE}), 1e-9);
  }

  @Test
  void statistical_GAMMA_INV() {
    JsHelper.assertDeep(Errors.NA, Statistical.GAMMA_INV(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NA, Statistical.GAMMA_INV(new Object[] {1.0, 9.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.GAMMA_INV(new Object[] {-1.0, 9.0, 2.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.GAMMA_INV(new Object[] {1.0, -9.0, 2.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.GAMMA_INV(new Object[] {1.0, 9.0, -2.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMA_INV(new Object[] {"hello", 9.0, 2.0}));
    JsHelper.assertClose(10.000011, Statistical.GAMMA_INV(new Object[] {0.068094, 9.0, 2.0}), 1e-6);
  }

  @Test
  void statistical_GAMMALN() {
    JsHelper.assertClose(1.7917594692280547, Statistical.GAMMALN(new Object[] {4.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMALN(new Object[] {"invalid"}));
  }

  @Test
  void statistical_GAMMALN_PRECISE() {
    JsHelper.assertDeep(Errors.NA, Statistical.GAMMALN_PRECISE(new Object[0]));
    JsHelper.assertDeep(Errors.NUM, Statistical.GAMMALN_PRECISE(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.GAMMALN_PRECISE(new Object[] {-1.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAMMALN_PRECISE(new Object[] {"string"}));
    JsHelper.assertClose(2.453736571, Statistical.GAMMALN_PRECISE(new Object[] {4.5}), 1e-6);
  }

  @Test
  void statistical_GAUSS() {
    JsHelper.assertClose(0.4772498680518208, Statistical.GAUSS(new Object[] {2.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.GAUSS(new Object[] {"invalid"}));
  }

  @Test
  void statistical_GEOMEAN() {
    JsHelper.assertClose(5.476986969656962, Statistical.GEOMEAN(new Object[] {JsArray.of(4.0, 5.0, 8.0, 7.0, 11.0, 4.0, 3.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.GEOMEAN(new Object[] {JsArray.of(4.0, 5.0, 8.0, 7.0, "invalid", 4.0, 3.0)}));
  }

  @Test
  void statistical_GROWTH_should_compute_values_along_an_exponential_trend() {
  }

  @Test
  void statistical_GROWTH_if_known_x_is_omitted_it_is_assumed_to_be_the_array_1_2_3_that_is_the_same_size_as_known_y_should_compute_values_along_an_exponential_trend() {
  }

  @Test
  void statistical_GROWTH_if_new_x_is_omitted_it_is_assumed_to_be_the_same_as_known_x_should_compute_values_along_an_exponential_trend() {
  }

  @Test
  void statistical_GROWTH_should_work_with_array_like_column_notation() {
  }

  @Test
  void statistical_GROWTH_should_work_with_array_like_row_notation() {
  }

  @Test
  void statistical_GROWTH_should_accept_non_array_value_for_new_x() {
  }

  @Test
  void statistical_GROWTH_should_throw_an_error_with_invalid_parameters() {
  }

  @Test
  void statistical_HARMEAN() {
    JsHelper.assertClose(5.028375962061728, Statistical.HARMEAN(new Object[] {JsArray.of(4.0, 5.0, 8.0, 7.0, 11.0, 4.0, 3.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.HARMEAN(new Object[] {JsArray.of(4.0, 5.0, 8.0, 7.0, "invalid", 4.0, 3.0)}));
  }

  @Test
  void statistical_HYPGEOM_DIST() {
    JsHelper.assertClose(0.46542827657378744, Statistical.HYPGEOM_DIST(new Object[] {1.0, 4.0, 8.0, 20.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(0.3632610939112487, Statistical.HYPGEOM_DIST(new Object[] {1.0, 4.0, 8.0, 20.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.HYPGEOM_DIST(new Object[] {1.0, "invalid", 8.0, 20.0, Boolean.FALSE}));
  }

  @Test
  void statistical_INTERCEPT() {
    JsHelper.assertClose(0.04838709677419217, Statistical.INTERCEPT(new Object[] {JsArray.of(2.0, 3.0, 9.0, 1.0, 8.0), JsArray.of(6.0, 5.0, 11.0, 7.0, 5.0)}), 1e-9);
    JsHelper.assertDeep(Errors.NA, Statistical.INTERCEPT(new Object[] {JsArray.of(1.0, 2.0, 3.0), JsArray.of(1.0, 2.0, 3.0, 4.0)}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.INTERCEPT(new Object[] {JsArray.of(1.0, 2.0, 3.0), JsArray.of(1.0, "invalid", 3.0, 4.0)}));
  }

  @Test
  void statistical_KURT() {
    JsHelper.assertClose(-0.15179963720841627, Statistical.KURT(new Object[] {JsArray.of(3.0, 4.0, 5.0, 2.0, 3.0, 4.0, 5.0, 6.0, 4.0, 7.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.KURT(new Object[] {JsArray.of(3.0, 4.0, 5.0, 2.0, "invalid", 4.0, 5.0, 6.0, 4.0, 7.0)}));
  }

  @Test
  void statistical_LARGE_should_return_the_k_th_largest_value_in_a_data_set() {
    JsHelper.assertDeep(5.0, Statistical.LARGE(new Object[] {JsArray.of(1.0, 3.0, 2.0, 5.0, 4.0), 1.0}));
    JsHelper.assertDeep(3.0, Statistical.LARGE(new Object[] {JsArray.of(1.0, 3.0, 2.0, 5.0, 4.0), 3.0}));
  }

  @Test
  void statistical_LARGE_should_throw_an_error_in_case_of_malformed_parameters() {
    JsHelper.assertDeep(Errors.VALUE, Statistical.LARGE(new Object[] {JsArray.of(3.0, 5.0, 3.0), -3.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.LARGE(new Object[] {JsArray.of(3.0, 5.0, 3.0), 4.0}));
    JsHelper.assertDeep(Errors.DIV0, Statistical.LARGE(new Object[] {JsArray.of(1.0, 3.0, Errors.DIV0, 5.0, 4.0), 3.0}));
  }

  @Test
  void statistical_LARGE_should_ignore_invalid_values() {
    JsHelper.assertDeep(5.0, Statistical.LARGE(new Object[] {JsArray.of(1.0, 3.0, Undefined.VALUE, 5.0, 4.0), 1.0}));
    JsHelper.assertDeep(5.0, Statistical.LARGE(new Object[] {JsArray.of(1.0, 3.0, null, 5.0, 4.0), 1.0}));
    JsHelper.assertDeep(5.0, Statistical.LARGE(new Object[] {JsArray.of(1.0, 3.0, Boolean.TRUE, 5.0, 4.0), 1.0}));
    JsHelper.assertDeep(5.0, Statistical.LARGE(new Object[] {JsArray.of(1.0, 3.0, "string", 5.0, 4.0), 1.0}));
  }

  @Test
  void statistical_LINEST() {
    Object known_y = JsArray.of(1.0, 9.0, 5.0, 7.0);
    Object known_x = JsArray.of(0.0, 4.0, 2.0, 3.0);
    JsHelper.assertDeep(JsArray.of(2.0, 1.0), Statistical.LINEST(new Object[] {known_y, known_x}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.LINEST(new Object[] {known_y, "invalid"}));
  }

  @Test
  void statistical_LOGEST() {
    Object known_y = JsArray.of(1.0, 9.0, 5.0, 7.0);
    Object known_x = JsArray.of(0.0, 4.0, 2.0, 3.0);
    JsHelper.assertDeep(JsArray.of(1.751116, 1.194316), Statistical.LOGEST(new Object[] {known_y, known_x}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.LOGEST(new Object[] {known_y, "invalid"}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.LOGEST(new Object[] {known_y, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.LOGEST(new Object[] {known_y, Boolean.TRUE}));
  }

  @Test
  void statistical_LOGNORM_DIST() {
    JsHelper.assertClose(0.0390835557068005, Statistical.LOGNORM_DIST(new Object[] {4.0, 3.5, 1.2, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(0.01761759668181924, Statistical.LOGNORM_DIST(new Object[] {4.0, 3.5, 1.2, Boolean.FALSE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.LOGNORM_DIST(new Object[] {4.0, 3.5, "invalid", Boolean.FALSE}));
  }

  @Test
  void statistical_LOGNORM_INV() {
    JsHelper.assertClose(4.000000000000001, Statistical.LOGNORM_INV(new Object[] {0.0390835557068005, 3.5, 1.2}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.LOGNORM_INV(new Object[] {0.0390835557068005, "invalid", 1.2}));
  }

  @Test
  void statistical_MAX() {
    JsHelper.assertDeep(0.0, Statistical.MAX(new Object[0]));
    JsHelper.assertDeep(0.0, Statistical.MAX(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Statistical.MAX(new Object[] {Errors.NA}));
    JsHelper.assertClose(0.8, Statistical.MAX(new Object[] {JsArray.of(0.1, 0.2), JsArray.of(0.4, 0.8), JsArray.of(Boolean.TRUE, Boolean.FALSE)}), 1e-9);
    JsHelper.assertDeep(1.0, Statistical.MAX(new Object[] {JsArray.of(JsArray.of(0.0, 0.1, 0.2), JsArray.of(0.4, 0.8, 1.0), JsArray.of(Boolean.TRUE, Boolean.FALSE))}));
  }

  @Test
  void statistical_MAXA() {
    JsHelper.assertDeep(0.0, Statistical.MAXA(new Object[0]));
    JsHelper.assertDeep(0.0, Statistical.MAXA(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Statistical.MAXA(new Object[] {Errors.NA}));
    JsHelper.assertDeep(1.0, Statistical.MAXA(new Object[] {JsArray.of(0.1, 0.2), JsArray.of(0.4, 0.8), JsArray.of(Boolean.TRUE, Boolean.FALSE)}));
    JsHelper.assertDeep(1.0, Statistical.MAXA(new Object[] {JsArray.of(JsArray.of(0.1, 0.2), JsArray.of(0.4, 0.8), JsArray.of(Boolean.TRUE, Boolean.FALSE))}));
  }

  @Test
  void statistical_MAXIFS() {
    JsHelper.assertDeep(8.0, Statistical.MAXIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 4.0, 4.0, 1.0), ">2"}));
    JsHelper.assertDeep(16.0, Statistical.MAXIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 4.0, 4.0, 1.0), "*"}));
    JsHelper.assertDeep(8.0, Statistical.MAXIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 4.0, 4.0, 1.0), ">2", JsArray.of(1.0, 4.0, 4.0, 4.0), ">2"}));
    JsHelper.assertDeep(0.0, Statistical.MAXIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), ">2", JsArray.of(1.0, 1.0, 1.0, 1.0), ">2"}));
    JsHelper.assertDeep(16.0, Statistical.MAXIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), ">2", JsArray.of(1.0, 1.0, 1.0, 1.0), "*"}));
  }

  @Test
  void statistical_MEDIAN() {
    JsHelper.assertDeep(Errors.NUM, Statistical.MEDIAN(new Object[0]));
    JsHelper.assertDeep(Errors.NUM, Statistical.MEDIAN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Statistical.MEDIAN(new Object[] {Errors.NA}));
    JsHelper.assertDeep(3.0, Statistical.MEDIAN(new Object[] {1.0, 2.0, 3.0, 4.0, 5.0}));
    JsHelper.assertClose(3.5, Statistical.MEDIAN(new Object[] {1.0, 2.0, 3.0, 4.0, 5.0, 6.0}), 1e-9);
  }

  @Test
  void statistical_MIN() {
    JsHelper.assertDeep(0.0, Statistical.MIN(new Object[0]));
    JsHelper.assertDeep(0.0, Statistical.MIN(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Statistical.MIN(new Object[] {Errors.NA}));
    JsHelper.assertClose(0.1, Statistical.MIN(new Object[] {JsArray.of(0.1, 0.2), JsArray.of(0.4, 0.8), JsArray.of(Boolean.TRUE, Boolean.FALSE)}), 1e-9);
    JsHelper.assertDeep(0.0, Statistical.MIN(new Object[] {JsArray.of(0.0, 0.1, 0.2), JsArray.of(0.4, 0.8, 1.0), JsArray.of(Boolean.TRUE, Boolean.FALSE)}));
    JsHelper.assertDeep(0.0, Statistical.MIN(new Object[] {JsArray.of(JsArray.of(10.0, 0.0), JsArray.of(0.1, 0.2)), JsArray.of(JsArray.of(10.0, 0.4), JsArray.of(0.8, 1.0)), JsArray.of(JsArray.of(10.0, 10.0), JsArray.of(Boolean.TRUE, Boolean.FALSE))}));
  }

  @Test
  void statistical_MINA() {
    JsHelper.assertDeep(0.0, Statistical.MINA(new Object[0]));
    JsHelper.assertDeep(0.0, Statistical.MINA(new Object[] {Undefined.VALUE}));
    JsHelper.assertDeep(Errors.NA, Statistical.MINA(new Object[] {Errors.NA}));
    JsHelper.assertDeep(0.0, Statistical.MINA(new Object[] {JsArray.of(0.1, 0.2), JsArray.of(0.4, 0.8), JsArray.of(Boolean.TRUE, Boolean.FALSE)}));
    JsHelper.assertDeep(0.0, Statistical.MINA(new Object[] {JsArray.of(JsArray.of(10.0, 0.0), JsArray.of(0.1, 0.2)), JsArray.of(JsArray.of(10.0, 0.4), JsArray.of(0.8, 1.0)), JsArray.of(JsArray.of(10.0, 10.0), JsArray.of(Boolean.TRUE, Boolean.FALSE))}));
  }

  @Test
  void statistical_MINIFS() {
    JsHelper.assertDeep(4.0, Statistical.MINIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 4.0, 4.0, 1.0), ">2"}));
    JsHelper.assertDeep(2.0, Statistical.MINIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 4.0, 4.0, 1.0), "*"}));
    JsHelper.assertDeep(4.0, Statistical.MINIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 4.0, 4.0, 1.0), ">2", JsArray.of(4.0, 4.0, 4.0, 1.0), ">2"}));
    JsHelper.assertDeep(0.0, Statistical.MINIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), ">2", JsArray.of(1.0, 1.0, 1.0, 1.0), ">2"}));
    JsHelper.assertDeep(8.0, Statistical.MINIFS(new Object[] {JsArray.of(2.0, 4.0, 8.0, 16.0), JsArray.of(1.0, 2.0, 3.0, 4.0), ">2", JsArray.of(1.0, 1.0, 1.0, 1.0), "*"}));
  }

  @Test
  void statistical_MODE_MULT() {
    Object data = JsArray.of(1.0, 2.0, 3.0, 4.0, 3.0, 2.0, 1.0, 2.0, 3.0, 5.0, 6.0, 1.0);
    Object modes = Statistical.MODE_MULT(new Object[] {data});
    JsHelper.assertDeep(3.0, JsHelper.length(modes));
    JsHelper.assertContains(modes, 1.0);
    JsHelper.assertContains(modes, 2.0);
    JsHelper.assertContains(modes, 3.0);
    JsHelper.assertDeep(Errors.VALUE, Statistical.MODE_MULT(new Object[] {JsArray.of(1.0, 2.0, "invalid")}));
  }

  @Test
  void statistical_MODE_SNGL() {
    Object data = JsArray.of(5.6, 4.0, 4.0, 3.0, 2.0, 4.0);
    JsHelper.assertDeep(4.0, Statistical.MODE_SNGL(new Object[] {data}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.MODE_SNGL(new Object[] {JsArray.of(1.0, 2.0, "invalid")}));
  }

  @Test
  void statistical_NEGBINOM_DIST() {
    JsHelper.assertClose(0.05504866037517786, Statistical.NEGBINOM_DIST(new Object[] {10.0, 5.0, 0.25, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(0.3135140584781766, Statistical.NEGBINOM_DIST(new Object[] {10.0, 5.0, 0.25, Boolean.TRUE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.NEGBINOM_DIST(new Object[] {10.0, "invalid", 0.25, Boolean.TRUE}));
  }

  @Test
  void statistical_NORM_DIST() {
    JsHelper.assertClose(0.24197072451914337, Statistical.NORM_DIST(new Object[] {1.0, 0.0, 1.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(0.8413447460685429, Statistical.NORM_DIST(new Object[] {1.0, 0.0, 1.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.NORM_DIST(new Object[] {"Hello World!", 0.0, 1.0, Boolean.FALSE}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.NORM_DIST(new Object[] {0.0, "Hello World!", 1.0, Boolean.FALSE}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.NORM_DIST(new Object[] {0.0, 0.0, "Hello World!", Boolean.FALSE}));
    JsHelper.assertDeep(Errors.NUM, Statistical.NORM_DIST(new Object[] {0.0, 0.0, -1.0, Boolean.FALSE}));
  }

  @Test
  void statistical_NORM_INV() {
    JsHelper.assertClose(42.00000200956616, Statistical.NORM_INV(new Object[] {0.908789, 40.0, 1.5}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.NORM_INV(new Object[] {0.908789, "invalid", 1.5}));
  }

  @Test
  void statistical_NORM_S_DIST() {
    JsHelper.assertClose(0.8413447460685429, Statistical.NORM_S_DIST(new Object[] {1.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(0.24197072451914337, Statistical.NORM_S_DIST(new Object[] {1.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.NORM_S_DIST(new Object[] {"invalid", Boolean.FALSE}));
  }

  @Test
  void statistical_NORM_S_INV() {
    JsHelper.assertClose(1.3333346730441074, Statistical.NORM_S_INV(new Object[] {0.908789}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.NORM_S_INV(new Object[] {"invalid"}));
  }

  @Test
  void statistical_PEARSON() {
    Object independentValues = JsArray.of(9.0, 7.0, 5.0, 3.0, 1.0);
    Object depentendValues = JsArray.of(10.0, 6.0, 1.0, 5.0, 3.0);
    JsHelper.assertClose(0.6993786061802354, Statistical.PEARSON(new Object[] {independentValues, depentendValues}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.PEARSON(new Object[] {independentValues, depentendValues}));
  }

  @Test
  void statistical_PERCENTILE_EXC() {
    JsHelper.assertDeep(Errors.NUM, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.1}));
    JsHelper.assertDeep(1.0, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.2}));
    JsHelper.assertClose(1.25, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.25}), 1e-9);
    JsHelper.assertClose(1.5, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.3}), 1e-9);
    JsHelper.assertDeep(2.0, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.4}));
    JsHelper.assertClose(2.5, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.5}), 1e-9);
    JsHelper.assertDeep(3.0, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.6}));
    JsHelper.assertClose(3.5, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.7}), 1e-9);
    JsHelper.assertClose(3.75, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.75}), 1e-9);
    JsHelper.assertDeep(4.0, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.8}));
    JsHelper.assertDeep(Errors.NUM, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.9}));
    JsHelper.assertDeep(Errors.NUM, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.PERCENTILE_EXC(new Object[] {JsArray.of(1.0, "invalid", 3.0, 4.0), 1.0}));
  }

  @Test
  void statistical_PERCENTILE_INC() {
    JsHelper.assertDeep(1.0, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.0}));
    JsHelper.assertClose(1.3, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.1}), 1e-9);
    JsHelper.assertClose(1.6, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.2}), 1e-9);
    JsHelper.assertClose(1.75, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.25}), 1e-9);
    JsHelper.assertClose(1.9, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.3}), 1e-9);
    JsHelper.assertClose(2.2, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.4}), 1e-9);
    JsHelper.assertClose(2.5, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.5}), 1e-9);
    JsHelper.assertClose(2.8, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.6}), 1e-9);
    JsHelper.assertClose(3.1, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.7}), 1e-9);
    JsHelper.assertClose(3.25, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.75}), 1e-9);
    JsHelper.assertClose(3.4, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.8}), 1e-9);
    JsHelper.assertClose(3.7, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 0.9}), 1e-9);
    JsHelper.assertDeep(4.0, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.PERCENTILE_INC(new Object[] {JsArray.of(1.0, 2.0, "invalid", 4.0), 1.0}));
  }

  @Test
  void statistical_PERCENTRANK_EXC() {
    JsHelper.assertClose(0.2, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 1.0}), 1e-9);
    JsHelper.assertClose(0.4, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 2.0}), 1e-9);
    JsHelper.assertClose(0.6, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 3.0}), 1e-9);
    JsHelper.assertClose(0.8, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 4.0}), 1e-9);
    JsHelper.assertClose(0.25, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 1.25}), 1e-9);
    JsHelper.assertClose(0.5, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 2.5}), 1e-9);
    JsHelper.assertClose(0.75, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 3.75}), 1e-9);
    JsHelper.assertClose(0.2, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 1.0, 2.0}), 1e-9);
    JsHelper.assertClose(0.4, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 2.0, 2.0}), 1e-9);
    JsHelper.assertClose(0.6, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 3.0, 2.0}), 1e-9);
    JsHelper.assertClose(0.8, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 4.0, 2.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.PERCENTRANK_EXC(new Object[] {JsArray.of(1.0, 2.0, "invalid", 4.0), 4.0, 2.0}));
  }

  @Test
  void statistical_PERCENTRANK_INC() {
    JsHelper.assertDeep(0.0, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 1.0}));
    JsHelper.assertClose(0.333, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 2.0}), 1e-9);
    JsHelper.assertClose(0.666, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 3.0}), 1e-9);
    JsHelper.assertDeep(1.0, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 4.0}));
    JsHelper.assertClose(0.083, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 1.25}), 1e-9);
    JsHelper.assertClose(0.5, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 2.5}), 1e-9);
    JsHelper.assertClose(0.916, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 3.75}), 1e-9);
    JsHelper.assertDeep(0.0, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 1.0, 2.0}));
    JsHelper.assertClose(0.33, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 2.0, 2.0}), 1e-9);
    JsHelper.assertClose(0.66, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 3.0, 2.0}), 1e-9);
    JsHelper.assertDeep(1.0, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), 4.0, 2.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.PERCENTRANK_INC(new Object[] {JsArray.of(1.0, 2.0, 3.0, 4.0), "invalid", 2.0}));
  }

  @Test
  void statistical_PERMUT() {
    JsHelper.assertDeep(970200.0, Statistical.PERMUT(new Object[] {100.0, 3.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.PERMUT(new Object[] {100.0, "invalid"}));
  }

  @Test
  void statistical_PERMUTATIONA() {
    JsHelper.assertDeep(9.0, Statistical.PERMUTATIONA(new Object[] {3.0, 2.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.PERMUTATIONA(new Object[] {"invalid", 2.0}));
  }

  @Test
  void statistical_PHI() {
    JsHelper.assertClose(0.30113743215480443, Statistical.PHI(new Object[] {0.75}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.PHI(new Object[] {"invalid"}));
  }

  @Test
  void statistical_POISSON_DIST() {
    JsHelper.assertClose(0.12465201948308113, Statistical.POISSON_DIST(new Object[] {2.0, 5.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(0.08422433748856833, Statistical.POISSON_DIST(new Object[] {2.0, 5.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.POISSON_DIST(new Object[] {2.0, "invalid", Boolean.FALSE}));
  }

  @Test
  void statistical_PROB() {
    Object x = JsArray.of(0.0, 1.0, 2.0, 3.0);
    Object prob = JsArray.of(0.2, 0.3, 0.1, 0.4);
    JsHelper.assertClose(0.1, Statistical.PROB(new Object[] {x, prob, 2.0}), 1e-9);
    JsHelper.assertClose(0.8, Statistical.PROB(new Object[] {x, prob, 1.0, 3.0}), 1e-9);
    JsHelper.assertDeep(0.0, Statistical.PROB(new Object[] {x, prob}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.PROB(new Object[] {x, prob, 1.0, 3.0}));
  }

  @Test
  void statistical_QUARTILE_EXC_should_compute_QUARTILE_EXC() {
    Object data = JsArray.of(6.0, 7.0, 15.0, 36.0, 39.0, 40.0, 41.0, 42.0, 43.0, 47.0, 49.0);
    JsHelper.assertDeep(15.0, Statistical.QUARTILE_EXC(new Object[] {data, 1.0}));
    JsHelper.assertDeep(40.0, Statistical.QUARTILE_EXC(new Object[] {data, 2.0}));
    JsHelper.assertDeep(43.0, Statistical.QUARTILE_EXC(new Object[] {data, 3.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.QUARTILE_EXC(new Object[] {data, 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.QUARTILE_EXC(new Object[] {data, "invalid"}));
  }

  @Test
  void statistical_QUARTILE_EXC_should_ignore_string_in_input_data() {
    Object data = JsArray.of(6.0, 7.0, 15.0, 36.0, 39.0, "ignore me", 40.0, 41.0, 42.0, 43.0, 47.0, 49.0);
    JsHelper.assertDeep(15.0, Statistical.QUARTILE_EXC(new Object[] {data, 1.0}));
  }

  @Test
  void statistical_QUARTILE_INC_should_compute_QUARTILE_INC() {
    Object data = JsArray.of(1.0, 2.0, 4.0, 7.0, 8.0, 9.0, 10.0, 12.0);
    JsHelper.assertClose(3.5, Statistical.QUARTILE_INC(new Object[] {data, 1.0}), 1e-9);
    JsHelper.assertClose(7.5, Statistical.QUARTILE_INC(new Object[] {data, 2.0}), 1e-9);
    JsHelper.assertClose(9.25, Statistical.QUARTILE_INC(new Object[] {data, 3.0}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, Statistical.QUARTILE_INC(new Object[] {data, 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.QUARTILE_INC(new Object[] {data, "invalid"}));
  }

  @Test
  void statistical_QUARTILE_INC_should_ignore_string_in_input_data() {
    Object data = JsArray.of(1.0, 2.0, 4.0, 7.0, 8.0, 9.0, 10.0, "ignore me", 12.0);
    JsHelper.assertClose(3.5, Statistical.QUARTILE_INC(new Object[] {data, 1.0}), 1e-9);
  }

  @Test
  void statistical_RANK_AVG() {
    Object data = JsArray.of(89.0, 88.0, 92.0, 101.0, 94.0, 97.0, 95.0);
    JsHelper.assertDeep(4.0, Statistical.RANK_AVG(new Object[] {94.0, data}));
    JsHelper.assertDeep(1.0, Statistical.RANK_AVG(new Object[] {88.0, data, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.RANK_AVG(new Object[] {"invalid", data, 1.0}));
  }

  @Test
  void statistical_RANK_EQ() {
    Object data = JsArray.of(7.0, 3.5, 3.5, 1.0, 2.0);
    JsHelper.assertDeep(5.0, Statistical.RANK_EQ(new Object[] {JsHelper.index(data, 0), data, 1.0}));
    JsHelper.assertDeep(4.0, Statistical.RANK_EQ(new Object[] {JsHelper.index(data, 4), data}));
    JsHelper.assertDeep(3.0, Statistical.RANK_EQ(new Object[] {JsHelper.index(data, 1), data, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.RANK_EQ(new Object[] {"invalid", data, Boolean.TRUE}));
  }

  @Test
  void statistical_ROW() {
    JsHelper.assertDeep(Errors.NA, Statistical.ROW(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.ROW(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0))}));
    JsHelper.assertDeep(Errors.NUM, Statistical.ROW(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0)), -1.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.ROW(new Object[] {"hello", 1.0}));
    JsHelper.assertDeep(JsArray.of(1.0, 2.0), Statistical.ROW(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0)), 0.0}));
    JsHelper.assertDeep(JsArray.of(2.0, 4.0), Statistical.ROW(new Object[] {JsArray.of(JsArray.of(1.0, 2.0), JsArray.of(2.0, 3.0), JsArray.of(2.0, 4.0)), 2.0}));
  }

  @Test
  void statistical_RSQ() {
    Object y = JsArray.of(2.0, 3.0, 9.0, 1.0, 8.0, 7.0, 5.0);
    Object x = JsArray.of(6.0, 5.0, 11.0, 7.0, 5.0, 4.0, 4.0);
    JsHelper.assertClose(0.05795019157088122, Statistical.RSQ(new Object[] {y, x}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.RSQ(new Object[] {y, x}));
  }

  @Test
  void statistical_SKEW() {
    JsHelper.assertClose(0.3595430714067974, Statistical.SKEW(new Object[] {JsArray.of(3.0, 4.0, 5.0, 2.0, 3.0, 4.0, 5.0, 6.0, 4.0, 7.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.SKEW(new Object[] {JsArray.of(3.0, 4.0, 5.0, 2.0, 3.0, 4.0, 5.0, 6.0, "invalid", 7.0)}));
  }

  @Test
  void statistical_SKEW_P() {
    JsHelper.assertClose(0.303193339354144, Statistical.SKEW_P(new Object[] {JsArray.of(3.0, 4.0, 5.0, 2.0, 3.0, 4.0, 5.0, 6.0, 4.0, 7.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.SKEW_P(new Object[] {JsArray.of(3.0, 4.0, 5.0, "invalid", 3.0, 4.0, 5.0, 6.0, 4.0, 7.0)}));
  }

  @Test
  void statistical_SLOPE() {
    Object data_y = JsArray.of(2.0, 3.0, 9.0, 1.0, 8.0, 7.0, 5.0);
    Object data_x = JsArray.of(6.0, 5.0, 11.0, 7.0, 5.0, 4.0, 4.0);
    JsHelper.assertClose(0.3055555555555556, Statistical.SLOPE(new Object[] {data_y, data_x}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.SLOPE(new Object[] {data_y, data_x}));
  }

  @Test
  void statistical_SMALL() {
    JsHelper.assertDeep(4.0, Statistical.SMALL(new Object[] {JsArray.of(3.0, 4.0, 5.0, 2.0, 3.0, 4.0, 6.0, 4.0, 7.0), 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.SMALL(new Object[] {JsArray.of(3.0, 4.0, 5.0, 2.0, "invalid", 4.0, 6.0, 4.0, 7.0), 4.0}));
  }

  @Test
  void statistical_STANDARDIZE() {
    JsHelper.assertClose(1.3333333333333333, Statistical.STANDARDIZE(new Object[] {42.0, 40.0, 1.5}), 1e-9);
    JsHelper.assertDeep(0.0, Statistical.STANDARDIZE(new Object[] {10.0, 10.0, 10.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.STANDARDIZE(new Object[] {10.0, 10.0, "invalid"}));
  }

  @Test
  void statistical_STDEV_P() {
    Object data = JsArray.of(1345.0, 1301.0, 1368.0, 1322.0, 1310.0, 1370.0, 1318.0, 1350.0, 1303.0, 1299.0);
    JsHelper.assertClose(26.054558142482477, Statistical.STDEV_P(new Object[] {data}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, Statistical.STDEV_P(new Object[0]));
  }

  @Test
  void statistical_STDEV_S() {
    Object data = JsArray.of(1345.0, 1301.0, 1368.0, 1322.0, 1310.0, 1370.0, 1318.0, 1350.0, 1303.0, 1299.0, Boolean.TRUE, Boolean.FALSE, "nope");
    JsHelper.assertClose(27.46391571984349, Statistical.STDEV_S(new Object[] {data}), 1e-9);
  }

  @Test
  void statistical_STDEVA() {
    Object data = JsArray.of(1345.0, 1301.0, 1368.0, 1322.0, 1310.0, 1370.0, 1318.0, 1350.0, 1303.0, 1299.0);
    JsHelper.assertClose(27.46391571984349, Statistical.STDEVA(new Object[] {data}), 1e-9);
    Object data2 = JsArray.of(2.0, 1.0, Boolean.TRUE, Boolean.FALSE, "nope");
    JsHelper.assertClose(0.8366600265340756, Statistical.STDEVA(new Object[] {data2}), 1e-9);
  }

  @Test
  void statistical_STDEVPA() {
    Object data = JsArray.of(1345.0, 1301.0, 1368.0, 1322.0, 1310.0, 1370.0, 1318.0, 1350.0, 1303.0, 1299.0);
    JsHelper.assertClose(26.054558142482477, Statistical.STDEVPA(new Object[] {data}), 1e-9);
    Object data2 = JsArray.of(2.0, 1.0, Boolean.TRUE, Boolean.FALSE, "nope");
    JsHelper.assertClose(0.7483314773547883, Statistical.STDEVPA(new Object[] {data2}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, Statistical.STDEVPA(new Object[0]));
  }

  @Test
  void statistical_STEYX() {
    Object data_y = JsArray.of(2.0, 3.0, 9.0, 1.0, 8.0, 7.0, 5.0);
    Object data_x = JsArray.of(6.0, 5.0, 11.0, 7.0, 5.0, 4.0, 4.0);
    JsHelper.assertClose(3.305718950210041, Statistical.STEYX(new Object[] {data_y, data_x}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.STEYX(new Object[] {data_y, data_x}));
  }

  @Test
  void statistical_T_DIST() {
    JsHelper.assertDeep(Errors.NUM, Statistical.T_DIST(new Object[] {1.959999998, 60.0, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.T_DIST(new Object[] {8.0, "invalid", 1.0}));
    JsHelper.assertClose(0.027322465, Statistical.T_DIST(new Object[] {1.959999998, 60.0, 1.0}), 1e-9);
    JsHelper.assertClose(0.05464493, Statistical.T_DIST(new Object[] {1.959999998, 60.0, 2.0}), 1e-9);
    JsHelper.assertClose(0.014827220522043, Statistical.T_DIST(new Object[] {3.31, 4.0, 1.0}), 1e-9);
    JsHelper.assertClose(0.029654441044086, Statistical.T_DIST(new Object[] {3.31, 4.0, 2.0}), 1e-9);
  }

  @Test
  void statistical_T_DIST_2T() {
    JsHelper.assertDeep(Errors.NA, Statistical.T_DIST_2T(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.T_DIST_2T(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.T_DIST_2T(new Object[] {-1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.T_DIST_2T(new Object[] {1.1, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.T_DIST_2T(new Object[] {"hello", 1.0}));
    JsHelper.assertClose(0.092426312, Statistical.T_DIST_2T(new Object[] {2.0, 6.0}), 1e-9);
    JsHelper.assertClose(0.002490664, Statistical.T_DIST_2T(new Object[] {20.0, 2.0}), 1e-9);
    JsHelper.assertClose(0.05464493, Statistical.T_DIST_2T(new Object[] {1.959999998, 60.0}), 1e-9);
  }

  @Test
  void statistical_T_DIST_RT() {
    JsHelper.assertDeep(Errors.NA, Statistical.T_DIST_RT(new Object[0]));
    JsHelper.assertDeep(Errors.NA, Statistical.T_DIST_RT(new Object[] {1.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.T_DIST_RT(new Object[] {-1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.T_DIST_RT(new Object[] {1.1, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.T_DIST_RT(new Object[] {"hello", 1.0}));
    JsHelper.assertClose(0.025016522, Statistical.T_DIST_RT(new Object[] {2.0, 60.0}), 1e-9);
    JsHelper.assertClose(0.046213156, Statistical.T_DIST_RT(new Object[] {2.0, 6.0}), 1e-9);
    JsHelper.assertClose(0.027322465, Statistical.T_DIST_RT(new Object[] {1.959999998, 60.0}), 1e-9);
  }

  @Test
  void statistical_T_INV() {
    JsHelper.assertClose(1.2958210933417948, Statistical.T_INV(new Object[] {0.9, 60.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.T_INV(new Object[] {0.9, "invalid"}));
  }

  @Test
  void statistical_T_INV_2T() {
    JsHelper.assertClose(0.126194364, Statistical.T_INV_2T(new Object[] {0.9, 60.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.T_INV_2T(new Object[] {0.9, "invalid"}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.T_INV_2T(new Object[] {"invalid", 60.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.T_INV_2T(new Object[] {-1.0, 60.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.T_INV_2T(new Object[] {0.0, 60.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.T_INV_2T(new Object[] {1.1, 60.0}));
    JsHelper.assertDeep(Errors.NUM, Statistical.T_INV_2T(new Object[] {0.9, 0.5}));
  }

  @Test
  void statistical_T_TEST() {
    Object known_x = JsArray.of(5.0, 7.0, 5.0, 3.0, 5.0, 3.0, 3.0, 9.0);
    Object known_y = JsArray.of(8.0, 1.0, 4.0, 6.0, 6.0, 4.0, 1.0, 2.0);
    JsHelper.assertClose(0.41106918968115536, Statistical.T_TEST(new Object[] {known_x, known_y}), 1e-9);
    known_x = JsArray.of(3.0, 4.0, 5.0, 8.0, 9.0, 1.0, 2.0, 4.0, 5.0);
    known_y = JsArray.of(6.0, 9.0, 3.0, 5.0, 4.0, 4.0, 5.0, 3.0, 1.0);
    JsHelper.assertClose(0.923919926765508, Statistical.T_TEST(new Object[] {known_x, known_y}), 1e-9);
    known_x = JsArray.of(3.0, 4.0, 5.0, 8.0, 9.0, 1.0, 2.0, 4.0, 5.0);
    known_y = JsArray.of(6.0, 9.0, 3.0, 5.0, 4.0, 4.0, 5.0);
    JsHelper.assertClose(0.6141571469712601, Statistical.T_TEST(new Object[] {known_x, known_y}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.T_TEST(new Object[] {"invalid", known_y}));
  }

  @Test
  void statistical_TREND() {
    Object known_y = JsArray.of(1.0, 9.0, 5.0, 7.0);
    Object known_x = JsArray.of(0.0, 4.0, 2.0, 3.0);
    Object new_know_x = JsArray.of(5.0, 8.0);
    JsHelper.assertDeep(JsArray.of(11.0, 17.0), Statistical.TREND(new Object[] {known_y, known_x, new_know_x}));
    JsHelper.assertDeep(Errors.VALUE, Statistical.TREND(new Object[] {known_y, known_x, "invalid"}));
  }

  @Test
  void statistical_TRIMMEAN() {
    JsHelper.assertClose(3.7777777777777777, Statistical.TRIMMEAN(new Object[] {JsArray.of(4.0, 5.0, 6.0, 7.0, 2.0, 3.0, 4.0, 5.0, 1.0, 2.0, 3.0), 0.2}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.TRIMMEAN(new Object[] {JsArray.of(4.0, 5.0, 6.0, "invalid", 1.0, 2.0, 3.0), 0.2}));
  }

  @Test
  void statistical_VAR_P() {
    JsHelper.assertClose(13.333333333333334, Statistical.VAR_P(new Object[] {1.0, 2.0, 3.0, 4.0, 10.0, 10.0}), 1e-9);
    JsHelper.assertClose(1.25, Statistical.VAR_P(new Object[] {1.0, 2.0, 3.0, 4.0, Boolean.FALSE, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(1.25, Statistical.VAR_P(new Object[] {1.0, 2.0, 3.0, 4.0, "count as zero", Boolean.FALSE, Boolean.TRUE}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, Statistical.VAR_P(new Object[0]));
  }

  @Test
  void statistical_VAR_S() {
    JsHelper.assertDeep(16.0, Statistical.VAR_S(new Object[] {1.0, 2.0, 3.0, 4.0, 10.0, 10.0}));
    JsHelper.assertClose(1.6666666666666667, Statistical.VAR_S(new Object[] {1.0, 2.0, 3.0, 4.0, Boolean.FALSE, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(1.6666666666666667, Statistical.VAR_S(new Object[] {1.0, 2.0, 3.0, 4.0, "count as zero", Boolean.FALSE, Boolean.TRUE}), 1e-9);
  }

  @Test
  void statistical_VARA() {
    JsHelper.assertDeep(16.0, Statistical.VARA(new Object[] {1.0, 2.0, 3.0, 4.0, 10.0, 10.0}));
    JsHelper.assertClose(2.166666666666667, Statistical.VARA(new Object[] {1.0, 2.0, 3.0, 4.0, Boolean.FALSE, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(2.285714285714286, Statistical.VARA(new Object[] {1.0, 2.0, 3.0, 4.0, "count as zero", Boolean.FALSE, Boolean.TRUE}), 1e-9);
  }

  @Test
  void statistical_VARPA() {
    JsHelper.assertClose(13.333333333333334, Statistical.VARPA(new Object[] {1.0, 2.0, 3.0, 4.0, 10.0, 10.0}), 1e-9);
    JsHelper.assertClose(1.8055555555555556, Statistical.VARPA(new Object[] {1.0, 2.0, 3.0, 4.0, Boolean.FALSE, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(1.959183673469388, Statistical.VARPA(new Object[] {1.0, 2.0, 3.0, 4.0, "count as zero", Boolean.FALSE, Boolean.TRUE}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, Statistical.VARPA(new Object[0]));
  }

  @Test
  void statistical_WEIBULL_DIST() {
    JsHelper.assertClose(0.9295813900692769, Statistical.WEIBULL_DIST(new Object[] {105.0, 20.0, 100.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(0.03558886402450435, Statistical.WEIBULL_DIST(new Object[] {105.0, 20.0, 100.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.WEIBULL_DIST(new Object[] {105.0, 20.0, "invalid", Boolean.FALSE}));
  }

  @Test
  void statistical_Z_TEST() {
    Object data = JsArray.of(3.0, 6.0, 7.0, 8.0, 6.0, 5.0, 4.0, 2.0, 1.0, 9.0);
    JsHelper.assertClose(0.09057419685136381, Statistical.Z_TEST(new Object[] {data, 4.0}), 1e-9);
    JsHelper.assertClose(0.86304338912953, Statistical.Z_TEST(new Object[] {data, 6.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Statistical.Z_TEST(new Object[] {data, "invalid"}));
  }

}