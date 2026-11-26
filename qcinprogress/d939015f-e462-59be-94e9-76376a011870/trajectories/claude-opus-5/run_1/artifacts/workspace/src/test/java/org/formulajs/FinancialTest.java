package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class FinancialTest {
  @Test
  void ACCRINT() {
    assertValue(Errors.NUM, call("ACCRINT", "2/2/2012", "12/4/2013", "2/1/2012", num(0.1), num(1000.0), num(4.0), num(4.0), Boolean.FALSE));
    assertValue(Errors.VALUE, call("ACCRINT", "Hello World!", "3/30/2012", "12/4/2013", num(0.1), num(1000.0), num(2.0), num(0.0)));
    assertValue(Errors.VALUE, call("ACCRINT", "2/2/2012", "Hello World!", "12/4/2013", num(0.1), num(1000.0), num(2.0), num(0.0)));
    assertValue(Errors.VALUE, call("ACCRINT", "2/2/2012", "3/30/2012", "Hello World!", num(0.1), num(1000.0), num(2.0), num(0.0)));
    assertValue(Errors.NUM, call("ACCRINT", "2/2/2012", "3/30/2012", "12/4/2013", num(0.0), num(1000.0), num(2.0), num(0.0)));
    assertValue(Errors.NUM, call("ACCRINT", "2/2/2012", "3/30/2012", "12/4/2013", num(-0.1), num(1000.0), num(2.0), num(0.0)));
    assertValue(Errors.NUM, call("ACCRINT", "2/2/2012", "3/30/2012", "12/4/2013", num(0.1), num(0.0), num(2.0), num(0.0)));
    assertValue(Errors.NUM, call("ACCRINT", "2/2/2012", "3/30/2012", "12/4/2013", num(0.1), num(-1000.0), num(2.0), num(0.0)));
    assertValue(Errors.NUM, call("ACCRINT", "2/2/2012", "3/30/2012", "12/4/2013", num(0.1), num(1000.0), num(3.0), num(0.0)));
    assertValue(Errors.NUM, call("ACCRINT", "2/2/2012", "3/30/2012", "12/4/2013", num(0.1), num(1000.0), num(2.0), num(5.0)));
  }

  @Test
  void COUPDAYS() {
    assertValue(num(181.0), call("COUPDAYS", "01/25/2011", "11/15/2011", num(2.0), num(1.0)));
    assertValue(num(181.0), call("COUPDAYS", "01/25/2011", "11/15/2011", "2", num(1.0)));
    assertValue(num(181.0), call("COUPDAYS", "01/25/2011", "11/15/2011", num(2.0), "1"));
    assertValue(num(181.0), call("COUPDAYS", "01/25/2011", "11/15/2011", "2", "1"));
    assertValue(Errors.VALUE, call("COUPDAYS", "01/32/2011", "11/15/2011", num(2.0), num(1.0)));
    assertValue(Errors.VALUE, call("COUPDAYS", "01/25/2011", "11/33/2011", num(2.0), num(1.0)));
    assertValue(Errors.VALUE, call("COUPDAYS", "01/32/2011", "11/33/2011", num(2.0), num(1.0)));
    assertValue(Errors.NUM, call("COUPDAYS", "01/25/2011", "11/15/2011", num(0.0), num(1.0)));
    assertValue(num(365.0), call("COUPDAYS", "01/25/2011", "11/15/2011", num(1.0), num(1.0)));
    assertValue(Errors.NUM, call("COUPDAYS", "01/25/2011", "11/15/2011", num(3.0), num(1.0)));
    assertValue(num(92.0), call("COUPDAYS", "01/25/2011", "11/15/2011", num(4.0), num(1.0)));
    assertValue(Errors.NUM, call("COUPDAYS", "01/25/2011", "11/15/2011", num(5.0), num(1.0)));
    assertValue(Errors.NUM, call("COUPDAYS", "01/25/2011", "11/15/2011", num(2.0), num(-1.0)));
    assertValue(num(180.0), call("COUPDAYS", "01/25/2011", "11/15/2011", num(2.0), num(0.0)));
    assertValue(num(180.0), call("COUPDAYS", "01/25/2011", "11/15/2011", num(2.0), num(2.0)));
    assertValue(num(182.5), call("COUPDAYS", "01/25/2011", "11/15/2011", num(2.0), num(3.0)));
    assertValue(num(180.0), call("COUPDAYS", "01/25/2011", "11/15/2011", num(2.0), num(4.0)));
    assertValue(Errors.NUM, call("COUPDAYS", "01/25/2011", "11/15/2011", num(2.0), num(5.0)));
    assertValue(Errors.NUM, call("COUPDAYS", "12/25/2011", "11/15/2011", num(2.0), num(5.0)));
  }

  @Test
  void CUMIPMT() {
    assertApproximately(num(-262.766924283291), call("CUMIPMT", num(0.005333), num(120.0), num(737.17), num(1.0), num(120.0), num(0.0)), num(1e-9));
    assertApproximately(num(-257.462548900007), call("CUMIPMT", num(0.005333), num(120.0), num(737.17), num(1.0), num(120.0), num(1.0)), num(1e-9));
  }

  @Test
  void DB() {
    assertValue(num(319000.0), call("DB", num(1000000.0), num(100000.0), num(6.0), num(1.0)));
    assertValue(num(217239.0), call("DB", num(1000000.0), num(100000.0), num(6.0), num(2.0)));
    assertApproximately(num(147939.759), call("DB", num(1000000.0), num(100000.0), num(6.0), num(3.0)), num(1e-9));
    assertApproximately(num(100746.97587900002), call("DB", num(1000000.0), num(100000.0), num(6.0), num(4.0)), num(1e-9));
    assertApproximately(num(68608.690573599), call("DB", num(1000000.0), num(100000.0), num(6.0), num(5.0)), num(1e-9));
    assertApproximately(num(46722.518280620934), call("DB", num(1000000.0), num(100000.0), num(6.0), num(6.0)), num(1e-9));
    assertValue(num(159500.0), call("DB", num(1000000.0), num(100000.0), num(6.0), num(1.0), num(6.0)));
    assertApproximately(num(268119.5), call("DB", num(1000000.0), num(100000.0), num(6.0), num(2.0), num(6.0)), num(1e-9));
    assertApproximately(num(182589.3795), call("DB", num(1000000.0), num(100000.0), num(6.0), num(3.0), num(6.0)), num(1e-9));
    assertApproximately(num(124343.36743949998), call("DB", num(1000000.0), num(100000.0), num(6.0), num(4.0), num(6.0)), num(1e-9));
    assertApproximately(num(84677.83322629951), call("DB", num(1000000.0), num(100000.0), num(6.0), num(5.0), num(6.0)), num(1e-9));
    assertApproximately(num(57665.60442710997), call("DB", num(1000000.0), num(100000.0), num(6.0), num(6.0), num(6.0)), num(1e-9));
    assertValue(num(239250.0), call("DB", num(1000000.0), num(100000.0), num(6.0), num(1.0), num(9.0)));
    assertApproximately(num(242679.25), call("DB", num(1000000.0), num(100000.0), num(6.0), num(2.0), num(9.0)), num(1e-9));
    assertApproximately(num(165264.56925), call("DB", num(1000000.0), num(100000.0), num(6.0), num(3.0), num(9.0)), num(1e-9));
    assertApproximately(num(112545.17165925002), call("DB", num(1000000.0), num(100000.0), num(6.0), num(4.0), num(9.0)), num(1e-9));
    assertApproximately(num(76643.26189994926), call("DB", num(1000000.0), num(100000.0), num(6.0), num(5.0), num(9.0)), num(1e-9));
    assertApproximately(num(52194.061353865436), call("DB", num(1000000.0), num(100000.0), num(6.0), num(6.0), num(9.0)), num(1e-9));
    assertValue(Errors.VALUE, call("DB", "Hello World!", num(100000.0), num(6.0), num(1.0), num(6.0)));
    assertValue(Errors.VALUE, call("DB", num(1000000.0), "Hello World!", num(6.0), num(1.0), num(6.0)));
    assertValue(Errors.VALUE, call("DB", num(1000000.0), num(100000.0), "Hello World!", num(1.0), num(6.0)));
    assertValue(Errors.VALUE, call("DB", num(1000000.0), num(100000.0), num(6.0), "Hello World!", num(6.0)));
    assertValue(Errors.VALUE, call("DB", num(1000000.0), num(100000.0), num(6.0), num(1.0), "Hello World!"));
    assertValue(Errors.NUM, call("DB", num(-1000000.0), num(100000.0), num(6.0), num(1.0), num(6.0)));
    assertValue(Errors.NUM, call("DB", num(1000000.0), num(-100000.0), num(6.0), num(1.0), num(6.0)));
    assertValue(Errors.NUM, call("DB", num(1000000.0), num(100000.0), num(-6.0), num(1.0), num(6.0)));
    assertValue(Errors.NUM, call("DB", num(1000000.0), num(100000.0), num(6.0), num(-1.0), num(6.0)));
    assertValue(Errors.NUM, call("DB", num(1000000.0), num(100000.0), num(6.0), num(1.0), num(-1.0)));
    assertValue(Errors.NUM, call("DB", num(1000000.0), num(100000.0), num(6.0), num(1.0), num(13.0)));
    assertValue(Errors.NUM, call("DB", num(1000000.0), num(100000.0), num(6.0), num(7.0), num(6.0)));
    assertValue(num(0.0), call("DB", num(1000000.0), num(1000000.0), num(6.0), num(1.0), num(6.0)));
    assertValue(num(0.0), call("DB", num(100000.0), num(1000000.0), num(6.0), num(1.0), num(6.0)));
  }

  @Test
  void DDB() {
    assertApproximately(num(333333.3333333333), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(1.0)), num(1e-9));
    assertApproximately(num(222222.22222222225), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(2.0)), num(1e-9));
    assertApproximately(num(148148.14814814815), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(3.0)), num(1e-9));
    assertApproximately(num(98765.43209876546), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(4.0)), num(1e-9));
    assertApproximately(num(65843.62139917696), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(5.0)), num(1e-9));
    assertApproximately(num(31687.242798353895), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(6.0)), num(1e-9));
    assertValue(num(250000.0), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(1.0), num(1.5)));
    assertValue(num(187500.0), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(2.0), num(1.5)));
    assertValue(num(140625.0), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(3.0), num(1.5)));
    assertApproximately(num(105468.75), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(4.0), num(1.5)), num(1e-9));
    assertApproximately(num(79101.5625), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(5.0), num(1.5)), num(1e-9));
    assertApproximately(num(59326.171875), call("DDB", num(1000000.0), num(100000.0), num(6.0), num(6.0), num(1.5)), num(1e-9));
    assertValue(Errors.VALUE, call("DDB", "Hello World!", num(100000.0), num(6.0), num(6.0), num(1.5)));
    assertValue(Errors.VALUE, call("DDB", num(1000000.0), "Hello World!", num(6.0), num(6.0), num(1.5)));
    assertValue(Errors.VALUE, call("DDB", num(1000000.0), num(100000.0), "Hello World!", num(6.0), num(1.5)));
    assertValue(Errors.VALUE, call("DDB", num(1000000.0), num(100000.0), num(6.0), "Hello World!", num(1.5)));
    assertValue(Errors.VALUE, call("DDB", num(1000000.0), num(100000.0), num(6.0), num(6.0), "Hello World!"));
    assertValue(Errors.NUM, call("DDB", num(-1000000.0), num(100000.0), num(6.0), num(1.0), num(1.5)));
    assertValue(Errors.NUM, call("DDB", num(1000000.0), num(-100000.0), num(6.0), num(1.0), num(1.5)));
    assertValue(Errors.NUM, call("DDB", num(1000000.0), num(100000.0), num(-6.0), num(1.0), num(1.5)));
    assertValue(Errors.NUM, call("DDB", num(1000000.0), num(100000.0), num(6.0), num(-1.0), num(1.5)));
    assertValue(Errors.NUM, call("DDB", num(1000000.0), num(100000.0), num(6.0), num(1.0), num(-1.5)));
    assertValue(Errors.NUM, call("DDB", num(1000000.0), num(100000.0), num(6.0), num(1.0), num(0.0)));
    assertValue(Errors.NUM, call("DDB", num(1000000.0), num(100000.0), num(6.0), num(7.0), num(1.5)));
    assertValue(num(0.0), call("DDB", num(1000000.0), num(1000000.0), num(6.0), num(1.0), num(1.5)));
    assertValue(num(0.0), call("DDB", num(100000.0), num(1000000.0), num(6.0), num(1.0), num(1.5)));
  }

  @Test
  void should_calculate_the_discount_rate_for_a_security() {
    assertApproximately(num(0.0383), call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(100.0), num(0.0)), num(1e-11));
    assertApproximately(num(0.03883194444), call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(100.0), num(1.0)), num(1e-11));
    assertApproximately(num(0.0383), call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(100.0), num(2.0)), num(1e-11));
    assertApproximately(num(0.03883194444), call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(100.0), num(3.0)), num(1e-11));
    assertApproximately(num(0.03977307692), call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(100.0), num(4.0)), num(1e-11));
    assertApproximately(num(0.04459830508), call("DISC", "01/04/2023", "12/28/2023", num(95.6145), num(100.0), num(0.0)), num(1e-11));
    assertApproximately(num(0.0447125), call("DISC", "01/04/2023", "12/28/2023", num(95.6145), num(100.0), num(1.0)), num(1e-11));
    assertApproximately(num(0.0441), call("DISC", "01/04/2023", "12/28/2023", num(95.6145), num(100.0), num(2.0)), num(1e-11));
    assertApproximately(num(0.0447125), call("DISC", "01/04/2023", "12/28/2023", num(95.6145), num(100.0), num(3.0)), num(1e-11));
    assertApproximately(num(0.04459830508), call("DISC", "01/04/2023", "12/28/2023", num(95.6145), num(100.0), num(4.0)), num(1e-11));
  }

  @Test
  void should_throw_an_error_if_input_is_out_of_bounds() {
    assertValue(Errors.NUM, call("DISC", "01/04/2023", "01/31/2023", num(-1.0), num(100.0), num(1.0)));
    assertValue(Errors.NUM, call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(100.0), num(-1.0)));
    assertValue(Errors.NUM, call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(100.0), num(5.0)));
  }

  @Test
  void should_throw_an_error_if_input_is_of_unsupported_type_format() {
    assertValue(Errors.VALUE, call("DISC", "Hello World!", "01/31/2023", num(99.71275), num(100.0), num(1.0)));
    assertValue(Errors.VALUE, call("DISC", "01/04/2023", "Hello World!", num(99.71275), num(100.0), num(1.0)));
    assertValue(Errors.VALUE, call("DISC", "01/04/2023", "01/31/2023", "Hello World!", num(100.0), num(1.0)));
    assertValue(Errors.VALUE, call("DISC", "01/04/2023", "01/31/2023", num(99.71275), "Hello World!", num(1.0)));
    assertValue(Errors.VALUE, call("DISC", "01/04/2023", "01/31/2023", num(99.71275), num(100.0), "Hello World!"));
  }

  @Test
  void should_throw_an_error_if_maturity_is_earlier_than_settlement() {
    assertValue(Errors.VALUE, call("DISC", "01/04/2023", "01/03/2023", num(99.71275), num(100.0), num(1.0)));
  }

  @Test
  void DOLLARDE() {
    assertApproximately(num(1.1), call("DOLLARDE", num(1.1), num(1.0)), num(1e-9));
    assertApproximately(num(1.5), call("DOLLARDE", num(1.1), num(2.0)), num(1e-9));
    assertApproximately(num(1.25), call("DOLLARDE", num(1.1), num(4.0)), num(1e-9));
    assertApproximately(num(1.125), call("DOLLARDE", num(1.1), num(8.0)), num(1e-9));
    assertApproximately(num(1.625), call("DOLLARDE", num(1.1), num(16.0)), num(1e-9));
    assertApproximately(num(1.3125), call("DOLLARDE", num(1.1), num(32.0)), num(1e-9));
    assertApproximately(num(-1.1), call("DOLLARDE", num(-1.1), num(1.0)), num(1e-9));
    assertApproximately(num(-1.5), call("DOLLARDE", num(-1.1), num(2.0)), num(1e-9));
    assertApproximately(num(-1.25), call("DOLLARDE", num(-1.1), num(4.0)), num(1e-9));
    assertApproximately(num(-1.125), call("DOLLARDE", num(-1.1), num(8.0)), num(1e-9));
    assertApproximately(num(-1.625), call("DOLLARDE", num(-1.1), num(16.0)), num(1e-9));
    assertApproximately(num(-1.3125), call("DOLLARDE", num(-1.1), num(32.0)), num(1e-9));
    assertApproximately(num(1.1), call("DOLLARDE", num(1.1), num(1.5)), num(1e-9));
    assertValue(Errors.VALUE, call("DOLLARDE", "Hello World!", num(1.0)));
    assertValue(Errors.VALUE, call("DOLLARDE", num(1.1), "Hello World!"));
    assertValue(Errors.NUM, call("DOLLARDE", num(1.1), num(-1.0)));
    assertValue(Errors.DIV0, call("DOLLARDE", num(1.1), num(0.5)));
  }

  @Test
  void DOLLARFR() {
    assertApproximately(num(1.1), call("DOLLARFR", num(1.1), num(1.0)), num(1e-9));
    assertApproximately(num(1.1), call("DOLLARFR", num(1.5), num(2.0)), num(1e-9));
    assertApproximately(num(1.1), call("DOLLARFR", num(1.25), num(4.0)), num(1e-9));
    assertApproximately(num(1.1), call("DOLLARFR", num(1.125), num(8.0)), num(1e-9));
    assertApproximately(num(1.1), call("DOLLARFR", num(1.625), num(16.0)), num(1e-9));
    assertApproximately(num(1.1), call("DOLLARFR", num(1.3125), num(32.0)), num(1e-9));
    assertApproximately(num(-1.1), call("DOLLARFR", num(-1.1), num(1.0)), num(1e-9));
    assertApproximately(num(-1.1), call("DOLLARFR", num(-1.5), num(2.0)), num(1e-9));
    assertApproximately(num(-1.1), call("DOLLARFR", num(-1.25), num(4.0)), num(1e-9));
    assertApproximately(num(-1.1), call("DOLLARFR", num(-1.125), num(8.0)), num(1e-9));
    assertApproximately(num(-1.1), call("DOLLARFR", num(-1.625), num(16.0)), num(1e-9));
    assertApproximately(num(-1.1), call("DOLLARFR", num(-1.3125), num(32.0)), num(1e-9));
    assertApproximately(num(-1.1), call("DOLLARFR", num(-1.1), num(1.5)), num(1e-9));
    assertValue(Errors.VALUE, call("DOLLARFR", "Hello World!", num(1.0)));
    assertValue(Errors.VALUE, call("DOLLARFR", num(1.5), "Hello World!"));
    assertValue(Errors.NUM, call("DOLLARFR", num(1.5), num(-1.0)));
    assertValue(Errors.DIV0, call("DOLLARFR", num(1.5), num(0.5)));
  }

  @Test
  void EFFECT() {
    assertApproximately(num(0.10381289062499977), call("EFFECT", num(0.1), num(4.0)), num(1e-9));
    assertApproximately(num(0.10381289062499977), call("EFFECT", num(0.1), num(4.5)), num(1e-9));
    assertValue(Errors.VALUE, call("EFFECT", "Hello", num(4.0)));
    assertValue(Errors.VALUE, call("EFFECT", num(0.1), "World"));
    assertValue(Errors.NUM, call("EFFECT", num(-0.1), num(4.0)));
    assertValue(Errors.NUM, call("EFFECT", num(0.1), num(0.5)));
  }

  @Test
  void FV() {
    assertValue(num(2200.0), call("FV", num(0.0), num(12.0), num(-100.0), num(-1000.0), num(1.0)));
    assertValue(Errors.VALUE, call("FV", "invalid", num(12.0), num(-100.0), num(-1000.0), num(1.0)));
  }

  @Test
  void FVSCHEDULE() {
    assertApproximately(num(133.08900000000003), call("FVSCHEDULE", num(100.0), array(num(0.09), num(0.1), num(0.11))), num(1e-9));
    assertValue(Errors.VALUE, call("FVSCHEDULE", num(100.0), array("Hello World!", num(0.1), num(0.11))));
  }

  @Test
  void IRR() {
    assertApproximately(num(0.05715142887178467), call("IRR", array(num(-75000.0), num(12000.0), num(15000.0), num(18000.0), num(21000.0), num(24000.0))), num(1e-9));
    assertValue(Errors.NUM, call("IRR", array(num(12000.0), num(15000.0), num(18000.0), num(21000.0), num(24000.0))));
    assertValue(Errors.NUM, call("IRR", array(num(-12000.0), num(-15000.0), num(-18000.0), num(-21000.0), num(-24000.0))));
    assertValue(Errors.VALUE, call("IRR", array(num(-12000.0), num(-15000.0), num(-18000.0), num(-21000.0), num(-24000.0)), "invalid"));
  }

  @Test
  void should_escape_undefined_value() {
    assertApproximately(num(0.13918184162670671), call("IRR", array(num(-4500.0), num(3045.0), num(2371.0))), num(1e-9));
    assertApproximately(num(0.13918184162670671), call("IRR", array(num(-4500.0), null, num(3045.0), null, num(2371.0))), num(1e-9));
    assertApproximately(num(0.13918184162670671), call("IRR", array(array(num(-4500.0)), array((Object) null), array(num(3045.0)), array((Object) null), array(num(2371.0)))), num(1e-9));
  }

  @Test
  void MIRR() {
    assertValue(Errors.VALUE, call("MIRR", array(num(-75000.0), num(12000.0), num(15000.0), num(18000.0), num(21000.0), num(24000.0)), "invalid", num(0.12)));
  }

  @Test
  void NOMINAL() {
    assertApproximately(num(0.09645475633778045), call("NOMINAL", num(0.1), num(4.0)), num(1e-9));
    assertApproximately(num(0.09645475633778045), call("NOMINAL", num(0.1), num(4.5)), num(1e-9));
    assertValue(Errors.VALUE, call("NOMINAL", "Hello", num(4.0)));
    assertValue(Errors.VALUE, call("NOMINAL", num(0.1), "World"));
    assertValue(Errors.NUM, call("NOMINAL", num(-0.1), num(4.0)));
    assertValue(Errors.NUM, call("NOMINAL", num(0.1), num(0.5)));
  }

  @Test
  void NPER() {
    assertValue(num(90.0), call("NPER", num(0.0), num(-100.0), num(-1000.0), num(10000.0)));
    assertValue(Errors.VALUE, call("NPER", "invalid", num(-100.0), num(-1000.0)));
  }

  @Test
  void NPV() {
    assertApproximately(num(1031.3503176012546), call("NPV", num(0.1), num(-10000.0), num(2000.0), num(4000.0), num(8000.0)), num(1e-9));
    assertApproximately(num(1031.3503176012546), call("NPV", num(0.1), array(num(-10000.0), num(2000.0), num(4000.0), num(8000.0))), num(1e-9));
    assertApproximately(num(-68181.81818181818), call("NPV", num(0.1), array(num(-75000.0))), num(1e-9));
    assertApproximately(num(62448.362521940246), call("NPV", num(0.12), array(num(12000.0), num(15000.0), num(18000.0), num(21000.0), num(24000.0))), num(1e-9));
    assertValue(Errors.VALUE, call("NPV", "invalid", array(num(12000.0), num(15000.0), num(18000.0), num(21000.0), num(24000.0))));
  }

  @Test
  void PDURATION() {
    assertApproximately(num(7.272540897341714), call("PDURATION", num(0.1), num(1000.0), num(2000.0)), num(1e-9));
    assertValue(Errors.VALUE, call("PDURATION", "Hello World!", num(1000.0), num(2000.0)));
    assertValue(Errors.VALUE, call("PDURATION", num(0.1), "Hello World!", num(2000.0)));
    assertValue(Errors.VALUE, call("PDURATION", num(0.1), num(1000.0), "Hello World!"));
    assertValue(Errors.NUM, call("PDURATION", num(0.0), num(1000.0), num(2000.0)));
    assertValue(Errors.NUM, call("PDURATION", num(-0.1), num(1000.0), num(2000.0)));
  }

  @Test
  void PPMT() {
    assertApproximately(num(-27598.05346242135), call("PPMT", num(0.08), num(10.0), num(10.0), num(200000.0)), num(10e-9));
  }

  @Test
  void should_calculate_the_price_of_a_discounted_security() {
    assertApproximately(num(99.72555556), call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(100.0), num(0.0)), num(1e-8));
    assertApproximately(num(99.72931507), call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(100.0), num(1.0)), num(1e-8));
    assertApproximately(num(99.72555556), call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(100.0), num(2.0)), num(1e-8));
    assertApproximately(num(99.72931507), call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(100.0), num(3.0)), num(1e-8));
    assertApproximately(num(99.73611111), call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(100.0), num(4.0)), num(1e-8));
    assertApproximately(num(95.68555556), call("PRICEDISC", "01/05/2023", "12/28/2023", num(0.044), num(100.0), num(0.0)), num(1e-8));
    assertApproximately(num(95.69643836), call("PRICEDISC", "01/05/2023", "12/28/2023", num(0.044), num(100.0), num(1.0)), num(1e-8));
    assertApproximately(num(95.63666667), call("PRICEDISC", "01/05/2023", "12/28/2023", num(0.044), num(100.0), num(2.0)), num(1e-8));
    assertApproximately(num(95.69643836), call("PRICEDISC", "01/05/2023", "12/28/2023", num(0.044), num(100.0), num(3.0)), num(1e-8));
    assertApproximately(num(95.68555556), call("PRICEDISC", "01/05/2023", "12/28/2023", num(0.044), num(100.0), num(4.0)), num(1e-8));
  }

  @Test
  void should_throw_an_error_if_input_is_out_of_bounds_() {
    assertValue(Errors.NUM, call("PRICEDISC", "01/05/2023", "01/31/2023", num(-1.0), num(100.0), num(1.0)));
    assertValue(Errors.NUM, call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(100.0), num(-1.0)));
    assertValue(Errors.NUM, call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(100.0), num(5.0)));
  }

  @Test
  void should_throw_an_error_if_input_is_of_unsupported_type_format_() {
    assertValue(Errors.VALUE, call("PRICEDISC", "Hello World!", "01/31/2023", num(0.038), num(100.0), num(1.0)));
    assertValue(Errors.VALUE, call("PRICEDISC", "01/05/2023", "Hello World!", num(0.038), num(100.0), num(1.0)));
    assertValue(Errors.VALUE, call("PRICEDISC", "01/05/2023", "01/31/2023", "Hello World!", num(100.0), num(1.0)));
    assertValue(Errors.VALUE, call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), "Hello World!", num(1.0)));
    assertValue(Errors.VALUE, call("PRICEDISC", "01/05/2023", "01/31/2023", num(0.038), num(100.0), "Hello World!"));
  }

  @Test
  void should_throw_an_error_if_maturity_is_earlier_than_settlement_() {
    assertValue(Errors.VALUE, call("PRICEDISC", "01/05/2023", "01/04/2023", num(0.038), num(100.0), num(1.0)));
  }

  @Test
  void RATE() {
    assertValue(Errors.VALUE, call("RATE", "invalid", num(-1000.0), num(-10000.0), num(100000.0), num(1.0), num(1e-11)));
    assertApproximately(num(0.10646164), call("RATE", num(37.0), num(-7200.0), num(-40000.0), num(4477839.0), num(0.0)), num(1e-9));
  }

  @Test
  void RRI() {
    assertApproximately(num(0.011985024140399592), call("RRI", num(8.0), num(10000.0), num(11000.0)), num(1e-9));
    assertValue(Errors.VALUE, call("RRI", num(Double.NaN), num(10000.0), num(11000.0)));
    assertValue(Errors.NUM, call("RRI", num(0.0), num(10000.0), num(11000.0)));
  }

  @Test
  void SLN() {
    assertValue(num(2250.0), call("SLN", num(30000.0), num(7500.0), num(10.0)));
    assertValue(Errors.VALUE, call("SLN", num(Double.NaN), num(7500.0), num(10.0)));
    assertValue(Errors.NUM, call("SLN", num(30000.0), num(7500.0), num(0.0)));
  }

  @Test
  void SYD() {
    assertApproximately(num(4.181818181818182), call("SYD", num(30.0), num(7.0), num(10.0), num(1.0)), num(1e-9));
    assertValue(Errors.VALUE, call("SYD", num(Double.NaN), num(7.0), num(10.0), num(1.0)));
    assertValue(Errors.NUM, call("SYD", num(30.0), num(7.0), num(0.0), num(1.0)));
    assertValue(Errors.NUM, call("SYD", num(30.0), num(7.0), num(10.0), num(11.0)));
  }

  @Test
  void TBILLEQ() {
    assertApproximately(num(0.09412721351734614), call("TBILLEQ", "03/31/2008", "06/01/2008", num(0.0914)), num(1e-9));
    assertValue(Errors.VALUE, call("TBILLEQ", "invalid date", "06/01/2008", num(0.0914)));
    assertValue(Errors.NUM, call("TBILLEQ", "03/31/2008", "06/01/2008", num(0.0)));
    assertValue(Errors.NUM, call("TBILLEQ", "09/31/2008", "06/01/2008", num(0.0914)));
    assertValue(Errors.NUM, call("TBILLEQ", "03/31/2008", "06/01/2009", num(0.0914)));
  }

  @Test
  void TBILLPRICE() {
    assertApproximately(num(98.45127777777778), call("TBILLPRICE", "03/31/2008", "06/01/2008", num(0.0914)), num(1e-9));
    assertValue(Errors.VALUE, call("TBILLPRICE", "invalid date", "06/01/2008", num(0.0914)));
    assertValue(Errors.NUM, call("TBILLPRICE", "03/31/2008", "06/01/2008", num(0.0)));
    assertValue(Errors.NUM, call("TBILLPRICE", "09/31/2008", "06/01/2008", num(0.0914)));
    assertValue(Errors.NUM, call("TBILLPRICE", "03/31/2008", "06/01/2009", num(0.0914)));
  }

  @Test
  void TBILLYIELD() {
    assertValue(Errors.VALUE, call("TBILLYIELD", "invalid date", "06/01/2008", num(0.0914)));
    assertValue(Errors.NUM, call("TBILLYIELD", "03/31/2008", "06/01/2008", num(0.0)));
    assertValue(Errors.NUM, call("TBILLYIELD", "09/31/2008", "06/01/2008", num(0.0914)));
    assertValue(Errors.NUM, call("TBILLYIELD", "03/31/2008", "06/01/2009", num(0.0914)));
  }

}
