package org.formulajs.cli;

import java.util.Arrays;
import java.util.LinkedHashMap;
import java.util.Map;
import org.formulajs.js.Undefined;
import org.formulajs.lib.Database;
import org.formulajs.lib.DateTime;
import org.formulajs.lib.DateUtil;
import org.formulajs.lib.Engineering;
import org.formulajs.lib.Financial;
import org.formulajs.lib.Information;
import org.formulajs.lib.Logical;
import org.formulajs.lib.LookupReference;
import org.formulajs.lib.MathTrig;
import org.formulajs.lib.Statistical;
import org.formulajs.lib.Symbols;
import org.formulajs.lib.Text;

/**
 * The operations of the command: every function the library exports, by the name it is exported under, and every
 * function reachable through members of an export, by its dotted path.
 */
public final class Registry {
  /** A function of the library as the command calls it. */
  public interface Operation {
    Object call(Object[] arguments);
  }

  private static final Map<String, Operation> OPERATIONS = new LinkedHashMap<>();

  private Registry() {}

  public static Operation lookup(String name) {
    return OPERATIONS.get(name);
  }

  public static Map<String, Operation> operations() {
    return OPERATIONS;
  }

  /** Registers an operation of a fixed number of parameters, which missing arguments reach as undefined. */
  private static void reg(String name, int arity, Operation operation) {
    OPERATIONS.put(name, arguments -> operation.call(pad(arguments, arity)));
  }

  /** Registers an operation that reads its whole argument list. */
  private static void regv(String name, Operation operation) {
    OPERATIONS.put(name, operation);
  }

  private static void alias(String name, String of) {
    OPERATIONS.put(name, OPERATIONS.get(of));
  }

  private static Object[] pad(Object[] arguments, int arity) {
    if (arguments.length == arity) {
      return arguments;
    }
    Object[] padded = Arrays.copyOf(arguments, arity);
    for (int i = arguments.length; i < arity; i++) {
      padded[i] = Undefined.VALUE;
    }
    return padded;
  }

