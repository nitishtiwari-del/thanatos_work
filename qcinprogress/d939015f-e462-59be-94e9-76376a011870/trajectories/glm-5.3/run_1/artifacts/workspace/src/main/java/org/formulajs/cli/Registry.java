package org.formulajs.cli;

import org.formulajs.formula.Database;
import org.formulajs.formula.DateUtil;
import org.formulajs.formula.DateTime;
import org.formulajs.formula.Engineering;
import org.formulajs.formula.Financial;
import org.formulajs.formula.Information;
import org.formulajs.formula.Logical;
import org.formulajs.formula.LookupReference;
import org.formulajs.formula.MathTrig;
import org.formulajs.formula.Statistical;
import org.formulajs.formula.Symbols;
import org.formulajs.formula.Text;

/** The operations, registered under the names the library exports them under. */
public final class Registry {
  private Registry() {}

  static void registerAll() {
    registerUtils();
    registerInformation();
    registerLogical();
    registerMathTrig();
    registerStatistical();
    registerLookupReference();
    registerDateTime();
    registerText();
    registerDatabase();
    registerEngineering();
    registerFinancial();
    registerCompatibility();
  }

  private static void registerUtils() {
    Ops.register("utils.symbols.ADD", Symbols::ADD);
    Ops.register("utils.symbols.DIVIDE", Symbols::DIVIDE);
    Ops.register("utils.symbols.EQ", Symbols::EQ);
    Ops.register("utils.symbols.GT", Symbols::GT);
    Ops.register("utils.symbols.GTE", Symbols::GTE);
    Ops.register("utils.symbols.LT", Symbols::LT);
    Ops.register("utils.symbols.LTE", Symbols::LTE);
    Ops.register("utils.symbols.MINUS", Symbols::MINUS);
    Ops.register("utils.symbols.MULTIPLY", Symbols::MULTIPLY);
    Ops.register("utils.symbols.NE", Symbols::NE);
    Ops.register("utils.symbols.POW", Symbols::POW);
    Ops.register("utils.date.dateToSerial",
        args -> DateUtil.dateToSerial(
            args.length > 0 ? args[0] : org.formulajs.js.Undefined.VALUE));
    Ops.register("utils.date.serialToDate",
        args -> DateUtil.serialToDate(args.length > 0 ? args[0]
            : org.formulajs.js.Undefined.VALUE));
  }

  private static void registerInformation() {
    Ops.register("ERROR.TYPE", Information::ERROR_TYPE);
    Ops.register("ISBLANK", Information::ISBLANK);
    Ops.register("ISERR", Information::ISERR);
    Ops.register("ISERROR", Information::ISERROR);
    Ops.register("ISEVEN", Information::ISEVEN);
    Ops.register("ISLOGICAL", Information::ISLOGICAL);
    Ops.register("ISNA", Information::ISNA);
    Ops.register("ISNONTEXT", Information::ISNONTEXT);
    Ops.register("ISNUMBER", Information::ISNUMBER);
    Ops.register("ISODD", Information::ISODD);
    Ops.register("ISTEXT", Information::ISTEXT);
    Ops.register("N", Information::N);
    Ops.register("NA", Information::NA);
    Ops.register("TYPE", Information::TYPE);
  }

  private static void registerLogical() {
    Ops.register("AND", Logical::AND);
    Ops.register("FALSE", Logical::FALSE);
    Ops.register("IF", Logical::IF);
    Ops.register("IFS", Logical::IFS);
    Ops.register("IFERROR", Logical::IFERROR);
    Ops.register("IFNA", Logical::IFNA);
    Ops.register("NOT", Logical::NOT);
    Ops.register("OR", Logical::OR);
    Ops.register("TRUE", Logical::TRUE);
    Ops.register("XOR", Logical::XOR);
    Ops.register("SWITCH", Logical::SWITCH);
  }

