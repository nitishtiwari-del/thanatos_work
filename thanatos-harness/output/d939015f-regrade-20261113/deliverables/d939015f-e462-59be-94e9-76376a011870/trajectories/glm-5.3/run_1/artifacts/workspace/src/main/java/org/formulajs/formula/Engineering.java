/*
  The engineering functions of engineering.js.

  Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs), MIT licensed.

  The Bessel functions call bessel.js 1.0.2, (C) 2013-present SheetJS, Apache licensed.
*/

package org.formulajs.formula;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.JsError;
import org.formulajs.js.Num;
import org.formulajs.js.Str;
import org.formulajs.js.Undefined;
import org.formulajs.js.V8Math;

/** The engineering functions of engineering.js. */
public final class Engineering {
  private Engineering() {}

  private static boolean isValidBinaryNumber(Object number) {
    return Js.toString(number).matches("[01]{1,10}");
  }

  /** BESSELI. */
  public static Object BESSELI(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object n = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(x, n)) {
      return Errors.VALUE;
    }
    return Bessel.besseli(asDouble(x), asDouble(n));
  }

  /** BESSELJ. */
  public static Object BESSELJ(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object n = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(x, n)) {
      return Errors.VALUE;
    }
    return Bessel.besselj(asDouble(x), asDouble(n));
  }

  /** BESSELK. */
  public static Object BESSELK(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object n = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(x, n)) {
      return Errors.VALUE;
    }
    return Bessel.besselk(asDouble(x), asDouble(n));
  }

  /** BESSELY. */
  public static Object BESSELY(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object n = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(x, n)) {
      return Errors.VALUE;
    }
    return Bessel.bessely(asDouble(x), asDouble(n));
  }

  /** BIN2DEC. */
  public static Object BIN2DEC(Object[] args) {
    Object number = arg(args, 0);
    if (!isValidBinaryNumber(number)) {
      return Errors.NUM;
    }
    double result = Num.parseInt(Js.toString(number), 2);
    String stringified = Js.toString(number);
    if (stringified.length() == 10 && "1".equals(stringified.substring(0, 1))) {
      return Js.minus(Num.parseInt(stringified.substring(1), 2), 512);
    }
    return result;
  }

  /** BIN2HEX. */
  public static Object BIN2HEX(Object[] args) {
    Object number = arg(args, 0);
    if (!isValidBinaryNumber(number)) {
      return Errors.NUM;
    }
    String stringified = Js.toString(number);
    if (stringified.length() == 10 && "1".equals(stringified.substring(0, 1))) {
      return toRadixString(Js.plus(1099511627264.0, Num.parseInt(stringified.substring(1), 2)), 16);
    }
    String result = toRadixString(Num.parseInt(Js.toString(number), 2), 16);
    return placesResult(args, 1, result);
  }

  /** BIN2OCT. */
  public static Object BIN2OCT(Object[] args) {
    Object number = arg(args, 0);
    if (!isValidBinaryNumber(number)) {
      return Errors.NUM;
    }
    String stringified = Js.toString(number);
    if (stringified.length() == 10 && "1".equals(stringified.substring(0, 1))) {
      return toRadixString(Js.plus(1073741312.0, Num.parseInt(stringified.substring(1), 2)), 8);
    }
    String result = toRadixString(Num.parseInt(Js.toString(number), 2), 8);
    return placesResult(args, 1, result);
  }

  /**
   * The places argument of the *2* conversions, which pads the result with zeros or fails, and
   * which is at the index of the arguments.
   */
  private static Object placesResult(Object[] args, int index, String result) {
    Object placesValue = args.length > index ? args[index] : Undefined.VALUE;
    if (placesValue instanceof Undefined) {
      return result;
    }
    double places = Js.toNumber(placesValue);
    if (Double.isNaN(places)) {
      return Errors.VALUE;
    }
    if (Js.lessThan(places, 0)) {
      return Errors.NUM;
    }
    places = Math.floor(places);
    if (Js.greaterThanOrEqual(places, result.length())) {
      Object repeated = Text.REPT(new Object[] {"0", Js.minus(places, result.length())});
      return Js.toString(repeated) + result;
    }
    return Errors.NUM;
  }

  /** BITAND. */
  public static Object BITAND(Object[] args) {
    Object number1 = Common.parseNumber(arg(args, 0));
    Object number2 = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(number1, number2)) {
      return Errors.VALUE;
    }
    double n1 = asDouble(number1);
    double n2 = asDouble(number2);
    if (Js.lessThan(n1, 0) || Js.lessThan(n2, 0)) {
      return Errors.NUM;
    }
    if (Math.floor(n1) != n1 || Math.floor(n2) != n2) {
      return Errors.NUM;
    }
    if (Js.greaterThan(n1, 281474976710655.0) || Js.greaterThan(n2, 281474976710655.0)) {
      return Errors.NUM;
    }
    return (double) (Js.toInt32(n1) & Js.toInt32(n2));
  }

  /** BITLSHIFT. */
  public static Object BITLSHIFT(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object shiftAmount = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(number, shiftAmount)) {
      return Errors.VALUE;
    }
    double n = asDouble(number);
    double shift = asDouble(shiftAmount);
    if (Js.lessThan(n, 0)) {
      return Errors.NUM;
    }
    if (Math.floor(n) != n) {
      return Errors.NUM;
    }
    if (Js.greaterThan(n, 281474976710655.0)) {
      return Errors.NUM;
    }
    if (Js.greaterThan(Js.abs(shift), 53)) {
      return Errors.NUM;
    }
    return Js.greaterThanOrEqual(shift, 0)
        ? (double) (Js.toInt32(n) << Js.toInt32(shift))
        : (double) (Js.toInt32(n) >> -Js.toInt32(shift));
  }

  /** BITOR. */
  public static Object BITOR(Object[] args) {
    Object number1 = Common.parseNumber(arg(args, 0));
    Object number2 = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(number1, number2)) {
      return Errors.VALUE;
    }
    double n1 = asDouble(number1);
    double n2 = asDouble(number2);
    if (Js.lessThan(n1, 0) || Js.lessThan(n2, 0)) {
      return Errors.NUM;
    }
    if (Math.floor(n1) != n1 || Math.floor(n2) != n2) {
      return Errors.NUM;
    }
    if (Js.greaterThan(n1, 281474976710655.0) || Js.greaterThan(n2, 281474976710655.0)) {
      return Errors.NUM;
    }
    return (double) (Js.toInt32(n1) | Js.toInt32(n2));
  }

  /** BITRSHIFT. */
  public static Object BITRSHIFT(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object shiftAmount = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(number, shiftAmount)) {
      return Errors.VALUE;
    }
    double n = asDouble(number);
    double shift = asDouble(shiftAmount);
    if (Js.lessThan(n, 0)) {
      return Errors.NUM;
    }
    if (Math.floor(n) != n) {
      return Errors.NUM;
    }
    if (Js.greaterThan(n, 281474976710655.0)) {
      return Errors.NUM;
    }
    if (Js.greaterThan(Js.abs(shift), 53)) {
      return Errors.NUM;
    }
    return Js.greaterThanOrEqual(shift, 0)
        ? (double) (Js.toInt32(n) >> Js.toInt32(shift))
        : (double) (Js.toInt32(n) << -Js.toInt32(shift));
  }

  /** BITXOR. */
  public static Object BITXOR(Object[] args) {
    Object number1 = Common.parseNumber(arg(args, 0));
    Object number2 = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(number1, number2)) {
      return Errors.VALUE;
    }
    double n1 = asDouble(number1);
    double n2 = asDouble(number2);
    if (Js.lessThan(n1, 0) || Js.lessThan(n2, 0)) {
      return Errors.NUM;
    }
    if (Math.floor(n1) != n1 || Math.floor(n2) != n2) {
      return Errors.NUM;
    }
    if (Js.greaterThan(n1, 281474976710655.0) || Js.greaterThan(n2, 281474976710655.0)) {
      return Errors.NUM;
    }
    return (double) (Js.toInt32(n1) ^ Js.toInt32(n2));
  }

  /** COMPLEX. */
  public static Object COMPLEX(Object[] args) {
    Object realNum = Common.parseNumber(arg(args, 0));
    Object iNum = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(realNum, iNum)) {
      return realNum;
    }
    Object suffixValue = args.length > 2 ? args[2] : Undefined.VALUE;
    String suffix = suffixValue instanceof Undefined ? "i" : Js.toString(suffixValue);
    if (!"i".equals(suffix) && !"j".equals(suffix)) {
      return Errors.VALUE;
    }
    double real = asDouble(realNum);
    double imaginary = asDouble(iNum);
    if (real == 0 && imaginary == 0) {
      return 0.0;
    }
    if (real == 0) {
      return imaginary == 1 ? suffix : Num.toJsString(imaginary) + suffix;
    }
    if (imaginary == 0) {
      return Num.toJsString(real);
    }
    String sign = Js.greaterThan(imaginary, 0) ? "+" : "";
    return Num.toJsString(real) + sign
        + (imaginary == 1 ? suffix : Num.toJsString(imaginary) + suffix);
  }

  /** The units of CONVERT, as the table the library uses them. */
  private static final Object[][] UNITS = {
      {"a.u. of action", "?", null, "action", false, false, 1.05457168181818e-34},
      {"a.u. of charge", "e", null, "electric_charge", false, false, 1.60217653141414e-19},
      {"a.u. of energy", "Eh", null, "energy", false, false, 4.35974417757576e-18},
      {"a.u. of length", "a?", null, "length", false, false, 5.29177210818182e-11},
      {"a.u. of mass", "m?", null, "mass", false, false, 9.10938261616162e-31},
      {"a.u. of time", "?/Eh", null, "time", false, false, 2.41888432650516e-17},
      {"admiralty knot", "admkn", null, "speed", false, true, 0.514773333},
      {"ampere", "A", null, "electric_current", true, false, 1.0},
      {"ampere per meter", "A/m", null, "magnetic_field_intensity", true, false, 1.0},
      {"\u00e5ngstr\u00f6m", "\u00c5", new String[] {"ang"}, "length", false, true, 1e-10},
      {"are", "ar", null, "area", false, true, 100.0},
      {"astronomical unit", "ua", null, "length", false, false, 1.49597870691667e-11},
      {"bar", "bar", null, "pressure", false, false, 100000.0},
      {"barn", "b", null, "area", false, false, 1e-28},
      {"becquerel", "Bq", null, "radioactivity", true, false, 1.0},
      {"bit", "bit", new String[] {"b"}, "information", false, true, 1.0},
      {"btu", "BTU", new String[] {"btu"}, "energy", false, true, 1055.05585262},
      {"byte", "byte", null, "information", false, true, 8.0},
      {"candela", "cd", null, "luminous_intensity", true, false, 1.0},
      {"candela per square metre", "cd/m?", null, "luminance", true, false, 1.0},
      {"coulomb", "C", null, "electric_charge", true, false, 1.0},
      {"cubic \u00e5ngstr\u00f6m", "ang3", new String[] {"ang^3"}, "volume", false, true, 1e-30},
      {"cubic foot", "ft3", new String[] {"ft^3"}, "volume", false, true, 0.028316846592},
      {"cubic inch", "in3", new String[] {"in^3"}, "volume", false, true, 0.000016387064},
      {"cubic light-year", "ly3", new String[] {"ly^3"}, "volume", false, true,
          8.46786664623715e-47},
      {"cubic metre", "m3", new String[] {"m^3"}, "volume", true, true, 1.0},
      {"cubic mile", "mi3", new String[] {"mi^3"}, "volume", false, true, 4168181825.44058},
      {"cubic nautical mile", "Nmi3", new String[] {"Nmi^3"}, "volume", false, true, 6352182208.0},
      {"cubic Pica", "Pica3",
          new String[] {"Picapt3", "Pica^3", "Picapt^3"}, "volume", false, true, 7.58660370370369e-8},
      {"cubic yard", "yd3", new String[] {"yd^3"}, "volume", false, true, 0.764554857984},
      {"cup", "cup", null, "volume", false, true, 0.0002365882365},
      {"dalton", "Da", new String[] {"u"}, "mass", false, false, 1.66053886282828e-27},
      {"day", "d", new String[] {"day"}, "time", false, true, 86400.0},
      {"degree", "\u00b0", null, "angle", false, false, 0.0174532925199433},
      {"degrees Rankine", "Rank", null, "temperature", false, true, 0.555555555555556},
      {"dyne", "dyn", new String[] {"dy"}, "force", false, true, 0.00001},
      {"electronvolt", "eV", new String[] {"ev"}, "energy", false, true, 1.60217656514141},
      {"ell", "ell", null, "length", false, true, 1.143},
      {"erg", "erg", new String[] {"e"}, "energy", false, true, 1e-7},
      {"farad", "F", null, "electric_capacitance", true, false, 1.0},
      {"fluid ounce", "oz", null, "volume", false, true, 0.0000295735295625},
      {"foot", "ft", null, "length", false, true, 0.3048},
      {"foot-pound", "flb", null, "energy", false, true, 1.3558179483314},
      {"gal", "Gal", null, "acceleration", false, false, 0.01},
      {"gallon", "gal", null, "volume", false, true, 0.003785411784},
      {"gauss", "G", new String[] {"ga"}, "magnetic_flux_density", false, true, 1.0},
      {"grain", "grain", null, "mass", false, true, 0.0000647989},
      {"gram", "g", null, "mass", false, true, 0.001},
      {"gray", "Gy", null, "absorbed_dose", true, false, 1.0},
      {"gross registered ton", "GRT", new String[] {"regton"}, "volume", false, true, 2.8316846592},
      {"hectare", "ha", null, "area", false, true, 10000.0},
      {"henry", "H", null, "inductance", true, false, 1.0},
      {"hertz", "Hz", null, "frequency", true, false, 1.0},
      {"horsepower", "HP", new String[] {"h"}, "power", false, true, 745.69987158227},
      {"horsepower-hour", "HPh", new String[] {"hh", "hph"}, "energy", false, true, 2684519.538},
      {"hour", "h", new String[] {"hr"}, "time", false, true, 3600.0},
      {"imperial gallon (U.K.)", "uk_gal", null, "volume", false, true, 0.00454609},
      {"imperial hundredweight", "lcwt", new String[] {"uk_cwt", "hweight"}, "mass", false, true,
          50.802345},
      {"imperial quart (U.K)", "uk_qt", null, "volume", false, true, 0.0011365225},
      {"imperial ton", "brton", new String[] {"uk_ton", "LTON"}, "mass", false, true,
          1016.046909},
      {"inch", "in", null, "length", false, true, 0.0254},
      {"international acre", "uk_acre", null, "area", false, true, 4046.8564224},
      {"IT calorie", "cal", null, "energy", false, true, 4.1868},
      {"joule", "J", null, "energy", true, true, 1.0},
      {"katal", "kat", null, "catalytic_activity", true, false, 1.0},
      {"kelvin", "K", new String[] {"kel"}, "temperature", true, true, 1.0},
      {"kilogram", "kg", null, "mass", true, true, 1.0},
      {"knot", "kn", null, "speed", false, true, 0.514444444444444},
      {"light-year", "ly", null, "length", false, true, 9460730472580800.0},
      {"litre", "L", new String[] {"l", "lt"}, "volume", false, true, 0.001},
      {"lumen", "lm", null, "luminous_flux", true, false, 1.0},
      {"lux", "lx", null, "illuminance", true, false, 1.0},
      {"maxwell", "Mx", null, "magnetic_flux", false, false, 1e-18},
      {"measurement ton", "MTON", null, "volume", false, true, 1.13267386368},
      {"meter per hour", "m/h", new String[] {"m/hr"}, "speed", false, true, 0.00027777777777778},
      {"meter per second", "m/s", new String[] {"m/sec"}, "speed", true, true, 1.0},
      {"meter per second squared", "m?s??", null, "acceleration", true, false, 1.0},
      {"parsec", "pc", new String[] {"parsec"}, "length", false, true, 30856775814671900.0},
      {"meter squared per second", "m?/s", null, "kinematic_viscosity", true, false, 1.0},
      {"metre", "m", null, "length", true, true, 1.0},
      {"miles per hour", "mph", null, "speed", false, true, 0.44704},
      {"millimetre of mercury", "mmHg", null, "pressure", false, false, 133.322},
      {"minute", "?", null, "angle", false, false, 0.000290888208665722},
      {"minute", "min", new String[] {"mn"}, "time", false, true, 60.0},
      {"modern teaspoon", "tspm", null, "volume", false, true, 0.000005},
      {"mole", "mol", null, "amount_of_substance", true, false, 1.0},
      {"morgen", "Morgen", null, "area", false, true, 2500.0},
      {"n.u. of action", "?", null, "action", false, false, 1.05457168181818e-34},
      {"n.u. of mass", "m?", null, "mass", false, false, 9.10938261616162e-31},
      {"n.u. of speed", "c?", null, "speed", false, false, 299792458.0},
      {"n.u. of time", "?/(me?c??)", null, "time", false, false, 1.28808866778687e-21},
      {"nautical mile", "M", new String[] {"Nmi"}, "length", false, true, 1852.0},
      {"newton", "N", null, "force", true, true, 1.0},
      {"\u0153rsted", "Oe ", null, "magnetic_field_intensity", false, false, 79.5774715459477},
      {"ohm", "\u03a9", null, "electric_resistance", true, false, 1.0},
      {"ounce mass", "ozm", null, "mass", false, true, 0.028349523125},
      {"pascal", "Pa", null, "pressure", true, false, 1.0},
      {"pascal second", "Pa?s", null, "dynamic_viscosity", true, false, 1.0},
      {"pferdest\u00e4rke", "PS", null, "power", false, true, 735.49875},
      {"phot", "ph", null, "illuminance", false, false, 0.0001},
      {"pica (1/6 inch)", "pica", null, "length", false, true, 0.00035277777777778},
      {"pica (1/72 inch)", "Pica", new String[] {"Picapt"}, "length", false, true,
          0.00423333333333333},
      {"poise", "P", null, "dynamic_viscosity", false, false, 0.1},
      {"pond", "pond", null, "force", false, true, 0.00980665},
      {"pound force", "lbf", null, "force", false, true, 4.4482216152605},
      {"pound mass", "lbm", null, "mass", false, true, 0.45359237},
      {"quart", "qt", null, "volume", false, true, 0.000946352946},
      {"radian", "rad", null, "angle", true, false, 1.0},
      {"second", "?", null, "angle", false, false, 0.00000484813681109536},
      {"second", "s", new String[] {"sec"}, "time", true, true, 1.0},
      {"short hundredweight", "cwt", new String[] {"shweight"}, "mass", false, true, 45.359237},
      {"siemens", "S", null, "electrical_conductance", true, false, 1.0},
      {"sievert", "Sv", null, "equivalent_dose", true, false, 1.0},
      {"slug", "sg", null, "mass", false, true, 14.59390294},
      {"square \u00e5ngstr\u00f6m", "ang2", new String[] {"ang^2"}, "area", false, true, 1e-20},
      {"square foot", "ft2", new String[] {"ft^2"}, "area", false, true, 0.09290304},
      {"square inch", "in2", new String[] {"in^2"}, "area", false, true, 0.00064516},
      {"square light-year", "ly2", new String[] {"ly^2"}, "area", false, true, 8.95054210748189e31},
      {"square meter", "m?", null, "area", true, true, 1.0},
      {"square mile", "mi2", new String[] {"mi^2"}, "area", false, true, 2589988.110336},
      {"square nautical mile", "Nmi2", new String[] {"Nmi^2"}, "area", false, true, 3429904.0},
      {"square Pica", "Pica2", new String[] {"Picapt2", "Pica^2", "Picapt^2"}, "area", false,
          true, 0.00001792111111111},
      {"square yard", "yd2", new String[] {"yd^2"}, "area", false, true, 0.83612736},
      {"statute mile", "mi", null, "length", false, true, 1609.344},
      {"steradian", "sr", null, "solid_angle", true, false, 1.0},
      {"stilb", "sb", null, "luminance", false, false, 0.0001},
      {"stokes", "St", null, "kinematic_viscosity", false, false, 0.0001},
      {"stone", "stone", null, "mass", false, true, 6.35029318},
      {"tablespoon", "tbs", null, "volume", false, true, 0.0000147868},
      {"teaspoon", "tsp", null, "volume", false, true, 0.00000492892},
      {"tesla", "T", null, "magnetic_flux_density", true, true, 1.0},
      {"thermodynamic calorie", "c", null, "energy", false, true, 4.184},
      {"ton", "ton", null, "mass", false, true, 907.18474},
      {"tonne", "t", null, "mass", false, false, 1000.0},
      {"U.K. pint", "uk_pt", null, "volume", false, true, 0.00056826125},
      {"U.S. bushel", "bushel", null, "volume", false, true, 0.03523907},
      {"U.S. oil barrel", "barrel", null, "volume", false, true, 0.158987295},
      {"U.S. pint", "pt", new String[] {"us_pt"}, "volume", false, true, 0.000473176473},
      {"U.S. survey mile", "survey_mi", null, "length", false, true, 1609.347219},
      {"U.S. survey/statute acre", "us_acre", null, "area", false, true, 4046.87261},
      {"volt", "V", null, "voltage", true, false, 1.0},
      {"watt", "W", null, "power", true, true, 1.0},
      {"watt-hour", "Wh", new String[] {"wh"}, "energy", false, true, 3600.0},
      {"weber", "Wb", null, "magnetic_flux", true, false, 1.0},
      {"yard", "yd", null, "length", false, true, 0.9144},
      {"year", "yr", null, "time", false, true, 31557600.0}};

  private static final String[][] BINARY_PREFIXES = {
      {"Yi", "yobi", "80", "1208925819614629174706176", "Yi", "yotta"},
      {"Zi", "zebi", "70", "1180591620717411303424", "Zi", "zetta"},
      {"Ei", "exbi", "60", "1152921504606846976", "Ei", "exa"},
      {"Pi", "pebi", "50", "1125899906842624", "Pi", "peta"},
      {"Ti", "tebi", "40", "1099511627776", "Ti", "tera"},
      {"Gi", "gibi", "30", "1073741824", "Gi", "giga"},
      {"Mi", "mebi", "20", "1048576", "Mi", "mega"},
      {"ki", "kibi", "10", "1024", "ki", "kilo"}};

  private static final String[][] UNIT_PREFIXES = {
      {"Y", "yotta", "1e24", "Y"},
      {"Z", "zetta", "1e21", "Z"},
      {"E", "exa", "1e18", "E"},
      {"P", "peta", "1e15", "P"},
      {"T", "tera", "1e12", "T"},
      {"G", "giga", "1e9", "G"},
      {"M", "mega", "1e6", "M"},
      {"k", "kilo", "1e3", "k"},
      {"h", "hecto", "1e2", "h"},
      {"e", "dekao", "1e1", "e"},
      {"d", "deci", "1e-1", "d"},
      {"c", "centi", "1e-2", "c"},
      {"m", "milli", "1e-3", "m"},
      {"u", "micro", "1e-6", "u"},
      {"n", "nano", "1e-9", "n"},
      {"p", "pico", "1e-12", "p"},
      {"f", "femto", "1e-15", "f"},
      {"a", "atto", "1e-18", "a"},
      {"z", "zepto", "1e-21", "z"},
      {"y", "yocto", "1e-24", "y"}};

  /** CONVERT. */
  public static Object CONVERT(Object[] args) {
    Object numberValue = Common.parseNumber(arg(args, 0));
    if (numberValue instanceof JsError) {
      return numberValue;
    }
    double number = asDouble(numberValue);
    // The units are looked up first, and the prefixes only read a unit that is not one of them
    Object fromUnitValue = arg(args, 1);
    Object toUnitValue = arg(args, 2);
    Object[] from = null;
    Object[] to = null;
    Object baseFromUnit = fromUnitValue;
    Object baseToUnit = toUnitValue;
    double fromMultiplier = 1;
    double toMultiplier = 1;
    for (Object[] unit : UNITS) {
      if (Js.strictEquals(unit[1], baseFromUnit) || altIndexOf(unit, baseFromUnit) >= 0) {
        from = unit;
      }
      if (Js.strictEquals(unit[1], baseToUnit) || altIndexOf(unit, baseToUnit) >= 0) {
        to = unit;
      }
    }
    if (from == null) {
      String fromUnit = Js.requireString(fromUnitValue, "from_unit", "substring");
      String[] fromBinaryPrefix = binaryPrefix(Str.substring(fromUnit, 0, 2));
      String[] fromUnitPrefix = unitPrefix(Str.substring(fromUnit, 0, 1));
      if (Str.substring(fromUnit, 0, 2).equals("da")) {
        fromUnitPrefix = new String[] {"da", "dekao", "1e1", "da"};
      }
      if (fromBinaryPrefix != null) {
        fromMultiplier = Double.parseDouble(fromBinaryPrefix[3]);
        baseFromUnit = Str.substring(fromUnit, 2, Js.NONE);
      } else if (fromUnitPrefix != null) {
        fromMultiplier = Double.parseDouble(fromUnitPrefix[2]);
        baseFromUnit = Str.substring(fromUnit, fromUnitPrefix[3].length(), Js.NONE);
      }
      for (Object[] unit : UNITS) {
        if (Js.strictEquals(unit[1], baseFromUnit) || altIndexOf(unit, baseFromUnit) >= 0) {
          from = unit;
        }
      }
    }
    if (to == null) {
      String toUnit = Js.requireString(toUnitValue, "to_unit", "substring");
      String[] toBinaryPrefix = binaryPrefix(Str.substring(toUnit, 0, 2));
      String[] toUnitPrefix = unitPrefix(Str.substring(toUnit, 0, 1));
      if (Str.substring(toUnit, 0, 2).equals("da")) {
        toUnitPrefix = new String[] {"da", "dekao", "1e1", "da"};
      }
      if (toBinaryPrefix != null) {
        toMultiplier = Double.parseDouble(toBinaryPrefix[3]);
        baseToUnit = Str.substring(toUnit, 2, Js.NONE);
      } else if (toUnitPrefix != null) {
        toMultiplier = Double.parseDouble(toUnitPrefix[2]);
        baseToUnit = Str.substring(toUnit, toUnitPrefix[3].length(), Js.NONE);
      }
      for (Object[] unit : UNITS) {
        if (Js.strictEquals(unit[1], baseToUnit) || altIndexOf(unit, baseToUnit) >= 0) {
          to = unit;
        }
      }
    }
    if (from == null || to == null) {
      return Errors.NA;
    }
    if (!from[3].equals(to[3])) {
      return Errors.NA;
    }
    return Js.divide(
        Js.times(Js.times(number, (Double) from[6]), fromMultiplier),
        Js.times((Double) to[6], toMultiplier));
  }

  private static int altIndexOf(Object[] unit, Object name) {
    String[] alt = (String[]) unit[2];
    if (alt == null) {
      return -1;
    }
    for (int i = 0; i < alt.length; i++) {
      if (Js.strictEquals(alt[i], name)) {
        return i;
      }
    }
    return -1;
  }

  private static String[] binaryPrefix(String name) {
    for (String[] prefix : BINARY_PREFIXES) {
      if (prefix[0].equals(name)) {
        return prefix;
      }
    }
    return null;
  }

  private static String[] unitPrefix(String name) {
    for (String[] prefix : UNIT_PREFIXES) {
      if (prefix[0].equals(name)) {
        return prefix;
      }
    }
    return null;
  }

  /** DEC2BIN. */
  public static Object DEC2BIN(Object[] args) {
    Object numberValue = Common.parseNumber(arg(args, 0));
    if (numberValue instanceof JsError) {
      return numberValue;
    }
    double number = asDouble(numberValue);
    if (!Js.toJsString(number).matches("^-?[0-9]{1,3}$") || Js.lessThan(number, -512)
        || Js.greaterThan(number, 511)) {
      return Errors.NUM;
    }
    if (Js.lessThan(number, 0)) {
      double value = Js.plus(512, number);
      return "1"
          + Js.toString(Text.REPT(new Object[] {"0", Js.minus(9, toRadixString(value, 2).length())}))
          + toRadixString(value, 2);
    }
    String result = toRadixString(Num.parseInt(Js.toJsString(number), 10), 2);
    return placesResult(args, 1, result);
  }

  /** DEC2HEX. */
  public static Object DEC2HEX(Object[] args) {
    Object numberValue = Common.parseNumber(arg(args, 0));
    if (numberValue instanceof JsError) {
      return numberValue;
    }
    double number = asDouble(numberValue);
    if (!Js.toJsString(number).matches("^-?[0-9]{1,12}$") || Js.lessThan(number, -549755813888.0)
        || Js.greaterThan(number, 549755813887.0)) {
      return Errors.NUM;
    }
    if (Js.lessThan(number, 0)) {
      return toRadixString(Js.plus(1099511627776.0, number), 16);
    }
    String result = toRadixString(Num.parseInt(Js.toJsString(number), 10), 16);
    return placesResult(args, 1, result);
  }

  /** DEC2OCT. */
  public static Object DEC2OCT(Object[] args) {
    Object numberValue = Common.parseNumber(arg(args, 0));
    if (numberValue instanceof JsError) {
      return numberValue;
    }
    double number = asDouble(numberValue);
    if (!Js.toJsString(number).matches("^-?[0-9]{1,9}$") || Js.lessThan(number, -536870912.0)
        || Js.greaterThan(number, 536870911.0)) {
      return Errors.NUM;
    }
    if (Js.lessThan(number, 0)) {
      return toRadixString(Js.plus(1073741824.0, number), 8);
    }
    String result = toRadixString(Num.parseInt(Js.toJsString(number), 10), 8);
    return placesResult(args, 1, result);
  }

  /** Number.prototype.toString(radix) of an integer, as the conversions use it. */
  private static String toRadixString(double value, int radix) {
    if (value == 0) {
      return "0";
    }
    boolean negative = value < 0;
    long integer = (long) Math.abs(value);
    StringBuilder out = new StringBuilder();
    while (integer > 0) {
      long digit = integer % radix;
      out.append((char) (digit < 10 ? '0' + digit : 'a' + digit - 10));
      integer /= radix;
    }
    String digits = out.reverse().toString();
    return negative ? "-" + digits : digits;
  }

  /** DELTA. */
  public static Object DELTA(Object[] args) {
    Object number2Value = args.length > 1 ? args[1] : Undefined.VALUE;
    Object number1 = Common.parseNumber(arg(args, 0));
    Object number2 =
        number2Value instanceof Undefined ? 0.0 : Common.parseNumber(number2Value);
    if (Common.anyIsError(number1, number2)) {
      return Errors.VALUE;
    }
    return Js.strictEquals(number1, number2) ? 1.0 : 0.0;
  }

  /** ERF. */
  public static Object ERF(Object[] args) {
    Object upperLimitValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object lowerLimit = Common.parseNumber(arg(args, 0));
    Object upperLimit =
        upperLimitValue instanceof Undefined ? 0.0 : Common.parseNumber(upperLimitValue);
    if (Common.anyIsError(lowerLimit, upperLimit)) {
      return Errors.VALUE;
    }
    return JStat.erf(lowerLimit);
  }

  /** ERFC. */
  public static Object ERFC(Object[] args) {
    Object x = arg(args, 0);
    if (Double.isNaN(Js.toNumber(x))) {
      return Errors.VALUE;
    }
    return JStat.erfc(x);
  }

  /** GESTEP. */
  public static Object GESTEP(Object[] args) {
    Object stepValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object step = Js.toBoolean(stepValue) ? stepValue : 0.0;
    Object number = Common.parseNumber(arg(args, 0));
    if (Common.anyIsError(step, number)) {
      return number;
    }
    return Js.greaterThanOrEqual(number, step) ? 1.0 : 0.0;
  }

  /** HEX2BIN. */
  public static Object HEX2BIN(Object[] args) {
    Object number = arg(args, 0);
    String value = Js.toString(number);
    if (!value.matches("^[0-9A-Fa-f]{1,10}$")) {
      return Errors.NUM;
    }
    boolean negative =
        value.length() == 10 && Str.toLowerCase(value.substring(0, 1)).equals("f");
    double decimal =
        negative ? Js.minus(Num.parseInt(value, 16), 1099511627776.0)
            : Num.parseInt(value, 16);
    if (Js.lessThan(decimal, -512) || Js.greaterThan(decimal, 511)) {
      return Errors.NUM;
    }
    if (negative) {
      double shifted = Js.plus(512, decimal);
      return "1"
          + Js.toString(
              Text.REPT(new Object[] {"0", Js.minus(9, toRadixString(shifted, 2).length())}))
          + toRadixString(shifted, 2);
    }
    String result = toRadixString(decimal, 2);
    return placesResult(args, 1, result);
  }

  /** HEX2DEC. */
  public static Object HEX2DEC(Object[] args) {
    Object number = arg(args, 0);
    String value = Js.toString(number);
    if (!value.matches("^[0-9A-Fa-f]{1,10}$")) {
      return Errors.NUM;
    }
    double decimal = Num.parseInt(value, 16);
    return Js.greaterThanOrEqual(decimal, 549755813888.0)
        ? Js.minus(decimal, 1099511627776.0)
        : decimal;
  }

  /** HEX2OCT. */
  public static Object HEX2OCT(Object[] args) {
    Object number = arg(args, 0);
    String value = Js.toString(number);
    if (!value.matches("^[0-9A-Fa-f]{1,10}$")) {
      return Errors.NUM;
    }
    double decimal = Num.parseInt(value, 16);
    if (Js.greaterThan(decimal, 536870911.0) && Js.lessThan(decimal, 1098974756864.0)) {
      return Errors.NUM;
    }
    if (Js.greaterThanOrEqual(decimal, 1098974756864.0)) {
      return toRadixString(Js.minus(decimal, 1098437885952.0), 8);
    }
    String result = toRadixString(decimal, 8);
    return placesResult(args, 1, result);
  }

  /** IMABS. */
  public static Object IMABS(Object[] args) {
    Object x = IMREAL(new Object[] {arg(args, 0)});
    Object y = IMAGINARY(new Object[] {arg(args, 0)});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return Math.sqrt(Js.plus(V8Math.pow(asDouble(x), 2), V8Math.pow(asDouble(y), 2)));
  }

  /** IMAGINARY. */
  public static Object IMAGINARY(Object[] args) {
    Object inumber = arg(args, 0);
    if (inumber instanceof Undefined || Boolean.TRUE.equals(inumber)
        || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    if (Js.strictEquals(inumber, 0.0) || "0".equals(inumber)) {
      return 0.0;
    }
    if ("i".equals(inumber) || "j".equals(inumber)) {
      return 1.0;
    }
    String value = Js.toString(inumber);
    value = Str.replaceFirst(value, "+i", "+1i");
    value = Str.replaceFirst(value, "-i", "-1i");
    value = Str.replaceFirst(value, "+j", "+1j");
    value = Str.replaceFirst(value, "-j", "-1j");
    int plus = value.indexOf('+');
    int minus = value.indexOf('-');
    if (plus == 0) {
      plus = value.indexOf('+', 1);
    }
    if (minus == 0) {
      minus = value.indexOf('-', 1);
    }
    String last = Str.substring(value, Js.minus(value.length(), 1), Js.NONE);
    boolean unit = "i".equals(last) || "j".equals(last);
    if (plus >= 0 || minus >= 0) {
      if (!unit) {
        return Errors.NUM;
      }
      if (plus >= 0) {
        String left = value.substring(0, plus);
        String right = Str.substring(value, plus + 1, Js.minus(value.length(), 1));
        return Double.isNaN(Js.toNumber(left)) || Double.isNaN(Js.toNumber(right))
            ? Errors.NUM
            : Js.toNumber(right);
      }
      String left = value.substring(0, minus);
      String right = Str.substring(value, minus + 1, Js.minus(value.length(), 1));
      return Double.isNaN(Js.toNumber(left)) || Double.isNaN(Js.toNumber(right))
          ? Errors.NUM
          : -Js.toNumber(right);
    }
    if (unit) {
      String coefficient = Str.substring(value, 0, Js.minus(value.length(), 1));
      return Double.isNaN(Js.toNumber(coefficient)) ? Errors.NUM : coefficient;
    }
    return Double.isNaN(Js.toNumber(value)) ? Errors.NUM : 0.0;
  }

  /** IMARGUMENT. */
  public static Object IMARGUMENT(Object[] args) {
    Object x = IMREAL(new Object[] {arg(args, 0)});
    Object y = IMAGINARY(new Object[] {arg(args, 0)});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    // The coefficients keep their type: a coefficient that is a string is never zero, and the
    // arithmetic below reads it as a number.
    if (Js.strictEquals(x, 0.0) && Js.strictEquals(y, 0.0)) {
      return Errors.DIV0;
    }
    if (Js.strictEquals(x, 0.0) && Js.greaterThan(y, 0.0)) {
      return Js.divide(Math.PI, 2);
    }
    if (Js.strictEquals(x, 0.0) && Js.lessThan(y, 0.0)) {
      return Js.divide(-Math.PI, 2);
    }
    if (Js.strictEquals(y, 0.0) && Js.greaterThan(x, 0.0)) {
      return 0.0;
    }
    if (Js.strictEquals(y, 0.0) && Js.lessThan(x, 0.0)) {
      return -Math.PI;
    }
    double xd = Js.toNumber(x);
    double yd = Js.toNumber(y);
    if (Js.greaterThan(xd, 0.0)) {
      return V8Math.atan(Js.divide(yd, xd));
    }
    if (Js.lessThan(xd, 0.0) && Js.greaterThanOrEqual(yd, 0.0)) {
      return Js.plus(V8Math.atan(Js.divide(yd, xd)), Math.PI);
    }
    return Js.minus(V8Math.atan(Js.divide(yd, xd)), Math.PI);
  }

  /** IMCONJUGATE. */
  public static Object IMCONJUGATE(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    return Js.toNumber(y) != 0
        ? COMPLEX(new Object[] {x, Js.times(asDouble(y), -1), unit})
        : inumber;
  }

  /** IMCOS. */
  public static Object IMCOS(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    return COMPLEX(new Object[] {
        Js.divide(Js.times(V8Math.cos(asDouble(x)),
            Js.plus(V8Math.exp(asDouble(y)), V8Math.exp(Js.times(-1, asDouble(y))))), 2),
        Js.divide(Js.times(-V8Math.sin(asDouble(x)),
            Js.minus(V8Math.exp(asDouble(y)), V8Math.exp(Js.times(-1, asDouble(y))))), 2),
        unit});
  }

  /** IMCOSH. */
  public static Object IMCOSH(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    return COMPLEX(new Object[] {
        Js.divide(Js.times(V8Math.cos(asDouble(y)),
            Js.plus(V8Math.exp(asDouble(x)), V8Math.exp(Js.times(-1, asDouble(x))))), 2),
        Js.divide(Js.times(V8Math.sin(asDouble(y)),
            Js.minus(V8Math.exp(asDouble(x)), V8Math.exp(Js.times(-1, asDouble(x))))), 2),
        unit});
  }

  /** IMCOT. */
  public static Object IMCOT(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return IMDIV(
        new Object[] {IMCOS(new Object[] {inumber}), IMSIN(new Object[] {inumber})});
  }

  /** IMDIV. */
  public static Object IMDIV(Object[] args) {
    Object inumber1 = arg(args, 0);
    Object inumber2 = arg(args, 1);
    Object a = IMREAL(new Object[] {inumber1});
    Object b = IMAGINARY(new Object[] {inumber1});
    Object c = IMREAL(new Object[] {inumber2});
    Object d = IMAGINARY(new Object[] {inumber2});
    if (Common.anyIsError(a, b, c, d)) {
      return Errors.VALUE;
    }
    // Both substring calls run, whichever way the imaginary unit turns out.
    String unit1 = unitOf(inumber1, "inumber1");
    String unit2 = unitOf(inumber2, "inumber2");
    String unit = unit1.equals("j") || unit2.equals("j") ? "j" : "i";
    if (Js.strictEquals(c, 0.0) && Js.strictEquals(d, 0.0)) {
      return Errors.NUM;
    }
    double den = Js.plus(Js.times(asDouble(c), asDouble(c)), Js.times(asDouble(d), asDouble(d)));
    return COMPLEX(new Object[] {
        Js.divide(
            Js.plus(Js.times(asDouble(a), asDouble(c)), Js.times(asDouble(b), asDouble(d))), den),
        Js.divide(
            Js.minus(Js.times(asDouble(b), asDouble(c)), Js.times(asDouble(a), asDouble(d))), den),
        unit});
  }

  /** IMEXP. */
  public static Object IMEXP(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    double e = V8Math.exp(asDouble(x));
    return COMPLEX(new Object[] {
        Js.times(e, V8Math.cos(asDouble(y))), Js.times(e, V8Math.sin(asDouble(y))), unit});
  }

  /** IMLN. */
  public static Object IMLN(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    double modulus = Math.sqrt(
        Js.plus(Js.times(asDouble(x), asDouble(x)), Js.times(asDouble(y), asDouble(y))));
    return COMPLEX(new Object[] {
        V8Math.log(modulus), V8Math.atan(Js.divide(asDouble(y), asDouble(x))), unit});
  }

  /** IMLOG10. */
  public static Object IMLOG10(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    double modulus = Math.sqrt(
        Js.plus(Js.times(asDouble(x), asDouble(x)), Js.times(asDouble(y), asDouble(y))));
    return COMPLEX(new Object[] {
        Js.divide(V8Math.log(modulus), V8Math.log(10)),
        Js.divide(V8Math.atan(Js.divide(asDouble(y), asDouble(x))), V8Math.log(10)), unit});
  }

  /** IMLOG2. */
  public static Object IMLOG2(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    double modulus = Math.sqrt(
        Js.plus(Js.times(asDouble(x), asDouble(x)), Js.times(asDouble(y), asDouble(y))));
    return COMPLEX(new Object[] {
        Js.divide(V8Math.log(modulus), V8Math.log(2)),
        Js.divide(V8Math.atan(Js.divide(asDouble(y), asDouble(x))), V8Math.log(2)), unit});
  }

  /** IMPOWER. */
  public static Object IMPOWER(Object[] args) {
    Object inumber = arg(args, 0);
    Object number = Common.parseNumber(arg(args, 1));
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(number, x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    double p = V8Math.pow(asDouble(IMABS(new Object[] {inumber})), asDouble(number));
    double t = asDouble(IMARGUMENT(new Object[] {inumber}));
    return COMPLEX(new Object[] {
        Js.times(p, V8Math.cos(Js.times(asDouble(number), t))),
        Js.times(p, V8Math.sin(Js.times(asDouble(number), t))), unit});
  }

  /** IMPRODUCT. */
  public static Object IMPRODUCT(Object[] args) {
    if (args.length == 0) {
      return Errors.VALUE;
    }
    Object result = args[0];
    for (int i = 1; i < args.length; i++) {
      Object a = IMREAL(new Object[] {result});
      Object b = IMAGINARY(new Object[] {result});
      Object c = IMREAL(new Object[] {args[i]});
      Object d = IMAGINARY(new Object[] {args[i]});
      if (Common.anyIsError(a, b, c, d)) {
        return Errors.VALUE;
      }
      result = COMPLEX(new Object[] {
          Js.minus(Js.times(asDouble(a), asDouble(c)), Js.times(asDouble(b), asDouble(d))),
          Js.plus(Js.times(asDouble(a), asDouble(d)), Js.times(asDouble(b), asDouble(c)))});
    }
    return result;
  }

  /** IMREAL. */
  public static Object IMREAL(Object[] args) {
    Object inumber = arg(args, 0);
    if (inumber instanceof Undefined || Boolean.TRUE.equals(inumber)
        || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    if (Js.strictEquals(inumber, 0.0) || "0".equals(inumber)) {
      return 0.0;
    }
    if (isSpecialImaginary(inumber)) {
      return 0.0;
    }
    String value = Js.toString(inumber);
    int plus = value.indexOf('+');
    int minus = value.indexOf('-');
    if (plus == 0) {
      plus = value.indexOf('+', 1);
    }
    if (minus == 0) {
      minus = value.indexOf('-', 1);
    }
    String last = Str.substring(value, Js.minus(value.length(), 1), Js.NONE);
    boolean unit = "i".equals(last) || "j".equals(last);
    if (plus >= 0 || minus >= 0) {
      if (!unit) {
        return Errors.NUM;
      }
      int sign = plus >= 0 ? plus : minus;
      String left = value.substring(0, sign);
      String right = Str.substring(value, sign + 1, Js.minus(value.length(), 1));
      return Double.isNaN(Js.toNumber(left)) || Double.isNaN(Js.toNumber(right))
          ? Errors.NUM
          : Js.toNumber(left);
    }
    if (unit) {
      String coefficient = Str.substring(value, 0, Js.minus(value.length(), 1));
      return Double.isNaN(Js.toNumber(coefficient)) ? Errors.NUM : 0.0;
    }
    return Double.isNaN(Js.toNumber(value)) ? Errors.NUM : value;
  }

  /** The special imaginary cases of IMREAL. */
  private static boolean isSpecialImaginary(Object inumber) {
    String[] specials = {"i", "+i", "1i", "+1i", "-i", "-1i", "j", "+j", "1j", "+1j", "-j", "-1j"};
    for (String special : specials) {
      if (special.equals(inumber)) {
        return true;
      }
    }
    return false;
  }

  /** IMSEC. */
  public static Object IMSEC(Object[] args) {
    Object inumber = arg(args, 0);
    if (Boolean.TRUE.equals(inumber) || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return IMDIV(new Object[] {"1", IMCOS(new Object[] {inumber})});
  }

  /** IMSECH. */
  public static Object IMSECH(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return IMDIV(new Object[] {"1", IMCOSH(new Object[] {inumber})});
  }

  /** IMSIN. */
  public static Object IMSIN(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    return COMPLEX(new Object[] {
        Js.divide(Js.times(V8Math.sin(asDouble(x)),
            Js.plus(V8Math.exp(asDouble(y)), V8Math.exp(Js.times(-1, asDouble(y))))), 2),
        Js.divide(Js.times(V8Math.cos(asDouble(x)),
            Js.minus(V8Math.exp(asDouble(y)), V8Math.exp(Js.times(-1, asDouble(y))))), 2),
        unit});
  }

  /** IMSINH. */
  public static Object IMSINH(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    return COMPLEX(new Object[] {
        Js.divide(Js.times(V8Math.cos(asDouble(y)),
            Js.minus(V8Math.exp(asDouble(x)), V8Math.exp(Js.times(-1, asDouble(x))))), 2),
        Js.divide(Js.times(V8Math.sin(asDouble(y)),
            Js.plus(V8Math.exp(asDouble(x)), V8Math.exp(Js.times(-1, asDouble(x))))), 2),
        unit});
  }

  /** IMSQRT. */
  public static Object IMSQRT(Object[] args) {
    Object inumber = arg(args, 0);
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    String unit = unitOf(inumber);
    double s = Math.sqrt(asDouble(IMABS(new Object[] {inumber})));
    double t = asDouble(IMARGUMENT(new Object[] {inumber}));
    return COMPLEX(new Object[] {
        Js.times(s, V8Math.cos(Js.divide(t, 2))),
        Js.times(s, V8Math.sin(Js.divide(t, 2))), unit});
  }

  /** IMCSC. */
  public static Object IMCSC(Object[] args) {
    Object inumber = arg(args, 0);
    if (Boolean.TRUE.equals(inumber) || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.NUM;
    }
    return IMDIV(new Object[] {"1", IMSIN(new Object[] {inumber})});
  }

  /** IMCSCH. */
  public static Object IMCSCH(Object[] args) {
    Object inumber = arg(args, 0);
    if (Boolean.TRUE.equals(inumber) || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.NUM;
    }
    return IMDIV(new Object[] {"1", IMSINH(new Object[] {inumber})});
  }

  /** IMSUB. */
  public static Object IMSUB(Object[] args) {
    Object inumber1 = arg(args, 0);
    Object inumber2 = arg(args, 1);
    Object a = IMREAL(new Object[] {inumber1});
    Object b = IMAGINARY(new Object[] {inumber1});
    Object c = IMREAL(new Object[] {inumber2});
    Object d = IMAGINARY(new Object[] {inumber2});
    if (Common.anyIsError(a, b, c, d)) {
      return Errors.VALUE;
    }
    // Both substring calls run, whichever way the imaginary unit turns out.
    String unit1 = unitOf(inumber1, "inumber1");
    String unit2 = unitOf(inumber2, "inumber2");
    String unit = unit1.equals("j") || unit2.equals("j") ? "j" : "i";
    return COMPLEX(new Object[] {
        Js.minus(asDouble(a), asDouble(c)), Js.minus(asDouble(b), asDouble(d)), unit});
  }

  /** IMSUM. */
  public static Object IMSUM(Object[] args) {
    if (args.length == 0) {
      return Errors.VALUE;
    }
    List<Object> flatArgs = Common.flatten(args);
    double numberSum = 0;
    double imaginarySum = 0;
    for (Object arg : flatArgs) {
      double realPart = Js.toNumber(IMREAL(new Object[] {arg}));
      double imaginaryPart = Js.toNumber(IMAGINARY(new Object[] {arg}));
      if (Common.anyIsError(realPart, imaginaryPart)) {
        return Errors.VALUE;
      }
      numberSum = Js.plus(numberSum, realPart);
      imaginarySum = Js.plus(imaginarySum, imaginaryPart);
    }
    return COMPLEX(new Object[] {numberSum, imaginarySum, "i"});
  }

  /** IMTAN. */
  public static Object IMTAN(Object[] args) {
    Object inumber = arg(args, 0);
    if (Boolean.TRUE.equals(inumber) || Boolean.FALSE.equals(inumber)) {
      return Errors.VALUE;
    }
    Object x = IMREAL(new Object[] {inumber});
    Object y = IMAGINARY(new Object[] {inumber});
    if (Common.anyIsError(x, y)) {
      return Errors.VALUE;
    }
    return IMDIV(
        new Object[] {IMSIN(new Object[] {inumber}), IMCOS(new Object[] {inumber})});
  }

  /** OCT2BIN. */
  public static Object OCT2BIN(Object[] args) {
    Object number = arg(args, 0);
    String value = Js.toString(number);
    if (!value.matches("^[0-7]{1,10}$")) {
      return Errors.NUM;
    }
    boolean negative = value.length() == 10 && "7".equals(value.substring(0, 1));
    double decimal =
        negative ? Js.minus(Num.parseInt(value, 8), 1073741824.0) : Num.parseInt(value, 8);
    if (Js.lessThan(decimal, -512) || Js.greaterThan(decimal, 511)) {
      return Errors.NUM;
    }
    if (negative) {
      double shifted = Js.plus(512, decimal);
      return "1"
          + Js.toString(
              Text.REPT(new Object[] {"0", Js.minus(9, toRadixString(shifted, 2).length())}))
          + toRadixString(shifted, 2);
    }
    String result = toRadixString(decimal, 2);
    return placesResult(args, 1, result);
  }

  /** OCT2DEC. */
  public static Object OCT2DEC(Object[] args) {
    Object number = arg(args, 0);
    String value = Js.toString(number);
    if (!value.matches("^[0-7]{1,10}$")) {
      return Errors.NUM;
    }
    double decimal = Num.parseInt(value, 8);
    return Js.greaterThanOrEqual(decimal, 536870912.0)
        ? Js.minus(decimal, 1073741824.0)
        : decimal;
  }

  /** OCT2HEX. */
  public static Object OCT2HEX(Object[] args) {
    Object number = arg(args, 0);
    String value = Js.toString(number);
    if (!value.matches("^[0-7]{1,10}$")) {
      return Errors.NUM;
    }
    double decimal = Num.parseInt(value, 8);
    if (Js.greaterThanOrEqual(decimal, 536870912.0)) {
      return "ff" + toRadixString(Js.plus(decimal, 3221225472.0), 16);
    }
    String result = toRadixString(decimal, 16);
    return placesResult(args, 1, result);
  }

  /** The imaginary unit of the inumber, as the IM* functions read it. */
  private static String unitOf(Object inumber) {
    return unitOf(inumber, "inumber");
  }

  private static String unitOf(Object inumber, String name) {
    String value = Js.requireString(inumber, name, "substring");
    String unit = Str.substring(value, Js.minus(value.length(), 1), Js.NONE);
    return "i".equals(unit) || "j".equals(unit) ? unit : "i";
  }

  private static Object arg(Object[] args, int index) {
    return Js.arg(args, index);
  }

  private static double asDouble(Object value) {
    return Js.toNumber(value);
  }
}
