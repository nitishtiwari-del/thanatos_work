package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class StatisticalTest {
  @Test
  void AVEDEV() {
    assertValue(Errors.NUM, call("AVEDEV", UNDEFINED));
    assertValue(num(0.0), call("AVEDEV", num(2.0), UNDEFINED, UNDEFINED));
    assertValue(Errors.NA, call("AVEDEV", Errors.NA));
    assertApproximately(num(4.5), call("AVEDEV", num(2.0), num(4.0), num(8.0), num(16.0)), num(1e-9));
    assertApproximately(num(4.5), call("AVEDEV", array(num(2.0), num(4.0), num(8.0), num(16.0))), num(1e-9));
    assertApproximately(num(4.5), call("AVEDEV", array(num(2.0), num(4.0)), array(num(8.0), num(16.0))), num(1e-9));
    assertValue(Errors.VALUE, call("AVEDEV", array(num(2.0), "invalid"), array(num(8.0), num(16.0))));
  }

  @Test
  void AVERAGE() {
    assertValue(Errors.DIV0, call("AVERAGE", UNDEFINED));
    assertValue(num(2.0), call("AVERAGE", num(2.0), UNDEFINED, UNDEFINED));
    assertValue(Errors.NA, call("AVERAGE", Errors.NA));
    assertApproximately(num(7.5), call("AVERAGE", num(2.0), num(4.0), num(8.0), num(16.0)), num(1e-9));
    assertApproximately(num(7.5), call("AVERAGE", array(num(2.0), num(4.0), num(8.0), num(16.0))), num(1e-9));
    assertApproximately(num(7.5), call("AVERAGE", array(num(2.0), num(4.0)), array(num(8.0), num(16.0))), num(1e-9));
  }

  @Test
  void AVERAGEA() {
    assertValue(Errors.DIV0, call("AVERAGEA", UNDEFINED));
    assertValue(num(2.0), call("AVERAGEA", num(2.0), UNDEFINED, UNDEFINED));
    assertValue(Errors.NA, call("AVERAGEA", Errors.NA));
    assertApproximately(num(7.5), call("AVERAGEA", num(2.0), num(4.0), num(8.0), num(16.0)), num(1e-9));
    assertApproximately(num(7.5), call("AVERAGEA", array(num(2.0), num(4.0), num(8.0), num(16.0))), num(1e-9));
    assertApproximately(num(7.5), call("AVERAGEA", array(num(2.0), num(4.0)), array(num(8.0), num(16.0))), num(1e-9));
    assertApproximately(num(3.5), call("AVERAGEA", array(num(2.0), num(4.0)), array(num(6.0), num(8.0)), array(Boolean.TRUE, Boolean.FALSE)), num(1e-9));
    assertApproximately(num(2.625), call("AVERAGEA", array(num(2.0), num(4.0)), array(num(6.0), num(8.0)), array(Boolean.TRUE, Boolean.FALSE), array("a", "b")), num(1e-9));
  }

  @Test
  void AVERAGEIF() {
    assertValue(num(12.0), call("AVERAGEIF", array(num(2.0), num(4.0), num(8.0), num(16.0)), ">5"));
    assertValue(num(7.5), call("AVERAGEIF", array(num(2.0), num(4.0), num(8.0), num(16.0)), "*"));
    assertApproximately(num(3.5), call("AVERAGEIF", array(num(2.0), num(4.0), num(8.0), num(16.0)), ">5", array(num(1.0), num(2.0), num(3.0), num(4.0))), num(1e-9));
    assertValue(Errors.VALUE, call("AVERAGEIF", array(num(2.0), num(4.0), "invalid", num(16.0)), ">5"));
    assertValue(Errors.NA, call("AVERAGEIF"));
  }

  @Test
  void AVERAGEIFS() {
    assertValue(num(12.0), call("AVERAGEIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2"));
    assertValue(num(7.5), call("AVERAGEIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), "*"));
    assertValue(num(12.0), call("AVERAGEIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2", array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2"));
    assertValue(num(0.0), call("AVERAGEIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2", array(num(1.0), num(1.0), num(1.0), num(1.0)), ">2"));
    assertValue(num(12.0), call("AVERAGEIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2", array(num(1.0), num(1.0), num(1.0), num(1.0)), "*"));
  }

  @Test
  void BETA_DIST() {
    assertApproximately(num(0.6854705810117458), call("BETA.DIST", num(2.0), num(8.0), num(10.0), Boolean.TRUE, num(1.0), num(3.0)), num(1e-9));
    assertValue(Errors.VALUE, call("BETA.DIST", num(2.0), num(8.0), num(10.0)));
    assertValue(Errors.VALUE, call("BETA.DIST", num(2.0), num(8.0), "invalid", num(1.0), num(3.0)));
  }

  @Test
  void BETA_INV() {
    assertApproximately(num(1.9999999999999998), call("BETA.INV", num(0.6854705810117458), num(8.0), num(10.0), num(1.0), num(3.0)), num(1e-9));
    assertValue(Errors.VALUE, call("BETA.INV", num(0.6854705810117458), "invalid", num(10.0), num(1.0), num(3.0)));
  }

  @Test
  void BINOM_DIST() {
    assertApproximately(num(0.205078125), call("BINOM.DIST", num(6.0), num(10.0), num(0.5), Boolean.FALSE), num(1e-9));
    assertValue(Errors.VALUE, call("BINOM.DIST", num(6.0), "invalid", num(0.5), Boolean.FALSE));
  }

  @Test
  void BINOM_DIST_RANGE() {
    assertApproximately(num(0.08397496742904752), call("BINOM.DIST.RANGE", num(60.0), num(0.75), num(48.0)), num(1e-9));
    assertApproximately(num(0.5236297934718873), call("BINOM.DIST.RANGE", num(60.0), num(0.75), num(45.0), num(50.0)), num(1e-9));
    assertValue(Errors.VALUE, call("BINOM.DIST.RANGE", num(60.0), num(0.75), "invalid", num(50.0)));
  }

  @Test
  void BINOM_INV() {
    assertValue(num(4.0), call("BINOM.INV", num(6.0), num(0.5), num(0.75)));
    assertValue(Errors.VALUE, call("BINOM.INV", num(6.0), "invalid", num(0.75)));
  }

  @Test
  void CHISQ_DIST() {
    assertApproximately(num(0.5204998778130242), call("CHISQ.DIST", num(0.5), num(1.0), Boolean.TRUE), num(1e-9));
    assertValue(Errors.VALUE, call("CHISQ.DIST", num(0.5), "invalid", Boolean.TRUE));
  }

  @Test
  void CHISQ_DIST_RT() {
    assertValue(Errors.NA, call("CHISQ.DIST.RT"));
    assertValue(Errors.NA, call("CHISQ.DIST.RT", num(1.0)));
    assertValue(Errors.NUM, call("CHISQ.DIST.RT", num(-3.0), num(4.0)));
    assertValue(Errors.VALUE, call("CHISQ.DIST.RT", "hello", num(4.0)));
    assertApproximately(num(0.5578254), call("CHISQ.DIST.RT", num(3.0), num(4.0)), num(1e-6));
  }

  @Test
  void CHISQ_INV() {
    assertApproximately(num(3.283020286473263), call("CHISQ.INV", num(0.93), num(1.0)), num(1e-9));
    assertApproximately(num(1.83258146374831), call("CHISQ.INV", num(0.6), num(2.0)), num(1e-9));
    assertValue(Errors.VALUE, call("CHISQ.INV", num(0.6), "invalid"));
  }

  @Test
  void CHISQ_INV_RT() {
    assertValue(Errors.NA, call("CHISQ.INV.RT"));
    assertValue(Errors.NA, call("CHISQ.INV.RT", num(0.5)));
    assertValue(Errors.NUM, call("CHISQ.INV.RT", num(-1.0), num(2.0)));
    assertValue(Errors.NUM, call("CHISQ.INV.RT", num(0.4), num(0.5)));
    assertValue(Errors.VALUE, call("CHISQ.INV.RT", num(0.5), "hello"));
    assertApproximately(num(6.210757195), call("CHISQ.INV.RT", num(0.4), num(6.0)), num(1e-9));
  }

  @Test
  void CHISQ_TEST() {
    assertValue(Errors.NA, call("CHISQ.TEST"));
    assertValue(Errors.NA, call("CHISQ.TEST", array(num(58.0), num(11.0), num(10.0), num(35.0), num(25.0), num(23.0))));
    assertValue(Errors.VALUE, call("CHISQ.TEST", array(num(58.0), num(11.0), num(10.0), num(35.0), num(25.0), num(23.0)), "a"));
    assertValue(Errors.VALUE, call("CHISQ.TEST", array(num(58.0), num(11.0), num(10.0), num(35.0), num(25.0), num(23.0)), array(num(45.35), num(17.56), num(16.09), num(47.65), num(18.44))));
  }

  @Test
  void CONFIDENCE_NORM() {
    assertApproximately(num(0.6929519121748391), call("CONFIDENCE.NORM", num(0.05), num(2.5), num(50.0)), num(1e-9));
    assertValue(Errors.VALUE, call("CONFIDENCE.NORM", num(0.05), "invalid", num(50.0)));
  }

  @Test
  void CONFIDENCE_T() {
    assertApproximately(num(0.28419685015290463), call("CONFIDENCE.T", num(0.05), num(1.0), num(50.0)), num(1e-9));
    assertValue(Errors.VALUE, call("CONFIDENCE.T", num(0.05), num(1.0), "invalid"));
  }

  @Test
  void CORREL() {
    assertApproximately(num(0.9970544855015815), call("CORREL", array(num(3.0), num(2.0), num(4.0), num(5.0), num(6.0)), array(num(9.0), num(7.0), num(12.0), num(15.0), num(17.0))), num(1e-9));
    assertValue(Errors.VALUE, call("CORREL", array(num(3.0), num(2.0), num(4.0), num(5.0), num(6.0)), array(num(9.0), num(7.0), num(12.0), "invalid", num(17.0))));
  }

  @Test
  void COUNT() {
    assertValue(num(0.0), call("COUNT"));
    assertValue(num(0.0), call("COUNT", UNDEFINED));
    assertValue(num(0.0), call("COUNT", Errors.NA));
    assertValue(num(4.0), call("COUNT", num(1.0), num(2.0), num(3.0), num(4.0)));
    assertValue(num(3.0), call("COUNT", num(1.0), num(2.0), Errors.DIV0, num(4.0)));
    assertValue(num(4.0), call("COUNT", array(num(1.0), num(2.0), num(3.0), num(4.0))));
    assertValue(num(4.0), call("COUNT", array(num(1.0), num(2.0)), array(num(3.0), num(4.0))));
  }

  @Test
  void COUNTA() {
    assertValue(num(0.0), call("COUNTA"));
    assertValue(num(0.0), call("COUNTA", UNDEFINED));
    assertValue(num(1.0), call("COUNTA", Errors.NA));
    assertValue(num(3.0), call("COUNTA", num(1.0), num(2.0), Errors.DIV0));
    assertValue(num(4.0), call("COUNTA", num(1.0), null, num(3.0), "a", "", "c"));
    assertValue(num(4.0), call("COUNTA", array(num(1.0), null, num(3.0), "a", "", "c")));
    assertValue(num(4.0), call("COUNTA", array(num(1.0), null, num(3.0)), array("a", "", "c")));
  }

  @Test
  void COUNTBLANK() {
    assertValue(num(0.0), call("COUNTBLANK"));
    assertValue(num(1.0), call("COUNTBLANK", UNDEFINED));
    assertValue(num(0.0), call("COUNTBLANK", Errors.NA));
    assertValue(num(0.0), call("COUNTBLANK", num(1.0), num(2.0), Errors.DIV0));
    assertValue(num(2.0), call("COUNTBLANK", num(1.0), null, num(3.0), "a", "", "c"));
    assertValue(num(2.0), call("COUNTBLANK", array(num(1.0), null, num(3.0), "a", "", "c")));
    assertValue(num(2.0), call("COUNTBLANK", array(num(1.0), null, num(3.0)), array("a", "", "c")));
  }

  @Test
  void COUNTIF() {
    assertValue(num(1.0), call("COUNTIF", array(Boolean.TRUE, Boolean.FALSE), "=1"));
    assertValue(num(0.0), call("COUNTIF", array(UNDEFINED), ">1"));
    assertValue(num(0.0), call("COUNTIF", array(Errors.NA), ">1"));
    assertValue(num(1.0), call("COUNTIF", array(num(1.0), null, num(3.0), "a", ""), ">1"));
    assertValue(num(0.0), call("COUNTIF", array(num(1.0), null, "c", "a", ""), ">1"));
  }

  @Test
  void COUNTIFS() {
    assertValue(num(0.0), call("COUNTIFS", array(UNDEFINED), ">1"));
    assertValue(num(0.0), call("COUNTIFS", array(Errors.NA), ">1"));
    assertValue(num(1.0), call("COUNTIFS", array(num(1.0), null, num(3.0), "a", ""), ">1"));
    assertValue(num(0.0), call("COUNTIFS", array(num(1.0), null, "c", "a", ""), ">1"));
    assertValue(num(1.0), call("COUNTIFS", array(num(1.0), null), "1", array(num(2.0), null), "2"));
    assertValue(num(0.0), call("COUNTIFS", array(num(1.0), null), "1", array(null, num(2.0)), "2"));
    assertValue(num(1.0), call("COUNTIFS", array(num(1.0), null), "1", array(null, num(2.0)), "*"));
    assertValue(num(2.0), call("COUNTIFS", array(num(1.0), null), "*", array(null, num(2.0)), "*"));
    assertValue(num(1.0), call("COUNTIFS", array(array(num(1.0)), array((Object) null)), "1", array(array(num(2.0)), array(num(1.0))), "2"));
  }

  @Test
  void COVARIANCE_P() {
    assertApproximately(num(5.2), call("COVARIANCE.P", array(num(3.0), num(2.0), num(4.0), num(5.0), num(6.0)), array(num(9.0), num(7.0), num(12.0), num(15.0), num(17.0))), num(1e-9));
    assertValue(Errors.VALUE, call("COVARIANCE.P", array(num(3.0), num(2.0), num(4.0), num(5.0), num(6.0)), array(num(9.0), "invalid", num(12.0), num(15.0), num(17.0))));
  }

  @Test
  void COVARIANCE_S() {
    assertApproximately(num(9.666666666666668), call("COVARIANCE.S", array(num(2.0), num(4.0), num(8.0)), array(num(5.0), num(11.0), num(12.0))), num(1e-9));
    assertValue(Errors.VALUE, call("COVARIANCE.S", array(num(2.0), num(4.0), num(8.0)), array(num(5.0), "invalid", num(12.0))));
  }

  @Test
  void DEVSQ() {
    assertValue(num(48.0), call("DEVSQ", array(num(4.0), num(5.0), num(8.0), num(7.0), num(11.0), num(4.0), num(3.0))));
    assertValue(Errors.VALUE, call("DEVSQ", array(num(4.0), num(5.0), num(8.0), num(7.0), "invalid", num(4.0), num(3.0))));
  }

  @Test
  void EXPON_DIST() {
    assertApproximately(num(0.8646647167633873), call("EXPON.DIST", num(0.2), num(10.0), Boolean.TRUE), num(1e-9));
    assertApproximately(num(1.353352832366127), call("EXPON.DIST", num(0.2), num(10.0), Boolean.FALSE), num(1e-9));
    assertValue(Errors.VALUE, call("EXPON.DIST", num(0.2), "invalid", Boolean.FALSE));
  }

  @Test
  void F_DIST() {
    assertApproximately(num(0.0012237995987608916), call("F.DIST", num(15.20686486), num(6.0), num(4.0), Boolean.FALSE), num(1e-9));
    assertApproximately(num(0.9899999999985833), call("F.DIST", num(15.20686486), num(6.0), num(4.0), Boolean.TRUE), num(1e-9));
    assertValue(Errors.VALUE, call("F.DIST", num(15.20686486), num(6.0), "invalid", Boolean.FALSE));
  }

  @Test
  void F_DIST_RT() {
    assertValue(Errors.NA, call("F.DIST.RT"));
    assertValue(Errors.NA, call("F.DIST.RT", num(1.0)));
    assertValue(Errors.NUM, call("F.DIST.RT", num(-3.0), num(6.0), num(4.0)));
    assertValue(Errors.NUM, call("F.DIST.RT", num(4.0), num(-5.0), num(4.0)));
    assertValue(Errors.VALUE, call("F.DIST.RT", "hello", num(6.0), num(4.0)));
    assertApproximately(num(0.01), call("F.DIST.RT", num(15.20686486), num(6.0), num(4.0)), num(1e-3));
  }

  @Test
  void F_INV() {
    assertApproximately(num(0.10930991412457851), call("F.INV", num(0.01), num(6.0), num(4.0)), num(1e-9));
    assertValue(Errors.NUM, call("F.INV", num(0.0), num(6.0), num(4.0)));
    assertValue(Errors.VALUE, call("F.INV", num(0.0), "invalid", num(4.0)));
  }

  @Test
  void F_INV_RT() {
    assertValue(Errors.NA, call("F.INV.RT"));
    assertValue(Errors.NA, call("F.INV.RT", num(1.0), num(2.0)));
    assertValue(Errors.NUM, call("F.INV.RT", num(-1.0), num(6.0), num(4.0)));
    assertValue(Errors.NUM, call("F.INV.RT", num(1.2), num(-5.0), num(4.0)));
    assertValue(Errors.VALUE, call("F.INV.RT", num(0.5), "hello", num(4.0)));
    assertApproximately(num(15.20686486), call("F.INV.RT", num(0.01), num(6.0), num(4.0)), num(1e-8));
  }

  @Test
  void F_TEST() {
    assertValue(Errors.NA, call("F.TEST"));
    assertValue(Errors.NA, call("F.TEST", "invalid", num(100.0)));
    assertValue(Errors.NA, call("F.TEST", array(num(1.0), num(3.0), num(5.0), num(7.0), num(9.0))));
    assertValue(Errors.DIV0, call("F.TEST", array(num(1.0), num(3.0), num(5.0), num(7.0), num(9.0)), array()));
    assertValue(Errors.DIV0, call("F.TEST", array(num(1.0), num(3.0), num(5.0), num(7.0), num(9.0)), array(num(1.0))));
    assertValue(Errors.DIV0, call("F.TEST", array(num(1.0)), array(num(1.0), num(3.0), num(5.0), num(7.0), num(9.0))));
    assertValue(Errors.DIV0, call("F.TEST", array(num(1.0)), array(num(1.0))));
    assertApproximately(num(1.282), call("F.TEST", array(num(1.0), num(3.0), num(5.0), num(7.0), num(9.0)), array(num(5.0), num(9.0), num(3.0), num(8.0), num(3.0))), num(1e-3));
    assertApproximately(num(0.1497), call("F.TEST", array(num(4.0), num(2.0), num(5.0), num(1.0), num(3.0)), array(num(8.0), num(3.0), num(9.0), num(0.0), num(1.0))), num(1e-4));
  }

  @Test
  void FISHER() {
    assertApproximately(num(0.9729550745276566), call("FISHER", num(0.75)), num(1e-9));
    assertValue(Errors.VALUE, call("FISHER", "invalid"));
  }

  @Test
  void FISHERINV() {
    assertApproximately(num(0.75), call("FISHERINV", num(0.9729550745276566)), num(1e-9));
    assertValue(Errors.VALUE, call("FISHERINV", "invalid"));
  }

  @Test
  void FORECAST() {
    assertApproximately(num(10.607253086419755), call("FORECAST", num(30.0), array(num(6.0), num(7.0), num(9.0), num(15.0), num(21.0)), array(num(20.0), num(28.0), num(31.0), num(38.0), num(40.0))), num(1e-9));
    assertValue(Errors.VALUE, call("FORECAST", num(30.0), array(num(6.0), num(7.0), "invalid", num(15.0), num(21.0)), array(num(20.0), num(28.0), num(31.0), num(38.0), num(40.0))));
  }

  @Test
  void FREQUENCY() {
    assertValue(array(num(1.0), num(2.0), num(4.0), num(2.0)), call("FREQUENCY", array(num(79.0), num(85.0), num(78.0), num(85.0), num(50.0), num(81.0), num(95.0), num(88.0), num(97.0)), array(num(70.0), num(79.0), num(89.0))));
    assertValue(Errors.VALUE, call("FREQUENCY", array(num(79.0), num(85.0), num(78.0), num(85.0), num(50.0), num(81.0), "invalid", num(88.0), num(97.0)), array(num(70.0), num(79.0), num(89.0))));
  }

  @Test
  void GAMMA() {
    assertApproximately(num(1.3293403919101043), call("GAMMA", num(2.5)), num(1e-9));
    assertApproximately(num(0.26786611734776916), call("GAMMA", num(-3.75)), num(1e-9));
    assertValue(Errors.NUM, call("GAMMA", num(0.0)));
    assertValue(Errors.NUM, call("GAMMA", num(-2.0)));
    assertValue(Errors.VALUE, call("GAMMA", "invalid"));
  }

  @Test
  void GAMMA_DIST() {
    assertValue(Errors.NA, call("GAMMA.DIST", num(1.0)));
    assertValue(Errors.NA, call("GAMMA.DIST", num(1.0), num(9.0), num(2.0)));
    assertValue(Errors.VALUE, call("GAMMA.DIST", num(-1.0), num(9.0), num(2.0), Boolean.TRUE));
    assertValue(Errors.VALUE, call("GAMMA.DIST", num(1.0), num(-9.0), num(2.0), Boolean.TRUE));
    assertValue(Errors.VALUE, call("GAMMA.DIST", num(1.0), num(9.0), num(-2.0), Boolean.TRUE));
    assertValue(Errors.VALUE, call("GAMMA.DIST", "invalid", num(9.0), num(-2.0), Boolean.TRUE));
    assertValue(Errors.VALUE, call("GAMMA.DIST", num(1.0), "invalid", num(-2.0), Boolean.TRUE));
    assertValue(Errors.VALUE, call("GAMMA.DIST", num(1.0), num(9.0), "invalid", Boolean.TRUE));
    assertApproximately(num(0.068094), call("GAMMA.DIST", num(10.00001131), num(9.0), num(2.0), Boolean.TRUE), num(1e-6));
    assertApproximately(num(0.03263913), call("GAMMA.DIST", num(10.00001131), num(9.0), num(2.0), Boolean.FALSE), num(1e-9));
  }

  @Test
  void GAMMA_INV() {
    assertValue(Errors.NA, call("GAMMA.INV", num(1.0)));
    assertValue(Errors.NA, call("GAMMA.INV", num(1.0), num(9.0)));
    assertValue(Errors.NUM, call("GAMMA.INV", num(-1.0), num(9.0), num(2.0)));
    assertValue(Errors.NUM, call("GAMMA.INV", num(1.0), num(-9.0), num(2.0)));
    assertValue(Errors.NUM, call("GAMMA.INV", num(1.0), num(9.0), num(-2.0)));
    assertValue(Errors.VALUE, call("GAMMA.INV", "hello", num(9.0), num(2.0)));
    assertApproximately(num(10.000011), call("GAMMA.INV", num(0.068094), num(9.0), num(2.0)), num(1e-6));
  }

  @Test
  void GAMMALN() {
    assertApproximately(num(1.7917594692280547), call("GAMMALN", num(4.0)), num(1e-9));
    assertValue(Errors.VALUE, call("GAMMALN", "invalid"));
  }

  @Test
  void GAMMALN_PRECISE() {
    assertValue(Errors.NA, call("GAMMALN.PRECISE"));
    assertValue(Errors.NUM, call("GAMMALN.PRECISE", num(0.0)));
    assertValue(Errors.NUM, call("GAMMALN.PRECISE", num(-1.0)));
    assertValue(Errors.VALUE, call("GAMMALN.PRECISE", "string"));
    assertApproximately(num(2.453736571), call("GAMMALN.PRECISE", num(4.5)), num(1e-6));
  }

  @Test
  void GAUSS() {
    assertApproximately(num(0.4772498680518208), call("GAUSS", num(2.0)), num(1e-9));
    assertValue(Errors.VALUE, call("GAUSS", "invalid"));
  }

  @Test
  void GEOMEAN() {
    assertApproximately(num(5.476986969656962), call("GEOMEAN", array(num(4.0), num(5.0), num(8.0), num(7.0), num(11.0), num(4.0), num(3.0))), num(1e-9));
    assertValue(Errors.VALUE, call("GEOMEAN", array(num(4.0), num(5.0), num(8.0), num(7.0), "invalid", num(4.0), num(3.0))));
  }

  @Test
  void HARMEAN() {
    assertApproximately(num(5.028375962061728), call("HARMEAN", array(num(4.0), num(5.0), num(8.0), num(7.0), num(11.0), num(4.0), num(3.0))), num(1e-9));
    assertValue(Errors.VALUE, call("HARMEAN", array(num(4.0), num(5.0), num(8.0), num(7.0), "invalid", num(4.0), num(3.0))));
  }

  @Test
  void HYPGEOM_DIST() {
    assertApproximately(num(0.46542827657378744), call("HYPGEOM.DIST", num(1.0), num(4.0), num(8.0), num(20.0), Boolean.TRUE), num(1e-9));
    assertApproximately(num(0.3632610939112487), call("HYPGEOM.DIST", num(1.0), num(4.0), num(8.0), num(20.0), Boolean.FALSE), num(1e-9));
    assertValue(Errors.VALUE, call("HYPGEOM.DIST", num(1.0), "invalid", num(8.0), num(20.0), Boolean.FALSE));
  }

  @Test
  void INTERCEPT() {
    assertApproximately(num(0.04838709677419217), call("INTERCEPT", array(num(2.0), num(3.0), num(9.0), num(1.0), num(8.0)), array(num(6.0), num(5.0), num(11.0), num(7.0), num(5.0))), num(1e-9));
    assertValue(Errors.NA, call("INTERCEPT", array(num(1.0), num(2.0), num(3.0)), array(num(1.0), num(2.0), num(3.0), num(4.0))));
    assertValue(Errors.VALUE, call("INTERCEPT", array(num(1.0), num(2.0), num(3.0)), array(num(1.0), "invalid", num(3.0), num(4.0))));
  }

  @Test
  void KURT() {
    assertApproximately(num(-0.15179963720841627), call("KURT", array(num(3.0), num(4.0), num(5.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0), num(4.0), num(7.0))), num(1e-9));
    assertValue(Errors.VALUE, call("KURT", array(num(3.0), num(4.0), num(5.0), num(2.0), "invalid", num(4.0), num(5.0), num(6.0), num(4.0), num(7.0))));
  }

  @Test
  void should_return_the_k_th_largest_value_in_a_data_set() {
    assertValue(num(5.0), call("LARGE", array(num(1.0), num(3.0), num(2.0), num(5.0), num(4.0)), num(1.0)));
    assertValue(num(3.0), call("LARGE", array(num(1.0), num(3.0), num(2.0), num(5.0), num(4.0)), num(3.0)));
  }

  @Test
  void should_throw_an_error_in_case_of_malformed_parameters() {
    assertValue(Errors.VALUE, call("LARGE", array(num(3.0), num(5.0), num(3.0)), num(-3.0)));
    assertValue(Errors.VALUE, call("LARGE", array(num(3.0), num(5.0), num(3.0)), num(4.0)));
    assertValue(Errors.DIV0, call("LARGE", array(num(1.0), num(3.0), Errors.DIV0, num(5.0), num(4.0)), num(3.0)));
  }

  @Test
  void should_ignore_invalid_values() {
    assertValue(num(5.0), call("LARGE", array(num(1.0), num(3.0), UNDEFINED, num(5.0), num(4.0)), num(1.0)));
    assertValue(num(5.0), call("LARGE", array(num(1.0), num(3.0), null, num(5.0), num(4.0)), num(1.0)));
    assertValue(num(5.0), call("LARGE", array(num(1.0), num(3.0), Boolean.TRUE, num(5.0), num(4.0)), num(1.0)));
    assertValue(num(5.0), call("LARGE", array(num(1.0), num(3.0), "string", num(5.0), num(4.0)), num(1.0)));
  }

  @Test
  void LOGNORM_DIST() {
    assertApproximately(num(0.0390835557068005), call("LOGNORM.DIST", num(4.0), num(3.5), num(1.2), Boolean.TRUE), num(1e-9));
    assertApproximately(num(0.01761759668181924), call("LOGNORM.DIST", num(4.0), num(3.5), num(1.2), Boolean.FALSE), num(1e-9));
    assertValue(Errors.VALUE, call("LOGNORM.DIST", num(4.0), num(3.5), "invalid", Boolean.FALSE));
  }

  @Test
  void LOGNORM_INV() {
    assertApproximately(num(4.000000000000001), call("LOGNORM.INV", num(0.0390835557068005), num(3.5), num(1.2)), num(1e-9));
    assertValue(Errors.VALUE, call("LOGNORM.INV", num(0.0390835557068005), "invalid", num(1.2)));
  }

  @Test
  void MAX() {
    assertValue(num(0.0), call("MAX"));
    assertValue(num(0.0), call("MAX", UNDEFINED));
    assertValue(Errors.NA, call("MAX", Errors.NA));
    assertApproximately(num(0.8), call("MAX", array(num(0.1), num(0.2)), array(num(0.4), num(0.8)), array(Boolean.TRUE, Boolean.FALSE)), num(1e-9));
  }

  @Test
  void MAXA() {
    assertValue(num(0.0), call("MAXA"));
    assertValue(num(0.0), call("MAXA", UNDEFINED));
    assertValue(Errors.NA, call("MAXA", Errors.NA));
    assertValue(num(1.0), call("MAXA", array(num(0.1), num(0.2)), array(num(0.4), num(0.8)), array(Boolean.TRUE, Boolean.FALSE)));
  }

  @Test
  void MAXIFS() {
    assertValue(num(8.0), call("MAXIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(4.0), num(4.0), num(1.0)), ">2"));
    assertValue(num(16.0), call("MAXIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(4.0), num(4.0), num(1.0)), "*"));
    assertValue(num(8.0), call("MAXIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(4.0), num(4.0), num(1.0)), ">2", array(num(1.0), num(4.0), num(4.0), num(4.0)), ">2"));
    assertValue(num(0.0), call("MAXIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2", array(num(1.0), num(1.0), num(1.0), num(1.0)), ">2"));
    assertValue(num(16.0), call("MAXIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2", array(num(1.0), num(1.0), num(1.0), num(1.0)), "*"));
  }

  @Test
  void MEDIAN() {
    assertValue(Errors.NUM, call("MEDIAN"));
    assertValue(Errors.NUM, call("MEDIAN", UNDEFINED));
    assertValue(Errors.NA, call("MEDIAN", Errors.NA));
    assertValue(num(3.0), call("MEDIAN", num(1.0), num(2.0), num(3.0), num(4.0), num(5.0)));
    assertApproximately(num(3.5), call("MEDIAN", num(1.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0)), num(1e-9));
  }

  @Test
  void MIN() {
    assertValue(num(0.0), call("MIN"));
    assertValue(num(0.0), call("MIN", UNDEFINED));
    assertValue(Errors.NA, call("MIN", Errors.NA));
    assertApproximately(num(0.1), call("MIN", array(num(0.1), num(0.2)), array(num(0.4), num(0.8)), array(Boolean.TRUE, Boolean.FALSE)), num(1e-9));
    assertValue(num(0.0), call("MIN", array(num(0.0), num(0.1), num(0.2)), array(num(0.4), num(0.8), num(1.0)), array(Boolean.TRUE, Boolean.FALSE)));
  }

  @Test
  void MINA() {
    assertValue(num(0.0), call("MINA"));
    assertValue(num(0.0), call("MINA", UNDEFINED));
    assertValue(Errors.NA, call("MINA", Errors.NA));
    assertValue(num(0.0), call("MINA", array(num(0.1), num(0.2)), array(num(0.4), num(0.8)), array(Boolean.TRUE, Boolean.FALSE)));
  }

  @Test
  void MINIFS() {
    assertValue(num(4.0), call("MINIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(4.0), num(4.0), num(1.0)), ">2"));
    assertValue(num(2.0), call("MINIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(4.0), num(4.0), num(1.0)), "*"));
    assertValue(num(4.0), call("MINIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(4.0), num(4.0), num(1.0)), ">2", array(num(4.0), num(4.0), num(4.0), num(1.0)), ">2"));
    assertValue(num(0.0), call("MINIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2", array(num(1.0), num(1.0), num(1.0), num(1.0)), ">2"));
    assertValue(num(8.0), call("MINIFS", array(num(2.0), num(4.0), num(8.0), num(16.0)), array(num(1.0), num(2.0), num(3.0), num(4.0)), ">2", array(num(1.0), num(1.0), num(1.0), num(1.0)), "*"));
  }

  @Test
  void MODE_MULT() {
    assertValue(Errors.VALUE, call("MODE.MULT", array(num(1.0), num(2.0), "invalid")));
  }

  @Test
  void MODE_SNGL() {
    assertValue(Errors.VALUE, call("MODE.SNGL", array(num(1.0), num(2.0), "invalid")));
  }

  @Test
  void NEGBINOM_DIST() {
    assertApproximately(num(0.05504866037517786), call("NEGBINOM.DIST", num(10.0), num(5.0), num(0.25), Boolean.FALSE), num(1e-9));
    assertApproximately(num(0.3135140584781766), call("NEGBINOM.DIST", num(10.0), num(5.0), num(0.25), Boolean.TRUE), num(1e-9));
    assertValue(Errors.VALUE, call("NEGBINOM.DIST", num(10.0), "invalid", num(0.25), Boolean.TRUE));
  }

  @Test
  void NORM_DIST() {
    assertApproximately(num(0.24197072451914337), call("NORM.DIST", num(1.0), num(0.0), num(1.0), Boolean.FALSE), num(1e-9));
    assertApproximately(num(0.8413447460685429), call("NORM.DIST", num(1.0), num(0.0), num(1.0), Boolean.TRUE), num(1e-9));
    assertValue(Errors.VALUE, call("NORM.DIST", "Hello World!", num(0.0), num(1.0), Boolean.FALSE));
    assertValue(Errors.VALUE, call("NORM.DIST", num(0.0), "Hello World!", num(1.0), Boolean.FALSE));
    assertValue(Errors.VALUE, call("NORM.DIST", num(0.0), num(0.0), "Hello World!", Boolean.FALSE));
    assertValue(Errors.NUM, call("NORM.DIST", num(0.0), num(0.0), num(-1.0), Boolean.FALSE));
  }

  @Test
  void NORM_INV() {
    assertApproximately(num(42.00000200956616), call("NORM.INV", num(0.908789), num(40.0), num(1.5)), num(1e-9));
    assertValue(Errors.VALUE, call("NORM.INV", num(0.908789), "invalid", num(1.5)));
  }

  @Test
  void NORM_S_DIST() {
    assertApproximately(num(0.8413447460685429), call("NORM.S.DIST", num(1.0), Boolean.TRUE), num(1e-9));
    assertApproximately(num(0.24197072451914337), call("NORM.S.DIST", num(1.0), Boolean.FALSE), num(1e-9));
    assertValue(Errors.VALUE, call("NORM.S.DIST", "invalid", Boolean.FALSE));
  }

  @Test
  void NORM_S_INV() {
    assertApproximately(num(1.3333346730441074), call("NORM.S.INV", num(0.908789)), num(1e-9));
    assertValue(Errors.VALUE, call("NORM.S.INV", "invalid"));
  }

  @Test
  void PERCENTILE_EXC() {
    assertValue(Errors.NUM, call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.0)));
    assertValue(Errors.NUM, call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.1)));
    assertValue(num(1.0), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.2)));
    assertApproximately(num(1.25), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.25)), num(1e-9));
    assertApproximately(num(1.5), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.3)), num(1e-9));
    assertValue(num(2.0), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.4)));
    assertApproximately(num(2.5), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.5)), num(1e-9));
    assertValue(num(3.0), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.6)));
    assertApproximately(num(3.5), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.7)), num(1e-9));
    assertApproximately(num(3.75), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.75)), num(1e-9));
    assertValue(num(4.0), call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.8)));
    assertValue(Errors.NUM, call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.9)));
    assertValue(Errors.NUM, call("PERCENTILE.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(1.0)));
    assertValue(Errors.VALUE, call("PERCENTILE.EXC", array(num(1.0), "invalid", num(3.0), num(4.0)), num(1.0)));
  }

  @Test
  void PERCENTILE_INC() {
    assertValue(num(1.0), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.0)));
    assertApproximately(num(1.3), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.1)), num(1e-9));
    assertApproximately(num(1.6), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.2)), num(1e-9));
    assertApproximately(num(1.75), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.25)), num(1e-9));
    assertApproximately(num(1.9), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.3)), num(1e-9));
    assertApproximately(num(2.2), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.4)), num(1e-9));
    assertApproximately(num(2.5), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.5)), num(1e-9));
    assertApproximately(num(2.8), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.6)), num(1e-9));
    assertApproximately(num(3.1), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.7)), num(1e-9));
    assertApproximately(num(3.25), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.75)), num(1e-9));
    assertApproximately(num(3.4), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.8)), num(1e-9));
    assertApproximately(num(3.7), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(0.9)), num(1e-9));
    assertValue(num(4.0), call("PERCENTILE.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(1.0)));
    assertValue(Errors.VALUE, call("PERCENTILE.INC", array(num(1.0), num(2.0), "invalid", num(4.0)), num(1.0)));
  }

  @Test
  void PERCENTRANK_EXC() {
    assertApproximately(num(0.2), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(1.0)), num(1e-9));
    assertApproximately(num(0.4), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(2.0)), num(1e-9));
    assertApproximately(num(0.6), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(3.0)), num(1e-9));
    assertApproximately(num(0.8), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(4.0)), num(1e-9));
    assertApproximately(num(0.25), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(1.25)), num(1e-9));
    assertApproximately(num(0.5), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(2.5)), num(1e-9));
    assertApproximately(num(0.75), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(3.75)), num(1e-9));
    assertApproximately(num(0.2), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(1.0), num(2.0)), num(1e-9));
    assertApproximately(num(0.4), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(2.0), num(2.0)), num(1e-9));
    assertApproximately(num(0.6), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(3.0), num(2.0)), num(1e-9));
    assertApproximately(num(0.8), call("PERCENTRANK.EXC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(4.0), num(2.0)), num(1e-9));
    assertValue(Errors.VALUE, call("PERCENTRANK.EXC", array(num(1.0), num(2.0), "invalid", num(4.0)), num(4.0), num(2.0)));
  }

  @Test
  void PERCENTRANK_INC() {
    assertValue(num(0.0), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(1.0)));
    assertApproximately(num(0.333), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(2.0)), num(1e-9));
    assertApproximately(num(0.666), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(3.0)), num(1e-9));
    assertValue(num(1.0), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(4.0)));
    assertApproximately(num(0.083), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(1.25)), num(1e-9));
    assertApproximately(num(0.5), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(2.5)), num(1e-9));
    assertApproximately(num(0.916), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(3.75)), num(1e-9));
    assertValue(num(0.0), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(1.0), num(2.0)));
    assertApproximately(num(0.33), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(2.0), num(2.0)), num(1e-9));
    assertApproximately(num(0.66), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(3.0), num(2.0)), num(1e-9));
    assertValue(num(1.0), call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), num(4.0), num(2.0)));
    assertValue(Errors.VALUE, call("PERCENTRANK.INC", array(num(1.0), num(2.0), num(3.0), num(4.0)), "invalid", num(2.0)));
  }

  @Test
  void PERMUT() {
    assertValue(num(970200.0), call("PERMUT", num(100.0), num(3.0)));
    assertValue(Errors.VALUE, call("PERMUT", num(100.0), "invalid"));
  }

  @Test
  void PERMUTATIONA() {
    assertValue(num(9.0), call("PERMUTATIONA", num(3.0), num(2.0)));
    assertValue(Errors.VALUE, call("PERMUTATIONA", "invalid", num(2.0)));
  }

  @Test
  void PHI() {
    assertApproximately(num(0.30113743215480443), call("PHI", num(0.75)), num(1e-9));
    assertValue(Errors.VALUE, call("PHI", "invalid"));
  }

  @Test
  void POISSON_DIST() {
    assertApproximately(num(0.12465201948308113), call("POISSON.DIST", num(2.0), num(5.0), Boolean.TRUE), num(1e-9));
    assertApproximately(num(0.08422433748856833), call("POISSON.DIST", num(2.0), num(5.0), Boolean.FALSE), num(1e-9));
    assertValue(Errors.VALUE, call("POISSON.DIST", num(2.0), "invalid", Boolean.FALSE));
  }

  @Test
  void ROW() {
    assertValue(Errors.NA, call("ROW"));
    assertValue(Errors.VALUE, call("ROW", "hello", num(1.0)));
  }

  @Test
  void SKEW() {
    assertApproximately(num(0.3595430714067974), call("SKEW", array(num(3.0), num(4.0), num(5.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0), num(4.0), num(7.0))), num(1e-9));
    assertValue(Errors.VALUE, call("SKEW", array(num(3.0), num(4.0), num(5.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0), "invalid", num(7.0))));
  }

  @Test
  void SKEW_P() {
    assertApproximately(num(0.303193339354144), call("SKEW.P", array(num(3.0), num(4.0), num(5.0), num(2.0), num(3.0), num(4.0), num(5.0), num(6.0), num(4.0), num(7.0))), num(1e-9));
    assertValue(Errors.VALUE, call("SKEW.P", array(num(3.0), num(4.0), num(5.0), "invalid", num(3.0), num(4.0), num(5.0), num(6.0), num(4.0), num(7.0))));
  }

  @Test
  void SMALL() {
    assertValue(num(4.0), call("SMALL", array(num(3.0), num(4.0), num(5.0), num(2.0), num(3.0), num(4.0), num(6.0), num(4.0), num(7.0)), num(4.0)));
    assertValue(Errors.VALUE, call("SMALL", array(num(3.0), num(4.0), num(5.0), num(2.0), "invalid", num(4.0), num(6.0), num(4.0), num(7.0)), num(4.0)));
  }

  @Test
  void STANDARDIZE() {
    assertApproximately(num(1.3333333333333333), call("STANDARDIZE", num(42.0), num(40.0), num(1.5)), num(1e-9));
    assertValue(num(0.0), call("STANDARDIZE", num(10.0), num(10.0), num(10.0)));
    assertValue(Errors.VALUE, call("STANDARDIZE", num(10.0), num(10.0), "invalid"));
  }

  @Test
  void STDEV_P() {
    assertValue(Errors.NUM, call("STDEV.P"));
  }

  @Test
  void STDEVPA() {
    assertValue(Errors.NUM, call("STDEVPA"));
  }

  @Test
  void T_DIST() {
    assertValue(Errors.NUM, call("T.DIST", num(1.959999998), num(60.0), num(0.0)));
    assertValue(Errors.VALUE, call("T.DIST", num(8.0), "invalid", num(1.0)));
    assertApproximately(num(0.027322465), call("T.DIST", num(1.959999998), num(60.0), num(1.0)), num(1e-9));
    assertApproximately(num(0.05464493), call("T.DIST", num(1.959999998), num(60.0), num(2.0)), num(1e-9));
    assertApproximately(num(0.014827220522043), call("T.DIST", num(3.31), num(4.0), num(1.0)), num(1e-9));
    assertApproximately(num(0.029654441044086), call("T.DIST", num(3.31), num(4.0), num(2.0)), num(1e-9));
  }

  @Test
  void T_DIST_2T() {
    assertValue(Errors.NA, call("T.DIST.2T"));
    assertValue(Errors.NA, call("T.DIST.2T", num(1.0)));
    assertValue(Errors.NUM, call("T.DIST.2T", num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("T.DIST.2T", num(1.1), num(0.0)));
    assertValue(Errors.VALUE, call("T.DIST.2T", "hello", num(1.0)));
    assertApproximately(num(0.092426312), call("T.DIST.2T", num(2.0), num(6.0)), num(1e-9));
    assertApproximately(num(0.002490664), call("T.DIST.2T", num(20.0), num(2.0)), num(1e-9));
    assertApproximately(num(0.05464493), call("T.DIST.2T", num(1.959999998), num(60.0)), num(1e-9));
  }

  @Test
  void T_DIST_RT() {
    assertValue(Errors.NA, call("T.DIST.RT"));
    assertValue(Errors.NA, call("T.DIST.RT", num(1.0)));
    assertValue(Errors.NUM, call("T.DIST.RT", num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("T.DIST.RT", num(1.1), num(0.0)));
    assertValue(Errors.VALUE, call("T.DIST.RT", "hello", num(1.0)));
    assertApproximately(num(0.025016522), call("T.DIST.RT", num(2.0), num(60.0)), num(1e-9));
    assertApproximately(num(0.046213156), call("T.DIST.RT", num(2.0), num(6.0)), num(1e-9));
    assertApproximately(num(0.027322465), call("T.DIST.RT", num(1.959999998), num(60.0)), num(1e-9));
  }

  @Test
  void T_INV() {
    assertApproximately(num(1.2958210933417948), call("T.INV", num(0.9), num(60.0)), num(1e-9));
    assertValue(Errors.VALUE, call("T.INV", num(0.9), "invalid"));
  }

  @Test
  void T_INV_2T() {
    assertApproximately(num(0.126194364), call("T.INV.2T", num(0.9), num(60.0)), num(1e-9));
    assertValue(Errors.VALUE, call("T.INV.2T", num(0.9), "invalid"));
    assertValue(Errors.VALUE, call("T.INV.2T", "invalid", num(60.0)));
    assertValue(Errors.NUM, call("T.INV.2T", num(-1.0), num(60.0)));
    assertValue(Errors.NUM, call("T.INV.2T", num(0.0), num(60.0)));
    assertValue(Errors.NUM, call("T.INV.2T", num(1.1), num(60.0)));
    assertValue(Errors.NUM, call("T.INV.2T", num(0.9), num(0.5)));
  }

  @Test
  void TRIMMEAN() {
    assertApproximately(num(3.7777777777777777), call("TRIMMEAN", array(num(4.0), num(5.0), num(6.0), num(7.0), num(2.0), num(3.0), num(4.0), num(5.0), num(1.0), num(2.0), num(3.0)), num(0.2)), num(1e-9));
    assertValue(Errors.VALUE, call("TRIMMEAN", array(num(4.0), num(5.0), num(6.0), "invalid", num(1.0), num(2.0), num(3.0)), num(0.2)));
  }

  @Test
  void VAR_P() {
    assertApproximately(num(13.333333333333334), call("VAR.P", num(1.0), num(2.0), num(3.0), num(4.0), num(10.0), num(10.0)), num(1e-9));
    assertApproximately(num(1.25), call("VAR.P", num(1.0), num(2.0), num(3.0), num(4.0), Boolean.FALSE, Boolean.TRUE), num(1e-9));
    assertApproximately(num(1.25), call("VAR.P", num(1.0), num(2.0), num(3.0), num(4.0), "count as zero", Boolean.FALSE, Boolean.TRUE), num(1e-9));
    assertValue(Errors.NUM, call("VAR.P"));
  }

  @Test
  void VAR_S() {
    assertValue(num(16.0), call("VAR.S", num(1.0), num(2.0), num(3.0), num(4.0), num(10.0), num(10.0)));
    assertApproximately(num(1.6666666666666667), call("VAR.S", num(1.0), num(2.0), num(3.0), num(4.0), Boolean.FALSE, Boolean.TRUE), num(1e-9));
    assertApproximately(num(1.6666666666666667), call("VAR.S", num(1.0), num(2.0), num(3.0), num(4.0), "count as zero", Boolean.FALSE, Boolean.TRUE), num(1e-9));
  }

  @Test
  void VARA() {
    assertValue(num(16.0), call("VARA", num(1.0), num(2.0), num(3.0), num(4.0), num(10.0), num(10.0)));
    assertApproximately(num(2.166666666666667), call("VARA", num(1.0), num(2.0), num(3.0), num(4.0), Boolean.FALSE, Boolean.TRUE), num(1e-9));
    assertApproximately(num(2.285714285714286), call("VARA", num(1.0), num(2.0), num(3.0), num(4.0), "count as zero", Boolean.FALSE, Boolean.TRUE), num(1e-9));
  }

  @Test
  void VARPA() {
    assertApproximately(num(13.333333333333334), call("VARPA", num(1.0), num(2.0), num(3.0), num(4.0), num(10.0), num(10.0)), num(1e-9));
    assertApproximately(num(1.8055555555555556), call("VARPA", num(1.0), num(2.0), num(3.0), num(4.0), Boolean.FALSE, Boolean.TRUE), num(1e-9));
    assertApproximately(num(1.959183673469388), call("VARPA", num(1.0), num(2.0), num(3.0), num(4.0), "count as zero", Boolean.FALSE, Boolean.TRUE), num(1e-9));
    assertValue(Errors.NUM, call("VARPA"));
  }

  @Test
  void WEIBULL_DIST() {
    assertApproximately(num(0.9295813900692769), call("WEIBULL.DIST", num(105.0), num(20.0), num(100.0), Boolean.TRUE), num(1e-9));
    assertApproximately(num(0.03558886402450435), call("WEIBULL.DIST", num(105.0), num(20.0), num(100.0), Boolean.FALSE), num(1e-9));
    assertValue(Errors.VALUE, call("WEIBULL.DIST", num(105.0), num(20.0), "invalid", Boolean.FALSE));
  }

}