  private static void registerMathTrig() {
    Ops.register("ABS", MathTrig::ABS);
    Ops.register("ACOS", MathTrig::ACOS);
    Ops.register("ACOSH", MathTrig::ACOSH);
    Ops.register("ACOT", MathTrig::ACOT);
    Ops.register("ACOTH", MathTrig::ACOTH);
    Ops.register("AGGREGATE", MathTrig::AGGREGATE);
    Ops.register("ARABIC", MathTrig::ARABIC);
    Ops.register("ASIN", MathTrig::ASIN);
    Ops.register("ASINH", MathTrig::ASINH);
    Ops.register("ATAN", MathTrig::ATAN);
    Ops.register("ATAN2", MathTrig::ATAN2);
    Ops.register("ATANH", MathTrig::ATANH);
    Ops.register("BASE", MathTrig::BASE);
    Ops.register("CEILING", MathTrig::CEILING);
    Ops.register("CEILING.MATH", MathTrig::CEILING_MATH);
    Ops.register("CEILING.PRECISE", MathTrig::CEILING_PRECISE);
    Ops.register("COMBIN", MathTrig::COMBIN);
    Ops.register("COMBINA", MathTrig::COMBINA);
    Ops.register("COS", MathTrig::COS);
    Ops.register("COSH", MathTrig::COSH);
    Ops.register("COT", MathTrig::COT);
    Ops.register("COTH", MathTrig::COTH);
    Ops.register("CSC", MathTrig::CSC);
    Ops.register("CSCH", MathTrig::CSCH);
    Ops.register("DECIMAL", MathTrig::DECIMAL);
    Ops.register("DEGREES", MathTrig::DEGREES);
    Ops.register("EVEN", MathTrig::EVEN);
    Ops.register("EXP", MathTrig::EXP);
    Ops.register("FACT", MathTrig::FACT);
    Ops.register("FACTDOUBLE", MathTrig::FACTDOUBLE);
    Ops.register("FLOOR", MathTrig::FLOOR);
    Ops.register("FLOOR.MATH", MathTrig::FLOOR_MATH);
    Ops.register("FLOOR.PRECISE", MathTrig::FLOOR_PRECISE);
    Ops.register("GCD", MathTrig::GCD);
    Ops.register("INT", MathTrig::INT);
    Ops.register("ISO.CEILING", MathTrig::ISO_CEILING);
    Ops.register("ISO.CEILING.MATH", MathTrig::CEILING_MATH);
    Ops.register("ISO.CEILING.PRECISE", MathTrig::CEILING_PRECISE);
    Ops.register("LCM", MathTrig::LCM);
    Ops.register("LN", MathTrig::LN);
    Ops.register("LOG", MathTrig::LOG);
    Ops.register("LOG10", MathTrig::LOG10);
    Ops.register("MMULT", MathTrig::MMULT);
    Ops.register("MOD", MathTrig::MOD);
    Ops.register("MROUND", MathTrig::MROUND);
    Ops.register("MULTINOMIAL", MathTrig::MULTINOMIAL);
    Ops.register("MUNIT", MathTrig::MUNIT);
    Ops.register("ODD", MathTrig::ODD);
    Ops.register("PI", MathTrig::PI);
    Ops.register("POWER", MathTrig::POWER);
    Ops.register("PRODUCT", MathTrig::PRODUCT);
    Ops.register("QUOTIENT", MathTrig::QUOTIENT);
    Ops.register("RADIANS", MathTrig::RADIANS);
    Ops.register("ROMAN", MathTrig::ROMAN);
    Ops.register("ROUND", MathTrig::ROUND);
    Ops.register("ROUNDDOWN", MathTrig::ROUNDDOWN);
    Ops.register("ROUNDUP", MathTrig::ROUNDUP);
    Ops.register("SEC", MathTrig::SEC);
    Ops.register("SECH", MathTrig::SECH);
    Ops.register("SERIESSUM", MathTrig::SERIESSUM);
    Ops.register("SIGN", MathTrig::SIGN);
    Ops.register("SIN", MathTrig::SIN);
    Ops.register("SINH", MathTrig::SINH);
    Ops.register("SQRT", MathTrig::SQRT);
    Ops.register("SQRTPI", MathTrig::SQRTPI);
    Ops.register("SUBTOTAL", MathTrig::SUBTOTAL);
    Ops.register("SUM", MathTrig::SUM);
    Ops.register("SUMIF", MathTrig::SUMIF);
    Ops.register("SUMIFS", MathTrig::SUMIFS);
    Ops.register("SUMPRODUCT", MathTrig::SUMPRODUCT);
    Ops.register("SUMSQ", MathTrig::SUMSQ);
    Ops.register("SUMX2MY2", MathTrig::SUMX2MY2);
    Ops.register("SUMX2PY2", MathTrig::SUMX2PY2);
    Ops.register("SUMXMY2", MathTrig::SUMXMY2);
    Ops.register("TAN", MathTrig::TAN);
    Ops.register("TANH", MathTrig::TANH);
    Ops.register("TRUNC", MathTrig::TRUNC);
  }

