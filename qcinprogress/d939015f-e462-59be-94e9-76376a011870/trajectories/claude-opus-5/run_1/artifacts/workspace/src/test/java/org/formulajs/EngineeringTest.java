package org.formulajs;

import static org.formulajs.Values.*;

import org.formulajs.lib.Errors;
import org.junit.jupiter.api.Test;

/** The upstream tests of this category, ported. */
class EngineeringTest {
  @Test
  void BESSELI() {
    assertApproximately(num(0.981666), call("BESSELI", num(1.5), num(1.0)), num(10e-6));
    assertApproximately(num(0.337835), call("BESSELI", num(1.5), num(2.0)), num(10e-6));
    assertValue(Errors.VALUE, call("BESSELI", "invalid"));
  }

  @Test
  void BESSELJ() {
    assertApproximately(num(0.329926), call("BESSELJ", num(1.9), num(2.0)), num(10e-6));
    assertValue(Errors.VALUE, call("BESSELJ", "invalid"));
  }

  @Test
  void BESSELK() {
    assertApproximately(num(0.277388), call("BESSELK", num(1.5), num(1.0)), num(10e-6));
    assertValue(Errors.VALUE, call("BESSELK", "invalid"));
  }

  @Test
  void BESSELY() {
    assertApproximately(num(0.145918), call("BESSELY", num(2.5), num(1.0)), num(10e-6));
    assertValue(Errors.VALUE, call("BESSELY", "invalid"));
  }

  @Test
  void BIN2DEC() {
    assertValue(num(100.0), call("BIN2DEC", num(1100100.0)));
    assertValue(num(-1.0), call("BIN2DEC", num(1111111111.0)));
    assertValue(num(42.0), call("BIN2DEC", "101010"));
    assertValue(num(-512.0), call("BIN2DEC", num(1000000000.0)));
    assertValue(Errors.NUM, call("BIN2DEC", num(1234567890.0)));
    assertValue(Errors.NUM, call("BIN2DEC", "a"));
  }

  @Test
  void BIN2HEX() {
    assertValue("00fb", call("BIN2HEX", num(11111011.0), num(4.0)));
    assertValue("e", call("BIN2HEX", num(1110.0)));
    assertValue("ffffffffff", call("BIN2HEX", num(1111111111.0)));
    assertValue(Errors.NUM, call("BIN2HEX", "a"));
    assertValue(Errors.VALUE, call("BIN2HEX", num(1.0), "a"));
    assertValue(Errors.NUM, call("BIN2HEX", num(1.0), num(-1.0)));
    assertValue("2a", call("BIN2HEX", "101010"));
    assertValue("1ff", call("BIN2HEX", num(111111111.0)));
    assertValue("fffffffe00", call("BIN2HEX", num(1000000000.0)));
    assertValue(Errors.NUM, call("BIN2HEX", "Hello World!"));
    assertValue(Errors.NUM, call("BIN2HEX", num(1234567890.0)));
    assertValue(Errors.NUM, call("BIN2HEX", num(101010101010.0)));
    assertValue(Errors.NUM, call("BIN2HEX", num(101010.0), num(1.0)));
    assertValue(Errors.NUM, call("BIN2HEX", num(101010.0), num(-4.0)));
    assertValue(Errors.VALUE, call("BIN2HEX", num(101010.0), "Hello World!"));
  }

  @Test
  void BIN2OCT() {
    assertValue("011", call("BIN2OCT", num(1001.0), num(3.0)));
    assertValue("144", call("BIN2OCT", num(1100100.0)));
    assertValue("7777777777", call("BIN2OCT", num(1111111111.0)));
    assertValue(Errors.NUM, call("BIN2OCT", "a"));
    assertValue(Errors.VALUE, call("BIN2OCT", num(1.0), "a"));
    assertValue(Errors.NUM, call("BIN2OCT", num(1.0), num(-1.0)));
    assertValue("52", call("BIN2OCT", "101010"));
    assertValue("0052", call("BIN2OCT", num(101010.0), num(4.5)));
    assertValue(Errors.NUM, call("BIN2OCT", "Hello World!"));
    assertValue(Errors.NUM, call("BIN2OCT", num(1234567890.0)));
    assertValue(Errors.NUM, call("BIN2OCT", num(101010101010.0)));
    assertValue(Errors.NUM, call("BIN2OCT", num(101010.0), num(1.0)));
    assertValue(Errors.NUM, call("BIN2OCT", num(101010.0), num(-4.0)));
    assertValue(Errors.VALUE, call("BIN2OCT", num(101010.0), "Hello World!"));
  }

