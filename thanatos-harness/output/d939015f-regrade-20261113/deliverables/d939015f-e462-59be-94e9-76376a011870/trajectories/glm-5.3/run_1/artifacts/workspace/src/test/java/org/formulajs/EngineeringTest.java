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

/** The tests ported from engineering.js. */
final class EngineeringTest {

  @Test
  void engineering_BESSELI() {
    JsHelper.assertClose(0.981666, Engineering.BESSELI(new Object[] {1.5, 1.0}), 10e-6);
    JsHelper.assertClose(0.337835, Engineering.BESSELI(new Object[] {1.5, 2.0}), 10e-6);
    JsHelper.assertDeep(Errors.VALUE, Engineering.BESSELI(new Object[] {"invalid"}));
  }

  @Test
  void engineering_BESSELJ() {
    JsHelper.assertClose(0.329926, Engineering.BESSELJ(new Object[] {1.9, 2.0}), 10e-6);
    JsHelper.assertDeep(Errors.VALUE, Engineering.BESSELJ(new Object[] {"invalid"}));
  }

  @Test
  void engineering_BESSELK() {
    JsHelper.assertClose(0.277388, Engineering.BESSELK(new Object[] {1.5, 1.0}), 10e-6);
    JsHelper.assertDeep(Errors.VALUE, Engineering.BESSELK(new Object[] {"invalid"}));
  }

  @Test
  void engineering_BESSELY() {
    JsHelper.assertClose(0.145918, Engineering.BESSELY(new Object[] {2.5, 1.0}), 10e-6);
    JsHelper.assertDeep(Errors.VALUE, Engineering.BESSELY(new Object[] {"invalid"}));
  }