  private static void registerStatistical() {
    Ops.register("AVEDEV", Statistical::AVEDEV);
    Ops.register("AVERAGE", Statistical::AVERAGE);
    Ops.register("AVERAGEA", Statistical::AVERAGEA);
    Ops.register("AVERAGEIF", Statistical::AVERAGEIF);
    Ops.register("AVERAGEIFS", Statistical::AVERAGEIFS);
    Ops.register("BETA.DIST", Statistical::BETA_DIST);
    Ops.register("BETA.INV", Statistical::BETA_INV);
    Ops.register("BINOM.DIST", Statistical::BINOM_DIST);
    Ops.register("BINOM.DIST.RANGE", Statistical::BINOM_DIST_RANGE);
    Ops.register("BINOM.INV", Statistical::BINOM_INV);
    Ops.register("CHISQ.DIST", Statistical::CHISQ_DIST);
    Ops.register("CHISQ.DIST.RT", Statistical::CHISQ_DIST_RT);
    Ops.register("CHISQ.INV", Statistical::CHISQ_INV);
    Ops.register("CHISQ.INV.RT", Statistical::CHISQ_INV_RT);
    Ops.register("CHISQ.TEST", Statistical::CHISQ_TEST);
    Ops.register("CONFIDENCE.NORM", Statistical::CONFIDENCE_NORM);
    Ops.register("CONFIDENCE.T", Statistical::CONFIDENCE_T);
    Ops.register("CORREL", Statistical::CORREL);
    Ops.register("COUNT", Statistical::COUNT);
    Ops.register("COUNTA", Statistical::COUNTA);
    Ops.register("COUNTBLANK", Statistical::COUNTBLANK);
    Ops.register("COUNTIF", Statistical::COUNTIF);
    Ops.register("COUNTIFS", Statistical::COUNTIFS);
    Ops.register("COVARIANCE.P", Statistical::COVARIANCE_P);
    Ops.register("COVARIANCE.S", Statistical::COVARIANCE_S);
    Ops.register("DEVSQ", Statistical::DEVSQ);
    Ops.register("EXPON.DIST", Statistical::EXPON_DIST);
    Ops.register("F.DIST", Statistical::F_DIST);
    Ops.register("F.DIST.RT", Statistical::F_DIST_RT);
    Ops.register("F.INV", Statistical::F_INV);
    Ops.register("F.INV.RT", Statistical::F_INV_RT);
    Ops.register("F.TEST", Statistical::F_TEST);
    Ops.register("FISHER", Statistical::FISHER);
    Ops.register("FISHERINV", Statistical::FISHERINV);
    Ops.register("FORECAST", Statistical::FORECAST);
    Ops.register("FREQUENCY", Statistical::FREQUENCY);
    Ops.register("GAMMA", Statistical::GAMMA);
    Ops.register("GAMMA.DIST", Statistical::GAMMA_DIST);
    Ops.register("GAMMA.INV", Statistical::GAMMA_INV);
    Ops.register("GAMMALN", Statistical::GAMMALN);
    Ops.register("GAMMALN.PRECISE", Statistical::GAMMALN_PRECISE);
    Ops.register("GAUSS", Statistical::GAUSS);
    Ops.register("GEOMEAN", Statistical::GEOMEAN);
    Ops.register("GROWTH", Statistical::GROWTH);
    Ops.register("HARMEAN", Statistical::HARMEAN);
    Ops.register("HYPGEOM.DIST", Statistical::HYPGEOM_DIST);
    Ops.register("INTERCEPT", Statistical::INTERCEPT);
    Ops.register("KURT", Statistical::KURT);
    Ops.register("LARGE", Statistical::LARGE);
    Ops.register("LINEST", Statistical::LINEST);
    Ops.register("LOGEST", Statistical::LOGEST);
    Ops.register("LOGNORM.DIST", Statistical::LOGNORM_DIST);
    Ops.register("LOGNORM.INV", Statistical::LOGNORM_INV);
    Ops.register("MAX", Statistical::MAX);
    Ops.register("MAXA", Statistical::MAXA);
    Ops.register("MAXIFS", Statistical::MAXIFS);
    Ops.register("MEDIAN", Statistical::MEDIAN);
    Ops.register("MIN", Statistical::MIN);
    Ops.register("MINA", Statistical::MINA);
    Ops.register("MINIFS", Statistical::MINIFS);
    Ops.register("MODE.MULT", Statistical::MODE_MULT);
    Ops.register("MODE.SNGL", Statistical::MODE_SNGL);
    Ops.register("NEGBINOM.DIST", Statistical::NEGBINOM_DIST);
    Ops.register("NORM.DIST", Statistical::NORM_DIST);
    Ops.register("NORM.INV", Statistical::NORM_INV);
    Ops.register("NORM.S.DIST", Statistical::NORM_S_DIST);
    Ops.register("NORM.S.INV", Statistical::NORM_S_INV);
    Ops.register("PEARSON", Statistical::PEARSON);
    Ops.register("PERCENTILE.EXC", Statistical::PERCENTILE_EXC);
    Ops.register("PERCENTILE.INC", Statistical::PERCENTILE_INC);
    Ops.register("PERCENTRANK.EXC", Statistical::PERCENTRANK_EXC);
    Ops.register("PERCENTRANK.INC", Statistical::PERCENTRANK_INC);
    Ops.register("PERMUT", Statistical::PERMUT);
    Ops.register("PERMUTATIONA", Statistical::PERMUTATIONA);
    Ops.register("PHI", Statistical::PHI);
    Ops.register("POISSON.DIST", Statistical::POISSON_DIST);
    Ops.register("PROB", Statistical::PROB);
    Ops.register("QUARTILE.EXC", Statistical::QUARTILE_EXC);
    Ops.register("QUARTILE.INC", Statistical::QUARTILE_INC);
    Ops.register("RANK.AVG", Statistical::RANK_AVG);
    Ops.register("RANK.EQ", Statistical::RANK_EQ);
    Ops.register("ROW", Statistical::ROW);
    Ops.register("RSQ", Statistical::RSQ);
    Ops.register("SKEW", Statistical::SKEW);
    Ops.register("SKEW.P", Statistical::SKEW_P);
    Ops.register("SLOPE", Statistical::SLOPE);
    Ops.register("SMALL", Statistical::SMALL);
    Ops.register("STANDARDIZE", Statistical::STANDARDIZE);
    Ops.register("STDEV.P", Statistical::STDEV_P);
    Ops.register("STDEV.S", Statistical::STDEV_S);
    Ops.register("STDEVA", Statistical::STDEVA);
    Ops.register("STDEVPA", Statistical::STDEVPA);
    Ops.register("STEYX", Statistical::STEYX);
    Ops.register("T.DIST", Statistical::T_DIST);
    Ops.register("T.DIST.2T", Statistical::T_DIST_2T);
    Ops.register("T.DIST.RT", Statistical::T_DIST_RT);
    Ops.register("T.INV", Statistical::T_INV);
    Ops.register("T.INV.2T", Statistical::T_INV_2T);
    Ops.register("T.TEST", Statistical::T_TEST);
    Ops.register("TREND", Statistical::TREND);
    Ops.register("TRIMMEAN", Statistical::TRIMMEAN);
    Ops.register("VAR.P", Statistical::VAR_P);
    Ops.register("VAR.S", Statistical::VAR_S);
    Ops.register("VARA", Statistical::VARA);
    Ops.register("VARPA", Statistical::VARPA);
    Ops.register("WEIBULL.DIST", Statistical::WEIBULL_DIST);
    Ops.register("Z.TEST", Statistical::Z_TEST);
  }