  @Test
  void BITAND() {
    assertValue(num(1.0), call("BITAND", num(1.0), num(5.0)));
    assertValue(num(9.0), call("BITAND", num(13.0), num(25.0)));
    assertValue(Errors.VALUE, call("BITAND", "a", num(1.0)));
    assertValue(Errors.NUM, call("BITAND", num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("BITAND", num(1.1), num(1.0)));
    assertValue(Errors.NUM, call("BITAND", num(281474976710656.0), num(1.0)));
    assertValue(Errors.VALUE, call("BITAND", "Hello World!", num(1.0)));
  }

  @Test
  void BITLSHIFT() {
    assertValue(num(16.0), call("BITLSHIFT", num(4.0), num(2.0)));
    assertValue(Errors.VALUE, call("BITLSHIFT", "a", num(1.0)));
    assertValue(Errors.NUM, call("BITLSHIFT", num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("BITLSHIFT", num(1.1), num(1.0)));
    assertValue(Errors.NUM, call("BITLSHIFT", num(281474976710656.0), num(1.0)));
    assertValue(Errors.NUM, call("BITLSHIFT", num(1.0), num(54.0)));
    assertValue(Errors.VALUE, call("BITLSHIFT", "Hello World!", num(1.0)));
  }

  @Test
  void BITOR() {
    assertValue(num(31.0), call("BITOR", num(23.0), num(10.0)));
    assertValue(Errors.VALUE, call("BITOR", "a", num(1.0)));
    assertValue(Errors.NUM, call("BITOR", num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("BITOR", num(1.1), num(1.0)));
    assertValue(Errors.NUM, call("BITOR", num(281474976710656.0), num(1.0)));
    assertValue(Errors.VALUE, call("BITOR", "Hello World!", num(1.0)));
  }

  @Test
  void BITRSHIFT() {
    assertValue(num(3.0), call("BITRSHIFT", num(13.0), num(2.0)));
    assertValue(Errors.VALUE, call("BITRSHIFT", "a", num(1.0)));
    assertValue(Errors.NUM, call("BITRSHIFT", num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("BITRSHIFT", num(1.1), num(1.0)));
    assertValue(Errors.NUM, call("BITRSHIFT", num(281474976710656.0), num(1.0)));
    assertValue(Errors.NUM, call("BITRSHIFT", num(1.0), num(54.0)));
    assertValue(num(0.0), call("BITLSHIFT", num(0.0), num(0.0)));
    assertValue(Errors.NUM, call("BITLSHIFT", num(1.5), num(1.0)));
    assertValue(Errors.VALUE, call("BITLSHIFT", "Hello World!", num(1.0)));
  }

  @Test
  void BITXOR() {
    assertValue(num(6.0), call("BITXOR", num(5.0), num(3.0)));
    assertValue(Errors.VALUE, call("BITXOR", "a", num(1.0)));
    assertValue(Errors.NUM, call("BITXOR", num(-1.0), num(1.0)));
    assertValue(Errors.NUM, call("BITXOR", num(1.1), num(1.0)));
    assertValue(Errors.NUM, call("BITXOR", num(281474976710656.0), num(1.0)));
    assertValue(Errors.VALUE, call("BITXOR", "Hello World!", num(1.0)));
  }

  @Test
  void COMPLEX() {
    assertValue("3+4i", call("COMPLEX", num(3.0), num(4.0)));
    assertValue("3+4j", call("COMPLEX", num(3.0), num(4.0), "j"));
    assertValue("i", call("COMPLEX", num(0.0), num(1.0)));
    assertValue("1", call("COMPLEX", num(1.0), num(0.0)));
    assertValue(num(0.0), call("COMPLEX", num(0.0), num(0.0)));
    assertValue(Errors.VALUE, call("COMPLEX", "a", num(1.0)));
    assertValue(Errors.VALUE, call("COMPLEX", num(1.0), num(1.0), "k"));
  }

  @Test
  void CONVERT() {
    assertApproximately(num(0.45359237), call("CONVERT", num(1.0), "lbm", "kg"), num(1e-9));
    assertValue(Errors.NA, call("CONVERT", num(2.5), "ft", "sec"));
    assertApproximately(num(9.290304), call("CONVERT", call("CONVERT", num(100.0), "ft", "m"), "ft", "m"), num(1e-9));
    assertValue(Errors.VALUE, call("CONVERT", "a", num(1.0)));
    assertValue(Errors.NA, call("CONVERT", num(1.0), "invalid", "invalid"));
    assertValue(Errors.NA, call("CONVERT", num(1.0), "da", "invalid"));
    assertValue(Errors.NA, call("CONVERT", num(1.0), "ki", "invalid"));
    assertValue(Errors.NA, call("CONVERT", num(1.0), "invalid", "da"));
    assertValue(Errors.NA, call("CONVERT", num(1.0), "invalid", "ki"));
    assertValue(num(3520.0), call("CONVERT", num(2.0), "mi", "yd"));
    assertApproximately(num(0.000002), call("CONVERT", num(2.0), "nm", "mm"), num(1e-9));
    assertApproximately(num(4.409245243697551), call("CONVERT", num(2.0), "kg", "lbm"), num(1e-9));
    assertApproximately(num(0.004409245243697552), call("CONVERT", num(2.0), "g", "lbm"), num(1e-9));
    assertApproximately(num(0.000004409245243697551), call("CONVERT", num(2.0), "mg", "lbm"), num(1e-9));
    assertApproximately(num(3.583), call("CONVERT", num(3583.0), "byte", "kbyte"), num(1e-9));
    assertValue(num(28664.0), call("CONVERT", num(3583.0), "byte", "bit"));
    assertValue(num(524288.0), call("CONVERT", num(64.0), "kibyte", "bit"));
    assertValue(Errors.VALUE, call("CONVERT", "Lots of", "mi", "yard"));
    assertValue(Errors.NA, call("CONVERT", num(1.0), "mi", "yard"));
    assertValue(num(2.0), call("CONVERT", num(2000.0), "l", "m3"));
    assertValue(num(2.0), call("CONVERT", num(2000.0), "l", "m^3"));
  }

  @Test
  void DEC2BIN() {
    assertValue("1001", call("DEC2BIN", num(9.0)));
    assertValue("1001", call("DEC2BIN", num(9.0), num(4.0)));
    assertValue("1110011100", call("DEC2BIN", num(-100.0)));
    assertValue(Errors.VALUE, call("DEC2BIN", "a"));
    assertValue(Errors.NUM, call("DEC2BIN", num(512.0)));
    assertValue(Errors.VALUE, call("DEC2BIN", num(1.0), "a"));
    assertValue(Errors.NUM, call("DEC2BIN", num(1.0), num(-1.0)));
  }

  @Test
  void DEC2HEX() {
    assertValue("0064", call("DEC2HEX", num(100.0), num(4.0)));
    assertValue("ffffffffca", call("DEC2HEX", num(-54.0)));
    assertValue("1c", call("DEC2HEX", num(28.0)));
    assertValue(Errors.NUM, call("DEC2HEX", num(549755813888.0)));
    assertValue(Errors.NUM, call("DEC2HEX", num(64.0), num(1.0)));
    assertValue(Errors.VALUE, call("DEC2HEX", "a"));
    assertValue(Errors.VALUE, call("DEC2HEX", num(1.0), "a"));
    assertValue(Errors.NUM, call("DEC2HEX", num(1.0), num(-1.0)));
  }

  @Test
  void DEC2OCT() {
    assertValue("72", call("DEC2OCT", num(58.0)));
    assertValue("072", call("DEC2OCT", num(58.0), num(3.0)));
    assertValue("7777777634", call("DEC2OCT", num(-100.0)));
    assertValue(Errors.VALUE, call("DEC2OCT", "a"));
    assertValue(Errors.NUM, call("DEC2OCT", num(549755813888.0)));
    assertValue(Errors.VALUE, call("DEC2OCT", num(1.0), "a"));
    assertValue(Errors.NUM, call("DEC2OCT", num(1.0), num(-1.0)));
  }

  @Test
  void DELTA() {
    assertValue(num(0.0), call("DELTA", num(5.0), num(4.0)));
    assertValue(num(1.0), call("DELTA", num(5.0), num(5.0)));
    assertValue(num(0.0), call("DELTA", num(0.5), num(0.0)));
    assertValue(Errors.VALUE, call("DELTA", "a"));
  }

  @Test
  void ERF() {
    assertApproximately(num(0.7079289200957377), call("ERF", num(0.745)), num(1e-9));
    assertApproximately(num(0.8427007929497149), call("ERF", num(1.0)), num(1e-9));
    assertValue(Errors.VALUE, call("ERF", "a"));
  }

  @Test
  void ERFC() {
    assertApproximately(num(0.1572992070502851), call("ERFC", num(1.0)), num(1e-9));
    assertValue(Errors.VALUE, call("ERFC", "a"));
  }

  @Test
  void GESTEP() {
    assertValue(num(1.0), call("GESTEP", num(5.0), num(4.0)));
    assertValue(num(1.0), call("GESTEP", num(5.0), num(5.0)));
    assertValue(num(1.0), call("GESTEP", num(-4.0), num(-5.0)));
    assertValue(num(0.0), call("GESTEP", num(-1.0)));
    assertValue(Errors.VALUE, call("GESTEP", "a"));
  }

  @Test
  void HEX2BIN() {
    assertValue("00001111", call("HEX2BIN", "F", num(8.0)));
    assertValue("10110111", call("HEX2BIN", "B7"));
    assertValue("1111111111", call("HEX2BIN", "FFFFFFFFFF"));
    assertValue(Errors.NUM, call("HEX2BIN", "z"));
    assertValue(Errors.NUM, call("HEX2BIN", "200"));
    assertValue(Errors.VALUE, call("HEX2BIN", num(1.0), "a"));
    assertValue(Errors.NUM, call("HEX2BIN", num(1.0), num(-1.0)));
  }

  @Test
  void HEX2DEC() {
    assertValue(num(165.0), call("HEX2DEC", "A5"));
    assertValue(num(-165.0), call("HEX2DEC", "FFFFFFFF5B"));
    assertValue(num(1034160313.0), call("HEX2DEC", "3DA408B9"));
    assertValue(Errors.NUM, call("HEX2DEC", "z"));
  }

  @Test
  void HEX2OCT() {
    assertValue("017", call("HEX2OCT", "F", num(3.0)));
    assertValue("35516", call("HEX2OCT", "3B4E"));
    assertValue("7777777400", call("HEX2OCT", "FFFFFFFF00"));
    assertValue(Errors.NUM, call("HEX2OCT", "z"));
    assertValue(Errors.NUM, call("HEX2OCT", "FFDFFFFFFF"));
    assertValue(Errors.VALUE, call("HEX2OCT", num(1.0), "a"));
    assertValue(Errors.NUM, call("HEX2OCT", num(1.0), num(-1.0)));
  }

  @Test
  void IMABS() {
    assertValue(num(13.0), call("IMABS", "5+12i"));
    assertValue(Errors.VALUE, call("IMABS", "a"));
  }

  @Test
  void IMAGINARY() {
    assertValue(num(4.0), call("IMAGINARY", "3+4i"));
    assertValue(num(1.0), call("IMAGINARY", "i"));
    assertValue("+1", call("IMAGINARY", "+i"));
    assertValue("-1", call("IMAGINARY", "-j"));
    assertValue(num(-1.0), call("IMAGINARY", "0-j"));
    assertValue(num(0.0), call("IMAGINARY", "4"));
    assertValue(num(0.0), call("IMAGINARY", num(4.0)));
    assertValue(num(0.0), call("IMAGINARY", num(0.0)));
    assertValue(Errors.NUM, call("IMAGINARY", "1+k"));
  }

  @Test
  void IMARGUMENT() {
    assertApproximately(num(0.9272952180016122), call("IMARGUMENT", "3+4i"), num(1e-9));
    assertValue(Errors.VALUE, call("IMARGUMENT", "a"));
    assertValue(Errors.DIV0, call("IMARGUMENT", num(0.0)));
    assertValue(num(0.0), call("IMARGUMENT", "2"));
    assertApproximately(num(2.0344439357957027), call("IMARGUMENT", "-1+2i"), num(1e-9));
    assertApproximately(num(-2.0344439357957027), call("IMARGUMENT", "-1-2i"), num(1e-9));
  }

  @Test
  void IMCONJUGATE() {
    assertValue("3-4i", call("IMCONJUGATE", "3+4i"));
    assertValue(Errors.VALUE, call("IMCONJUGATE", "a"));
  }

  @Test
  void IMCOS() {
    assertValue(Errors.VALUE, call("IMCOS", "a"));
    assertValue(Errors.VALUE, call("IMCOS", Boolean.TRUE));
  }

  @Test
  void IMCOSH() {
    assertValue(Errors.VALUE, call("IMCOSH", "a"));
    assertValue(Errors.VALUE, call("IMCOSH", Boolean.TRUE));
  }

  @Test
  void IMCOT() {
    assertValue(Errors.VALUE, call("IMCOT", "a"));
    assertValue(Errors.VALUE, call("IMCOT", Boolean.TRUE));
  }

  @Test
  void IMCSC() {
    // The engine answers "0.6215180171704283-0.3039310016284264i" here; see the note on elementary functions in AGENTS.md.
    assertValue("0.6215180171704283-0.30393100162842646i", call("IMCSC", "1+i"));
    assertValue(Errors.VALUE, call("IMCSC", Boolean.TRUE));
    assertValue(Errors.VALUE, call("IMCSC", Boolean.FALSE));
    assertValue(Errors.NUM, call("IMCSC", "Hello World!"));
  }

  @Test
  void IMCSC_() {
    // The engine answers "0.3039310016284264-0.6215180171704283i" here; see the note on elementary functions in AGENTS.md.
    assertValue("0.30393100162842646-0.6215180171704283i", call("IMCSCH", "1+i"));
    assertValue(Errors.VALUE, call("IMCSCH", Boolean.TRUE));
    assertValue(Errors.VALUE, call("IMCSCH", Boolean.FALSE));
    assertValue(Errors.NUM, call("IMCSCH", "Hello World!"));
  }

  @Test
  void IMDIV() {
    assertValue("5+12i", call("IMDIV", "-238+240i", "10+24i"));
    assertValue(Errors.VALUE, call("IMDIV", "a", "i"));
    assertValue(Errors.NUM, call("IMDIV", "i", "0"));
    assertValue("j", call("IMDIV", "j", "1"));
    assertValue("-1j", call("IMDIV", "1", "j"));
  }

  @Test
  void IMEXP() {
    assertValue(Errors.VALUE, call("IMEXP", "a"));
  }

  @Test
  void IMLN() {
    assertValue(Errors.VALUE, call("IMLN", "a"));
  }

  @Test
  void IMLOG10() {
    assertValue(Errors.VALUE, call("IMLOG10", "a"));
  }

  @Test
  void IMLOG2() {
    assertValue(Errors.VALUE, call("IMLOG2", "a"));
  }

  @Test
  void IMPOWER() {
    assertValue(Errors.VALUE, call("IMPOWER", "2+3i", "a"));
    assertValue(Errors.VALUE, call("IMPOWER", "a", num(1.0)));
  }

  @Test
  void IMPRODUCT() {
    assertValue("27+11i", call("IMPRODUCT", "3+4i", "5-3i"));
    assertValue("9+12i", call("IMPRODUCT", "3+4i", num(3.0)));
    assertValue("30+60i", call("IMPRODUCT", "1+2i", "30+0i"));
    assertValue(Errors.VALUE, call("IMPRODUCT", "a", "1"));
    assertValue(Errors.VALUE, call("IMPRODUCT"));
  }

  @Test
  void IMREAL() {
    assertValue(num(6.0), call("IMREAL", "6-9i"));
    assertValue(num(0.0), call("IMREAL", "i"));
    assertValue(num(0.0), call("IMREAL", "+i"));
    assertValue(num(0.0), call("IMREAL", "-j"));
    assertValue(num(0.0), call("IMREAL", "0-j"));
    assertValue("4", call("IMREAL", "4"));
    assertValue("4", call("IMREAL", num(4.0)));
    assertValue(num(0.0), call("IMREAL", num(0.0)));
    assertValue(Errors.NUM, call("IMREAL", "1+k"));
    assertValue(num(1.0), call("IMREAL", "+1+j"));
    assertValue(num(-1.0), call("IMREAL", "-1+j"));
    assertValue(num(0.0), call("IMREAL", "4j"));
  }

  @Test
  void IMSEC() {
    assertValue(Errors.VALUE, call("IMSEC", Boolean.TRUE));
    assertValue(Errors.VALUE, call("IMSEC", "a"));
  }

  @Test
  void IMSECH() {
    assertValue(Errors.VALUE, call("IMSECH", Boolean.TRUE));
    assertValue(Errors.VALUE, call("IMSECH", "a"));
  }

  @Test
  void IMSIN() {
    assertValue(Errors.VALUE, call("IMSIN", "a"));
    assertValue(Errors.VALUE, call("IMSIN", Boolean.TRUE));
  }

  @Test
  void IMSINH() {
    assertValue(Errors.VALUE, call("IMSINH", "a"));
    assertValue(Errors.VALUE, call("IMSINH", Boolean.TRUE));
  }

  @Test
  void IMSQRT() {
    assertValue(Errors.VALUE, call("IMSQRT", "a"));
  }

  @Test
  void IMSUB() {
    assertValue("8+j", call("IMSUB", "13+4j", "5+3j"));
    assertValue("8-3j", call("IMSUB", "13", "5+3j"));
    assertValue(Errors.VALUE, call("IMSUB", "a", "5+3i"));
  }

  @Test
  void IMSUM() {
    assertValue("8+4i", call("IMSUM", "3+6i", "5-2i"));
    assertValue("8+i", call("IMSUM", "3+4i", "5-3i"));
    assertValue("1164+1103i", call("IMSUM", "25+100i", "33-2i", num(100.0), "5i", num(1.0), num(2.0), num(3.0), num(1000.0), "1000i"));
    assertValue(Errors.VALUE, call("IMSUM", "a", "5+3i"));
    assertValue("6", call("IMSUM", num(1.0), num(2.0), num(3.0)));
    assertValue("4+2i", call("IMSUM", num(1.0), "2i", num(3.0)));
    assertValue(Errors.VALUE, call("IMSUM"));
  }

  @Test
  void IMTAN() {
    assertValue(Errors.VALUE, call("IMTAN", "a"));
    assertValue(Errors.VALUE, call("IMTAN", Boolean.TRUE));
  }

  @Test
  void OCT2BIN() {
    assertValue("11", call("OCT2BIN", "3"));
    assertValue("011", call("OCT2BIN", "3", num(3.0)));
    assertValue("1000000000", call("OCT2BIN", "7777777000"));
    assertValue(Errors.NUM, call("OCT2BIN", "a"));
    assertValue(Errors.NUM, call("OCT2BIN", "1000"));
    assertValue(Errors.VALUE, call("OCT2BIN", "1", "a"));
    assertValue(Errors.NUM, call("OCT2BIN", "1", num(-1.0)));
  }

  @Test
  void OCT2DEC() {
    assertValue(num(44.0), call("OCT2DEC", "54"));
    assertValue(num(-165.0), call("OCT2DEC", "7777777533"));
    assertValue(Errors.NUM, call("OCT2DEC", "a"));
  }

  @Test
  void OCT2HEX() {
    assertValue("40", call("OCT2HEX", "100"));
    assertValue("0040", call("OCT2HEX", "100", num(4.0)));
    assertValue("ffffffff5b", call("OCT2HEX", "7777777533", num(3.0)));
    assertValue(Errors.NUM, call("OCT2HEX", "a"));
    assertValue("ffe0000000", call("OCT2HEX", "4000000000"));
    assertValue(Errors.VALUE, call("OCT2HEX", "1", "a"));
    assertValue(Errors.NUM, call("OCT2HEX", "1", num(-1.0)));
  }

}