  static {
    // Mathematics and trigonometry
    reg("ABS", 1, a -> MathTrig.ABS(a[0]));
    reg("ACOS", 1, a -> MathTrig.ACOS(a[0]));
    reg("ACOSH", 1, a -> MathTrig.ACOSH(a[0]));
    reg("ACOT", 1, a -> MathTrig.ACOT(a[0]));
    reg("ACOTH", 1, a -> MathTrig.ACOTH(a[0]));
    reg("AGGREGATE", 4, a -> MathTrig.AGGREGATE(a[0], a[1], a[2], a[3]));
    reg("ARABIC", 1, a -> MathTrig.ARABIC(a[0]));
    reg("ASIN", 1, a -> MathTrig.ASIN(a[0]));
    reg("ASINH", 1, a -> MathTrig.ASINH(a[0]));
    reg("ATAN", 1, a -> MathTrig.ATAN(a[0]));
    reg("ATAN2", 2, a -> MathTrig.ATAN2(a[0], a[1]));
    reg("ATANH", 1, a -> MathTrig.ATANH(a[0]));
    reg("BASE", 3, a -> MathTrig.BASE(a[0], a[1], a[2]));
    reg("CEILING", 2, a -> MathTrig.CEILING(a[0], a[1]));
    reg("CEILING.MATH", 3, a -> MathTrig.ceilingMath(a[0], a[1], a[2]));
    reg("CEILING.PRECISE", 2, a -> MathTrig.ceilingPrecise(a[0], a[1]));
    reg("COMBIN", 2, a -> MathTrig.COMBIN(a[0], a[1]));
    reg("COMBINA", 2, a -> MathTrig.COMBINA(a[0], a[1]));
    reg("COS", 1, a -> MathTrig.COS(a[0]));
    reg("COSH", 1, a -> MathTrig.COSH(a[0]));
    reg("COT", 1, a -> MathTrig.COT(a[0]));
    reg("COTH", 1, a -> MathTrig.COTH(a[0]));
    reg("CSC", 1, a -> MathTrig.CSC(a[0]));
    reg("CSCH", 1, a -> MathTrig.CSCH(a[0]));
    regv("DECIMAL", MathTrig::DECIMAL);
    reg("DEGREES", 1, a -> MathTrig.DEGREES(a[0]));
    reg("EVEN", 1, a -> MathTrig.EVEN(a[0]));
    regv("EXP", MathTrig::EXP);
    reg("FACT", 1, a -> MathTrig.FACT(a[0]));
    reg("FACTDOUBLE", 1, a -> MathTrig.FACTDOUBLE(a[0]));
    reg("FLOOR", 2, a -> MathTrig.FLOOR(a[0], a[1]));
    reg("FLOOR.MATH", 3, a -> MathTrig.floorMath(a[0], a[1], a[2]));
    reg("FLOOR.PRECISE", 2, a -> MathTrig.floorPrecise(a[0], a[1]));
    regv("GCD", MathTrig::GCD);
    reg("INT", 1, a -> MathTrig.INT(a[0]));
    alias("ISO.CEILING", "CEILING");
    alias("ISO.CEILING.MATH", "CEILING.MATH");
    alias("ISO.CEILING.PRECISE", "CEILING.PRECISE");
    regv("LCM", MathTrig::LCM);
    reg("LN", 1, a -> MathTrig.LN(a[0]));
    reg("LOG", 2, a -> MathTrig.LOG(a[0], a[1]));
    reg("LOG10", 1, a -> MathTrig.LOG10(a[0]));
    reg("MMULT", 2, a -> MathTrig.MMULT(a[0], a[1]));
    reg("MOD", 2, a -> MathTrig.MOD(a[0], a[1]));
    reg("MROUND", 2, a -> MathTrig.MROUND(a[0], a[1]));
    regv("MULTINOMIAL", MathTrig::MULTINOMIAL);
    regv("MUNIT", MathTrig::MUNIT);
    reg("ODD", 1, a -> MathTrig.ODD(a[0]));
    reg("PI", 0, a -> MathTrig.PI());
    reg("POWER", 2, a -> MathTrig.POWER(a[0], a[1]));
    regv("PRODUCT", MathTrig::PRODUCT);
    reg("QUOTIENT", 2, a -> MathTrig.QUOTIENT(a[0], a[1]));
    reg("RADIANS", 1, a -> MathTrig.RADIANS(a[0]));
    reg("ROMAN", 1, a -> MathTrig.ROMAN(a[0]));
    reg("ROUND", 2, a -> MathTrig.ROUND(a[0], a[1]));
    reg("ROUNDDOWN", 2, a -> MathTrig.ROUNDDOWN(a[0], a[1]));
    reg("ROUNDUP", 2, a -> MathTrig.ROUNDUP(a[0], a[1]));
    reg("SEC", 1, a -> MathTrig.SEC(a[0]));
    reg("SECH", 1, a -> MathTrig.SECH(a[0]));
    reg("SERIESSUM", 4, a -> MathTrig.SERIESSUM(a[0], a[1], a[2], a[3]));
    reg("SIGN", 1, a -> MathTrig.SIGN(a[0]));
    reg("SIN", 1, a -> MathTrig.SIN(a[0]));
    reg("SINH", 1, a -> MathTrig.SINH(a[0]));
    reg("SQRT", 1, a -> MathTrig.SQRT(a[0]));
    reg("SQRTPI", 1, a -> MathTrig.SQRTPI(a[0]));
    reg("SUBTOTAL", 2, a -> MathTrig.SUBTOTAL(a[0], a[1]));
    regv("SUM", MathTrig::SUM);
    reg("SUMIF", 3, a -> MathTrig.SUMIF(a[0], a[1], a[2]));
    regv("SUMIFS", MathTrig::SUMIFS);
    regv("SUMPRODUCT", MathTrig::SUMPRODUCT);
    regv("SUMSQ", MathTrig::SUMSQ);
    reg("SUMX2MY2", 2, a -> MathTrig.SUMX2MY2(a[0], a[1]));
    reg("SUMX2PY2", 2, a -> MathTrig.SUMX2PY2(a[0], a[1]));
    reg("SUMXMY2", 2, a -> MathTrig.SUMXMY2(a[0], a[1]));
    reg("TAN", 1, a -> MathTrig.TAN(a[0]));
    reg("TANH", 1, a -> MathTrig.TANH(a[0]));
    reg("TRUNC", 2, a -> MathTrig.TRUNC(a[0], a[1]));

    // Statistics
    regv("AVEDEV", Statistical::AVEDEV);
    regv("AVERAGE", Statistical::AVERAGE);
    regv("AVERAGEA", Statistical::AVERAGEA);
    regv("AVERAGEIF", Statistical::AVERAGEIF);
    regv("AVERAGEIFS", Statistical::AVERAGEIFS);
    regv("BETA.DIST", Statistical::betaDist);
    reg("BETA.INV", 5, a -> Statistical.betaInv(a[0], a[1], a[2], a[3], a[4]));
    reg("BINOM.DIST", 4, a -> Statistical.binomDist(a[0], a[1], a[2], a[3]));
    reg("BINOM.DIST.RANGE", 4, a -> Statistical.binomDistRange(a[0], a[1], a[2], a[3]));
    reg("BINOM.INV", 3, a -> Statistical.binomInv(a[0], a[1], a[2]));
    alias("BINOMDIST.RANGE", "BINOM.DIST.RANGE");
    reg("CHISQ.DIST", 3, a -> Statistical.chisqDist(a[0], a[1], a[2]));
    reg("CHISQ.DIST.RT", 2, a -> Statistical.chisqDistRt(a[0], a[1]));
    reg("CHISQ.INV", 2, a -> Statistical.chisqInv(a[0], a[1]));
    reg("CHISQ.INV.RT", 2, a -> Statistical.chisqInvRt(a[0], a[1]));
    regv("CHISQ.TEST", Statistical::chisqTest);
    reg("CONFIDENCE.NORM", 3, a -> Statistical.confidenceNorm(a[0], a[1], a[2]));
    reg("CONFIDENCE.T", 3, a -> Statistical.confidenceT(a[0], a[1], a[2]));
    reg("CORREL", 2, a -> Statistical.CORREL(a[0], a[1]));
    regv("COUNT", Statistical::COUNT);
    regv("COUNTA", Statistical::COUNTA);
    regv("COUNTBLANK", Statistical::COUNTBLANK);
    reg("COUNTIF", 2, a -> Statistical.COUNTIF(a[0], a[1]));
    regv("COUNTIFS", Statistical::COUNTIFS);
    reg("COVARIANCE.P", 2, a -> Statistical.covarianceP(a[0], a[1]));
    reg("COVARIANCE.S", 2, a -> Statistical.covarianceS(a[0], a[1]));
    regv("DEVSQ", Statistical::DEVSQ);
    reg("EXPON.DIST", 3, a -> Statistical.exponDist(a[0], a[1], a[2]));
    reg("F.DIST", 4, a -> Statistical.fDist(a[0], a[1], a[2], a[3]));
    regv("F.DIST.RT", Statistical::fDistRt);
    reg("F.INV", 3, a -> Statistical.fInv(a[0], a[1], a[2]));
    regv("F.INV.RT", Statistical::fInvRt);
    reg("F.TEST", 2, a -> Statistical.fTest(a[0], a[1]));
    reg("FISHER", 1, a -> Statistical.FISHER(a[0]));
    reg("FISHERINV", 1, a -> Statistical.FISHERINV(a[0]));
    reg("FORECAST", 3, a -> Statistical.FORECAST(a[0], a[1], a[2]));
    reg("FREQUENCY", 2, a -> Statistical.FREQUENCY(a[0], a[1]));
    reg("GAMMA", 1, a -> Statistical.GAMMA(a[0]));
    regv("GAMMA.DIST", Statistical::gammaDist);
    regv("GAMMA.INV", Statistical::gammaInv);
    reg("GAMMALN", 1, a -> Statistical.GAMMALN(a[0]));
    regv("GAMMALN.PRECISE", Statistical::gammalnPrecise);
    reg("GAUSS", 1, a -> Statistical.GAUSS(a[0]));
    regv("GEOMEAN", Statistical::GEOMEAN);
    reg("GROWTH", 4, a -> Statistical.GROWTH(a[0], a[1], a[2], a[3]));
    regv("HARMEAN", Statistical::HARMEAN);
    reg("HYPGEOM.DIST", 5, a -> Statistical.hypgeomDist(a[0], a[1], a[2], a[3], a[4]));
    reg("INTERCEPT", 2, a -> Statistical.INTERCEPT(a[0], a[1]));
    regv("KURT", Statistical::KURT);
    reg("LARGE", 2, a -> Statistical.LARGE(a[0], a[1]));
    reg("LINEST", 2, a -> Statistical.LINEST(a[0], a[1]));
    reg("LOGEST", 2, a -> Statistical.LOGEST(a[0], a[1]));
    reg("LOGNORM.DIST", 4, a -> Statistical.lognormDist(a[0], a[1], a[2], a[3]));
    reg("LOGNORM.INV", 3, a -> Statistical.lognormInv(a[0], a[1], a[2]));
    regv("MAX", Statistical::MAX);
    regv("MAXA", Statistical::MAXA);
    regv("MAXIFS", Statistical::MAXIFS);
    regv("MEDIAN", Statistical::MEDIAN);
    regv("MIN", Statistical::MIN);
    regv("MINA", Statistical::MINA);
    regv("MINIFS", Statistical::MINIFS);
    regv("MODE.MULT", Statistical::modeMult);
    regv("MODE.SNGL", Statistical::modeSngl);
    reg("NEGBINOM.DIST", 4, a -> Statistical.negbinomDist(a[0], a[1], a[2], a[3]));
    reg("NORM.DIST", 4, a -> Statistical.normDist(a[0], a[1], a[2], a[3]));
    reg("NORM.INV", 3, a -> Statistical.normInv(a[0], a[1], a[2]));
    reg("NORM.S.DIST", 2, a -> Statistical.normSDist(a[0], a[1]));
    reg("NORM.S.INV", 1, a -> Statistical.normSInv(a[0]));
    reg("PEARSON", 2, a -> Statistical.PEARSON(a[0], a[1]));
    reg("PERCENTILE.EXC", 2, a -> Statistical.percentileExc(a[0], a[1]));
    reg("PERCENTILE.INC", 2, a -> Statistical.percentileInc(a[0], a[1]));
    reg("PERCENTRANK.EXC", 3, a -> Statistical.percentrankExc(a[0], a[1], a[2]));
    reg("PERCENTRANK.INC", 3, a -> Statistical.percentrankInc(a[0], a[1], a[2]));
    reg("PERMUT", 2, a -> Statistical.PERMUT(a[0], a[1]));
    reg("PERMUTATIONA", 2, a -> Statistical.PERMUTATIONA(a[0], a[1]));
    reg("PHI", 1, a -> Statistical.PHI(a[0]));
    reg("POISSON.DIST", 3, a -> Statistical.poissonDist(a[0], a[1], a[2]));
    reg("PROB", 4, a -> Statistical.PROB(a[0], a[1], a[2], a[3]));
    reg("QUARTILE.EXC", 2, a -> Statistical.quartileExc(a[0], a[1]));
    reg("QUARTILE.INC", 2, a -> Statistical.quartileInc(a[0], a[1]));
    reg("RANK.AVG", 3, a -> Statistical.rankAvg(a[0], a[1], a[2]));
    reg("RANK.EQ", 3, a -> Statistical.rankEq(a[0], a[1], a[2]));
    regv("ROW", Statistical::ROW);
    reg("RSQ", 2, a -> Statistical.RSQ(a[0], a[1]));
    regv("SKEW", Statistical::SKEW);
    regv("SKEW.P", Statistical::skewP);
    reg("SLOPE", 2, a -> Statistical.SLOPE(a[0], a[1]));
    reg("SMALL", 2, a -> Statistical.SMALL(a[0], a[1]));
    reg("STANDARDIZE", 3, a -> Statistical.STANDARDIZE(a[0], a[1], a[2]));
    regv("STDEV.P", Statistical::stdevP);
    regv("STDEV.S", Statistical::stdevS);
    regv("STDEVA", Statistical::STDEVA);
    regv("STDEVPA", Statistical::STDEVPA);
    reg("STEYX", 2, a -> Statistical.STEYX(a[0], a[1]));
    reg("T.DIST", 3, a -> Statistical.tDist(a[0], a[1], a[2]));
    regv("T.DIST.2T", Statistical::tDist2T);
    regv("T.DIST.RT", Statistical::tDistRt);
    reg("T.INV", 2, a -> Statistical.tInv(a[0], a[1]));
    reg("T.INV.2T", 2, a -> Statistical.tInv2T(a[0], a[1]));
    reg("T.TEST", 2, a -> Statistical.tTest(a[0], a[1]));
    reg("TREND", 3, a -> Statistical.TREND(a[0], a[1], a[2]));
    reg("TRIMMEAN", 2, a -> Statistical.TRIMMEAN(a[0], a[1]));
    regv("VAR.P", Statistical::varP);
    regv("VAR.S", Statistical::varS);
    regv("VARA", Statistical::VARA);
    regv("VARPA", Statistical::VARPA);
    reg("WEIBULL.DIST", 4, a -> Statistical.weibullDist(a[0], a[1], a[2], a[3]));
    reg("Z.TEST", 3, a -> Statistical.zTest(a[0], a[1], a[2]));

    // Text
    reg("CHAR", 1, a -> Text.CHAR(a[0]));
    reg("CLEAN", 1, a -> Text.CLEAN(a[0]));
    reg("CODE", 1, a -> Text.CODE(a[0]));
    regv("CONCATENATE", Text::CONCATENATE);
    alias("CONCAT", "CONCATENATE");
    reg("DOLLAR", 2, a -> Text.DOLLAR(a[0], a[1]));
    regv("EXACT", Text::EXACT);
    regv("FIND", Text::FIND);
    reg("FIXED", 3, a -> Text.FIXED(a[0], a[1], a[2]));
    reg("LEFT", 2, a -> Text.LEFT(a[0], a[1]));
    regv("LEN", Text::LEN);
    regv("LOWER", Text::LOWER);
    reg("MID", 3, a -> Text.MID(a[0], a[1], a[2]));
    reg("NUMBERVALUE", 3, a -> Text.NUMBERVALUE(a[0], a[1], a[2]));
    reg("PROPER", 1, a -> Text.PROPER(a[0]));
    reg("REPLACE", 4, a -> Text.REPLACE(a[0], a[1], a[2], a[3]));
    reg("REPT", 2, a -> Text.REPT(a[0], a[1]));
    reg("RIGHT", 2, a -> Text.RIGHT(a[0], a[1]));
    reg("SEARCH", 3, a -> Text.SEARCH(a[0], a[1], a[2]));
    regv("SUBSTITUTE", Text::SUBSTITUTE);
    reg("T", 1, a -> Text.T(a[0]));
    reg("TEXT", 2, a -> Text.TEXT(a[0], a[1]));
    regv("TEXTJOIN", Text::TEXTJOIN);
    reg("TRIM", 1, a -> Text.TRIM(a[0]));
    alias("UNICHAR", "CHAR");
    alias("UNICODE", "CODE");
    reg("UPPER", 1, a -> Text.UPPER(a[0]));
    reg("VALUE", 1, a -> Text.VALUE(a[0]));

    // Date and time
    reg("DATE", 3, a -> DateTime.DATE(a[0], a[1], a[2]));
    reg("DATEDIF", 3, a -> DateTime.DATEDIF(a[0], a[1], a[2]));
    reg("DATEVALUE", 1, a -> DateTime.DATEVALUE(a[0]));
    reg("DAY", 1, a -> DateTime.DAY(a[0]));
    reg("DAYS", 2, a -> DateTime.DAYS(a[0], a[1]));
    reg("DAYS360", 3, a -> DateTime.DAYS360(a[0], a[1], a[2]));
    reg("EDATE", 2, a -> DateTime.EDATE(a[0], a[1]));
    reg("EOMONTH", 2, a -> DateTime.EOMONTH(a[0], a[1]));
    reg("HOUR", 1, a -> DateTime.HOUR(a[0]));
    reg("ISOWEEKNUM", 1, a -> DateTime.ISOWEEKNUM(a[0]));
    reg("MINUTE", 1, a -> DateTime.MINUTE(a[0]));
    reg("MONTH", 1, a -> DateTime.MONTH(a[0]));
    reg("NETWORKDAYS", 3, a -> DateTime.NETWORKDAYS(a[0], a[1], a[2]));
    reg("NETWORKDAYS.INTL", 4, a -> DateTime.networkdaysIntl(a[0], a[1], a[2], a[3]));
    reg("SECOND", 1, a -> DateTime.SECOND(a[0]));
    reg("TIME", 3, a -> DateTime.TIME(a[0], a[1], a[2]));
    reg("TIMEVALUE", 1, a -> DateTime.TIMEVALUE(a[0]));
    reg("WEEKDAY", 2, a -> DateTime.WEEKDAY(a[0], a[1]));
    reg("WEEKNUM", 2, a -> DateTime.WEEKNUM(a[0], a[1]));
    reg("WORKDAY", 3, a -> DateTime.WORKDAY(a[0], a[1], a[2]));
    reg("WORKDAY.INTL", 4, a -> DateTime.workdayIntl(a[0], a[1], a[2], a[3]));
    reg("YEAR", 1, a -> DateTime.YEAR(a[0]));
    reg("YEARFRAC", 3, a -> DateTime.YEARFRAC(a[0], a[1], a[2]));

    // Engineering
    reg("BESSELI", 2, a -> Engineering.BESSELI(a[0], a[1]));
    reg("BESSELJ", 2, a -> Engineering.BESSELJ(a[0], a[1]));
    reg("BESSELK", 2, a -> Engineering.BESSELK(a[0], a[1]));
    reg("BESSELY", 2, a -> Engineering.BESSELY(a[0], a[1]));
    reg("BIN2DEC", 1, a -> Engineering.BIN2DEC(a[0]));
    reg("BIN2HEX", 2, a -> Engineering.BIN2HEX(a[0], a[1]));
    reg("BIN2OCT", 2, a -> Engineering.BIN2OCT(a[0], a[1]));
    reg("BITAND", 2, a -> Engineering.BITAND(a[0], a[1]));
    reg("BITLSHIFT", 2, a -> Engineering.BITLSHIFT(a[0], a[1]));
    reg("BITOR", 2, a -> Engineering.BITOR(a[0], a[1]));
    reg("BITRSHIFT", 2, a -> Engineering.BITRSHIFT(a[0], a[1]));
    reg("BITXOR", 2, a -> Engineering.BITXOR(a[0], a[1]));
    reg("COMPLEX", 3, a -> Engineering.COMPLEX(a[0], a[1], a[2]));
    reg("CONVERT", 3, a -> Engineering.CONVERT(a[0], a[1], a[2]));
    reg("DEC2BIN", 2, a -> Engineering.DEC2BIN(a[0], a[1]));
    reg("DEC2HEX", 2, a -> Engineering.DEC2HEX(a[0], a[1]));
    reg("DEC2OCT", 2, a -> Engineering.DEC2OCT(a[0], a[1]));
    reg("DELTA", 2, a -> Engineering.DELTA(a[0], a[1]));
    reg("ERF", 2, a -> Engineering.ERF(a[0], a[1]));
    reg("ERFC", 1, a -> Engineering.ERFC(a[0]));
    reg("GESTEP", 2, a -> Engineering.GESTEP(a[0], a[1]));
    reg("HEX2BIN", 2, a -> Engineering.HEX2BIN(a[0], a[1]));
    reg("HEX2DEC", 1, a -> Engineering.HEX2DEC(a[0]));
    reg("HEX2OCT", 2, a -> Engineering.HEX2OCT(a[0], a[1]));
    reg("IMABS", 1, a -> Engineering.IMABS(a[0]));
    reg("IMAGINARY", 1, a -> Engineering.IMAGINARY(a[0]));
    reg("IMARGUMENT", 1, a -> Engineering.IMARGUMENT(a[0]));
    reg("IMCONJUGATE", 1, a -> Engineering.IMCONJUGATE(a[0]));
    reg("IMCOS", 1, a -> Engineering.IMCOS(a[0]));
    reg("IMCOSH", 1, a -> Engineering.IMCOSH(a[0]));
    reg("IMCOT", 1, a -> Engineering.IMCOT(a[0]));
    reg("IMCSC", 1, a -> Engineering.IMCSC(a[0]));
    reg("IMCSCH", 1, a -> Engineering.IMCSCH(a[0]));
    reg("IMDIV", 2, a -> Engineering.IMDIV(a[0], a[1]));
    reg("IMEXP", 1, a -> Engineering.IMEXP(a[0]));
    reg("IMLN", 1, a -> Engineering.IMLN(a[0]));
    reg("IMLOG10", 1, a -> Engineering.IMLOG10(a[0]));
    reg("IMLOG2", 1, a -> Engineering.IMLOG2(a[0]));
    reg("IMPOWER", 2, a -> Engineering.IMPOWER(a[0], a[1]));
    regv("IMPRODUCT", Engineering::IMPRODUCT);
    reg("IMREAL", 1, a -> Engineering.IMREAL(a[0]));
    reg("IMSEC", 1, a -> Engineering.IMSEC(a[0]));
    reg("IMSECH", 1, a -> Engineering.IMSECH(a[0]));
    reg("IMSIN", 1, a -> Engineering.IMSIN(a[0]));
    reg("IMSINH", 1, a -> Engineering.IMSINH(a[0]));
    reg("IMSQRT", 1, a -> Engineering.IMSQRT(a[0]));
    reg("IMSUB", 2, a -> Engineering.IMSUB(a[0], a[1]));
    regv("IMSUM", Engineering::IMSUM);
    reg("IMTAN", 1, a -> Engineering.IMTAN(a[0]));
    reg("OCT2BIN", 2, a -> Engineering.OCT2BIN(a[0], a[1]));
    reg("OCT2DEC", 1, a -> Engineering.OCT2DEC(a[0]));
    reg("OCT2HEX", 2, a -> Engineering.OCT2HEX(a[0], a[1]));

    // Financial
    reg("ACCRINT", 7, a -> Financial.ACCRINT(a[0], a[1], a[2], a[3], a[4], a[5], a[6]));
    reg("COUPDAYS", 4, a -> Financial.COUPDAYS(a[0], a[1], a[2], a[3]));
    reg("CUMIPMT", 6, a -> Financial.CUMIPMT(a[0], a[1], a[2], a[3], a[4], a[5]));
    reg("CUMPRINC", 6, a -> Financial.CUMPRINC(a[0], a[1], a[2], a[3], a[4], a[5]));
    reg("DB", 5, a -> Financial.DB(a[0], a[1], a[2], a[3], a[4]));
    reg("DDB", 5, a -> Financial.DDB(a[0], a[1], a[2], a[3], a[4]));
    reg("DISC", 5, a -> Financial.DISC(a[0], a[1], a[2], a[3], a[4]));
    reg("DOLLARDE", 2, a -> Financial.DOLLARDE(a[0], a[1]));
    reg("DOLLARFR", 2, a -> Financial.DOLLARFR(a[0], a[1]));
    reg("EFFECT", 2, a -> Financial.EFFECT(a[0], a[1]));
    reg("FV", 5, a -> Financial.FV(a[0], a[1], a[2], a[3], a[4]));
    reg("FVSCHEDULE", 2, a -> Financial.FVSCHEDULE(a[0], a[1]));
    reg("IPMT", 6, a -> Financial.IPMT(a[0], a[1], a[2], a[3], a[4], a[5]));
    reg("IRR", 2, a -> Financial.IRR(a[0], a[1]));
    reg("ISPMT", 4, a -> Financial.ISPMT(a[0], a[1], a[2], a[3]));
    reg("MIRR", 3, a -> Financial.MIRR(a[0], a[1], a[2]));
    reg("NOMINAL", 2, a -> Financial.NOMINAL(a[0], a[1]));
    reg("NPER", 5, a -> Financial.NPER(a[0], a[1], a[2], a[3], a[4]));
    regv("NPV", Financial::NPV);
    reg("PDURATION", 3, a -> Financial.PDURATION(a[0], a[1], a[2]));
    reg("PMT", 5, a -> Financial.PMT(a[0], a[1], a[2], a[3], a[4]));
    reg("PPMT", 6, a -> Financial.PPMT(a[0], a[1], a[2], a[3], a[4], a[5]));
    reg("PRICEDISC", 5, a -> Financial.PRICEDISC(a[0], a[1], a[2], a[3], a[4]));
    reg("PV", 5, a -> Financial.PV(a[0], a[1], a[2], a[3], a[4]));
    reg("RATE", 6, a -> Financial.RATE(a[0], a[1], a[2], a[3], a[4], a[5]));
    reg("RRI", 3, a -> Financial.RRI(a[0], a[1], a[2]));
    reg("SLN", 3, a -> Financial.SLN(a[0], a[1], a[2]));
    reg("SYD", 4, a -> Financial.SYD(a[0], a[1], a[2], a[3]));
    reg("TBILLEQ", 3, a -> Financial.TBILLEQ(a[0], a[1], a[2]));
    reg("TBILLPRICE", 3, a -> Financial.TBILLPRICE(a[0], a[1], a[2]));
    reg("TBILLYIELD", 3, a -> Financial.TBILLYIELD(a[0], a[1], a[2]));
    reg("XIRR", 3, a -> Financial.XIRR(a[0], a[1], a[2]));
    reg("XNPV", 3, a -> Financial.XNPV(a[0], a[1], a[2]));

    // Information
    reg("ERROR.TYPE", 1, a -> Information.errorType(a[0]));
    reg("ISBLANK", 1, a -> Information.ISBLANK(a[0]));
    reg("ISERR", 1, a -> Information.ISERR(a[0]));
    reg("ISERROR", 1, a -> Information.ISERROR(a[0]));
    reg("ISEVEN", 1, a -> Information.ISEVEN(a[0]));
    reg("ISLOGICAL", 1, a -> Information.ISLOGICAL(a[0]));
    reg("ISNA", 1, a -> Information.ISNA(a[0]));
    reg("ISNONTEXT", 1, a -> Information.ISNONTEXT(a[0]));
    reg("ISNUMBER", 1, a -> Information.ISNUMBER(a[0]));
    reg("ISODD", 1, a -> Information.ISODD(a[0]));
    reg("ISTEXT", 1, a -> Information.ISTEXT(a[0]));
    reg("N", 1, a -> Information.N(a[0]));
    reg("NA", 0, a -> Information.NA());
    reg("TYPE", 1, a -> Information.TYPE(a[0]));

    // Logic
    regv("AND", Logical::AND);
    reg("FALSE", 0, a -> Logical.FALSE());
    regv("IF", Logical::IF);
    reg("IFERROR", 2, a -> Logical.IFERROR(a[0], a[1]));
    reg("IFNA", 2, a -> Logical.IFNA(a[0], a[1]));
    regv("IFS", Logical::IFS);
    reg("NOT", 1, a -> Logical.NOT(a[0]));
    regv("OR", Logical::OR);
    regv("SWITCH", Logical::SWITCH);
    reg("TRUE", 0, a -> Logical.TRUE());
    regv("XOR", Logical::XOR);

    // Lookup and reference
    regv("CHOOSE", LookupReference::CHOOSE);
    regv("CHOOSECOLS", LookupReference::CHOOSECOLS);
    regv("CHOOSEROWS", LookupReference::CHOOSEROWS);
    regv("COLUMN", LookupReference::COLUMN);
    regv("COLUMNS", LookupReference::COLUMNS);
    reg("DROP", 3, a -> LookupReference.DROP(a[0], a[1], a[2]));
    reg("EXPAND", 4, a -> LookupReference.EXPAND(a[0], a[1], a[2], a[3]));
    reg("HLOOKUP", 4, a -> LookupReference.HLOOKUP(a[0], a[1], a[2], a[3]));
    regv("HSTACK", LookupReference::HSTACK);
    reg("INDEX", 3, a -> LookupReference.INDEX(a[0], a[1], a[2]));
    reg("LOOKUP", 3, a -> LookupReference.LOOKUP(a[0], a[1], a[2]));
    regv("MATCH", LookupReference::MATCH);
    regv("ROWS", LookupReference::ROWS);
    reg("SORT", 4, a -> LookupReference.SORT(a[0], a[1], a[2], a[3]));
    reg("TAKE", 3, a -> LookupReference.TAKE(a[0], a[1], a[2]));
    reg("TRANSPOSE", 1, a -> LookupReference.TRANSPOSE(a[0]));
    regv("UNIQUE", LookupReference::UNIQUE);
    reg("VLOOKUP", 4, a -> LookupReference.VLOOKUP(a[0], a[1], a[2], a[3]));
    regv("VSTACK", LookupReference::VSTACK);

    // Databases
    reg("DAVERAGE", 3, a -> Database.DAVERAGE(a[0], a[1], a[2]));
    reg("DCOUNT", 3, a -> Database.DCOUNT(a[0], a[1], a[2]));
    reg("DCOUNTA", 3, a -> Database.DCOUNTA(a[0], a[1], a[2]));
    reg("DGET", 3, a -> Database.DGET(a[0], a[1], a[2]));
    reg("DMAX", 3, a -> Database.DMAX(a[0], a[1], a[2]));
    reg("DMIN", 3, a -> Database.DMIN(a[0], a[1], a[2]));
    reg("DPRODUCT", 3, a -> Database.DPRODUCT(a[0], a[1], a[2]));
    reg("DSTDEV", 3, a -> Database.DSTDEV(a[0], a[1], a[2]));
    reg("DSTDEVP", 3, a -> Database.DSTDEVP(a[0], a[1], a[2]));
    reg("DSUM", 3, a -> Database.DSUM(a[0], a[1], a[2]));
    reg("DVAR", 3, a -> Database.DVAR(a[0], a[1], a[2]));
    reg("DVARP", 3, a -> Database.DVARP(a[0], a[1], a[2]));

    // The operators of Formula.js
    regv("utils.symbols.ADD", Symbols::ADD);
    regv("utils.symbols.DIVIDE", Symbols::DIVIDE);
    regv("utils.symbols.EQ", Symbols::EQ);
    regv("utils.symbols.GT", Symbols::GT);
    regv("utils.symbols.GTE", Symbols::GTE);
    regv("utils.symbols.LT", Symbols::LT);
    regv("utils.symbols.LTE", Symbols::LTE);
    regv("utils.symbols.MINUS", Symbols::MINUS);
    regv("utils.symbols.MULTIPLY", Symbols::MULTIPLY);
    regv("utils.symbols.NE", Symbols::NE);
    regv("utils.symbols.POW", Symbols::POW);
    reg("utils.date.dateToSerial", 1, a -> DateUtil.dateToSerial(a[0]));
    reg("utils.date.serialToDate", 1, a -> DateUtil.serialToDate(a[0]));

    // The compatibility names, which are the same functions under their older names
    alias("BETADIST", "BETA.DIST");
    alias("BETAINV", "BETA.INV");
    alias("BINOMDIST", "BINOM.DIST");
    alias("CEILINGMATH", "CEILING.MATH");
    alias("CEILINGPRECISE", "CEILING.PRECISE");
    alias("CHIDIST", "CHISQ.DIST");
    alias("CHIDIST.RT", "CHISQ.DIST.RT");
    alias("CHIDISTRT", "CHISQ.DIST.RT");
    alias("CHIINV", "CHISQ.INV");
    alias("CHIINV.RT", "CHISQ.INV.RT");
    alias("CHIINVRT", "CHISQ.INV.RT");
    alias("CHITEST", "CHISQ.TEST");
    alias("COVAR", "COVARIANCE.P");
    alias("COVARIANCEP", "COVARIANCE.P");
    alias("COVARIANCES", "COVARIANCE.S");
    alias("CRITBINOM", "BINOM.INV");
    alias("EXPONDIST", "EXPON.DIST");
    alias("FDIST", "F.DIST");
    alias("FDIST.RT", "F.DIST.RT");
    alias("FDISTRT", "F.DIST.RT");
    alias("FINV", "F.INV");
    alias("FINV.RT", "F.INV.RT");
    alias("FINVRT", "F.INV.RT");
    alias("FLOORMATH", "FLOOR.MATH");
    alias("FLOORPRECISE", "FLOOR.PRECISE");
    alias("FTEST", "F.TEST");
    alias("GAMMADIST", "GAMMA.DIST");
    alias("GAMMAINV", "GAMMA.INV");
    alias("GAMMALNPRECISE", "GAMMALN.PRECISE");
    alias("HYPGEOMDIST", "HYPGEOM.DIST");
    alias("LOGINV", "LOGNORM.INV");
    alias("LOGNORMDIST", "LOGNORM.DIST");
    alias("LOGNORMINV", "LOGNORM.INV");
    alias("MODEMULT", "MODE.MULT");
    alias("MODESNGL", "MODE.SNGL");
    alias("NEGBINOMDIST", "NEGBINOM.DIST");
    alias("NETWORKDAYSINTL", "NETWORKDAYS.INTL");
    alias("NORMDIST", "NORM.DIST");
    alias("NORMINV", "NORM.INV");
    alias("NORMSDIST", "NORM.S.DIST");
    alias("NORMSINV", "NORM.S.INV");
    alias("PERCENTILEEXC", "PERCENTILE.EXC");
    alias("PERCENTILEINC", "PERCENTILE.INC");
    alias("PERCENTRANKEXC", "PERCENTRANK.EXC");
    alias("PERCENTRANKINC", "PERCENTRANK.INC");
    alias("POISSONDIST", "POISSON.DIST");
    alias("QUARTILEEXC", "QUARTILE.EXC");
    alias("QUARTILEINC", "QUARTILE.INC");
    alias("RANKAVG", "RANK.AVG");
    alias("RANKEQ", "RANK.EQ");
    alias("SKEWP", "SKEW.P");
    alias("STDEVP", "STDEV.P");
    alias("STDEVS", "STDEV.S");
    alias("TDIST", "T.DIST");
    alias("TDIST.2T", "T.DIST.2T");
    alias("TDIST.RT", "T.DIST.RT");
    alias("TDISTRT", "T.DIST.RT");
    alias("TINV", "T.INV");
    alias("TINV.2T", "T.INV.2T");
    alias("TTEST", "T.TEST");
    alias("VARP", "VAR.P");
    alias("VARS", "VAR.S");
    alias("WEIBULLDIST", "WEIBULL.DIST");
    alias("WORKDAYINTL", "WORKDAY.INTL");
    alias("ZTEST", "Z.TEST");
  }
}