  private static void registerLookupReference() {
    Ops.register("CHOOSE", LookupReference::CHOOSE);
    Ops.register("CHOOSECOLS", LookupReference::CHOOSECOLS);
    Ops.register("CHOOSEROWS", LookupReference::CHOOSEROWS);
    Ops.register("COLUMN", LookupReference::COLUMN);
    Ops.register("COLUMNS", LookupReference::COLUMNS);
    Ops.register("DROP", LookupReference::DROP);
    Ops.register("EXPAND", LookupReference::EXPAND);
    Ops.register("HLOOKUP", LookupReference::HLOOKUP);
    Ops.register("HSTACK", LookupReference::HSTACK);
    Ops.register("INDEX", LookupReference::INDEX);
    Ops.register("LOOKUP", LookupReference::LOOKUP);
    Ops.register("MATCH", LookupReference::MATCH);
    Ops.register("ROWS", LookupReference::ROWS);
    Ops.register("SORT", LookupReference::SORT);
    Ops.register("TAKE", LookupReference::TAKE);
    Ops.register("TRANSPOSE", LookupReference::TRANSPOSE);
    Ops.register("UNIQUE", LookupReference::UNIQUE);
    Ops.register("VLOOKUP", LookupReference::VLOOKUP);
    Ops.register("VSTACK", LookupReference::VSTACK);
  }

