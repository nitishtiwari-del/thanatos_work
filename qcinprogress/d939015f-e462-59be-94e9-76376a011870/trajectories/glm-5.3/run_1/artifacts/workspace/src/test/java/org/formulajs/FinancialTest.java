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

/** The tests ported from financial.js. */
final class FinancialTest {

  @Test
  void financial_ACCRINT() {
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 0.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 0.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 0.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.58413132694938, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 1.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.58413132694938, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 1.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.58413132694938, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 1.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(186.38888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 2.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(186.38888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 2.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(186.38888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 2.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.83561643835617, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 3.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.83561643835617, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 3.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.83561643835617, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 3.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 4.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 4.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 4.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 0.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 0.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 0.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.58413132694938, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 1.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.58413132694938, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 1.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.58413132694938, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 1.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(186.38888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 2.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(186.38888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 2.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(186.38888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 2.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.83561643835617, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 3.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.83561643835617, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 3.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.83561643835617, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 3.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 1.0, 4.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 2.0, 4.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(183.88888888888889, Financial.ACCRINT(new Object[] {"2/2/2012", "3/30/2012", "12/4/2013", 0.1, 1000.0, 4.0, 4.0, Boolean.FALSE}), 1e-9);
    JsHelper.assertClose(16.11111111111111, Financial.ACCRINT(new Object[] {"2/2/2012", "12/4/2013", "3/30/2012", 0.1, 1000.0, 1.0, 0.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(16.11111111111111, Financial.ACCRINT(new Object[] {"2/2/2012", "12/4/2013", "3/30/2012", 0.1, 1000.0, 2.0, 0.0, Boolean.TRUE}), 1e-9);
    JsHelper.assertClose(16.11111111111111, Financial.ACCRINT(new Object[] {"2/2/2012", "12/4/2013", "3/30/2012", 0.1, 1000.0, 4.0, 0.0, Boolean.TRUE}), 1e-9);
  }

  @Test
  void financial_COUPDAYS() {
    JsHelper.assertDeep(181.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 2.0, 1.0}));
    JsHelper.assertDeep(181.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", "2", 1.0}));
    JsHelper.assertDeep(181.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 2.0, "1"}));
    JsHelper.assertDeep(181.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", "2", "1"}));
    JsHelper.assertDeep(Errors.VALUE, Financial.COUPDAYS(new Object[] {"01/32/2011", "11/15/2011", 2.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/33/2011", 2.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.COUPDAYS(new Object[] {"01/32/2011", "11/33/2011", 2.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 0.0, 1.0}));
    JsHelper.assertDeep(365.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 3.0, 1.0}));
    JsHelper.assertDeep(92.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 4.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 5.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 2.0, -1.0}));
    JsHelper.assertDeep(180.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 2.0, 0.0}));
    JsHelper.assertDeep(180.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 2.0, 2.0}));
    JsHelper.assertDeep(182.5, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 2.0, 3.0}));
    JsHelper.assertDeep(180.0, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 2.0, 4.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.COUPDAYS(new Object[] {"01/25/2011", "11/15/2011", 2.0, 5.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.COUPDAYS(new Object[] {"12/25/2011", "11/15/2011", 2.0, 5.0}));
  }

  @Test
  void financial_CUMIPMT() {
    JsHelper.assertClose(-262.766924283291, Financial.CUMIPMT(new Object[] {0.005333, 120.0, 737.17, 1.0, 120.0, 0.0}), 1e-9);
    JsHelper.assertClose(-257.462548900007, Financial.CUMIPMT(new Object[] {0.005333, 120.0, 737.17, 1.0, 120.0, 1.0}), 1e-9);
  }

  @Test
  void financial_CUMPRINC() {
  }

  @Test
  void financial_DB() {
    JsHelper.assertDeep(319000.0, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 1.0}));
    JsHelper.assertDeep(217239.0, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 2.0}));
    JsHelper.assertClose(147939.759, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 3.0}), 1e-9);
    JsHelper.assertClose(100746.97587900002, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 4.0}), 1e-9);
    JsHelper.assertClose(68608.690573599, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 5.0}), 1e-9);
    JsHelper.assertClose(46722.518280620934, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 6.0}), 1e-9);
    JsHelper.assertDeep(159500.0, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 1.0, 6.0}));
    JsHelper.assertClose(268119.5, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 2.0, 6.0}), 1e-9);
    JsHelper.assertClose(182589.3795, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 3.0, 6.0}), 1e-9);
    JsHelper.assertClose(124343.36743949998, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 4.0, 6.0}), 1e-9);
    JsHelper.assertClose(84677.83322629951, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 5.0, 6.0}), 1e-9);
    JsHelper.assertClose(57665.60442710997, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 6.0, 6.0}), 1e-9);
    JsHelper.assertDeep(239250.0, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 1.0, 9.0}));
    JsHelper.assertClose(242679.25, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 2.0, 9.0}), 1e-9);
    JsHelper.assertClose(165264.56925, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 3.0, 9.0}), 1e-9);
    JsHelper.assertClose(112545.17165925002, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 4.0, 9.0}), 1e-9);
    JsHelper.assertClose(76643.26189994926, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 5.0, 9.0}), 1e-9);
    JsHelper.assertClose(52194.061353865436, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 6.0, 9.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.DB(new Object[] {"Hello World!", 100000.0, 6.0, 1.0, 6.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DB(new Object[] {1000000.0, "Hello World!", 6.0, 1.0, 6.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DB(new Object[] {1000000.0, 100000.0, "Hello World!", 1.0, 6.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, "Hello World!", 6.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 1.0, "Hello World!"}));
    JsHelper.assertDeep(Errors.NUM, Financial.DB(new Object[] {-1000000.0, 100000.0, 6.0, 1.0, 6.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DB(new Object[] {1000000.0, -100000.0, 6.0, 1.0, 6.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DB(new Object[] {1000000.0, 100000.0, -6.0, 1.0, 6.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, -1.0, 6.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 1.0, -1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 1.0, 13.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DB(new Object[] {1000000.0, 100000.0, 6.0, 7.0, 6.0}));
    JsHelper.assertDeep(0.0, Financial.DB(new Object[] {1000000.0, 1000000.0, 6.0, 1.0, 6.0}));
    JsHelper.assertDeep(0.0, Financial.DB(new Object[] {100000.0, 1000000.0, 6.0, 1.0, 6.0}));
  }

  @Test
  void financial_DDB() {
    JsHelper.assertClose(333333.3333333333, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 1.0}), 1e-9);
    JsHelper.assertClose(222222.22222222225, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 2.0}), 1e-9);
    JsHelper.assertClose(148148.14814814815, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 3.0}), 1e-9);
    JsHelper.assertClose(98765.43209876546, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 4.0}), 1e-9);
    JsHelper.assertClose(65843.62139917696, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 5.0}), 1e-9);
    JsHelper.assertClose(31687.242798353895, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 6.0}), 1e-9);
    JsHelper.assertDeep(250000.0, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 1.0, 1.5}));
    JsHelper.assertDeep(187500.0, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 2.0, 1.5}));
    JsHelper.assertDeep(140625.0, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 3.0, 1.5}));
    JsHelper.assertClose(105468.75, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 4.0, 1.5}), 1e-9);
    JsHelper.assertClose(79101.5625, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 5.0, 1.5}), 1e-9);
    JsHelper.assertClose(59326.171875, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 6.0, 1.5}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.DDB(new Object[] {"Hello World!", 100000.0, 6.0, 6.0, 1.5}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DDB(new Object[] {1000000.0, "Hello World!", 6.0, 6.0, 1.5}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DDB(new Object[] {1000000.0, 100000.0, "Hello World!", 6.0, 1.5}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, "Hello World!", 1.5}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 6.0, "Hello World!"}));
    JsHelper.assertDeep(Errors.NUM, Financial.DDB(new Object[] {-1000000.0, 100000.0, 6.0, 1.0, 1.5}));
    JsHelper.assertDeep(Errors.NUM, Financial.DDB(new Object[] {1000000.0, -100000.0, 6.0, 1.0, 1.5}));
    JsHelper.assertDeep(Errors.NUM, Financial.DDB(new Object[] {1000000.0, 100000.0, -6.0, 1.0, 1.5}));
    JsHelper.assertDeep(Errors.NUM, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, -1.0, 1.5}));
    JsHelper.assertDeep(Errors.NUM, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 1.0, -1.5}));
    JsHelper.assertDeep(Errors.NUM, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 1.0, 0.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DDB(new Object[] {1000000.0, 100000.0, 6.0, 7.0, 1.5}));
    JsHelper.assertDeep(0.0, Financial.DDB(new Object[] {1000000.0, 1000000.0, 6.0, 1.0, 1.5}));
    JsHelper.assertDeep(0.0, Financial.DDB(new Object[] {100000.0, 1000000.0, 6.0, 1.0, 1.5}));
  }

  @Test
  void financial_DISC_should_calculate_the_discount_rate_for_a_security() {
    JsHelper.assertClose(0.0383, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, 100.0, 0.0}), 1e-11);
    JsHelper.assertClose(0.03883194444, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, 100.0, 1.0}), 1e-11);
    JsHelper.assertClose(0.0383, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, 100.0, 2.0}), 1e-11);
    JsHelper.assertClose(0.03883194444, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, 100.0, 3.0}), 1e-11);
    JsHelper.assertClose(0.03977307692, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, 100.0, 4.0}), 1e-11);
    JsHelper.assertClose(0.04459830508, Financial.DISC(new Object[] {"01/04/2023", "12/28/2023", 95.6145, 100.0, 0.0}), 1e-11);
    JsHelper.assertClose(0.0447125, Financial.DISC(new Object[] {"01/04/2023", "12/28/2023", 95.6145, 100.0, 1.0}), 1e-11);
    JsHelper.assertClose(0.0441, Financial.DISC(new Object[] {"01/04/2023", "12/28/2023", 95.6145, 100.0, 2.0}), 1e-11);
    JsHelper.assertClose(0.0447125, Financial.DISC(new Object[] {"01/04/2023", "12/28/2023", 95.6145, 100.0, 3.0}), 1e-11);
    JsHelper.assertClose(0.04459830508, Financial.DISC(new Object[] {"01/04/2023", "12/28/2023", 95.6145, 100.0, 4.0}), 1e-11);
  }

  @Test
  void financial_DISC_should_throw_an_error_if_input_is_out_of_bounds() {
    JsHelper.assertDeep(Errors.NUM, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", -1.0, 100.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, -1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, 100.0, -1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, 100.0, 5.0}));
  }

  @Test
  void financial_DISC_should_throw_an_error_if_input_is_of_unsupported_type_format() {
    JsHelper.assertDeep(Errors.VALUE, Financial.DISC(new Object[] {"Hello World!", "01/31/2023", 99.71275, 100.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DISC(new Object[] {"01/04/2023", "Hello World!", 99.71275, 100.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", "Hello World!", 100.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, "Hello World!", 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DISC(new Object[] {"01/04/2023", "01/31/2023", 99.71275, 100.0, "Hello World!"}));
  }

  @Test
  void financial_DISC_should_throw_an_error_if_maturity_is_earlier_than_settlement() {
    JsHelper.assertDeep(Errors.VALUE, Financial.DISC(new Object[] {"01/04/2023", "01/03/2023", 99.71275, 100.0, 1.0}));
  }

  @Test
  void financial_DOLLARDE() {
    JsHelper.assertClose(1.1, Financial.DOLLARDE(new Object[] {1.1, 1.0}), 1e-9);
    JsHelper.assertClose(1.5, Financial.DOLLARDE(new Object[] {1.1, 2.0}), 1e-9);
    JsHelper.assertClose(1.25, Financial.DOLLARDE(new Object[] {1.1, 4.0}), 1e-9);
    JsHelper.assertClose(1.125, Financial.DOLLARDE(new Object[] {1.1, 8.0}), 1e-9);
    JsHelper.assertClose(1.625, Financial.DOLLARDE(new Object[] {1.1, 16.0}), 1e-9);
    JsHelper.assertClose(1.3125, Financial.DOLLARDE(new Object[] {1.1, 32.0}), 1e-9);
    JsHelper.assertClose(-1.1, Financial.DOLLARDE(new Object[] {-1.1, 1.0}), 1e-9);
    JsHelper.assertClose(-1.5, Financial.DOLLARDE(new Object[] {-1.1, 2.0}), 1e-9);
    JsHelper.assertClose(-1.25, Financial.DOLLARDE(new Object[] {-1.1, 4.0}), 1e-9);
    JsHelper.assertClose(-1.125, Financial.DOLLARDE(new Object[] {-1.1, 8.0}), 1e-9);
    JsHelper.assertClose(-1.625, Financial.DOLLARDE(new Object[] {-1.1, 16.0}), 1e-9);
    JsHelper.assertClose(-1.3125, Financial.DOLLARDE(new Object[] {-1.1, 32.0}), 1e-9);
    JsHelper.assertClose(1.1, Financial.DOLLARDE(new Object[] {1.1, 1.5}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.DOLLARDE(new Object[] {"Hello World!", 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DOLLARDE(new Object[] {1.1, "Hello World!"}));
    JsHelper.assertDeep(Errors.NUM, Financial.DOLLARDE(new Object[] {1.1, -1.0}));
    JsHelper.assertDeep(Errors.DIV0, Financial.DOLLARDE(new Object[] {1.1, 0.5}));
  }

  @Test
  void financial_DOLLARFR() {
    JsHelper.assertClose(1.1, Financial.DOLLARFR(new Object[] {1.1, 1.0}), 1e-9);
    JsHelper.assertClose(1.1, Financial.DOLLARFR(new Object[] {1.5, 2.0}), 1e-9);
    JsHelper.assertClose(1.1, Financial.DOLLARFR(new Object[] {1.25, 4.0}), 1e-9);
    JsHelper.assertClose(1.1, Financial.DOLLARFR(new Object[] {1.125, 8.0}), 1e-9);
    JsHelper.assertClose(1.1, Financial.DOLLARFR(new Object[] {1.625, 16.0}), 1e-9);
    JsHelper.assertClose(1.1, Financial.DOLLARFR(new Object[] {1.3125, 32.0}), 1e-9);
    JsHelper.assertClose(-1.1, Financial.DOLLARFR(new Object[] {-1.1, 1.0}), 1e-9);
    JsHelper.assertClose(-1.1, Financial.DOLLARFR(new Object[] {-1.5, 2.0}), 1e-9);
    JsHelper.assertClose(-1.1, Financial.DOLLARFR(new Object[] {-1.25, 4.0}), 1e-9);
    JsHelper.assertClose(-1.1, Financial.DOLLARFR(new Object[] {-1.125, 8.0}), 1e-9);
    JsHelper.assertClose(-1.1, Financial.DOLLARFR(new Object[] {-1.625, 16.0}), 1e-9);
    JsHelper.assertClose(-1.1, Financial.DOLLARFR(new Object[] {-1.3125, 32.0}), 1e-9);
    JsHelper.assertClose(-1.1, Financial.DOLLARFR(new Object[] {-1.1, 1.5}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.DOLLARFR(new Object[] {"Hello World!", 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.DOLLARFR(new Object[] {1.5, "Hello World!"}));
    JsHelper.assertDeep(Errors.NUM, Financial.DOLLARFR(new Object[] {1.5, -1.0}));
    JsHelper.assertDeep(Errors.DIV0, Financial.DOLLARFR(new Object[] {1.5, 0.5}));
  }

  @Test
  void financial_EFFECT() {
    JsHelper.assertClose(0.10381289062499977, Financial.EFFECT(new Object[] {0.1, 4.0}), 1e-9);
    JsHelper.assertClose(0.10381289062499977, Financial.EFFECT(new Object[] {0.1, 4.5}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.EFFECT(new Object[] {"Hello", 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.EFFECT(new Object[] {0.1, "World"}));
    JsHelper.assertDeep(Errors.NUM, Financial.EFFECT(new Object[] {-0.1, 4.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.EFFECT(new Object[] {0.1, 0.5}));
  }

  @Test
  void financial_FV() {
    JsHelper.assertDeep(2200.0, Financial.FV(new Object[] {0.0, 12.0, -100.0, -1000.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.FV(new Object[] {"invalid", 12.0, -100.0, -1000.0, 1.0}));
  }

  @Test
  void financial_FVSCHEDULE() {
    JsHelper.assertClose(133.08900000000003, Financial.FVSCHEDULE(new Object[] {100.0, JsArray.of(0.09, 0.1, 0.11)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.FVSCHEDULE(new Object[] {100.0, JsArray.of("Hello World!", 0.1, 0.11)}));
  }

  @Test
  void financial_IPMT() {
  }

  @Test
  void financial_IRR_IRR() {
    JsHelper.assertClose(0.05715142887178467, Financial.IRR(new Object[] {JsArray.of(-75000.0, 12000.0, 15000.0, 18000.0, 21000.0, 24000.0)}), 1e-9);
    JsHelper.assertClose(0.05715142887178467, Financial.IRR(new Object[] {JsArray.of(JsArray.of(-75000.0, 12000.0), JsArray.of(15000.0, 18000.0), JsArray.of(21000.0, 24000.0))}), 1e-9);
    JsHelper.assertClose(0.05715142887178467, Financial.IRR(new Object[] {JsArray.of(-75000.0, 12000.0, 15000.0, 18000.0, 21000.0, 24000.0), 0.1}), 1e-9);
    JsHelper.assertClose(0.05715142887178447, Financial.IRR(new Object[] {JsArray.of(-75000.0, 12000.0, 15000.0, 18000.0, 21000.0, 24000.0), 0.075}), 1e-9);
    JsHelper.assertClose(0.05715142887178453, Financial.IRR(new Object[] {JsArray.of(-75000.0, 12000.0, 15000.0, 18000.0, 21000.0, 24000.0), 0.05}), 1e-9);
    JsHelper.assertDeep(Errors.NUM, Financial.IRR(new Object[] {JsArray.of(12000.0, 15000.0, 18000.0, 21000.0, 24000.0)}));
    JsHelper.assertDeep(Errors.NUM, Financial.IRR(new Object[] {JsArray.of(-12000.0, -15000.0, -18000.0, -21000.0, -24000.0)}));
    JsHelper.assertDeep(Errors.VALUE, Financial.IRR(new Object[] {JsArray.of(-12000.0, -15000.0, -18000.0, -21000.0, -24000.0), "invalid"}));
    JsHelper.assertClose(-0.33923419058193316, Financial.IRR(new Object[] {JsArray.of(-9765000.0, -24338874.0, -3354506.0, 814300.0, 1595562.0, 1975118.0, 1688159.0, 391944.0)}), 1e-9);
  }

  @Test
  void financial_IRR_should_escape_undefined_value() {
    JsHelper.assertClose(0.13918184162670671, Financial.IRR(new Object[] {JsArray.of(-4500.0, 3045.0, 2371.0)}), 1e-9);
    JsHelper.assertClose(0.13918184162670671, Financial.IRR(new Object[] {JsArray.of(-4500.0, null, 3045.0, null, 2371.0)}), 1e-9);
    JsHelper.assertClose(0.13918184162670671, Financial.IRR(new Object[] {JsArray.of(JsArray.of(-4500.0), JsArray.of(null), JsArray.of(3045.0), JsArray.of(null), JsArray.of(2371.0))}), 1e-9);
  }

  @Test
  void financial_ISPMT() {
  }

  @Test
  void financial_MIRR() {
    JsHelper.assertClose(0.07971710360838036, Financial.MIRR(new Object[] {JsArray.of(-75000.0, 12000.0, 15000.0, 18000.0, 21000.0, 24000.0), 0.1, 0.12}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.MIRR(new Object[] {JsArray.of(-75000.0, 12000.0, 15000.0, 18000.0, 21000.0, 24000.0), "invalid", 0.12}));
  }

  @Test
  void financial_NOMINAL() {
    JsHelper.assertClose(0.09645475633778045, Financial.NOMINAL(new Object[] {0.1, 4.0}), 1e-9);
    JsHelper.assertClose(0.09645475633778045, Financial.NOMINAL(new Object[] {0.1, 4.5}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.NOMINAL(new Object[] {"Hello", 4.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.NOMINAL(new Object[] {0.1, "World"}));
    JsHelper.assertDeep(Errors.NUM, Financial.NOMINAL(new Object[] {-0.1, 4.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.NOMINAL(new Object[] {0.1, 0.5}));
  }

  @Test
  void financial_NPER() {
    JsHelper.assertDeep(90.0, Financial.NPER(new Object[] {0.0, -100.0, -1000.0, 10000.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.NPER(new Object[] {"invalid", -100.0, -1000.0}));
  }

  @Test
  void financial_NPV() {
    JsHelper.assertClose(1031.3503176012546, Financial.NPV(new Object[] {0.1, -10000.0, 2000.0, 4000.0, 8000.0}), 1e-9);
    JsHelper.assertClose(1031.3503176012546, Financial.NPV(new Object[] {0.1, JsArray.of(-10000.0, 2000.0, 4000.0, 8000.0)}), 1e-9);
    JsHelper.assertClose(-68181.81818181818, Financial.NPV(new Object[] {0.1, JsArray.of(-75000.0)}), 1e-9);
    JsHelper.assertClose(62448.362521940246, Financial.NPV(new Object[] {0.12, JsArray.of(12000.0, 15000.0, 18000.0, 21000.0, 24000.0)}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.NPV(new Object[] {"invalid", JsArray.of(12000.0, 15000.0, 18000.0, 21000.0, 24000.0)}));
  }

  @Test
  void financial_PDURATION() {
    JsHelper.assertClose(7.272540897341714, Financial.PDURATION(new Object[] {0.1, 1000.0, 2000.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.PDURATION(new Object[] {"Hello World!", 1000.0, 2000.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.PDURATION(new Object[] {0.1, "Hello World!", 2000.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.PDURATION(new Object[] {0.1, 1000.0, "Hello World!"}));
    JsHelper.assertDeep(Errors.NUM, Financial.PDURATION(new Object[] {0.0, 1000.0, 2000.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.PDURATION(new Object[] {-0.1, 1000.0, 2000.0}));
  }

  @Test
  void financial_PMT() {
  }

  @Test
  void financial_PPMT() {
    JsHelper.assertClose(-27598.05346242135, Financial.PPMT(new Object[] {0.08, 10.0, 10.0, 200000.0}), 10e-9);
  }

  @Test
  void financial_PRICEDISC_should_calculate_the_price_of_a_discounted_security() {
    JsHelper.assertClose(99.72555556, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, 100.0, 0.0}), 1e-8);
    JsHelper.assertClose(99.72931507, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, 100.0, 1.0}), 1e-8);
    JsHelper.assertClose(99.72555556, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, 100.0, 2.0}), 1e-8);
    JsHelper.assertClose(99.72931507, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, 100.0, 3.0}), 1e-8);
    JsHelper.assertClose(99.73611111, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, 100.0, 4.0}), 1e-8);
    JsHelper.assertClose(95.68555556, Financial.PRICEDISC(new Object[] {"01/05/2023", "12/28/2023", 0.044, 100.0, 0.0}), 1e-8);
    JsHelper.assertClose(95.69643836, Financial.PRICEDISC(new Object[] {"01/05/2023", "12/28/2023", 0.044, 100.0, 1.0}), 1e-8);
    JsHelper.assertClose(95.63666667, Financial.PRICEDISC(new Object[] {"01/05/2023", "12/28/2023", 0.044, 100.0, 2.0}), 1e-8);
    JsHelper.assertClose(95.69643836, Financial.PRICEDISC(new Object[] {"01/05/2023", "12/28/2023", 0.044, 100.0, 3.0}), 1e-8);
    JsHelper.assertClose(95.68555556, Financial.PRICEDISC(new Object[] {"01/05/2023", "12/28/2023", 0.044, 100.0, 4.0}), 1e-8);
  }

  @Test
  void financial_PRICEDISC_should_throw_an_error_if_input_is_out_of_bounds() {
    JsHelper.assertDeep(Errors.NUM, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", -1.0, 100.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, -1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, 100.0, -1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, 100.0, 5.0}));
  }

  @Test
  void financial_PRICEDISC_should_throw_an_error_if_input_is_of_unsupported_type_format() {
    JsHelper.assertDeep(Errors.VALUE, Financial.PRICEDISC(new Object[] {"Hello World!", "01/31/2023", 0.038, 100.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.PRICEDISC(new Object[] {"01/05/2023", "Hello World!", 0.038, 100.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", "Hello World!", 100.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, "Hello World!", 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/31/2023", 0.038, 100.0, "Hello World!"}));
  }

  @Test
  void financial_PRICEDISC_should_throw_an_error_if_maturity_is_earlier_than_settlement() {
    JsHelper.assertDeep(Errors.VALUE, Financial.PRICEDISC(new Object[] {"01/05/2023", "01/04/2023", 0.038, 100.0, 1.0}));
  }

  @Test
  void financial_PV() {
  }

  @Test
  void financial_RATE() {
    JsHelper.assertDeep(Errors.VALUE, Financial.RATE(new Object[] {"invalid", -1000.0, -10000.0, 100000.0, 1.0, 1e-11}));
    JsHelper.assertClose(0.10646164, Financial.RATE(new Object[] {37.0, -7200.0, -40000.0, 4477839.0, 0.0}), 1e-9);
  }

  @Test
  void financial_RRI() {
    JsHelper.assertClose(0.011985024140399592, Financial.RRI(new Object[] {8.0, 10000.0, 11000.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.RRI(new Object[] {Double.NaN, 10000.0, 11000.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.RRI(new Object[] {0.0, 10000.0, 11000.0}));
  }

  @Test
  void financial_SLN() {
    JsHelper.assertDeep(2250.0, Financial.SLN(new Object[] {30000.0, 7500.0, 10.0}));
    JsHelper.assertDeep(Errors.VALUE, Financial.SLN(new Object[] {Double.NaN, 7500.0, 10.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.SLN(new Object[] {30000.0, 7500.0, 0.0}));
  }

  @Test
  void financial_SYD() {
    JsHelper.assertClose(4.181818181818182, Financial.SYD(new Object[] {30.0, 7.0, 10.0, 1.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.SYD(new Object[] {Double.NaN, 7.0, 10.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.SYD(new Object[] {30.0, 7.0, 0.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.SYD(new Object[] {30.0, 7.0, 10.0, 11.0}));
  }

  @Test
  void financial_TBILLEQ() {
    JsHelper.assertClose(0.09412721351734614, Financial.TBILLEQ(new Object[] {"03/31/2008", "06/01/2008", 0.0914}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.TBILLEQ(new Object[] {"invalid date", "06/01/2008", 0.0914}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLEQ(new Object[] {"03/31/2008", "06/01/2008", 0.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLEQ(new Object[] {"09/31/2008", "06/01/2008", 0.0914}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLEQ(new Object[] {"03/31/2008", "06/01/2009", 0.0914}));
  }

  @Test
  void financial_TBILLPRICE() {
    JsHelper.assertClose(98.45127777777778, Financial.TBILLPRICE(new Object[] {"03/31/2008", "06/01/2008", 0.0914}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.TBILLPRICE(new Object[] {"invalid date", "06/01/2008", 0.0914}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLPRICE(new Object[] {"03/31/2008", "06/01/2008", 0.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLPRICE(new Object[] {"09/31/2008", "06/01/2008", 0.0914}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLPRICE(new Object[] {"03/31/2008", "06/01/2009", 0.0914}));
  }

  @Test
  void financial_TBILLYIELD() {
    JsHelper.assertClose(0.09283779963354702, Financial.TBILLYIELD(new Object[] {"03/31/2008", "06/01/2008", 98.45127777777778}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Financial.TBILLYIELD(new Object[] {"invalid date", "06/01/2008", 0.0914}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLYIELD(new Object[] {"03/31/2008", "06/01/2008", 0.0}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLYIELD(new Object[] {"09/31/2008", "06/01/2008", 0.0914}));
    JsHelper.assertDeep(Errors.NUM, Financial.TBILLYIELD(new Object[] {"03/31/2008", "06/01/2009", 0.0914}));
  }

  @Test
  void financial_XIRR() {
    Object values = JsArray.of(-10000.0, 2750.0, 4250.0, 3250.0, 2750.0);
    Object dates = JsArray.of("01/jan/08", "01/mar/08", "30/oct/08", "15/feb/09", "01/apr/09");
    JsHelper.assertClose(0.373362535, Financial.XIRR(new Object[] {values, dates, 0.1}), 1e-4);
    JsHelper.assertDeep(Errors.NUM, Financial.XIRR(new Object[] {values, dates, 0.1}));
    JsHelper.assertDeep(Errors.VALUE, Financial.XIRR(new Object[] {values, dates, "invalid"}));
  }

  @Test
  void financial_XNPV() {
    Object values = JsArray.of(-10000.0, 2750.0, 4250.0, 3250.0, 2750.0);
    Object dates = JsArray.of("01/01/2008", "03/01/2008", "10/30/2008", "02/15/2009", "04/01/2009");
    JsHelper.assertClose(2086.6718943024616, Financial.XNPV(new Object[] {0.09, values, dates}), 1e-1);
    JsHelper.assertDeep(Errors.VALUE, Financial.XNPV(new Object[] {"invalid", values, dates}));
  }

}