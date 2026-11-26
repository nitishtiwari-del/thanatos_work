// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.formulajs.js.JS;
import org.formulajs.js.JSNumber;
import org.formulajs.js.Undefined;

/** The engineering functions: base conversions, bit operations, unit conversion and complex numbers. */
public final class Engineering {
  private Engineering() {}

  private static boolean isValidBinaryNumber(Object number) {
    String text = JS.toStr(number);
    if (text.isEmpty() || text.length() > 10) {
      return false;
    }
    for (int i = 0; i < text.length(); i++) {
      char c = text.charAt(i);
      if (c != '0' && c != '1') {
        return false;
      }
    }
    return true;
  }

  /** The test of {@code /^[0-7]{1,10}$/}. */
  private static boolean isValidOctalNumber(Object number) {
    String text = JS.toStr(number);
    if (text.isEmpty() || text.length() > 10) {
      return false;
    }
    for (int i = 0; i < text.length(); i++) {
      char c = text.charAt(i);
      if (c < '0' || c > '7') {
        return false;
      }
    }
    return true;
  }

  /** The test of {@code /^[0-9A-Fa-f]{1,10}$/}. */
  private static boolean isValidHexNumber(Object number) {
    String text = JS.toStr(number);
    if (text.isEmpty() || text.length() > 10) {
      return false;
    }
    for (int i = 0; i < text.length(); i++) {
      char c = text.charAt(i);
      boolean hex = (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
      if (!hex) {
        return false;
      }
    }
    return true;
  }

  /** The test of {@code /^-?[0-9]{1,digits}$/}. */
  private static boolean isDecimalWithDigits(Object number, int digits) {
    String text = JS.toStr(number);
    int i = 0;
    if (i < text.length() && text.charAt(i) == '-') {
      i++;
    }
    int count = text.length() - i;
    if (count < 1 || count > digits) {
      return false;
    }
    for (; i < text.length(); i++) {
      char c = text.charAt(i);
      if (c < '0' || c > '9') {
        return false;
      }
    }
    return true;
  }

  public static Object BESSELI(Object xArg, Object nArg) {
    Object x = Common.parseNumber(xArg);
    Object n = Common.parseNumber(nArg);
    if (Common.anyIsError(x, n)) {
      return Errors.VALUE;
    }
    return Bessel.besseli(JS.d(x), JS.d(n));
  }

  public static Object BESSELJ(Object xArg, Object nArg) {
    Object x = Common.parseNumber(xArg);
    Object n = Common.parseNumber(nArg);
    if (Common.anyIsError(x, n)) {
      return Errors.VALUE;
    }
    return Bessel.besselj(JS.d(x), JS.d(n));
  }

  public static Object BESSELK(Object xArg, Object nArg) {
    Object x = Common.parseNumber(xArg);
    Object n = Common.parseNumber(nArg);
    if (Common.anyIsError(x, n)) {
      return Errors.VALUE;
    }
    return Bessel.besselk(JS.d(x), JS.d(n));
  }

  public static Object BESSELY(Object xArg, Object nArg) {
    Object x = Common.parseNumber(xArg);
    Object n = Common.parseNumber(nArg);
    if (Common.anyIsError(x, n)) {
      return Errors.VALUE;
    }
    return Bessel.bessely(JS.d(x), JS.d(n));
  }

  public static Object BIN2DEC(Object number) {
    if (!isValidBinaryNumber(number)) {
      return Errors.NUM;
    }
    double result = JSNumber.parseInt(JS.toStr(number), 2);
    String stringified = JS.callToString(number, "number.toString");
    if (stringified.length() == 10 && stringified.startsWith("1")) {
      return Double.valueOf(JSNumber.parseInt(stringified.substring(1), 2) - 512);
    }
    return Double.valueOf(result);
  }

  public static Object BIN2HEX(Object number, Object places) {
    if (!isValidBinaryNumber(number)) {
      return Errors.NUM;
    }
    String stringified = JS.callToString(number, "number.toString");
    if (stringified.length() == 10 && stringified.startsWith("1")) {
      return JSNumber.toRadixString(1099511627264.0 + JSNumber.parseInt(stringified.substring(1), 2), 16);
    }
    String result = JSNumber.toRadixString(JSNumber.parseInt(JS.toStr(number), 2), 16);
    return pad(result, places);
  }

  public static Object BIN2OCT(Object number, Object places) {
    if (!isValidBinaryNumber(number)) {
      return Errors.NUM;
    }
    String stringified = JS.callToString(number, "number.toString");
    if (stringified.length() == 10 && stringified.startsWith("1")) {
      return JSNumber.toRadixString(1073741312.0 + JSNumber.parseInt(stringified.substring(1), 2), 8);
    }
    String result = JSNumber.toRadixString(JSNumber.parseInt(JS.toStr(number), 2), 8);
    return pad(result, places);
  }

  /** The shared tail of the base conversions: pad with zeros to the requested number of places. */
  private static Object pad(String result, Object places) {
    if (JS.isUndefined(places)) {
      return result;
    }
    if (JS.isNaNLoose(places)) {
      return Errors.VALUE;
    }
    if (JS.lt(places, 0.0)) {
      return Errors.NUM;
    }
    double count = Math.floor(JS.toNumber(places));
    return count >= result.length()
        ? JS.toStr(Text.REPT("0", Double.valueOf(count - result.length()))) + result
        : Errors.NUM;
  }

  public static Object BITAND(Object number1Arg, Object number2Arg) {
    Object number1 = Common.parseNumber(number1Arg);
    Object number2 = Common.parseNumber(number2Arg);
    if (Common.anyIsError(number1, number2)) {
      return Errors.VALUE;
    }
    double a = JS.d(number1);
    double b = JS.d(number2);
    if (a < 0 || b < 0) {
      return Errors.NUM;
    }
    if (Math.floor(a) != a || Math.floor(b) != b) {
      return Errors.NUM;
    }
    if (a > 281474976710655.0 || b > 281474976710655.0) {
      return Errors.NUM;
    }
    return Double.valueOf(JS.toInt32(a) & JS.toInt32(b));
  }

  public static Object BITLSHIFT(Object numberArg, Object shiftAmountArg) {
    Object number = Common.parseNumber(numberArg);
    Object shiftAmount = Common.parseNumber(shiftAmountArg);
    if (Common.anyIsError(number, shiftAmount)) {
      return Errors.VALUE;
    }
    double n = JS.d(number);
    double shift = JS.d(shiftAmount);
    if (n < 0) {
      return Errors.NUM;
    }
    if (Math.floor(n) != n) {
      return Errors.NUM;
    }
    if (n > 281474976710655.0) {
      return Errors.NUM;
    }
    if (Math.abs(shift) > 53) {
      return Errors.NUM;
    }
    int value = JS.toInt32(n);
    int count = JS.toInt32(shift);
    return Double.valueOf(shift >= 0 ? value << (count & 31) : value >> ((-count) & 31));
  }

  public static Object BITOR(Object number1Arg, Object number2Arg) {
    Object number1 = Common.parseNumber(number1Arg);
    Object number2 = Common.parseNumber(number2Arg);
    if (Common.anyIsError(number1, number2)) {
      return Errors.VALUE;
    }
    double a = JS.d(number1);
    double b = JS.d(number2);
    if (a < 0 || b < 0) {
      return Errors.NUM;
    }
    if (Math.floor(a) != a || Math.floor(b) != b) {
      return Errors.NUM;
    }
    if (a > 281474976710655.0 || b > 281474976710655.0) {
      return Errors.NUM;
    }
    return Double.valueOf(JS.toInt32(a) | JS.toInt32(b));
  }

  public static Object BITRSHIFT(Object numberArg, Object shiftAmountArg) {
    Object number = Common.parseNumber(numberArg);
    Object shiftAmount = Common.parseNumber(shiftAmountArg);
    if (Common.anyIsError(number, shiftAmount)) {
      return Errors.VALUE;
    }
    double n = JS.d(number);
    double shift = JS.d(shiftAmount);
    if (n < 0) {
      return Errors.NUM;
    }
    if (Math.floor(n) != n) {
      return Errors.NUM;
    }
    if (n > 281474976710655.0) {
      return Errors.NUM;
    }
    if (Math.abs(shift) > 53) {
      return Errors.NUM;
    }
    int value = JS.toInt32(n);
    int count = JS.toInt32(shift);
    return Double.valueOf(shift >= 0 ? value >> (count & 31) : value << ((-count) & 31));
  }

  public static Object BITXOR(Object number1Arg, Object number2Arg) {
    Object number1 = Common.parseNumber(number1Arg);
    Object number2 = Common.parseNumber(number2Arg);
    if (Common.anyIsError(number1, number2)) {
      return Errors.VALUE;
    }
    double a = JS.d(number1);
    double b = JS.d(number2);
    if (a < 0 || b < 0) {
      return Errors.NUM;
    }
    if (Math.floor(a) != a || Math.floor(b) != b) {
      return Errors.NUM;
    }
    if (a > 281474976710655.0 || b > 281474976710655.0) {
      return Errors.NUM;
    }
    return Double.valueOf(JS.toInt32(a) ^ JS.toInt32(b));
  }

  public static Object COMPLEX(Object realNumArg, Object iNumArg, Object suffixArg) {
    Object realNum = Common.parseNumber(realNumArg);
    Object iNum = Common.parseNumber(iNumArg);
    if (Common.anyIsError(realNum, iNum)) {
      return realNum;
    }
    Object suffix = JS.isUndefined(suffixArg) ? "i" : suffixArg;
    if (!JS.strictEquals(suffix, "i") && !JS.strictEquals(suffix, "j")) {
      return Errors.VALUE;
    }
    double real = JS.d(realNum);
    double imaginary = JS.d(iNum);
    if (real == 0 && imaginary == 0) {
      return Double.valueOf(0);
    } else if (real == 0) {
      return imaginary == 1 ? suffix : JSNumber.toStr(imaginary) + JS.toStr(suffix);
    } else if (imaginary == 0) {
      return JSNumber.toStr(real);
    } else {
      String sign = imaginary > 0 ? "+" : "";
      return JSNumber.toStr(real) + sign
          + (imaginary == 1 ? JS.toStr(suffix) : JSNumber.toStr(imaginary) + JS.toStr(suffix));
    }
  }

  public static Object COMPLEX(Object realNum, Object iNum) {
    return COMPLEX(realNum, iNum, Undefined.VALUE);
  }

  // ---------------------------------------------------------------- CONVERT

  /** A unit of the CONVERT function: its symbol, alternate symbols, quantity and ratio to the base unit. */
  private record Unit(String symbol, String[] alternates, String quantity, double ratio) {}

  private static final Map<String, Double> BINARY_PREFIXES = new LinkedHashMap<>();
  private static final Map<String, Object[]> UNIT_PREFIXES = new LinkedHashMap<>();

  static {
    BINARY_PREFIXES.put("Yi", 1208925819614629174706176.0);
    BINARY_PREFIXES.put("Zi", 1180591620717411303424.0);
    BINARY_PREFIXES.put("Ei", 1152921504606846976.0);
    BINARY_PREFIXES.put("Pi", 1125899906842624.0);
    BINARY_PREFIXES.put("Ti", 1099511627776.0);
    BINARY_PREFIXES.put("Gi", 1073741824.0);
    BINARY_PREFIXES.put("Mi", 1048576.0);
    BINARY_PREFIXES.put("ki", 1024.0);

    UNIT_PREFIXES.put("Y", new Object[] {1e24, "Y"});
    UNIT_PREFIXES.put("Z", new Object[] {1e21, "Z"});
    UNIT_PREFIXES.put("E", new Object[] {1e18, "E"});
    UNIT_PREFIXES.put("P", new Object[] {1e15, "P"});
    UNIT_PREFIXES.put("T", new Object[] {1e12, "T"});
    UNIT_PREFIXES.put("G", new Object[] {1e9, "G"});
    UNIT_PREFIXES.put("M", new Object[] {1e6, "M"});
    UNIT_PREFIXES.put("k", new Object[] {1e3, "k"});
    UNIT_PREFIXES.put("h", new Object[] {1e2, "h"});
    UNIT_PREFIXES.put("e", new Object[] {1e1, "e"});
    UNIT_PREFIXES.put("d", new Object[] {1e-1, "d"});
    UNIT_PREFIXES.put("c", new Object[] {1e-2, "c"});
    UNIT_PREFIXES.put("m", new Object[] {1e-3, "m"});
    UNIT_PREFIXES.put("u", new Object[] {1e-6, "u"});
    UNIT_PREFIXES.put("n", new Object[] {1e-9, "n"});
    UNIT_PREFIXES.put("p", new Object[] {1e-12, "p"});
    UNIT_PREFIXES.put("f", new Object[] {1e-15, "f"});
    UNIT_PREFIXES.put("a", new Object[] {1e-18, "a"});
    UNIT_PREFIXES.put("z", new Object[] {1e-21, "z"});
    UNIT_PREFIXES.put("y", new Object[] {1e-24, "y"});
  }

  /** The 146 units CONVERT knows, by symbol, alternate symbols, quantity and ratio to the base unit. */
  private static final Unit[] UNITS = {
    new Unit("?", null, "action", 1.05457168181818e-34),
    new Unit("e", null, "electric_charge", 1.60217653141414e-19),
    new Unit("Eh", null, "energy", 4.35974417757576e-18),
    new Unit("a?", null, "length", 5.29177210818182e-11),
    new Unit("m?", null, "mass", 9.10938261616162e-31),
    new Unit("?/Eh", null, "time", 2.41888432650516e-17),
    new Unit("admkn", null, "speed", 0.514773333),
    new Unit("A", null, "electric_current", 1),
    new Unit("A/m", null, "magnetic_field_intensity", 1),
    new Unit("\u00c5", new String[] {"ang"}, "length", 1e-10),
    new Unit("ar", null, "area", 100),
    new Unit("ua", null, "length", 1.49597870691667e-11),
    new Unit("bar", null, "pressure", 100000),
    new Unit("b", null, "area", 1e-28),
    new Unit("Bq", null, "radioactivity", 1),
    new Unit("bit", new String[] {"b"}, "information", 1),
    new Unit("BTU", new String[] {"btu"}, "energy", 1055.05585262),
    new Unit("byte", null, "information", 8),
    new Unit("cd", null, "luminous_intensity", 1),
    new Unit("cd/m?", null, "luminance", 1),
    new Unit("C", null, "electric_charge", 1),
    new Unit("ang3", new String[] {"ang^3"}, "volume", 1e-30),
    new Unit("ft3", new String[] {"ft^3"}, "volume", 0.028316846592),
    new Unit("in3", new String[] {"in^3"}, "volume", 1.6387064e-05),
    new Unit("ly3", new String[] {"ly^3"}, "volume", 8.46786664623715e-47),
    new Unit("m3", new String[] {"m^3"}, "volume", 1),
    new Unit("mi3", new String[] {"mi^3"}, "volume", 4168181825.44058),
    new Unit("Nmi3", new String[] {"Nmi^3"}, "volume", 6352182208.0),
    new Unit("Pica3", new String[] {"Picapt3", "Pica^3", "Picapt^3"}, "volume", 7.58660370370369e-08),
    new Unit("yd3", new String[] {"yd^3"}, "volume", 0.764554857984),
    new Unit("cup", null, "volume", 0.0002365882365),
    new Unit("Da", new String[] {"u"}, "mass", 1.66053886282828e-27),
    new Unit("d", new String[] {"day"}, "time", 86400),
    new Unit("\u00b0", null, "angle", 0.0174532925199433),
    new Unit("Rank", null, "temperature", 0.555555555555556),
    new Unit("dyn", new String[] {"dy"}, "force", 1e-05),
    new Unit("eV", new String[] {"ev"}, "energy", 1.60217656514141),
    new Unit("ell", null, "length", 1.143),
    new Unit("erg", new String[] {"e"}, "energy", 1e-07),
    new Unit("F", null, "electric_capacitance", 1),
    new Unit("oz", null, "volume", 2.95735295625e-05),
    new Unit("ft", null, "length", 0.3048),
    new Unit("flb", null, "energy", 1.3558179483314),
    new Unit("Gal", null, "acceleration", 0.01),
    new Unit("gal", null, "volume", 0.003785411784),
    new Unit("G", new String[] {"ga"}, "magnetic_flux_density", 1),
    new Unit("grain", null, "mass", 6.47989e-05),
    new Unit("g", null, "mass", 0.001),
    new Unit("Gy", null, "absorbed_dose", 1),
    new Unit("GRT", new String[] {"regton"}, "volume", 2.8316846592),
    new Unit("ha", null, "area", 10000),
    new Unit("H", null, "inductance", 1),
    new Unit("Hz", null, "frequency", 1),
    new Unit("HP", new String[] {"h"}, "power", 745.69987158227),
    new Unit("HPh", new String[] {"hh", "hph"}, "energy", 2684519.538),
    new Unit("h", new String[] {"hr"}, "time", 3600),
    new Unit("uk_gal", null, "volume", 0.00454609),
    new Unit("lcwt", new String[] {"uk_cwt", "hweight"}, "mass", 50.802345),
    new Unit("uk_qt", null, "volume", 0.0011365225),
    new Unit("brton", new String[] {"uk_ton", "LTON"}, "mass", 1016.046909),
    new Unit("in", null, "length", 0.0254),
    new Unit("uk_acre", null, "area", 4046.8564224),
    new Unit("cal", null, "energy", 4.1868),
    new Unit("J", null, "energy", 1),
    new Unit("kat", null, "catalytic_activity", 1),
    new Unit("K", new String[] {"kel"}, "temperature", 1),
    new Unit("kg", null, "mass", 1),
    new Unit("kn", null, "speed", 0.514444444444444),
    new Unit("ly", null, "length", 9460730472580800.0),
    new Unit("L", new String[] {"l", "lt"}, "volume", 0.001),
    new Unit("lm", null, "luminous_flux", 1),
    new Unit("lx", null, "illuminance", 1),
    new Unit("Mx", null, "magnetic_flux", 1e-18),
    new Unit("MTON", null, "volume", 1.13267386368),
    new Unit("m/h", new String[] {"m/hr"}, "speed", 0.00027777777777778),
    new Unit("m/s", new String[] {"m/sec"}, "speed", 1),
    new Unit("m?s??", null, "acceleration", 1),
    new Unit("pc", new String[] {"parsec"}, "length", 3.08567758146719e+16),
    new Unit("m?/s", null, "kinematic_viscosity", 1),
    new Unit("m", null, "length", 1),
    new Unit("mph", null, "speed", 0.44704),
    new Unit("mmHg", null, "pressure", 133.322),
    new Unit("?", null, "angle", 0.000290888208665722),
    new Unit("min", new String[] {"mn"}, "time", 60),
    new Unit("tspm", null, "volume", 5e-06),
    new Unit("mol", null, "amount_of_substance", 1),
    new Unit("Morgen", null, "area", 2500),
    new Unit("?", null, "action", 1.05457168181818e-34),
    new Unit("m?", null, "mass", 9.10938261616162e-31),
    new Unit("c?", null, "speed", 299792458),
    new Unit("?/(me?c??)", null, "time", 1.28808866778687e-21),
    new Unit("M", new String[] {"Nmi"}, "length", 1852),
    new Unit("N", null, "force", 1),
    new Unit("Oe ", null, "magnetic_field_intensity", 79.5774715459477),
    new Unit("\u03a9", null, "electric_resistance", 1),
    new Unit("ozm", null, "mass", 0.028349523125),
    new Unit("Pa", null, "pressure", 1),
    new Unit("Pa?s", null, "dynamic_viscosity", 1),
    new Unit("PS", null, "power", 735.49875),
    new Unit("ph", null, "illuminance", 0.0001),
    new Unit("pica", null, "length", 0.00035277777777778),
    new Unit("Pica", new String[] {"Picapt"}, "length", 0.00423333333333333),
    new Unit("P", null, "dynamic_viscosity", 0.1),
    new Unit("pond", null, "force", 0.00980665),
    new Unit("lbf", null, "force", 4.4482216152605),
    new Unit("lbm", null, "mass", 0.45359237),
    new Unit("qt", null, "volume", 0.000946352946),
    new Unit("rad", null, "angle", 1),
    new Unit("?", null, "angle", 4.84813681109536e-06),
    new Unit("s", new String[] {"sec"}, "time", 1),
    new Unit("cwt", new String[] {"shweight"}, "mass", 45.359237),
    new Unit("S", null, "electrical_conductance", 1),
    new Unit("Sv", null, "equivalent_dose", 1),
    new Unit("sg", null, "mass", 14.59390294),
    new Unit("ang2", new String[] {"ang^2"}, "area", 1e-20),
    new Unit("ft2", new String[] {"ft^2"}, "area", 0.09290304),
    new Unit("in2", new String[] {"in^2"}, "area", 0.00064516),
    new Unit("ly2", new String[] {"ly^2"}, "area", 8.95054210748189e+31),
    new Unit("m?", null, "area", 1),
    new Unit("mi2", new String[] {"mi^2"}, "area", 2589988.110336),
    new Unit("Nmi2", new String[] {"Nmi^2"}, "area", 3429904),
    new Unit("Pica2", new String[] {"Picapt2", "Pica^2", "Picapt^2"}, "area", 1.792111111111e-05),
    new Unit("yd2", new String[] {"yd^2"}, "area", 0.83612736),
    new Unit("mi", null, "length", 1609.344),
    new Unit("sr", null, "solid_angle", 1),
    new Unit("sb", null, "luminance", 0.0001),
    new Unit("St", null, "kinematic_viscosity", 0.0001),
    new Unit("stone", null, "mass", 6.35029318),
    new Unit("tbs", null, "volume", 1.47868e-05),
    new Unit("tsp", null, "volume", 4.92892e-06),
    new Unit("T", null, "magnetic_flux_density", 1),
    new Unit("c", null, "energy", 4.184),
    new Unit("ton", null, "mass", 907.18474),
    new Unit("t", null, "mass", 1000),
    new Unit("uk_pt", null, "volume", 0.00056826125),
    new Unit("bushel", null, "volume", 0.03523907),
    new Unit("barrel", null, "volume", 0.158987295),
    new Unit("pt", new String[] {"us_pt"}, "volume", 0.000473176473),
    new Unit("survey_mi", null, "length", 1609.347219),
    new Unit("us_acre", null, "area", 4046.87261),
    new Unit("V", null, "voltage", 1),
    new Unit("W", null, "power", 1),
    new Unit("Wh", new String[] {"wh"}, "energy", 3600),
    new Unit("Wb", null, "magnetic_flux", 1),
    new Unit("yd", null, "length", 0.9144),
    new Unit("yr", null, "time", 31557600),
  };

  public static Object CONVERT(Object numberArg, Object fromUnitArg, Object toUnitArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    Unit from = null;
    Unit to = null;
    Object baseFromUnit = fromUnitArg;
    Object baseToUnit = toUnitArg;
    double fromMultiplier = 1;
    double toMultiplier = 1;

    for (Unit unit : UNITS) {
      String[] alt = unit.alternates() == null ? new String[0] : unit.alternates();
      if (JS.strictEquals(unit.symbol(), baseFromUnit) || contains(alt, baseFromUnit)) {
        from = unit;
      }
      if (JS.strictEquals(unit.symbol(), baseToUnit) || contains(alt, baseToUnit)) {
        to = unit;
      }
    }

    if (from == null) {
      String fromUnit = JS.stringReceiver(fromUnitArg, "from_unit.substring", "substring");
      Double fromBinaryPrefix = BINARY_PREFIXES.get(JS.substring(fromUnit, 0, 2));
      Object[] fromUnitPrefix = UNIT_PREFIXES.get(JS.substring(fromUnit, 0, 1));
      if (JS.substring(fromUnit, 0, 2).equals("da")) {
        fromUnitPrefix = new Object[] {1e1, "da"};
      }
      if (fromBinaryPrefix != null) {
        fromMultiplier = fromBinaryPrefix;
        baseFromUnit = JS.substring(fromUnit, 2);
      } else if (fromUnitPrefix != null) {
        fromMultiplier = (Double) fromUnitPrefix[0];
        baseFromUnit = JS.substring(fromUnit, ((String) fromUnitPrefix[1]).length());
      }
      for (Unit unit : UNITS) {
        String[] alt = unit.alternates() == null ? new String[0] : unit.alternates();
        if (JS.strictEquals(unit.symbol(), baseFromUnit) || contains(alt, baseFromUnit)) {
          from = unit;
        }
      }
    }

    if (to == null) {
      String toUnit = JS.stringReceiver(toUnitArg, "to_unit.substring", "substring");
      Double toBinaryPrefix = BINARY_PREFIXES.get(JS.substring(toUnit, 0, 2));
      Object[] toUnitPrefix = UNIT_PREFIXES.get(JS.substring(toUnit, 0, 1));
      if (JS.substring(toUnit, 0, 2).equals("da")) {
        toUnitPrefix = new Object[] {1e1, "da"};
      }
      if (toBinaryPrefix != null) {
        toMultiplier = toBinaryPrefix;
        baseToUnit = JS.substring(toUnit, 2);
      } else if (toUnitPrefix != null) {
        toMultiplier = (Double) toUnitPrefix[0];
        baseToUnit = JS.substring(toUnit, ((String) toUnitPrefix[1]).length());
      }
      for (Unit unit : UNITS) {
        String[] alt = unit.alternates() == null ? new String[0] : unit.alternates();
        if (JS.strictEquals(unit.symbol(), baseToUnit) || contains(alt, baseToUnit)) {
          to = unit;
        }
      }
    }

    if (from == null || to == null) {
      return Errors.NA;
    }
    if (!from.quantity().equals(to.quantity())) {
      return Errors.NA;
    }
    return Double.valueOf((JS.d(number) * from.ratio() * fromMultiplier) / (to.ratio() * toMultiplier));
  }

  private static boolean contains(String[] alternates, Object value) {
    for (String alternate : alternates) {
      if (JS.strictEquals(alternate, value)) {
        return true;
      }
    }
    return false;
  }

  // ---------------------------------------------------------------- DEC2*

  public static Object DEC2BIN(Object numberArg, Object places) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (!isDecimalWithDigits(number, 3) || n < -512 || n > 511) {
      return Errors.NUM;
    }
    if (n < 0) {
      String binary = JSNumber.toRadixString(512 + n, 2);
      return "1" + JS.toStr(Text.REPT("0", Double.valueOf(9 - binary.length()))) + binary;
    }
    String result = JSNumber.toRadixString(JSNumber.parseInt(JSNumber.toStr(n), 10), 2);
    return pad(result, places);
  }