  private static void registerDateTime() {
    Ops.register("DATE", DateTime::DATE);
    Ops.register("DATEDIF", DateTime::DATEDIF);
    Ops.register("DATEVALUE", DateTime::DATEVALUE);
    Ops.register("DAY", DateTime::DAY);
    Ops.register("DAYS", DateTime::DAYS);
    Ops.register("DAYS360", DateTime::DAYS360);
    Ops.register("EDATE", DateTime::EDATE);
    Ops.register("EOMONTH", DateTime::EOMONTH);
    Ops.register("HOUR", DateTime::HOUR);
    Ops.register("ISOWEEKNUM", DateTime::ISOWEEKNUM);
    Ops.register("MINUTE", DateTime::MINUTE);
    Ops.register("MONTH", DateTime::MONTH);
    Ops.register("NETWORKDAYS", DateTime::NETWORKDAYS);
    Ops.register("NETWORKDAYS.INTL", DateTime::NETWORKDAYS_INTL);
    Ops.register("SECOND", DateTime::SECOND);
    Ops.register("TIME", DateTime::TIME);
    Ops.register("TIMEVALUE", DateTime::TIMEVALUE);
    Ops.register("WEEKDAY", DateTime::WEEKDAY);
    Ops.register("WEEKNUM", DateTime::WEEKNUM);
    Ops.register("WORKDAY", DateTime::WORKDAY);
    Ops.register("WORKDAY.INTL", DateTime::WORKDAY_INTL);
    Ops.register("YEAR", DateTime::YEAR);
    Ops.register("YEARFRAC", DateTime::YEARFRAC);
  }

  private static void registerText() {
    Ops.register("CHAR", Text::CHAR);
    Ops.register("CLEAN", Text::CLEAN);
    Ops.register("CODE", Text::CODE);
    Ops.register("CONCAT", Text::CONCATENATE);
    Ops.register("CONCATENATE", Text::CONCATENATE);
    Ops.register("EXACT", Text::EXACT);
    Ops.register("FIND", Text::FIND);
    Ops.register("FIXED", Text::FIXED);
    Ops.register("LEFT", Text::LEFT);
    Ops.register("LEN", Text::LEN);
    Ops.register("LOWER", Text::LOWER);
    Ops.register("MID", Text::MID);
    Ops.register("NUMBERVALUE", Text::NUMBERVALUE);
    Ops.register("PROPER", Text::PROPER);
    Ops.register("REPLACE", Text::REPLACE);
    Ops.register("REPT", Text::REPT);
    Ops.register("RIGHT", Text::RIGHT);
    Ops.register("SEARCH", Text::SEARCH);
    Ops.register("SUBSTITUTE", Text::SUBSTITUTE);
    Ops.register("TEXT", Text::TEXT);
    Ops.register("T", Text::T);
    Ops.register("DOLLAR", Text::DOLLAR);
    Ops.register("TEXTJOIN", Text::TEXTJOIN);
    Ops.register("TRIM", Text::TRIM);
    Ops.register("UNICHAR", Text::UNICHAR);
    Ops.register("UNICODE", Text::UNICODE);
    Ops.register("UPPER", Text::UPPER);
    Ops.register("VALUE", Text::VALUE);
  }