  @Test
  void engineering_BIN2DEC() {
    JsHelper.assertDeep(100.0, Engineering.BIN2DEC(new Object[] {1100100.0}));
    JsHelper.assertDeep(-1.0, Engineering.BIN2DEC(new Object[] {1111111111.0}));
    JsHelper.assertDeep(42.0, Engineering.BIN2DEC(new Object[] {"101010"}));
    JsHelper.assertDeep(-512.0, Engineering.BIN2DEC(new Object[] {1000000000.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2DEC(new Object[] {1234567890.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2DEC(new Object[] {"a"}));
  }

  @Test
  void engineering_BIN2HEX() {
    JsHelper.assertDeep("00fb", Engineering.BIN2HEX(new Object[] {11111011.0, 4.0}));
    JsHelper.assertDeep("e", Engineering.BIN2HEX(new Object[] {1110.0}));
    JsHelper.assertDeep("ffffffffff", Engineering.BIN2HEX(new Object[] {1111111111.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2HEX(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BIN2HEX(new Object[] {1.0, "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2HEX(new Object[] {1.0, -1.0}));
    JsHelper.assertDeep("2a", Engineering.BIN2HEX(new Object[] {"101010"}));
    JsHelper.assertDeep("1ff", Engineering.BIN2HEX(new Object[] {111111111.0}));
    JsHelper.assertDeep("fffffffe00", Engineering.BIN2HEX(new Object[] {1000000000.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2HEX(new Object[] {"Hello World!"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2HEX(new Object[] {1234567890.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2HEX(new Object[] {101010101010.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2HEX(new Object[] {101010.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2HEX(new Object[] {101010.0, -4.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BIN2HEX(new Object[] {101010.0, "Hello World!"}));
  }

  @Test
  void engineering_BIN2OCT() {
    JsHelper.assertDeep("011", Engineering.BIN2OCT(new Object[] {1001.0, 3.0}));
    JsHelper.assertDeep("144", Engineering.BIN2OCT(new Object[] {1100100.0}));
    JsHelper.assertDeep("7777777777", Engineering.BIN2OCT(new Object[] {1111111111.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2OCT(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BIN2OCT(new Object[] {1.0, "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2OCT(new Object[] {1.0, -1.0}));
    JsHelper.assertDeep("52", Engineering.BIN2OCT(new Object[] {"101010"}));
    JsHelper.assertDeep("0052", Engineering.BIN2OCT(new Object[] {101010.0, 4.5}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2OCT(new Object[] {"Hello World!"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2OCT(new Object[] {1234567890.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2OCT(new Object[] {101010101010.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2OCT(new Object[] {101010.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BIN2OCT(new Object[] {101010.0, -4.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BIN2OCT(new Object[] {101010.0, "Hello World!"}));
  }

  @Test
  void engineering_BITAND() {
    JsHelper.assertDeep(1.0, Engineering.BITAND(new Object[] {1.0, 5.0}));
    JsHelper.assertDeep(9.0, Engineering.BITAND(new Object[] {13.0, 25.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITAND(new Object[] {"a", 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITAND(new Object[] {-1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITAND(new Object[] {1.1, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITAND(new Object[] {281474976710656.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITAND(new Object[] {"Hello World!", 1.0}));
  }

  @Test
  void engineering_BITLSHIFT() {
    JsHelper.assertDeep(16.0, Engineering.BITLSHIFT(new Object[] {4.0, 2.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITLSHIFT(new Object[] {"a", 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITLSHIFT(new Object[] {-1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITLSHIFT(new Object[] {1.1, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITLSHIFT(new Object[] {281474976710656.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITLSHIFT(new Object[] {1.0, 54.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITLSHIFT(new Object[] {"Hello World!", 1.0}));
  }

  @Test
  void engineering_BITOR() {
    JsHelper.assertDeep(31.0, Engineering.BITOR(new Object[] {23.0, 10.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITOR(new Object[] {"a", 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITOR(new Object[] {-1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITOR(new Object[] {1.1, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITOR(new Object[] {281474976710656.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITOR(new Object[] {"Hello World!", 1.0}));
  }

  @Test
  void engineering_BITRSHIFT() {
    JsHelper.assertDeep(3.0, Engineering.BITRSHIFT(new Object[] {13.0, 2.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITRSHIFT(new Object[] {"a", 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITRSHIFT(new Object[] {-1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITRSHIFT(new Object[] {1.1, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITRSHIFT(new Object[] {281474976710656.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITRSHIFT(new Object[] {1.0, 54.0}));
    JsHelper.assertDeep(0.0, Engineering.BITLSHIFT(new Object[] {0.0, 0.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITLSHIFT(new Object[] {1.5, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITLSHIFT(new Object[] {"Hello World!", 1.0}));
  }

  @Test
  void engineering_BITXOR() {
    JsHelper.assertDeep(6.0, Engineering.BITXOR(new Object[] {5.0, 3.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITXOR(new Object[] {"a", 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITXOR(new Object[] {-1.0, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITXOR(new Object[] {1.1, 1.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.BITXOR(new Object[] {281474976710656.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.BITXOR(new Object[] {"Hello World!", 1.0}));
  }

  @Test
  void engineering_COMPLEX() {
    JsHelper.assertDeep("3+4i", Engineering.COMPLEX(new Object[] {3.0, 4.0}));
    JsHelper.assertDeep("3+4j", Engineering.COMPLEX(new Object[] {3.0, 4.0, "j"}));
    JsHelper.assertDeep("i", Engineering.COMPLEX(new Object[] {0.0, 1.0}));
    JsHelper.assertDeep("1", Engineering.COMPLEX(new Object[] {1.0, 0.0}));
    JsHelper.assertDeep(0.0, Engineering.COMPLEX(new Object[] {0.0, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.COMPLEX(new Object[] {"a", 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.COMPLEX(new Object[] {1.0, 1.0, "k"}));
  }

  @Test
  void engineering_CONVERT() {
    JsHelper.assertClose(0.45359237, Engineering.CONVERT(new Object[] {1.0, "lbm", "kg"}), 1e-9);
    JsHelper.assertDeep(Errors.NA, Engineering.CONVERT(new Object[] {2.5, "ft", "sec"}));
    JsHelper.assertClose(9.290304, Engineering.CONVERT(new Object[] {Engineering.CONVERT(new Object[] {100.0, "ft", "m"}), "ft", "m"}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.CONVERT(new Object[] {"a", 1.0}));
    JsHelper.assertDeep(Errors.NA, Engineering.CONVERT(new Object[] {1.0, "invalid", "invalid"}));
    JsHelper.assertDeep(Errors.NA, Engineering.CONVERT(new Object[] {1.0, "da", "invalid"}));
    JsHelper.assertDeep(Errors.NA, Engineering.CONVERT(new Object[] {1.0, "ki", "invalid"}));
    JsHelper.assertDeep(Errors.NA, Engineering.CONVERT(new Object[] {1.0, "invalid", "da"}));
    JsHelper.assertDeep(Errors.NA, Engineering.CONVERT(new Object[] {1.0, "invalid", "ki"}));
    JsHelper.assertDeep(3520.0, Engineering.CONVERT(new Object[] {2.0, "mi", "yd"}));
    JsHelper.assertClose(0.000002, Engineering.CONVERT(new Object[] {2.0, "nm", "mm"}), 1e-9);
    JsHelper.assertClose(4.409245243697551, Engineering.CONVERT(new Object[] {2.0, "kg", "lbm"}), 1e-9);
    JsHelper.assertClose(0.004409245243697552, Engineering.CONVERT(new Object[] {2.0, "g", "lbm"}), 1e-9);
    JsHelper.assertClose(0.000004409245243697551, Engineering.CONVERT(new Object[] {2.0, "mg", "lbm"}), 1e-9);
    JsHelper.assertClose(3.583, Engineering.CONVERT(new Object[] {3583.0, "byte", "kbyte"}), 1e-9);
    JsHelper.assertDeep(28664.0, Engineering.CONVERT(new Object[] {3583.0, "byte", "bit"}));
    JsHelper.assertDeep(524288.0, Engineering.CONVERT(new Object[] {64.0, "kibyte", "bit"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.CONVERT(new Object[] {"Lots of", "mi", "yard"}));
    JsHelper.assertDeep(Errors.NA, Engineering.CONVERT(new Object[] {1.0, "mi", "yard"}));
    JsHelper.assertDeep(2.0, Engineering.CONVERT(new Object[] {2000.0, "l", "m3"}));
    JsHelper.assertDeep(2.0, Engineering.CONVERT(new Object[] {2000.0, "l", "m^3"}));
  }

  @Test
  void engineering_DEC2BIN() {
    JsHelper.assertDeep("1001", Engineering.DEC2BIN(new Object[] {9.0}));
    JsHelper.assertDeep("1001", Engineering.DEC2BIN(new Object[] {9.0, 4.0}));
    JsHelper.assertDeep("1110011100", Engineering.DEC2BIN(new Object[] {-100.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.DEC2BIN(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.DEC2BIN(new Object[] {512.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.DEC2BIN(new Object[] {1.0, "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.DEC2BIN(new Object[] {1.0, -1.0}));
  }

  @Test
  void engineering_DEC2HEX() {
    JsHelper.assertDeep("0064", Engineering.DEC2HEX(new Object[] {100.0, 4.0}));
    JsHelper.assertDeep("ffffffffca", Engineering.DEC2HEX(new Object[] {-54.0}));
    JsHelper.assertDeep("1c", Engineering.DEC2HEX(new Object[] {28.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.DEC2HEX(new Object[] {549755813888.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.DEC2HEX(new Object[] {64.0, 1.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.DEC2HEX(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.DEC2HEX(new Object[] {1.0, "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.DEC2HEX(new Object[] {1.0, -1.0}));
  }

  @Test
  void engineering_DEC2OCT() {
    JsHelper.assertDeep("72", Engineering.DEC2OCT(new Object[] {58.0}));
    JsHelper.assertDeep("072", Engineering.DEC2OCT(new Object[] {58.0, 3.0}));
    JsHelper.assertDeep("7777777634", Engineering.DEC2OCT(new Object[] {-100.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.DEC2OCT(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.DEC2OCT(new Object[] {549755813888.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.DEC2OCT(new Object[] {1.0, "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.DEC2OCT(new Object[] {1.0, -1.0}));
  }

  @Test
  void engineering_DELTA() {
    JsHelper.assertDeep(0.0, Engineering.DELTA(new Object[] {5.0, 4.0}));
    JsHelper.assertDeep(1.0, Engineering.DELTA(new Object[] {5.0, 5.0}));
    JsHelper.assertDeep(0.0, Engineering.DELTA(new Object[] {0.5, 0.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.DELTA(new Object[] {"a"}));
  }

  @Test
  void engineering_ERF() {
    JsHelper.assertClose(0.7079289200957377, Engineering.ERF(new Object[] {0.745}), 1e-9);
    JsHelper.assertClose(0.8427007929497149, Engineering.ERF(new Object[] {1.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.ERF(new Object[] {"a"}));
  }

  @Test
  void engineering_ERFC() {
    JsHelper.assertClose(0.1572992070502851, Engineering.ERFC(new Object[] {1.0}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.ERFC(new Object[] {"a"}));
  }

  @Test
  void engineering_GESTEP() {
    JsHelper.assertDeep(1.0, Engineering.GESTEP(new Object[] {5.0, 4.0}));
    JsHelper.assertDeep(1.0, Engineering.GESTEP(new Object[] {5.0, 5.0}));
    JsHelper.assertDeep(1.0, Engineering.GESTEP(new Object[] {-4.0, -5.0}));
    JsHelper.assertDeep(0.0, Engineering.GESTEP(new Object[] {-1.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.GESTEP(new Object[] {"a"}));
  }

  @Test
  void engineering_HEX2BIN() {
    JsHelper.assertDeep("00001111", Engineering.HEX2BIN(new Object[] {"F", 8.0}));
    JsHelper.assertDeep("10110111", Engineering.HEX2BIN(new Object[] {"B7"}));
    JsHelper.assertDeep("1111111111", Engineering.HEX2BIN(new Object[] {"FFFFFFFFFF"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.HEX2BIN(new Object[] {"z"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.HEX2BIN(new Object[] {"200"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.HEX2BIN(new Object[] {1.0, "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.HEX2BIN(new Object[] {1.0, -1.0}));
  }

  @Test
  void engineering_HEX2DEC() {
    JsHelper.assertDeep(165.0, Engineering.HEX2DEC(new Object[] {"A5"}));
    JsHelper.assertDeep(-165.0, Engineering.HEX2DEC(new Object[] {"FFFFFFFF5B"}));
    JsHelper.assertDeep(1034160313.0, Engineering.HEX2DEC(new Object[] {"3DA408B9"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.HEX2DEC(new Object[] {"z"}));
  }

  @Test
  void engineering_HEX2OCT() {
    JsHelper.assertDeep("017", Engineering.HEX2OCT(new Object[] {"F", 3.0}));
    JsHelper.assertDeep("35516", Engineering.HEX2OCT(new Object[] {"3B4E"}));
    JsHelper.assertDeep("7777777400", Engineering.HEX2OCT(new Object[] {"FFFFFFFF00"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.HEX2OCT(new Object[] {"z"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.HEX2OCT(new Object[] {"FFDFFFFFFF"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.HEX2OCT(new Object[] {1.0, "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.HEX2OCT(new Object[] {1.0, -1.0}));
  }

  @Test
  void engineering_IMABS() {
    JsHelper.assertDeep(13.0, Engineering.IMABS(new Object[] {"5+12i"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMABS(new Object[] {"a"}));
  }

  @Test
  void engineering_IMAGINARY() {
    JsHelper.assertDeep(4.0, Engineering.IMAGINARY(new Object[] {"3+4i"}));
    JsHelper.assertDeep(1.0, Engineering.IMAGINARY(new Object[] {"i"}));
    JsHelper.assertDeep("+1", Engineering.IMAGINARY(new Object[] {"+i"}));
    JsHelper.assertDeep("-1", Engineering.IMAGINARY(new Object[] {"-j"}));
    JsHelper.assertDeep(-1.0, Engineering.IMAGINARY(new Object[] {"0-j"}));
    JsHelper.assertDeep(0.0, Engineering.IMAGINARY(new Object[] {"4"}));
    JsHelper.assertDeep(0.0, Engineering.IMAGINARY(new Object[] {4.0}));
    JsHelper.assertDeep(0.0, Engineering.IMAGINARY(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.IMAGINARY(new Object[] {"1+k"}));
  }

  @Test
  void engineering_IMARGUMENT() {
    JsHelper.assertClose(0.9272952180016122, Engineering.IMARGUMENT(new Object[] {"3+4i"}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMARGUMENT(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.DIV0, Engineering.IMARGUMENT(new Object[] {0.0}));
    JsHelper.assertDeep(0.0, Engineering.IMARGUMENT(new Object[] {"2"}));
    JsHelper.assertClose(2.0344439357957027, Engineering.IMARGUMENT(new Object[] {"-1+2i"}), 1e-9);
    JsHelper.assertClose(-2.0344439357957027, Engineering.IMARGUMENT(new Object[] {"-1-2i"}), 1e-9);
  }

  @Test
  void engineering_IMCONJUGATE() {
    JsHelper.assertDeep("3-4i", Engineering.IMCONJUGATE(new Object[] {"3+4i"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCONJUGATE(new Object[] {"a"}));
  }

  @Test
  void engineering_IMCOS() {
    Object im = Engineering.IMCOS(new Object[] {"1+i"});
    JsHelper.assertClose(0.8337300251311491, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(-0.9888977057628651, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCOS(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCOS(new Object[] {Boolean.TRUE}));
  }

  @Test
  void engineering_IMCOSH() {
    Object im = Engineering.IMCOSH(new Object[] {"4+3i"});
    JsHelper.assertClose(-27.034945603074224, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(3.851153334811777, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCOSH(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCOSH(new Object[] {Boolean.TRUE}));
  }

  @Test
  void engineering_IMCOT() {
    Object im = Engineering.IMCOT(new Object[] {"4+3i"});
    JsHelper.assertClose(0.0049011823943044056, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(-0.9992669278059017, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCOT(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCOT(new Object[] {Boolean.TRUE}));
  }

  @Test
  void engineering_IMCSC() {
    JsHelper.assertDeep("0.6215180171704283-0.3039310016284264i", Engineering.IMCSC(new Object[] {"1+i"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCSC(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCSC(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep(Errors.NUM, Engineering.IMCSC(new Object[] {"Hello World!"}));
  }

  @Test
  void engineering_IMCSC_() {
    JsHelper.assertDeep("0.3039310016284264-0.6215180171704283i", Engineering.IMCSCH(new Object[] {"1+i"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCSCH(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMCSCH(new Object[] {Boolean.FALSE}));
    JsHelper.assertDeep(Errors.NUM, Engineering.IMCSCH(new Object[] {"Hello World!"}));
  }

  @Test
  void engineering_IMDIV() {
    JsHelper.assertDeep("5+12i", Engineering.IMDIV(new Object[] {"-238+240i", "10+24i"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMDIV(new Object[] {"a", "i"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.IMDIV(new Object[] {"i", "0"}));
    JsHelper.assertDeep("j", Engineering.IMDIV(new Object[] {"j", "1"}));
    JsHelper.assertDeep("-1j", Engineering.IMDIV(new Object[] {"1", "j"}));
  }

  @Test
  void engineering_IMEXP() {
    Object im = Engineering.IMEXP(new Object[] {"1+i"});
    JsHelper.assertClose(1.4686939399158851, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(2.2873552871788423, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMEXP(new Object[] {"a"}));
  }

  @Test
  void engineering_IMLN() {
    Object im = Engineering.IMLN(new Object[] {"3+4i"});
    JsHelper.assertClose(1.6094379124341003, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(0.9272952180016122, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMLN(new Object[] {"a"}));
  }

  @Test
  void engineering_IMLOG10() {
    Object im = Engineering.IMLOG10(new Object[] {"3+4i"});
    JsHelper.assertClose(0.6989700043360187, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(0.4027191962733731, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMLOG10(new Object[] {"a"}));
  }

  @Test
  void engineering_IMLOG2() {
    Object im = Engineering.IMLOG2(new Object[] {"3+4i"});
    JsHelper.assertClose(2.321928094887362, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(1.3378042124509761, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMLOG2(new Object[] {"a"}));
  }

  @Test
  void engineering_IMPOWER() {
    Object im = Engineering.IMPOWER(new Object[] {"2+3i", 3.0});
    JsHelper.assertClose(-45.99999999999999, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(9.000000000000007, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMPOWER(new Object[] {"2+3i", "a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMPOWER(new Object[] {"a", 1.0}));
  }

  @Test
  void engineering_IMPRODUCT() {
    JsHelper.assertDeep("27+11i", Engineering.IMPRODUCT(new Object[] {"3+4i", "5-3i"}));
    JsHelper.assertDeep("9+12i", Engineering.IMPRODUCT(new Object[] {"3+4i", 3.0}));
    JsHelper.assertDeep("30+60i", Engineering.IMPRODUCT(new Object[] {"1+2i", "30+0i"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMPRODUCT(new Object[] {"a", "1"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMPRODUCT(new Object[0]));
  }

  @Test
  void engineering_IMREAL() {
    JsHelper.assertDeep(6.0, Engineering.IMREAL(new Object[] {"6-9i"}));
    JsHelper.assertDeep(0.0, Engineering.IMREAL(new Object[] {"i"}));
    JsHelper.assertDeep(0.0, Engineering.IMREAL(new Object[] {"+i"}));
    JsHelper.assertDeep(0.0, Engineering.IMREAL(new Object[] {"-j"}));
    JsHelper.assertDeep(0.0, Engineering.IMREAL(new Object[] {"0-j"}));
    JsHelper.assertDeep("4", Engineering.IMREAL(new Object[] {"4"}));
    JsHelper.assertDeep("4", Engineering.IMREAL(new Object[] {4.0}));
    JsHelper.assertDeep(0.0, Engineering.IMREAL(new Object[] {0.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.IMREAL(new Object[] {"1+k"}));
    JsHelper.assertDeep(1.0, Engineering.IMREAL(new Object[] {"+1+j"}));
    JsHelper.assertDeep(-1.0, Engineering.IMREAL(new Object[] {"-1+j"}));
    JsHelper.assertDeep(0.0, Engineering.IMREAL(new Object[] {"4j"}));
  }

  @Test
  void engineering_IMSEC() {
    Object im = Engineering.IMSEC(new Object[] {"4+3i"});
    JsHelper.assertClose(-0.06529402785794704, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(-0.07522496030277322, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSEC(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSEC(new Object[] {"a"}));
  }

  @Test
  void engineering_IMSECH() {
    Object im = Engineering.IMSECH(new Object[] {"4+3i"});
    JsHelper.assertClose(-0.03625349691586887, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(-0.005164344607753179, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSECH(new Object[] {Boolean.TRUE}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSECH(new Object[] {"a"}));
  }

  @Test
  void engineering_IMSIN() {
    Object im = Engineering.IMSIN(new Object[] {"4+3i"});
    JsHelper.assertClose(-7.61923172032141, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(-6.5481200409110025, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSIN(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSIN(new Object[] {Boolean.TRUE}));
  }

  @Test
  void engineering_IMSINH() {
    Object im = Engineering.IMSINH(new Object[] {"4+3i"});
    JsHelper.assertClose(-27.016813258003932, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(3.853738037919377, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSINH(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSINH(new Object[] {Boolean.TRUE}));
  }

  @Test
  void engineering_IMSQRT() {
    Object im = Engineering.IMSQRT(new Object[] {"1+i"});
    JsHelper.assertClose(1.0986841134678098, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(0.45508986056222733, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSQRT(new Object[] {"a"}));
  }

  @Test
  void engineering_IMSUB() {
    JsHelper.assertDeep("8+j", Engineering.IMSUB(new Object[] {"13+4j", "5+3j"}));
    JsHelper.assertDeep("8-3j", Engineering.IMSUB(new Object[] {"13", "5+3j"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSUB(new Object[] {"a", "5+3i"}));
  }

  @Test
  void engineering_IMSUM() {
    JsHelper.assertDeep("8+4i", Engineering.IMSUM(new Object[] {"3+6i", "5-2i"}));
    JsHelper.assertDeep("8+i", Engineering.IMSUM(new Object[] {"3+4i", "5-3i"}));
    JsHelper.assertDeep("1164+1103i", Engineering.IMSUM(new Object[] {"25+100i", "33-2i", 100.0, "5i", 1.0, 2.0, 3.0, 1000.0, "1000i"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSUM(new Object[] {"a", "5+3i"}));
    JsHelper.assertDeep("6", Engineering.IMSUM(new Object[] {1.0, 2.0, 3.0}));
    JsHelper.assertDeep("4+2i", Engineering.IMSUM(new Object[] {1.0, "2i", 3.0}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMSUM(new Object[0]));
  }

  @Test
  void engineering_IMTAN() {
    Object im = Engineering.IMTAN(new Object[] {"4+3i"});
    JsHelper.assertClose(0.004908258067495992, Engineering.IMREAL(new Object[] {im}), 1e-9);
    JsHelper.assertClose(1.000709536067233, Engineering.IMAGINARY(new Object[] {im}), 1e-9);
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMTAN(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.IMTAN(new Object[] {Boolean.TRUE}));
  }

  @Test
  void engineering_OCT2BIN() {
    JsHelper.assertDeep("11", Engineering.OCT2BIN(new Object[] {"3"}));
    JsHelper.assertDeep("011", Engineering.OCT2BIN(new Object[] {"3", 3.0}));
    JsHelper.assertDeep("1000000000", Engineering.OCT2BIN(new Object[] {"7777777000"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.OCT2BIN(new Object[] {"a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.OCT2BIN(new Object[] {"1000"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.OCT2BIN(new Object[] {"1", "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.OCT2BIN(new Object[] {"1", -1.0}));
  }

  @Test
  void engineering_OCT2DEC() {
    JsHelper.assertDeep(44.0, Engineering.OCT2DEC(new Object[] {"54"}));
    JsHelper.assertDeep(-165.0, Engineering.OCT2DEC(new Object[] {"7777777533"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.OCT2DEC(new Object[] {"a"}));
  }

  @Test
  void engineering_OCT2HEX() {
    JsHelper.assertDeep("40", Engineering.OCT2HEX(new Object[] {"100"}));
    JsHelper.assertDeep("0040", Engineering.OCT2HEX(new Object[] {"100", 4.0}));
    JsHelper.assertDeep("ffffffff5b", Engineering.OCT2HEX(new Object[] {"7777777533", 3.0}));
    JsHelper.assertDeep(Errors.NUM, Engineering.OCT2HEX(new Object[] {"a"}));
    JsHelper.assertDeep("ffe0000000", Engineering.OCT2HEX(new Object[] {"4000000000"}));
    JsHelper.assertDeep(Errors.VALUE, Engineering.OCT2HEX(new Object[] {"1", "a"}));
    JsHelper.assertDeep(Errors.NUM, Engineering.OCT2HEX(new Object[] {"1", -1.0}));
  }

}