  public static Object DEC2HEX(Object numberArg, Object places) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (!isDecimalWithDigits(number, 12) || n < -549755813888.0 || n > 549755813887.0) {
      return Errors.NUM;
    }
    if (n < 0) {
      return JSNumber.toRadixString(1099511627776.0 + n, 16);
    }
    String result = JSNumber.toRadixString(JSNumber.parseInt(JSNumber.toStr(n), 10), 16);
    return pad(result, places);
  }

  public static Object DEC2OCT(Object numberArg, Object places) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (!isDecimalWithDigits(number, 9) || n < -536870912.0 || n > 536870911.0) {
      return Errors.NUM;
    }
    if (n < 0) {
      return JSNumber.toRadixString(1073741824.0 + n, 8);
    }
    String result = JSNumber.toRadixString(JSNumber.parseInt(JSNumber.toStr(n), 10), 8);
    return pad(result, places);
  }

  public static Object DELTA(Object number1Arg, Object number2Arg) {
    Object number2 = JS.isUndefined(number2Arg) ? Double.valueOf(0) : number2Arg;
    Object number1 = Common.parseNumber(number1Arg);
    number2 = Common.parseNumber(number2);
    if (Common.anyIsError(number1, number2)) {
      return Errors.VALUE;
    }
    return JS.strictEquals(number1, number2) ? Double.valueOf(1) : Double.valueOf(0);
  }

  public static Object ERF(Object lowerLimitArg, Object upperLimitArg) {
    Object upperLimit = JS.isUndefined(upperLimitArg) ? Double.valueOf(0) : upperLimitArg;
    Object lowerLimit = Common.parseNumber(lowerLimitArg);
    upperLimit = Common.parseNumber(upperLimit);
    if (Common.anyIsError(lowerLimit, upperLimit)) {
      return Errors.VALUE;
    }
    return JStat.erf(JS.d(lowerLimit));
  }

  public static Object ERFC(Object x) {
    if (JS.isNaNLoose(x)) {
      return Errors.VALUE;
    }
    return Double.valueOf(1 - JStat.erfLoose(x));
  }

  public static Object GESTEP(Object numberArg, Object stepArg) {
    Object step = JS.truthy(stepArg) ? stepArg : Double.valueOf(0);
    Object number = Common.parseNumber(numberArg);
    if (Common.anyIsError(step, number)) {
      return number;
    }
    return JS.ge(number, step) ? Double.valueOf(1) : Double.valueOf(0);
  }

  public static Object HEX2BIN(Object number, Object places) {
    if (!isValidHexNumber(number)) {
      return Errors.NUM;
    }
    String text = JS.toStr(number);
    boolean negative = text.length() == 10 && JS.toLowerCase(text.substring(0, 1)).equals("f");
    double decimal = negative
        ? JSNumber.parseInt(text, 16) - 1099511627776.0
        : JSNumber.parseInt(text, 16);
    if (decimal < -512 || decimal > 511) {
      return Errors.NUM;
    }
    if (negative) {
      String binary = JSNumber.toRadixString(512 + decimal, 2);
      return "1" + JS.toStr(Text.REPT("0", Double.valueOf(9 - binary.length()))) + binary;
    }
    String result = JSNumber.toRadixString(decimal, 2);
    return pad(result, places);
  }

  public static Object HEX2DEC(Object number) {
    if (!isValidHexNumber(number)) {
      return Errors.NUM;
    }
    double decimal = JSNumber.parseInt(JS.toStr(number), 16);
    return Double.valueOf(decimal >= 549755813888.0 ? decimal - 1099511627776.0 : decimal);
  }

  public static Object HEX2OCT(Object number, Object places) {
    if (!isValidHexNumber(number)) {
      return Errors.NUM;
    }
    double decimal = JSNumber.parseInt(JS.toStr(number), 16);
    if (decimal > 536870911.0 && decimal < 1098974756864.0) {
      return Errors.NUM;
    }
    if (decimal >= 1098974756864.0) {
      return JSNumber.toRadixString(decimal - 1098437885952.0, 8);
    }
    String result = JSNumber.toRadixString(decimal, 8);
    return pad(result, places);
  }

  // ---------------------------------------------------------------- complex numbers

  public static Object IMABS(Object inumber) {
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return Math.sqrt(StrictMath.pow(JS.toNumber(x), 2) + StrictMath.pow(JS.toNumber(y), 2));
  }

  public static Object IMAGINARY(Object inumberArg) {
    if (JS.isUndefined(inumberArg) || Boolean.TRUE.equals(inumberArg) || Boolean.FALSE.equals(inumberArg)) {
      return Errors.VALUE;
    }
    if (JS.strictEquals(inumberArg, Double.valueOf(0)) || JS.strictEquals(inumberArg, "0")) {
      return Double.valueOf(0);
    }
    if (JS.strictEquals(inumberArg, "i") || JS.strictEquals(inumberArg, "j")) {
      return Double.valueOf(1);
    }
    String inumber = JS.toStr(JS.add(inumberArg, ""));
    inumber = JS.replaceFirst(inumber, "+i", "+1i");
    inumber = JS.replaceFirst(inumber, "-i", "-1i");
    inumber = JS.replaceFirst(inumber, "+j", "+1j");
    inumber = JS.replaceFirst(inumber, "-j", "-1j");
    double plus = JS.indexOf(inumber, "+");
    double minus = JS.indexOf(inumber, "-");
    if (plus == 0) {
      plus = JS.indexOf(inumber, "+", 1);
    }
    if (minus == 0) {
      minus = JS.indexOf(inumber, "-", 1);
    }
    String last = JS.substring(inumber, inumber.length() - 1, inumber.length());
    boolean unit = last.equals("i") || last.equals("j");
    if (plus >= 0 || minus >= 0) {
      if (!unit) {
        return Errors.NUM;
      }
      if (plus >= 0) {
        return JS.isNaNLoose(JS.substring(inumber, 0, plus))
            || JS.isNaNLoose(JS.substring(inumber, plus + 1, inumber.length() - 1))
            ? Errors.NUM
            : Double.valueOf(JS.toNumber(JS.substring(inumber, plus + 1, inumber.length() - 1)));
      } else {
        return JS.isNaNLoose(JS.substring(inumber, 0, minus))
            || JS.isNaNLoose(JS.substring(inumber, minus + 1, inumber.length() - 1))
            ? Errors.NUM
            : Double.valueOf(-JS.toNumber(JS.substring(inumber, minus + 1, inumber.length() - 1)));
      }
    } else {
      if (unit) {
        return JS.isNaNLoose(JS.substring(inumber, 0, inumber.length() - 1))
            ? Errors.NUM
            : (Object) JS.substring(inumber, 0, inumber.length() - 1);
      } else {
        return JS.isNaNLoose(inumber) ? Errors.NUM : (Object) Double.valueOf(0);
      }
    }
  }

  public static Object IMARGUMENT(Object inumber) {
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    Object zero = Double.valueOf(0);
    if (JS.strictEquals(x, zero) && JS.strictEquals(y, zero)) {
      return Errors.DIV0;
    }
    if (JS.strictEquals(x, zero) && JS.gt(y, zero)) {
      return Math.PI / 2;
    }
    if (JS.strictEquals(x, zero) && JS.lt(y, zero)) {
      return -Math.PI / 2;
    }
    if (JS.strictEquals(y, zero) && JS.gt(x, zero)) {
      return Double.valueOf(0);
    }
    if (JS.strictEquals(y, zero) && JS.lt(x, zero)) {
      return -Math.PI;
    }
    double quotient = JS.toNumber(y) / JS.toNumber(x);
    if (JS.gt(x, zero)) {
      return StrictMath.atan(quotient);
    } else if (JS.lt(x, zero) && JS.ge(y, zero)) {
      return StrictMath.atan(quotient) + Math.PI;
    } else {
      return StrictMath.atan(quotient) - Math.PI;
    }
  }

  public static Object IMCONJUGATE(Object inumber) {
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    return !JS.strictEquals(y, Double.valueOf(0))
        ? COMPLEX(x, Double.valueOf(-JS.toNumber(y)), unit)
        : inumber;
  }

  /** The suffix of a complex number, which must be read from its text. */
  private static String imaginaryUnit(Object inumber) {
    String text = JS.stringReceiver(inumber, "inumber.substring", "substring");
    String unit = JS.substring(text, text.length() - 1);
    return unit.equals("i") || unit.equals("j") ? unit : "i";
  }

  public static Object IMCOS(Object inumber) {
    Object xValue = IMREAL(inumber);
    Object yValue = IMAGINARY(inumber);
    if (Common.anyIsError(xValue, yValue)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double x = JS.toNumber(xValue);
    double y = JS.toNumber(yValue);
    return COMPLEX(
        Double.valueOf((StrictMath.cos(x) * (StrictMath.exp(y) + StrictMath.exp(-y))) / 2),
        Double.valueOf((-StrictMath.sin(x) * (StrictMath.exp(y) - StrictMath.exp(-y))) / 2),
        unit);
  }

  public static Object IMCOSH(Object inumber) {
    Object xValue = IMREAL(inumber);
    Object yValue = IMAGINARY(inumber);
    if (Common.anyIsError(xValue, yValue)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double x = JS.toNumber(xValue);
    double y = JS.toNumber(yValue);
    return COMPLEX(
        Double.valueOf((StrictMath.cos(y) * (StrictMath.exp(x) + StrictMath.exp(-x))) / 2),
        Double.valueOf((StrictMath.sin(y) * (StrictMath.exp(x) - StrictMath.exp(-x))) / 2),
        unit);
  }

  public static Object IMCOT(Object inumber) {
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return IMDIV(IMCOS(inumber), IMSIN(inumber));
  }

  public static Object IMDIV(Object inumber1, Object inumber2) {
    Object a = IMREAL(inumber1);
    Object b = IMAGINARY(inumber1);
    Object c = IMREAL(inumber2);
    Object d = IMAGINARY(inumber2);
    if (Common.anyIsError(a, b, c, d)) {
      return Errors.VALUE;
    }
    String unit1 = JS.substring(JS.stringReceiver(inumber1, "inumber1.substring", "substring"),
        JS.toStr(inumber1).length() - 1);
    String unit2 = JS.substring(JS.stringReceiver(inumber2, "inumber2.substring", "substring"),
        JS.toStr(inumber2).length() - 1);
    String unit = "i";
    if (unit1.equals("j")) {
      unit = "j";
    } else if (unit2.equals("j")) {
      unit = "j";
    }
    double x = JS.toNumber(a);
    double y = JS.toNumber(b);
    double u = JS.toNumber(c);
    double v = JS.toNumber(d);
    if (u == 0 && v == 0) {
      return Errors.NUM;
    }
    double den = u * u + v * v;
    return COMPLEX(Double.valueOf((x * u + y * v) / den), Double.valueOf((y * u - x * v) / den), unit);
  }

  public static Object IMEXP(Object inumber) {
    Object xValue = IMREAL(inumber);
    Object yValue = IMAGINARY(inumber);
    if (Common.anyIsError(xValue, yValue)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double x = JS.toNumber(xValue);
    double y = JS.toNumber(yValue);
    double e = StrictMath.exp(x);
    return COMPLEX(Double.valueOf(e * StrictMath.cos(y)), Double.valueOf(e * StrictMath.sin(y)), unit);
  }

  public static Object IMLN(Object inumber) {
    Object xValue = IMREAL(inumber);
    Object yValue = IMAGINARY(inumber);
    if (Common.anyIsError(xValue, yValue)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double x = JS.toNumber(xValue);
    double y = JS.toNumber(yValue);
    return COMPLEX(Double.valueOf(StrictMath.log(Math.sqrt(x * x + y * y))),
        Double.valueOf(StrictMath.atan(y / x)), unit);
  }

  public static Object IMLOG10(Object inumber) {
    Object xValue = IMREAL(inumber);
    Object yValue = IMAGINARY(inumber);
    if (Common.anyIsError(xValue, yValue)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double x = JS.toNumber(xValue);
    double y = JS.toNumber(yValue);
    return COMPLEX(Double.valueOf(StrictMath.log(Math.sqrt(x * x + y * y)) / StrictMath.log(10)),
        Double.valueOf(StrictMath.atan(y / x) / StrictMath.log(10)), unit);
  }

  public static Object IMLOG2(Object inumber) {
    Object xValue = IMREAL(inumber);
    Object yValue = IMAGINARY(inumber);
    if (Common.anyIsError(xValue, yValue)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double x = JS.toNumber(xValue);
    double y = JS.toNumber(yValue);
    return COMPLEX(Double.valueOf(StrictMath.log(Math.sqrt(x * x + y * y)) / StrictMath.log(2)),
        Double.valueOf(StrictMath.atan(y / x) / StrictMath.log(2)), unit);
  }

  public static Object IMPOWER(Object inumber, Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(number, x, y)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double n = JS.d(number);
    double p = StrictMath.pow(JS.toNumber(IMABS(inumber)), n);
    double t = JS.toNumber(IMARGUMENT(inumber));
    return COMPLEX(Double.valueOf(p * StrictMath.cos(n * t)), Double.valueOf(p * StrictMath.sin(n * t)), unit);
  }

  public static Object IMPRODUCT(Object... arguments) {
    if (arguments.length == 0) {
      return Errors.VALUE;
    }
    Object result = arguments[0];
    for (int i = 1; i < arguments.length; i++) {
      Object a = IMREAL(result);
      Object b = IMAGINARY(result);
      Object c = IMREAL(arguments[i]);
      Object d = IMAGINARY(arguments[i]);
      if (Common.anyIsError(a, b, c, d)) {
        return Errors.VALUE;
      }
      double x = JS.toNumber(a);
      double y = JS.toNumber(b);
      double u = JS.toNumber(c);
      double v = JS.toNumber(d);
      result = COMPLEX(Double.valueOf(x * u - y * v), Double.valueOf(x * v + y * u));
    }
    return result;
  }

  public static Object IMREAL(Object inumberArg) {
    if (JS.isUndefined(inumberArg) || Boolean.TRUE.equals(inumberArg) || Boolean.FALSE.equals(inumberArg)) {
      return Errors.VALUE;
    }
    if (JS.strictEquals(inumberArg, Double.valueOf(0)) || JS.strictEquals(inumberArg, "0")) {
      return Double.valueOf(0);
    }
    List<String> specials = List.of("i", "+i", "1i", "+1i", "-i", "-1i", "j", "+j", "1j", "+1j", "-j", "-1j");
    if (inumberArg instanceof String text && specials.contains(text)) {
      return Double.valueOf(0);
    }
    String inumber = JS.toStr(JS.add(inumberArg, ""));
    double plus = JS.indexOf(inumber, "+");
    double minus = JS.indexOf(inumber, "-");
    if (plus == 0) {
      plus = JS.indexOf(inumber, "+", 1);
    }
    if (minus == 0) {
      minus = JS.indexOf(inumber, "-", 1);
    }
    String last = JS.substring(inumber, inumber.length() - 1, inumber.length());
    boolean unit = last.equals("i") || last.equals("j");
    if (plus >= 0 || minus >= 0) {
      if (!unit) {
        return Errors.NUM;
      }
      if (plus >= 0) {
        return JS.isNaNLoose(JS.substring(inumber, 0, plus))
            || JS.isNaNLoose(JS.substring(inumber, plus + 1, inumber.length() - 1))
            ? Errors.NUM
            : Double.valueOf(JS.toNumber(JS.substring(inumber, 0, plus)));
      } else {
        return JS.isNaNLoose(JS.substring(inumber, 0, minus))
            || JS.isNaNLoose(JS.substring(inumber, minus + 1, inumber.length() - 1))
            ? Errors.NUM
            : Double.valueOf(JS.toNumber(JS.substring(inumber, 0, minus)));
      }
    } else {
      if (unit) {
        return JS.isNaNLoose(JS.substring(inumber, 0, inumber.length() - 1))
            ? Errors.NUM
            : (Object) Double.valueOf(0);
      } else {
        return JS.isNaNLoose(inumber) ? Errors.NUM : (Object) inumber;
      }
    }
  }

  public static Object IMSEC(Object inumber) {
    if (Boolean.TRUE.equals(inumber) || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return IMDIV("1", IMCOS(inumber));
  }

  public static Object IMSECH(Object inumber) {
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return IMDIV("1", IMCOSH(inumber));
  }

  public static Object IMSIN(Object inumber) {
    Object xValue = IMREAL(inumber);
    Object yValue = IMAGINARY(inumber);
    if (Common.anyIsError(xValue, yValue)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double x = JS.toNumber(xValue);
    double y = JS.toNumber(yValue);
    return COMPLEX(
        Double.valueOf((StrictMath.sin(x) * (StrictMath.exp(y) + StrictMath.exp(-y))) / 2),
        Double.valueOf((StrictMath.cos(x) * (StrictMath.exp(y) - StrictMath.exp(-y))) / 2),
        unit);
  }

  public static Object IMSINH(Object inumber) {
    Object xValue = IMREAL(inumber);
    Object yValue = IMAGINARY(inumber);
    if (Common.anyIsError(xValue, yValue)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double x = JS.toNumber(xValue);
    double y = JS.toNumber(yValue);
    return COMPLEX(
        Double.valueOf((StrictMath.cos(y) * (StrictMath.exp(x) - StrictMath.exp(-x))) / 2),
        Double.valueOf((StrictMath.sin(y) * (StrictMath.exp(x) + StrictMath.exp(-x))) / 2),
        unit);
  }

  public static Object IMSQRT(Object inumber) {
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = imaginaryUnit(inumber);
    double s = Math.sqrt(JS.toNumber(IMABS(inumber)));
    double t = JS.toNumber(IMARGUMENT(inumber));
    return COMPLEX(Double.valueOf(s * StrictMath.cos(t / 2)), Double.valueOf(s * StrictMath.sin(t / 2)), unit);
  }

  public static Object IMCSC(Object inumber) {
    if (Boolean.TRUE.equals(inumber) || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.NUM;
    }
    return IMDIV("1", IMSIN(inumber));
  }

  public static Object IMCSCH(Object inumber) {
    if (Boolean.TRUE.equals(inumber) || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.NUM;
    }
    return IMDIV("1", IMSINH(inumber));
  }

  public static Object IMSUB(Object inumber1, Object inumber2) {
    Object a = IMREAL(inumber1);
    Object b = IMAGINARY(inumber1);
    Object c = IMREAL(inumber2);
    Object d = IMAGINARY(inumber2);
    if (Common.anyIsError(a, b, c, d)) {
      return Errors.VALUE;
    }
    String unit1 = JS.substring(JS.stringReceiver(inumber1, "inumber1.substring", "substring"),
        JS.toStr(inumber1).length() - 1);
    String unit2 = JS.substring(JS.stringReceiver(inumber2, "inumber2.substring", "substring"),
        JS.toStr(inumber2).length() - 1);
    String unit = "i";
    if (unit1.equals("j")) {
      unit = "j";
    } else if (unit2.equals("j")) {
      unit = "j";
    }
    return COMPLEX(Double.valueOf(JS.toNumber(a) - JS.toNumber(c)),
        Double.valueOf(JS.toNumber(b) - JS.toNumber(d)), unit);
  }

  public static Object IMSUM(Object... arguments) {
    if (arguments.length == 0) {
      return Errors.VALUE;
    }
    double numberSum = 0;
    double imaginarySum = 0;
    for (Object arg : Common.flattenArgs(arguments)) {
      double realPart = JS.toNumber(IMREAL(arg));
      double imaginaryPart = JS.toNumber(IMAGINARY(arg));
      numberSum += realPart;
      imaginarySum += imaginaryPart;
    }
    return COMPLEX(Double.valueOf(numberSum), Double.valueOf(imaginarySum), "i");
  }

  public static Object IMTAN(Object inumber) {
    if (Boolean.TRUE.equals(inumber) || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    Object x = IMREAL(inumber);
    Object y = IMAGINARY(inumber);
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return IMDIV(IMSIN(inumber), IMCOS(inumber));
  }

  // ---------------------------------------------------------------- OCT2*

  public static Object OCT2BIN(Object number, Object places) {
    if (!isValidOctalNumber(number)) {
      return Errors.NUM;
    }
    String text = JS.toStr(number);
    boolean negative = text.length() == 10 && text.startsWith("7");
    double decimal = negative
        ? JSNumber.parseInt(text, 8) - 1073741824.0
        : JSNumber.parseInt(text, 8);
    if (decimal < -512 || decimal > 511) {
      return Errors.NUM;
    }
    if (negative) {
      String binary = JSNumber.toRadixString(512 + decimal, 2);
      return "1" + JS.toStr(Text.REPT("0", Double.valueOf(9 - binary.length()))) + binary;
    }
    String result = JSNumber.toRadixString(decimal, 2);
    return pad(result, places);
  }

  public static Object OCT2DEC(Object number) {
    if (!isValidOctalNumber(number)) {
      return Errors.NUM;
    }
    double decimal = JSNumber.parseInt(JS.toStr(number), 8);
    return Double.valueOf(decimal >= 536870912.0 ? decimal - 1073741824.0 : decimal);
  }

  public static Object OCT2HEX(Object number, Object places) {
    if (!isValidOctalNumber(number)) {
      return Errors.NUM;
    }
    double decimal = JSNumber.parseInt(JS.toStr(number), 8);
    if (decimal >= 536870912.0) {
      return "ff" + JSNumber.toRadixString(decimal + 3221225472.0, 16);
    }
    String result = JSNumber.toRadixString(decimal, 16);
    return pad(result, places);
  }
}