  private static void registerDatabase() {
    Ops.register("DAVERAGE", Database::DAVERAGE);
    Ops.register("DCOUNT", Database::DCOUNT);
    Ops.register("DCOUNTA", Database::DCOUNTA);
    Ops.register("DGET", Database::DGET);
    Ops.register("DMAX", Database::DMAX);
    Ops.register("DMIN", Database::DMIN);
    Ops.register("DPRODUCT", Database::DPRODUCT);
    Ops.register("DSTDEV", Database::DSTDEV);
    Ops.register("DSTDEVP", Database::DSTDEVP);
    Ops.register("DSUM", Database::DSUM);
    Ops.register("DVAR", Database::DVAR);
    Ops.register("DVARP", Database::DVARP);
  }

  private static void registerEngineering() {
    Ops.register("BESSELI", Engineering::BESSELI);
    Ops.register("BESSELJ", Engineering::BESSELJ);
    Ops.register("BESSELK", Engineering::BESSELK);
    Ops.register("BESSELY", Engineering::BESSELY);
    Ops.register("BIN2DEC", Engineering::BIN2DEC);
    Ops.register("BIN2HEX", Engineering::BIN2HEX);
    Ops.register("BIN2OCT", Engineering::BIN2OCT);
    Ops.register("BITAND", Engineering::BITAND);
    Ops.register("BITLSHIFT", Engineering::BITLSHIFT);
    Ops.register("BITOR", Engineering::BITOR);
    Ops.register("BITRSHIFT", Engineering::BITRSHIFT);
    Ops.register("BITXOR", Engineering::BITXOR);
    Ops.register("COMPLEX", Engineering::COMPLEX);
    Ops.register("CONVERT", Engineering::CONVERT);
    Ops.register("DEC2BIN", Engineering::DEC2BIN);
    Ops.register("DEC2HEX", Engineering::DEC2HEX);
    Ops.register("DEC2OCT", Engineering::DEC2OCT);
    Ops.register("DELTA", Engineering::DELTA);
    Ops.register("ERF", Engineering::ERF);
    Ops.register("ERFC", Engineering::ERFC);
    Ops.register("GESTEP", Engineering::GESTEP);
    Ops.register("HEX2BIN", Engineering::HEX2BIN);
    Ops.register("HEX2DEC", Engineering::HEX2DEC);
    Ops.register("HEX2OCT", Engineering::HEX2OCT);
    Ops.register("IMABS", Engineering::IMABS);
    Ops.register("IMAGINARY", Engineering::IMAGINARY);
    Ops.register("IMARGUMENT", Engineering::IMARGUMENT);
    Ops.register("IMCONJUGATE", Engineering::IMCONJUGATE);
    Ops.register("IMCOS", Engineering::IMCOS);
    Ops.register("IMCOSH", Engineering::IMCOSH);
    Ops.register("IMCOT", Engineering::IMCOT);
    Ops.register("IMCSC", Engineering::IMCSC);
    Ops.register("IMCSCH", Engineering::IMCSCH);
    Ops.register("IMDIV", Engineering::IMDIV);
    Ops.register("IMEXP", Engineering::IMEXP);
    Ops.register("IMLN", Engineering::IMLN);
    Ops.register("IMLOG10", Engineering::IMLOG10);
    Ops.register("IMLOG2", Engineering::IMLOG2);
    Ops.register("IMPOWER", Engineering::IMPOWER);
    Ops.register("IMPRODUCT", Engineering::IMPRODUCT);
    Ops.register("IMREAL", Engineering::IMREAL);
    Ops.register("IMSEC", Engineering::IMSEC);
    Ops.register("IMSECH", Engineering::IMSECH);
    Ops.register("IMSIN", Engineering::IMSIN);
    Ops.register("IMSINH", Engineering::IMSINH);
    Ops.register("IMSQRT", Engineering::IMSQRT);
    Ops.register("IMSUB", Engineering::IMSUB);
    Ops.register("IMSUM", Engineering::IMSUM);
    Ops.register("IMTAN", Engineering::IMTAN);
    Ops.register("OCT2BIN", Engineering::OCT2BIN);
    Ops.register("OCT2DEC", Engineering::OCT2DEC);
    Ops.register("OCT2HEX", Engineering::OCT2HEX);
  }

  private static void registerFinancial() {
    Ops.register("ACCRINT", Financial::ACCRINT);
    Ops.register("COUPDAYS", Financial::COUPDAYS);
    Ops.register("CUMIPMT", Financial::CUMIPMT);
    Ops.register("CUMPRINC", Financial::CUMPRINC);
    Ops.register("DB", Financial::DB);
    Ops.register("DDB", Financial::DDB);
    Ops.register("DISC", Financial::DISC);
    Ops.register("DOLLARDE", Financial::DOLLARDE);
    Ops.register("DOLLARFR", Financial::DOLLARFR);
    Ops.register("EFFECT", Financial::EFFECT);
    Ops.register("FV", Financial::FV);
    Ops.register("FVSCHEDULE", Financial::FVSCHEDULE);
    Ops.register("IPMT", Financial::IPMT);
    Ops.register("IRR", Financial::IRR);
    Ops.register("ISPMT", Financial::ISPMT);
    Ops.register("MIRR", Financial::MIRR);
    Ops.register("NPER", Financial::NPER);
    Ops.register("NPV", Financial::NPV);
    Ops.register("NOMINAL", Financial::NOMINAL);
    Ops.register("PDURATION", Financial::PDURATION);
    Ops.register("PMT", Financial::PMT);
    Ops.register("PPMT", Financial::PPMT);
    Ops.register("PRICEDISC", Financial::PRICEDISC);
    Ops.register("PV", Financial::PV);
    Ops.register("RATE", Financial::RATE);
    Ops.register("RRI", Financial::RRI);
    Ops.register("SLN", Financial::SLN);
    Ops.register("SYD", Financial::SYD);
    Ops.register("TBILLEQ", Financial::TBILLEQ);
    Ops.register("TBILLPRICE", Financial::TBILLPRICE);
    Ops.register("TBILLYIELD", Financial::TBILLYIELD);
    Ops.register("XIRR", Financial::XIRR);
    Ops.register("XNPV", Financial::XNPV);
  }

  /** The compatibility aliases of compatibility.js. */
  private static void registerCompatibility() {
    Ops.register("BETADIST", Statistical::BETA_DIST);
    Ops.register("BETAINV", Statistical::BETA_INV);
    Ops.register("BINOMDIST", Statistical::BINOM_DIST);
    Ops.register("BINOMDIST.RANGE", Statistical::BINOM_DIST_RANGE);
    Ops.register("CEILINGMATH", MathTrig::CEILING_MATH);
    Ops.register("CEILINGPRECISE", MathTrig::CEILING_PRECISE);
    Ops.register("CHIDIST", Statistical::CHISQ_DIST);
    Ops.register("CHIDIST.RT", Statistical::CHISQ_DIST_RT);
    Ops.register("CHIDISTRT", Statistical::CHISQ_DIST_RT);
    Ops.register("CHIINV", Statistical::CHISQ_INV);
    Ops.register("CHIINV.RT", Statistical::CHISQ_INV_RT);
    Ops.register("CHIINVRT", Statistical::CHISQ_INV_RT);
    Ops.register("CHITEST", Statistical::CHISQ_TEST);
    Ops.register("COVAR", Statistical::COVARIANCE_P);
    Ops.register("COVARIANCEP", Statistical::COVARIANCE_P);
    Ops.register("COVARIANCES", Statistical::COVARIANCE_S);
    Ops.register("CRITBINOM", Statistical::BINOM_INV);
    Ops.register("EXPONDIST", Statistical::EXPON_DIST);
    Ops.register("FDIST", Statistical::F_DIST);
    Ops.register("FDIST.RT", Statistical::F_DIST_RT);
    Ops.register("FDISTRT", Statistical::F_DIST_RT);
    Ops.register("FINV", Statistical::F_INV);
    Ops.register("FINV.RT", Statistical::F_INV_RT);
    Ops.register("FINVRT", Statistical::F_INV_RT);
    Ops.register("FLOORMATH", MathTrig::FLOOR_MATH);
    Ops.register("FLOORPRECISE", MathTrig::FLOOR_PRECISE);
    Ops.register("FTEST", Statistical::F_TEST);
    Ops.register("GAMMADIST", Statistical::GAMMA_DIST);
    Ops.register("GAMMAINV", Statistical::GAMMA_INV);
    Ops.register("GAMMALNPRECISE", Statistical::GAMMALN_PRECISE);
    Ops.register("HYPGEOMDIST", Statistical::HYPGEOM_DIST);
    Ops.register("LOGINV", Statistical::LOGNORM_INV);
    Ops.register("LOGNORMDIST", Statistical::LOGNORM_DIST);
    Ops.register("LOGNORMINV", Statistical::LOGNORM_INV);
    Ops.register("MODEMULT", Statistical::MODE_MULT);
    Ops.register("MODESNGL", Statistical::MODE_SNGL);
    Ops.register("NEGBINOMDIST", Statistical::NEGBINOM_DIST);
    Ops.register("NETWORKDAYSINTL", DateTime::NETWORKDAYS_INTL);
    Ops.register("NORMDIST", Statistical::NORM_DIST);
    Ops.register("NORMINV", Statistical::NORM_INV);
    Ops.register("NORMSDIST", Statistical::NORM_S_DIST);
    Ops.register("NORMSINV", Statistical::NORM_S_INV);
    Ops.register("PERCENTILEEXC", Statistical::PERCENTILE_EXC);
    Ops.register("PERCENTILEINC", Statistical::PERCENTILE_INC);
    Ops.register("PERCENTRANKEXC", Statistical::PERCENTRANK_EXC);
    Ops.register("PERCENTRANKINC", Statistical::PERCENTRANK_INC);
    Ops.register("POISSONDIST", Statistical::POISSON_DIST);
    Ops.register("QUARTILEEXC", Statistical::QUARTILE_EXC);
    Ops.register("QUARTILEINC", Statistical::QUARTILE_INC);
    Ops.register("RANKAVG", Statistical::RANK_AVG);
    Ops.register("RANKEQ", Statistical::RANK_EQ);
    Ops.register("SKEWP", Statistical::SKEW_P);
    Ops.register("STDEVP", Statistical::STDEV_P);
    Ops.register("STDEVS", Statistical::STDEV_S);
    Ops.register("TDIST", Statistical::T_DIST);
    Ops.register("TDIST.2T", Statistical::T_DIST_2T);
    Ops.register("TDIST.RT", Statistical::T_DIST_RT);
    Ops.register("TDISTRT", Statistical::T_DIST_RT);
    Ops.register("TINV", Statistical::T_INV);
    Ops.register("TINV.2T", Statistical::T_INV_2T);
    Ops.register("TTEST", Statistical::T_TEST);
    Ops.register("VARP", Statistical::VAR_P);
    Ops.register("VARS", Statistical::VAR_S);
    Ops.register("WEIBULLDIST", Statistical::WEIBULL_DIST);
    Ops.register("WORKDAYINTL", DateTime::WORKDAY_INTL);
    Ops.register("ZTEST", Statistical::Z_TEST);
  }

  private static double asDouble(Object value) {
    return value == null ? Double.NaN : org.formulajs.js.Js.toNumber(value);
  }
}
