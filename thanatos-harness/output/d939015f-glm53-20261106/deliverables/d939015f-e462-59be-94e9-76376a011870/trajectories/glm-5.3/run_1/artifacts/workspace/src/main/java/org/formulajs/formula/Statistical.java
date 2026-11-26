/*
  The statistical functions of statistical.js.

  Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs), MIT licensed.

  Parts of this file are ports of jStat 1.9.6, copyright (c) 2012 jStat contributors, MIT licensed.
*/

package org.formulajs.formula;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsError;
import org.formulajs.js.JsException;
import org.formulajs.js.Num;
import org.formulajs.js.Undefined;
import org.formulajs.js.V8Math;

/** The statistical functions of statistical.js, and the members of its namespace exports. */
public final class Statistical {
  private Statistical() {}

  private static final double SQRT2PI = 2.5066282746310002;

  /** AVEDEV. */
  public static Object AVEDEV(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    List<Object> defined = new ArrayList<>();
    for (Object el : flatArguments) {
      if (Common.isDefined(el)) {
        defined.add(el);
      }
    }
    if (defined.isEmpty()) {
      return Errors.NUM;
    }
    Object range = Common.parseNumberArray(defined);
    if (range instanceof JsError) {
      return range;
    }
    List<Object> values = (List<Object>) range;
    // jStat(range).subtract(jStat.mean(range)).abs()[0]
    double mean = JStat.mean(values);
    double[] deviations = new double[values.size()];
    for (int i = 0; i < values.size(); i++) {
      deviations[i] = Js.abs(Js.minus(JStat.number(values, i), mean));
    }
    double sum = 0;
    for (int i = deviations.length - 1; i >= 0; i--) {
      sum = Js.plus(sum, deviations[i]);
    }
    return Js.divide(sum, values.size());
  }

  /** AVERAGE. */
  public static Object AVERAGE(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    List<Object> defined = new ArrayList<>();
    for (Object el : flatArguments) {
      if (Common.isDefined(el)) {
        defined.add(el);
      }
    }
    if (defined.isEmpty()) {
      return Errors.DIV0;
    }
    Object someError = Common.anyError(defined.toArray());
    if (someError != null) {
      return someError;
    }
    List<Object> range = Common.numbers(defined.toArray());
    double sum = 0;
    double count = 0;
    for (Object el : range) {
      sum = Js.plus(sum, Js.toNumber(el));
      count = Js.plus(count, 1);
    }
    double result = Js.divide(sum, count);
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** AVERAGEA. */
  public static Object AVERAGEA(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    List<Object> defined = new ArrayList<>();
    for (Object el : flatArguments) {
      if (Common.isDefined(el)) {
        defined.add(el);
      }
    }
    if (defined.isEmpty()) {
      return Errors.DIV0;
    }
    Object someError = Common.anyError(defined.toArray());
    if (someError != null) {
      return someError;
    }
    List<Object> range = defined;
    double sum = 0;
    double count = 0;
    for (Object el : range) {
      if (Js.isNumber(el)) {
        sum = Js.plus(sum, Js.toNumber(el));
      }
      if (Boolean.TRUE.equals(el)) {
        sum = Js.plus(sum, 1);
      }
      if (el != null) {
        count = Js.plus(count, 1);
      }
    }
    double result = Js.divide(sum, count);
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** AVERAGEIF. */
  public static Object AVERAGEIF(Object[] args) {
    if (args.length <= 1) {
      return Errors.NA;
    }
    Object rangeValue = arg(args, 0);
    Object criteria = arg(args, 1);
    Object averageRangeValue = args.length > 2 ? args[2] : Undefined.VALUE;
    if (!Js.toBoolean(averageRangeValue)) {
      averageRangeValue = rangeValue;
    }
    List<Object> flatAverageRange = Common.flatten(new Object[] {averageRangeValue});
    List<Object> flatAverageRangeDefined = new ArrayList<>();
    for (Object el : flatAverageRange) {
      if (Common.isDefined(el)) {
        flatAverageRangeDefined.add(el);
      }
    }
    Object averageRange = Common.parseNumberArray(flatAverageRangeDefined);
    List<Object> range = Common.flatten(new Object[] {rangeValue});
    if (averageRange instanceof JsError) {
      return averageRange;
    }
    List<Object> averageRangeValues = (List<Object>) averageRange;
    double averageCount = 0;
    double result = 0;
    boolean isWildcard = criteria == null || criteria instanceof Undefined || "*".equals(criteria);
    List<CriteriaEval.Token> tokenizedCriteria =
        isWildcard ? null : CriteriaEval.parse(Js.toString(criteria));
    for (int i = 0; i < range.size(); i++) {
      Object value = range.get(i);
      if (isWildcard) {
        result = Js.plus(result, Js.toNumber(Js.element(averageRangeValues, i)));
        averageCount = Js.plus(averageCount, 1);
      } else {
        List<CriteriaEval.Token> tokens = new ArrayList<>();
        tokens.add(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL));
        tokens.addAll(tokenizedCriteria);
        if (CriteriaEval.compute(tokens)) {
          result = Js.plus(result, Js.toNumber(Js.element(averageRangeValues, i)));
          averageCount = Js.plus(averageCount, 1);
        }
      }
    }
    return Js.divide(result, averageCount);
  }

  /** AVERAGEIFS. */
  public static Object AVERAGEIFS(Object[] args) {
    Object applied = Common.applyCriteria(args);
    // values.reduce((acc, value) => acc + value, 0)
    if (!(applied instanceof List)) {
      throw JsException.type("values.reduce is not a function");
    }
    List<Object> values = (List<Object>) applied;
    double result = 0;
    for (Object value : values) {
      result = Js.plus(result, Js.toNumber(value));
    }
    double average = Js.divide(result, values.size());
    return Double.isNaN(average) ? 0.0 : average;
  }

  /** BETA.DIST. */
  public static Object BETA_DIST(Object[] args) {
    if (args.length < 4) {
      return Errors.VALUE;
    }
    Object x = arg(args, 0);
    Object alpha = arg(args, 1);
    Object beta = arg(args, 2);
    Object cumulative = arg(args, 3);
    Object a = args.length > 4 ? args[4] : Undefined.VALUE;
    Object b = args.length > 5 ? args[5] : Undefined.VALUE;
    if (a instanceof Undefined) {
      a = 0.0;
    }
    if (b instanceof Undefined) {
      b = 1.0;
    }
    x = Common.parseNumber(x);
    alpha = Common.parseNumber(alpha);
    beta = Common.parseNumber(beta);
    a = Common.parseNumber(a);
    b = Common.parseNumber(b);
    if (Common.anyIsError(x, alpha, beta, a, b)) {
      return Errors.VALUE;
    }
    double xd = Js.toNumber(x);
    double ad = Js.toNumber(a);
    double bd = Js.toNumber(b);
    xd = Js.divide(Js.minus(xd, ad), Js.minus(bd, ad));
    return Js.toBoolean(cumulative)
        ? JStat.Beta.cdf(xd, Js.toNumber(alpha), Js.toNumber(beta))
        : JStat.Beta.pdf(xd, Js.toNumber(alpha), Js.toNumber(beta));
  }

  /** BETA.INV. */
  public static Object BETA_INV(Object[] args) {
    Object probability = arg(args, 0);
    Object alpha = arg(args, 1);
    Object beta = arg(args, 2);
    Object a = args.length > 3 ? args[3] : Undefined.VALUE;
    Object b = args.length > 4 ? args[4] : Undefined.VALUE;
    if (a instanceof Undefined) {
      a = 0.0;
    }
    if (b instanceof Undefined) {
      b = 1.0;
    }
    probability = Common.parseNumber(probability);
    alpha = Common.parseNumber(alpha);
    beta = Common.parseNumber(beta);
    a = Common.parseNumber(a);
    b = Common.parseNumber(b);
    if (Common.anyIsError(probability, alpha, beta, a, b)) {
      return Errors.VALUE;
    }
    double ad = Js.toNumber(a);
    double bd = Js.toNumber(b);
    return Js.plus(
        Js.times(
            JStat.Beta.inv(Js.toNumber(probability), Js.toNumber(alpha), Js.toNumber(beta)),
            Js.minus(bd, ad)),
        ad);
  }

  /** BINOM.DIST. */
  public static Object BINOM_DIST(Object[] args) {
    Object numberS = Common.parseNumber(arg(args, 0));
    Object trials = Common.parseNumber(arg(args, 1));
    Object probabilityS = Common.parseNumber(arg(args, 2));
    Object cumulative = Common.parseNumber(arg(args, 3));
    if (Common.anyIsError(numberS, trials, probabilityS, cumulative)) {
      return Errors.VALUE;
    }
    return Js.toBoolean(cumulative)
        ? JStat.Binomial.cdf(asDouble(numberS), asDouble(trials), asDouble(probabilityS))
        : JStat.Binomial.pdf(asDouble(numberS), asDouble(trials), asDouble(probabilityS));
  }

  /** BINOM.DIST.RANGE. */
  public static Object BINOM_DIST_RANGE(Object[] args) {
    Object trialsValue = arg(args, 0);
    Object probabilitySValue = arg(args, 1);
    Object numberSValue = arg(args, 2);
    Object numberS2Value = args.length > 3 ? args[3] : Undefined.VALUE;
    if (numberS2Value instanceof Undefined) {
      numberS2Value = numberSValue;
    }
    Object trials = Common.parseNumber(trialsValue);
    Object probabilityS = Common.parseNumber(probabilitySValue);
    Object numberS = Common.parseNumber(numberSValue);
    Object numberS2 = Common.parseNumber(numberS2Value);
    if (Common.anyIsError(trials, probabilityS, numberS, numberS2)) {
      return Errors.VALUE;
    }
    double result = 0;
    double p = asDouble(probabilityS);
    for (double i = asDouble(numberS); i <= asDouble(numberS2); i = Js.plus(i, 1)) {
      Object combin = MathTrig.COMBIN(new Object[] {trials, i});
      result =
          Js.plus(
              result,
              Js.times(
                  Js.times(Js.toNumber(combin), V8Math.pow(p, i)),
                  V8Math.pow(Js.minus(1, p), Js.minus(asDouble(trials), i))));
    }
    return result;
  }

  /** BINOM.INV. */
  public static Object BINOM_INV(Object[] args) {
    Object trials = Common.parseNumber(arg(args, 0));
    Object probabilityS = Common.parseNumber(arg(args, 1));
    Object alpha = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(trials, probabilityS, alpha)) {
      return Errors.VALUE;
    }
    double x = 0;
    while (x <= asDouble(trials)) {
      if (JStat.Binomial.cdf(x, asDouble(trials), asDouble(probabilityS)) >= asDouble(alpha)) {
        return x;
      }
      x = Js.plus(x, 1);
    }
    return Undefined.VALUE;
  }

  /** CHISQ.DIST. */
  public static Object CHISQ_DIST(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object degFreedom = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(x, degFreedom)) {
      return Errors.VALUE;
    }
    return Js.toBoolean(arg(args, 2))
        ? JStat.Chisquare.cdf(asDouble(x), asDouble(degFreedom))
        : JStat.Chisquare.pdf(asDouble(x), asDouble(degFreedom));
  }

  /** CHISQ.DIST.RT. */
  public static Object CHISQ_DIST_RT(Object[] args) {
    Object x = arg(args, 0);
    Object degFreedom = arg(args, 1);
    if (toInt32(!Js.toBoolean(x)) != 0 || toInt32(!Js.toBoolean(degFreedom)) != 0) {
      return Errors.NA;
    }
    if (Js.lessThan(x, 1.0)
        || Js.greaterThan(degFreedom, V8Math.pow(10, 10))) {
      return Errors.NUM;
    }
    if (!Js.isNumber(x) || !Js.isNumber(degFreedom)) {
      return Errors.VALUE;
    }
    return Js.minus(1, JStat.Chisquare.cdf(asDouble(x), asDouble(degFreedom)));
  }

  /** CHISQ.INV. */
  public static Object CHISQ_INV(Object[] args) {
    Object probability = Common.parseNumber(arg(args, 0));
    Object degFreedom = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(probability, degFreedom)) {
      return Errors.VALUE;
    }
    return JStat.Chisquare.inv(asDouble(probability), asDouble(degFreedom));
  }

  /** CHISQ.INV.RT. */
  public static Object CHISQ_INV_RT(Object[] args) {
    Object probability = arg(args, 0);
    Object degFreedom = arg(args, 1);
    if (toInt32(!Js.toBoolean(probability)) != 0 || toInt32(!Js.toBoolean(degFreedom)) != 0) {
      return Errors.NA;
    }
    if (Js.lessThan(probability, 0.0)
        || Js.greaterThan(probability, 1.0)
        || Js.lessThan(degFreedom, 1.0)
        || Js.greaterThan(degFreedom, V8Math.pow(10, 10))) {
      return Errors.NUM;
    }
    if (!Js.isNumber(probability) || !Js.isNumber(degFreedom)) {
      return Errors.VALUE;
    }
    return JStat.Chisquare.inv(Js.minus(1.0, asDouble(probability)), asDouble(degFreedom));
  }

  /** CHISQ.TEST. */
  public static Object CHISQ_TEST(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object actualRangeValue = arg(args, 0);
    Object expectedRangeValue = arg(args, 1);
    if (!(actualRangeValue instanceof List) || !(expectedRangeValue instanceof List)) {
      return Errors.VALUE;
    }
    List<Object> actualRange = (List<Object>) actualRangeValue;
    List<Object> expectedRange = (List<Object>) expectedRangeValue;
    if (actualRange.size() != expectedRange.size()) {
      return Errors.VALUE;
    }
    Object firstActual = Js.element(actualRange, 0);
    Object firstExpected = Js.element(expectedRange, 0);
    if (Js.toBoolean(firstActual)
        && Js.toBoolean(firstExpected)
        && firstActual instanceof List
        && firstExpected instanceof List
        && ((List<?>) firstActual).size() != ((List<?>) firstExpected).size()) {
      return Errors.VALUE;
    }
    int row = actualRange.size();
    for (int i = 0; i < row; i++) {
      if (!(actualRange.get(i) instanceof List)) {
        JsArray replacement = new JsArray(1);
        replacement.add(actualRange.get(i));
        actualRange.set(i, replacement);
      }
      if (!(expectedRange.get(i) instanceof List)) {
        JsArray replacement = new JsArray(1);
        replacement.add(expectedRange.get(i));
        expectedRange.set(i, replacement);
      }
    }
    Object rowZero = actualRange.get(0);
    double col = lengthAsDouble(rowZero);
    double dof = col == 1 ? row - 1 : Js.times(row - 1, col - 1);
    double xsqr = 0;
    double pi = Math.PI;
    for (int i = 0; i < row; i++) {
      List<Object> actualRow = (List<Object>) actualRange.get(i);
      List<Object> expectedRow = (List<Object>) expectedRange.get(i);
      for (int j = 0; Js.lessThan((double) j, col); j++) {
        double actual = Js.toNumber(Js.element(actualRow, j));
        double expected = Js.toNumber(Js.element(expectedRow, j));
        xsqr =
            Js.plus(
                xsqr,
                Js.divide(
                    V8Math.pow(Js.minus(actual, expected), 2), expected));
      }
    }
    double p = V8Math.exp(Js.times(-0.5, xsqr));
    double k = dof;
    if (dof % 2 == 1) {
      p = Js.times(p, Math.sqrt(Js.divide(Js.times(2, xsqr), pi)));
    }
    while (k >= 2) {
      p = Js.times(Js.divide(p, k), xsqr);
      k = k - 2;
    }
    double t = p;
    double a = dof;
    while (t > 0.0000000001 * p) {
      a = a + 2;
      t = Js.times(Js.divide(t, a), xsqr);
      p = Js.plus(p, t);
    }
    return Js.divide(Js.round(Js.times(Js.minus(1, p), 1000000)), 1000000);
  }

  /** CONFIDENCE.NORM. */
  public static Object CONFIDENCE_NORM(Object[] args) {
    Object alpha = Common.parseNumber(arg(args, 0));
    Object standardDev = Common.parseNumber(arg(args, 1));
    Object size = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(alpha, standardDev, size)) {
      return Errors.VALUE;
    }
    return Js.minus(JStat.normalci(1, asDouble(alpha), asDouble(standardDev), asDouble(size))[1], 1);
  }

  /** CONFIDENCE.T. */
  public static Object CONFIDENCE_T(Object[] args) {
    Object alpha = Common.parseNumber(arg(args, 0));
    Object standardDev = Common.parseNumber(arg(args, 1));
    Object size = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(alpha, standardDev, size)) {
      return Errors.VALUE;
    }
    return Js.minus(JStat.tci(1, asDouble(alpha), asDouble(standardDev), asDouble(size))[1], 1);
  }

  /** CORREL. */
  public static Object CORREL(Object[] args) {
    Object array1 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object array2 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    return JStat.corrcoeff((List<Object>) array1, (List<Object>) array2);
  }

  /** COUNT. */
  public static Object COUNT(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    return (double) Common.numbers(flatArguments.toArray()).size();
  }

  /** COUNTA. */
  public static Object COUNTA(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    return Js.minus(flatArguments.size(), Js.toNumber(COUNTBLANK(flatArguments.toArray())));
  }

  /** COUNTBLANK. */
  public static Object COUNTBLANK(Object[] args) {
    List<Object> range = Common.flatten(args);
    double blanks = 0;
    for (Object element : range) {
      if (element == null || element instanceof Undefined || "".equals(element)) {
        blanks = Js.plus(blanks, 1);
      }
    }
    return blanks;
  }

  /** COUNTIF. */
  public static Object COUNTIF(Object[] args) {
    List<Object> range = Common.flatten(new Object[] {arg(args, 0)});
    Object criteria = arg(args, 1);
    boolean isWildcard = criteria == null || criteria instanceof Undefined || "*".equals(criteria);
    if (isWildcard) {
      return (double) range.size();
    }
    double matches = 0;
    List<CriteriaEval.Token> tokenizedCriteria = CriteriaEval.parse(Js.toString(criteria));
    for (Object value : range) {
      List<CriteriaEval.Token> tokens = new ArrayList<>();
      tokens.add(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL));
      tokens.addAll(tokenizedCriteria);
      if (CriteriaEval.compute(tokens)) {
        matches = Js.plus(matches, 1);
      }
    }
    return matches;
  }

  /** COUNTIFS. */
  public static Object COUNTIFS(Object[] args) {
    List<Object> all = Common.argsToArray(args);
    List<Object> firstRange = Common.flatten(new Object[] {Js.element(all, 0)});
    List<Object> results = new ArrayList<>(firstRange.size());
    for (int i = 0; i < firstRange.size(); i++) {
      results.add(Boolean.TRUE);
    }
    for (int i = 0; i < all.size(); i += 2) {
      List<Object> range = Common.flatten(new Object[] {all.get(i)});
      Object criteria = i + 1 < all.size() ? all.get(i + 1) : Undefined.VALUE;
      boolean isWildcard =
          criteria == null || criteria instanceof Undefined || "*".equals(criteria);
      if (!isWildcard) {
        List<CriteriaEval.Token> tokenizedCriteria = CriteriaEval.parse(Js.toString(criteria));
        for (int j = 0; j < range.size(); j++) {
          Object value = range.get(j);
          List<CriteriaEval.Token> tokens = new ArrayList<>();
          tokens.add(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL));
          tokens.addAll(tokenizedCriteria);
          // results[j] = results[j] && compute(tokens), which may write past the end.
          Object previous = j < results.size() ? results.get(j) : Undefined.VALUE;
          Object updated =
              Js.toBoolean(previous) ? (Object) CriteriaEval.compute(tokens) : previous;
          while (results.size() < j) {
            results.add(Undefined.VALUE);
          }
          if (j < results.size()) {
            results.set(j, updated);
          } else {
            results.add(updated);
          }
        }
      }
    }
    double result = 0;
    for (Object el : results) {
      if (Js.toBoolean(el)) {
        result = Js.plus(result, 1);
      }
    }
    return result;
  }

  /** COVARIANCE.P. */
  public static Object COVARIANCE_P(Object[] args) {
    Object array1 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object array2 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    List<Object> first = (List<Object>) array1;
    List<Object> second = (List<Object>) array2;
    double mean1 = JStat.mean(first);
    double mean2 = JStat.mean(second);
    double result = 0;
    for (int i = 0; i < first.size(); i++) {
      result =
          Js.plus(
              result,
              Js.times(
                  Js.minus(JStat.number(first, i), mean1),
                  Js.minus(JStat.number(second, i), mean2)));
    }
    return Js.divide(result, first.size());
  }

  /** COVARIANCE.S. */
  public static Object COVARIANCE_S(Object[] args) {
    Object array1 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object array2 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    return JStat.covariance((List<Object>) array1, (List<Object>) array2);
  }

  /** DEVSQ. */
  public static Object DEVSQ(Object[] args) {
    Object range = Common.parseNumberArray(Common.flatten(args));
    if (range instanceof JsError) {
      return range;
    }
    List<Object> values = (List<Object>) range;
    double mean = JStat.mean(values);
    double result = 0;
    for (int i = 0; i < values.size(); i++) {
      result = Js.plus(result, V8Math.pow(Js.minus(JStat.number(values, i), mean), 2));
    }
    return result;
  }

  /** EXPON.DIST. */
  public static Object EXPON_DIST(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object lambda = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(x, lambda)) {
      return Errors.VALUE;
    }
    return Js.toBoolean(arg(args, 2))
        ? JStat.Exponential.cdf(asDouble(x), asDouble(lambda))
        : JStat.Exponential.pdf(asDouble(x), asDouble(lambda));
  }

  /** F.DIST. */
  public static Object F_DIST(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object degFreedom1 = Common.parseNumber(arg(args, 1));
    Object degFreedom2 = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(x, degFreedom1, degFreedom2)) {
      return Errors.VALUE;
    }
    return Js.toBoolean(arg(args, 3))
        ? JStat.CentralF.cdf(asDouble(x), asDouble(degFreedom1), asDouble(degFreedom2))
        : JStat.CentralF.pdf(asDouble(x), asDouble(degFreedom1), asDouble(degFreedom2));
  }

  /** F.DIST.RT. */
  public static Object F_DIST_RT(Object[] args) {
    if (args.length != 3) {
      return Errors.NA;
    }
    Object x = arg(args, 0);
    Object degFreedom1 = arg(args, 1);
    Object degFreedom2 = arg(args, 2);
    if (Js.lessThan(x, 0.0)
        || Js.lessThan(degFreedom1, 1.0)
        || Js.lessThan(degFreedom2, 1.0)) {
      return Errors.NUM;
    }
    if (!Js.isNumber(x) || !Js.isNumber(degFreedom1) || !Js.isNumber(degFreedom2)) {
      return Errors.VALUE;
    }
    return Js.minus(1, JStat.CentralF.cdf(asDouble(x), asDouble(degFreedom1), asDouble(degFreedom2)));
  }

  /** F.INV. */
  public static Object F_INV(Object[] args) {
    Object probability = Common.parseNumber(arg(args, 0));
    Object degFreedom1 = Common.parseNumber(arg(args, 1));
    Object degFreedom2 = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(probability, degFreedom1, degFreedom2)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(asDouble(probability), 0.0)
        || Js.greaterThan(asDouble(probability), 1.0)) {
      return Errors.NUM;
    }
    return JStat.CentralF.inv(
        asDouble(probability), asDouble(degFreedom1), asDouble(degFreedom2));
  }

  /** F.INV.RT. */
  public static Object F_INV_RT(Object[] args) {
    if (args.length != 3) {
      return Errors.NA;
    }
    Object probability = arg(args, 0);
    Object degFreedom1 = arg(args, 1);
    Object degFreedom2 = arg(args, 2);
    if (Js.lessThan(probability, 0.0)
        || Js.greaterThan(probability, 1.0)
        || Js.lessThan(degFreedom1, 1.0)
        || Js.greaterThan(degFreedom1, V8Math.pow(10, 10))
        || Js.lessThan(degFreedom2, 1.0)
        || Js.greaterThan(degFreedom2, V8Math.pow(10, 10))) {
      return Errors.NUM;
    }
    if (!Js.isNumber(probability)
        || !Js.isNumber(degFreedom1)
        || !Js.isNumber(degFreedom2)) {
      return Errors.VALUE;
    }
    return JStat.CentralF.inv(
        Js.minus(1.0, asDouble(probability)), asDouble(degFreedom1), asDouble(degFreedom2));
  }

  /** F.TEST. */
  public static Object F_TEST(Object[] args) {
    Object array1Value = arg(args, 0);
    Object array2Value = arg(args, 1);
    if (!Js.toBoolean(array1Value) || !Js.toBoolean(array2Value)) {
      return Errors.NA;
    }
    if (!(array1Value instanceof List) || !(array2Value instanceof List)) {
      return Errors.NA;
    }
    List<Object> array1 = (List<Object>) array1Value;
    List<Object> array2 = (List<Object>) array2Value;
    if (array1.size() < 2 || array2.size() < 2) {
      return Errors.DIV0;
    }
    double x1 =
        Js.divide(
            Js.toNumber(MathTrig.SUM(new Object[] {array1})), array1.size());
    double x2 =
        Js.divide(
            Js.toNumber(MathTrig.SUM(new Object[] {array2})), array2.size());
    double sum1 = sumOfSquares(array1, x1);
    double sum2 = sumOfSquares(array2, x2);
    sum1 = Js.divide(sum1, array1.size() - 1);
    sum2 = Js.divide(sum2, array2.size() - 1);
    return Js.divide(sum1, sum2);
  }

  private static double sumOfSquares(List<Object> values, double x1) {
    double sum = 0;
    for (int i = 0; i < values.size(); i++) {
      sum = Js.plus(sum, V8Math.pow(Js.minus(Js.toNumber(values.get(i)), x1), 2));
    }
    return sum;
  }

  /** FISHER. */
  public static Object FISHER(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    if (x instanceof JsError) {
      return x;
    }
    return Js.divide(
        V8Math.log(Js.divide(Js.plus(1, asDouble(x)), Js.minus(1, asDouble(x)))), 2);
  }

  /** FISHERINV. */
  public static Object FISHERINV(Object[] args) {
    Object y = Common.parseNumber(arg(args, 0));
    if (y instanceof JsError) {
      return y;
    }
    double e2y = V8Math.exp(Js.times(2, asDouble(y)));
    return Js.divide(Js.minus(e2y, 1), Js.plus(e2y, 1));
  }

  /** FORECAST. */
  public static Object FORECAST(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object knownYs = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    Object knownXs = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 2)}));
    if (Common.anyIsError(x, knownYs, knownXs)) {
      return Errors.VALUE;
    }
    double xmean = JStat.mean(knownXs);
    double ymean = JStat.mean(knownYs);
    double num = 0;
    double den = 0;
    double n = JStat.lengthOf(knownXs);
    for (double i = 0; Js.lessThan(i, n); i = Js.plus(i, 1)) {
      num =
          Js.plus(
              num,
              Js.times(
                  Js.minus(Js.toNumber(Js.readIndex(knownXs, i)), xmean),
                  Js.minus(Js.toNumber(Js.readIndex(knownYs, i)), ymean)));
      den = Js.plus(
          den, V8Math.pow(Js.minus(Js.toNumber(Js.readIndex(knownXs, i)), xmean), 2));
    }
    double b = Js.divide(num, den);
    double a = Js.minus(ymean, Js.times(b, xmean));
    return Js.plus(a, Js.times(b, asDouble(x)));
  }

  /** FREQUENCY. */
  public static Object FREQUENCY(Object[] args) {
    Object dataArray = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object binsArray = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(dataArray, binsArray)) {
      return Errors.VALUE;
    }
    List<Object> data = (List<Object>) dataArray;
    List<Object> bins = (List<Object>) binsArray;
    int n = data.size();
    int b = bins.size();
    JsArray r = new JsArray(b + 1);
    for (int i = 0; i <= b; i++) {
      r.add(0.0);
      for (int j = 0; j < n; j++) {
        double value = Js.toNumber(data.get(j));
        if (i == 0) {
          if (Js.lessThanOrEqual(value, Js.toNumber(bins.get(0)))) {
            r.set(0, Js.plus(Js.toNumber(r.get(0)), 1));
          }
        } else if (i < b) {
          if (Js.greaterThan(value, Js.toNumber(bins.get(i - 1)))
              && Js.lessThanOrEqual(value, Js.toNumber(bins.get(i)))) {
            r.set(i, Js.plus(Js.toNumber(r.get(i)), 1));
          }
        } else {
          if (Js.greaterThan(value, Js.toNumber(bins.get(b - 1)))) {
            r.set(b, Js.plus(Js.toNumber(r.get(b)), 1));
          }
        }
      }
    }
    return r;
  }

  /** GAMMA. */
  public static Object GAMMA(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    if (n == 0) {
      return Errors.NUM;
    }
    if (Num.parseInt(Js.toJsString(n), 10) == n && n < 0) {
      return Errors.NUM;
    }
    return JStat.gammafn(n);
  }

  /** GAMMA.DIST. */
  public static Object GAMMA_DIST(Object[] args) {
    if (args.length != 4) {
      return Errors.NA;
    }
    Object value = arg(args, 0);
    Object alpha = arg(args, 1);
    Object beta = arg(args, 2);
    if (Js.lessThan(value, 0.0)
        || Js.lessThanOrEqual(alpha, 0.0)
        || Js.lessThanOrEqual(beta, 0.0)) {
      return Errors.VALUE;
    }
    if (!Js.isNumber(value) || !Js.isNumber(alpha) || !Js.isNumber(beta)) {
      return Errors.VALUE;
    }
    return Js.toBoolean(arg(args, 3))
        ? JStat.Gamma.cdf(asDouble(value), asDouble(alpha), asDouble(beta))
        : JStat.Gamma.pdf(asDouble(value), asDouble(alpha), asDouble(beta));
  }

  /** GAMMA.INV. */
  public static Object GAMMA_INV(Object[] args) {
    if (args.length != 3) {
      return Errors.NA;
    }
    Object probability = arg(args, 0);
    Object alpha = arg(args, 1);
    Object beta = arg(args, 2);
    if (Js.lessThan(probability, 0.0)
        || Js.greaterThan(probability, 1.0)
        || Js.lessThanOrEqual(alpha, 0.0)
        || Js.lessThanOrEqual(beta, 0.0)) {
      return Errors.NUM;
    }
    if (!Js.isNumber(probability) || !Js.isNumber(alpha) || !Js.isNumber(beta)) {
      return Errors.VALUE;
    }
    return JStat.Gamma.inv(asDouble(probability), asDouble(alpha), asDouble(beta));
  }

  /** GAMMALN. */
  public static Object GAMMALN(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    if (x instanceof JsError) {
      return x;
    }
    return JStat.gammaln(asDouble(x));
  }

  /** GAMMALN.PRECISE. */
  public static Object GAMMALN_PRECISE(Object[] args) {
    if (args.length != 1) {
      return Errors.NA;
    }
    Object x = arg(args, 0);
    if (Js.lessThanOrEqual(x, 0.0)) {
      return Errors.NUM;
    }
    if (!Js.isNumber(x)) {
      return Errors.VALUE;
    }
    return JStat.gammaln(asDouble(x));
  }

  /** GAUSS. */
  public static Object GAUSS(Object[] args) {
    Object z = Common.parseNumber(arg(args, 0));
    if (z instanceof JsError) {
      return z;
    }
    return Js.minus(JStat.Normal.cdf(asDouble(z), 0, 1), 0.5);
  }

  /** GEOMEAN. */
  public static Object GEOMEAN(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    return JStat.geomean((List<Object>) parsed);
  }

  /** GROWTH. */
  public static Object GROWTH(Object[] args) {
    Object knownYValue = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    if (knownYValue instanceof JsError) {
      return knownYValue;
    }
    List<Object> knownY = (List<Object>) knownYValue;
    Object knownXValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object newXValue = args.length > 2 ? args[2] : Undefined.VALUE;
    Object useConstValue = args.length > 3 ? args[3] : Undefined.VALUE;
    List<Object> knownX;
    if (knownXValue instanceof Undefined) {
      knownX = new ArrayList<>();
      for (int i = 1; i <= knownY.size(); i++) {
        knownX.add((double) i);
      }
    } else {
      knownX = Common.flatten(new Object[] {knownXValue});
    }
    List<Object> newX;
    if (newXValue instanceof Undefined) {
      newX = knownX;
    } else {
      newX = Common.flatten(new Object[] {newXValue});
    }
    Object knownXParsed = Common.parseNumberArray(Common.flatten(new Object[] {knownX}));
    Object newXParsed = Common.parseNumberArray(Common.flatten(new Object[] {newX}));
    if (Common.anyIsError(knownXParsed, newXParsed)) {
      return Errors.VALUE;
    }
    List<Object> knownXValues = (List<Object>) knownXParsed;
    List<Object> newXValues = (List<Object>) newXParsed;
    boolean useConst = useConstValue instanceof Undefined ? true : Js.toBoolean(useConstValue);
    int n = knownY.size();
    double avgX = 0;
    double avgY = 0;
    double avgXy = 0;
    double avgXx = 0;
    for (int i = 0; i < n; i++) {
      double x = JStat.number(knownXValues, i);
      double y = V8Math.log(JStat.number(knownY, i));
      avgX = Js.plus(avgX, x);
      avgY = Js.plus(avgY, y);
      avgXy = Js.plus(avgXy, Js.times(x, y));
      avgXx = Js.plus(avgXx, Js.times(x, x));
    }
    avgX = Js.divide(avgX, n);
    avgY = Js.divide(avgY, n);
    avgXy = Js.divide(avgXy, n);
    avgXx = Js.divide(avgXx, n);
    double beta;
    double alpha;
    if (useConst) {
      beta = Js.divide(Js.minus(avgXy, Js.times(avgX, avgY)), Js.minus(avgXx, Js.times(avgX, avgX)));
      alpha = Js.minus(avgY, Js.times(beta, avgX));
    } else {
      beta = Js.divide(avgXy, avgXx);
      alpha = 0;
    }
    JsArray newY = new JsArray(newXValues.size());
    for (int i = 0; i < newXValues.size(); i++) {
      newY.add(V8Math.exp(Js.plus(alpha, Js.times(beta, JStat.number(newXValues, i)))));
    }
    return newY;
  }

  /** HARMEAN. */
  public static Object HARMEAN(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> range = (List<Object>) parsed;
    int n = range.size();
    double den = 0;
    for (int i = 0; i < n; i++) {
      den = Js.plus(den, Js.divide(1, JStat.number(range, i)));
    }
    return Js.divide(n, den);
  }

  /** HYPGEOM.DIST. */
  public static Object HYPGEOM_DIST(Object[] args) {
    Object sampleS = Common.parseNumber(arg(args, 0));
    Object numberSample = Common.parseNumber(arg(args, 1));
    Object populationS = Common.parseNumber(arg(args, 2));
    Object numberPop = Common.parseNumber(arg(args, 3));
    if (Common.anyIsError(sampleS, numberSample, populationS, numberPop)) {
      return Errors.VALUE;
    }
    double x = asDouble(sampleS);
    double n = asDouble(numberSample);
    double m = asDouble(populationS);
    double nn = asDouble(numberPop);
    return Js.toBoolean(arg(args, 4)) ? hypgeomCdf(x, n, m, nn) : hypgeomPdf(x, n, m, nn);
  }

  private static double hypgeomPdf(double x, double n, double m, double nn) {
    return Js.divide(
        Js.times(
            Js.toNumber(MathTrig.COMBIN(new Object[] {m, x})),
            Js.toNumber(MathTrig.COMBIN(new Object[] {Js.minus(nn, m), Js.minus(n, x)}))),
        Js.toNumber(MathTrig.COMBIN(new Object[] {nn, n})));
  }

  private static double hypgeomCdf(double x, double n, double m, double nn) {
    double result = 0;
    for (double i = 0; i <= x; i = Js.plus(i, 1)) {
      result = Js.plus(result, hypgeomPdf(i, n, m, nn));
    }
    return result;
  }

  /** INTERCEPT. */
  public static Object INTERCEPT(Object[] args) {
    // parseNumberArray without flatten: the values pass through as they are
    Object knownY = Common.parseNumberArray(arg(args, 0));
    Object knownX = Common.parseNumberArray(arg(args, 1));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    // known_y.length !== known_x.length: undefined is equal to undefined here
    if (!Js.strictEquals(
        Js.readMember(knownY, "length"), Js.readMember(knownX, "length"))) {
      return Errors.NA;
    }
    return FORECAST(new Object[] {0.0, knownY, knownX});
  }

  /** KURT. */
  public static Object KURT(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> range = (List<Object>) parsed;
    double mean = JStat.mean(range);
    int n = range.size();
    double sigma = 0;
    for (int i = 0; i < n; i++) {
      sigma = Js.plus(sigma, V8Math.pow(Js.minus(JStat.number(range, i), mean), 4));
    }
    sigma = Js.divide(sigma, V8Math.pow(JStat.stdev(range, true), 4));
    return Js.minus(
        Js.times(
            Js.divide(Js.times(n, n + 1), Js.times(Js.times(n - 1, n - 2), n - 3)), sigma),
        Js.divide(
            Js.times(Js.times(3, n - 1), n - 1), Js.times(n - 2, n - 3)));
  }

  /** LARGE. */
  public static Object LARGE(Object[] args) {
    Object arrayValue = arg(args, 0);
    Object someError = anyErrorSpread(arrayValue);
    if (someError != null) {
      return someError;
    }
    Object k = arg(args, 1);
    if (k instanceof JsError) {
      return k;
    }
    List<Object> array = Common.numbers(Common.flatten(new Object[] {arrayValue}).toArray());
    Object parsedK = Common.parseNumber(k);
    double kd = asDouble(parsedK);
    if (Js.lessThan(kd, 0) || Js.lessThan(array.size(), kd)) {
      return Errors.VALUE;
    }
    JStat.jsSort(array, false);
    // array.sort((a, b) => b - a)[k - 1]: the index is a property key, so NaN is no index
    return Js.elementOf(array, Js.minus(kd, 1));
  }

  /**
   * anyError.apply(undefined, array), which spreads the value as JavaScript's
   * CreateListFromArrayLike does: undefined and null give no arguments, a primitive throws, and
   * any other object is read through its length.
   */
  private static Object anyErrorSpread(Object value) {
    if (value == null || value instanceof Undefined) {
      return Common.anyError();
    }
    if (Js.isString(value) || Js.isNumber(value) || Js.isBoolean(value)) {
      throw JsException.type("CreateListFromArrayLike called on non-object");
    }
    double length = Js.toLength(Js.toNumber(Js.readMember(value, "length")));
    Object[] elements = new Object[(int) length];
    for (int i = 0; i < elements.length; i++) {
      elements[i] = Js.readIndex(value, i);
    }
    return Common.anyError(elements);
  }

  /** LINEST. */
  public static Object LINEST(Object[] args) {
    Object knownY = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object knownX = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    double ymean = JStat.mean(knownY);
    double xmean = JStat.mean(knownX);
    double num = 0;
    double den = 0;
    double n = JStat.lengthOf(knownX);
    for (double i = 0; Js.lessThan(i, n); i = Js.plus(i, 1)) {
      num =
          Js.plus(
              num,
              Js.times(
                  Js.minus(Js.toNumber(Js.readIndex(knownX, i)), xmean),
                  Js.minus(Js.toNumber(Js.readIndex(knownY, i)), ymean)));
      den = Js.plus(
          den, V8Math.pow(Js.minus(Js.toNumber(Js.readIndex(knownX, i)), xmean), 2));
    }
    double m = Js.divide(num, den);
    double b = Js.minus(ymean, Js.times(m, xmean));
    JsArray out = new JsArray(2);
    out.add(m);
    out.add(b);
    return out;
  }

  /** LOGEST. */
  public static Object LOGEST(Object[] args) {
    Object knownY = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object knownX = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    List<Object> ys = (List<Object>) knownY;
    List<Object> xs = (List<Object>) knownX;
    if (ys.size() != xs.size()) {
      return Errors.VALUE;
    }
    for (int i = 0; i < ys.size(); i++) {
      ys.set(i, V8Math.log(JStat.number(ys, i)));
    }
    Object result = LINEST(new Object[] {ys, xs});
    if (result instanceof JsError) {
      return result;
    }
    List<Object> values = (List<Object>) result;
    values.set(0, Js.divide(Js.round(Js.times(V8Math.exp(asDouble(values.get(0))), 1000000)), 1000000));
    values.set(1, Js.divide(Js.round(Js.times(V8Math.exp(asDouble(values.get(1))), 1000000)), 1000000));
    return values;
  }

  /** LOGNORM.DIST. */
  public static Object LOGNORM_DIST(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object mean = Common.parseNumber(arg(args, 1));
    Object standardDev = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(x, mean, standardDev)) {
      return Errors.VALUE;
    }
    return Js.toBoolean(arg(args, 3))
        ? JStat.Lognormal.cdf(asDouble(x), asDouble(mean), asDouble(standardDev))
        : JStat.Lognormal.pdf(asDouble(x), asDouble(mean), asDouble(standardDev));
  }

  /** LOGNORM.INV. */
  public static Object LOGNORM_INV(Object[] args) {
    Object probability = Common.parseNumber(arg(args, 0));
    Object mean = Common.parseNumber(arg(args, 1));
    Object standardDev = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(probability, mean, standardDev)) {
      return Errors.VALUE;
    }
    return JStat.Lognormal.inv(asDouble(probability), asDouble(mean), asDouble(standardDev));
  }

  /** MAX. */
  public static Object MAX(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    Object someError = Common.anyError(flatArguments.toArray());
    if (someError != null) {
      return someError;
    }
    List<Object> range = Common.numbers(flatArguments.toArray());
    if (range.isEmpty()) {
      return 0.0;
    }
    double result = Js.toNumber(range.get(0));
    for (int i = 1; i < range.size(); i++) {
      result = Js.max(result, Js.toNumber(range.get(i)));
    }
    return result;
  }

  /** MAXA. */
  public static Object MAXA(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    Object someError = Common.anyError(flatArguments.toArray());
    if (someError != null) {
      return someError;
    }
    List<Object> range =
        Common.arrayValuesToNumbers(new ArrayList<>(flatArguments));
    for (int i = 0; i < range.size(); i++) {
      if (range.get(i) == null || range.get(i) instanceof Undefined) {
        range.set(i, 0.0);
      }
    }
    if (range.isEmpty()) {
      return 0.0;
    }
    double result = Js.toNumber(range.get(0));
    for (int i = 1; i < range.size(); i++) {
      result = Js.max(result, Js.toNumber(range.get(i)));
    }
    return result;
  }

  /** MAXIFS. */
  public static Object MAXIFS(Object[] args) {
    Object applied = Common.applyCriteria(args);
    // values.length === 0 ? 0 : Math.max.apply(Math, values)
    double length = Js.toNumber(Js.readMember(applied, "length"));
    if (length == 0) {
      return 0.0;
    }
    double result = Double.NEGATIVE_INFINITY;
    for (double i = 0; i < length; i = Js.plus(i, 1)) {
      result = Js.max(result, Js.toNumber(Js.readIndex(applied, i)));
    }
    return result;
  }

  /** MEDIAN. */
  public static Object MEDIAN(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    Object someError = Common.anyError(flatArguments.toArray());
    if (someError != null) {
      return someError;
    }
    List<Object> range =
        Common.arrayValuesToNumbers(new ArrayList<>(flatArguments));
    Object result = JStat.median(range);
    if (Double.isNaN(Js.toNumber(result))) {
      return Errors.NUM;
    }
    return result;
  }

  /** MIN. */
  public static Object MIN(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    Object someError = Common.anyError(flatArguments.toArray());
    if (someError != null) {
      return someError;
    }
    List<Object> range = Common.numbers(flatArguments.toArray());
    if (range.isEmpty()) {
      return 0.0;
    }
    double result = Js.toNumber(range.get(0));
    for (int i = 1; i < range.size(); i++) {
      result = Js.min(result, Js.toNumber(range.get(i)));
    }
    return result;
  }

  /** MINA. */
  public static Object MINA(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    Object someError = Common.anyError(flatArguments.toArray());
    if (someError != null) {
      return someError;
    }
    List<Object> range =
        Common.arrayValuesToNumbers(new ArrayList<>(flatArguments));
    for (int i = 0; i < range.size(); i++) {
      if (range.get(i) == null || range.get(i) instanceof Undefined) {
        range.set(i, 0.0);
      }
    }
    if (range.isEmpty()) {
      return 0.0;
    }
    double result = Js.toNumber(range.get(0));
    for (int i = 1; i < range.size(); i++) {
      result = Js.min(result, Js.toNumber(range.get(i)));
    }
    return result;
  }

  /** MINIFS. */
  public static Object MINIFS(Object[] args) {
    Object applied = Common.applyCriteria(args);
    // values.length === 0 ? 0 : Math.min.apply(Math, values)
    double length = Js.toNumber(Js.readMember(applied, "length"));
    if (length == 0) {
      return 0.0;
    }
    double result = Double.POSITIVE_INFINITY;
    for (double i = 0; i < length; i = Js.plus(i, 1)) {
      result = Js.min(result, Js.toNumber(Js.readIndex(applied, i)));
    }
    return result;
  }

  /** MODE.MULT. */
  public static Object MODE_MULT(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> range = (List<Object>) parsed;
    int n = range.size();
    Map<String, Double> count = new LinkedHashMap<>();
    List<Object> maxItems = new ArrayList<>();
    double max = 0;
    for (int i = 0; i < n; i++) {
      double currentItem = Js.toNumber(range.get(i));
      String key = Num.toJsString(currentItem);
      Double previous = count.get(key);
      double currentCount = previous == null ? 1 : previous + 1;
      count.put(key, currentCount);
      if (Js.greaterThan(currentCount, max)) {
        max = currentCount;
        maxItems = new ArrayList<>();
      }
      if (currentCount == max) {
        maxItems.add(currentItem);
      }
    }
    return Common.copyList(maxItems);
  }

  /** MODE.SNGL. */
  public static Object MODE_SNGL(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> range = (List<Object>) parsed;
    Object mult = MODE_MULT(new Object[] {range});
    // MODE.MULT(range).sort((a, b) => a - b)[0]
    if (!(mult instanceof List)) {
      throw JsException.type("MODE.MULT(...).sort is not a function");
    }
    List<Object> values = (List<Object>) mult;
    JStat.jsSort(values, true);
    return Js.element(values, 0);
  }

  /** NEGBINOM.DIST. */
  public static Object NEGBINOM_DIST(Object[] args) {
    Object numberF = Common.parseNumber(arg(args, 0));
    Object numberS = Common.parseNumber(arg(args, 1));
    Object probabilityS = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(numberF, numberS, probabilityS)) {
      return Errors.VALUE;
    }
    return Js.toBoolean(arg(args, 3))
        ? JStat.Negbin.cdf(asDouble(numberF), asDouble(numberS), asDouble(probabilityS))
        : JStat.Negbin.pdf(asDouble(numberF), asDouble(numberS), asDouble(probabilityS));
  }

  /** NORM.DIST. */
  public static Object NORM_DIST(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object mean = Common.parseNumber(arg(args, 1));
    Object standardDev = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(x, mean, standardDev)) {
      return Errors.VALUE;
    }
    if (Js.lessThanOrEqual(asDouble(standardDev), 0)) {
      return Errors.NUM;
    }
    return Js.toBoolean(arg(args, 3))
        ? JStat.Normal.cdf(asDouble(x), asDouble(mean), asDouble(standardDev))
        : JStat.Normal.pdf(asDouble(x), asDouble(mean), asDouble(standardDev));
  }

  /** NORM.INV. */
  public static Object NORM_INV(Object[] args) {
    Object probability = Common.parseNumber(arg(args, 0));
    Object mean = Common.parseNumber(arg(args, 1));
    Object standardDev = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(probability, mean, standardDev)) {
      return Errors.VALUE;
    }
    return JStat.Normal.inv(asDouble(probability), asDouble(mean), asDouble(standardDev));
  }

  /** NORM.S.DIST. */
  public static Object NORM_S_DIST(Object[] args) {
    Object z = Common.parseNumber(arg(args, 0));
    if (z instanceof JsError) {
      return Errors.VALUE;
    }
    return Js.toBoolean(arg(args, 1))
        ? JStat.Normal.cdf(asDouble(z), 0, 1)
        : JStat.Normal.pdf(asDouble(z), 0, 1);
  }

  /** NORM.S.INV. */
  public static Object NORM_S_INV(Object[] args) {
    Object probability = Common.parseNumber(arg(args, 0));
    if (probability instanceof JsError) {
      return Errors.VALUE;
    }
    return JStat.Normal.inv(asDouble(probability), 0, 1);
  }

  /** PEARSON. */
  public static Object PEARSON(Object[] args) {
    Object array2 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    Object array1 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    List<Object> first = (List<Object>) array1;
    List<Object> second = (List<Object>) array2;
    double xmean = JStat.mean(first);
    double ymean = JStat.mean(second);
    double num = 0;
    double den1 = 0;
    double den2 = 0;
    for (int i = 0; i < first.size(); i++) {
      num =
          Js.plus(
              num,
              Js.times(
                  Js.minus(JStat.number(first, i), xmean),
                  Js.minus(JStat.number(second, i), ymean)));
      den1 = Js.plus(den1, V8Math.pow(Js.minus(JStat.number(first, i), xmean), 2));
      den2 = Js.plus(den2, V8Math.pow(Js.minus(JStat.number(second, i), ymean), 2));
    }
    return Js.divide(num, Math.sqrt(Js.times(den1, den2)));
  }

  /** PERCENTILE.EXC. */
  public static Object PERCENTILE_EXC(Object[] args) {
    Object array = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object k = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(array, k)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) array;
    JStat.jsSort(values, true);
    int n = values.size();
    double kd = asDouble(k);
    if (Js.lessThan(kd, Js.divide(1, n + 1)) || Js.greaterThan(kd, Js.minus(1, Js.divide(1, n + 1)))) {
      return Errors.NUM;
    }
    double l = Js.minus(Js.times(kd, n + 1), 1);
    double fl = Math.floor(l);
    if (l == fl) {
      return Common.cleanFloat(Js.toNumber(Js.element(values, (int) l)));
    }
    double low = Js.toNumber(Js.element(values, (int) fl));
    double high = Js.toNumber(Js.element(values, (int) fl + 1));
    return Common.cleanFloat(
        Js.plus(low, Js.times(Js.minus(l, fl), Js.minus(high, low))));
  }

  /** PERCENTILE.INC. */
  public static Object PERCENTILE_INC(Object[] args) {
    Object array = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object k = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(array, k)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) array;
    JStat.jsSort(values, true);
    int n = values.size();
    double l = Js.times(asDouble(k), n - 1);
    double fl = Math.floor(l);
    if (l == fl) {
      return Common.cleanFloat(Js.toNumber(Js.element(values, (int) l)));
    }
    double low = Js.toNumber(Js.element(values, (int) fl));
    double high = Js.toNumber(Js.element(values, (int) fl + 1));
    return Common.cleanFloat(
        Js.plus(low, Js.times(Js.minus(l, fl), Js.minus(high, low))));
  }

  /** PERCENTRANK.EXC. */
  public static Object PERCENTRANK_EXC(Object[] args) {
    Object significance = args.length > 2 ? args[2] : Undefined.VALUE;
    if (significance instanceof Undefined) {
      significance = 3.0;
    }
    Object array = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object x = Common.parseNumber(arg(args, 1));
    significance = Common.parseNumber(significance);
    if (Common.anyIsError(array, x, significance)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) array;
    JStat.jsSort(values, true);
    Object uniquesValue =
        LookupReference.UNIQUE(((List<Object>) values).toArray());
    List<Object> uniques = (List<Object>) uniquesValue;
    int n = values.size();
    int m = uniques.size();
    double power = V8Math.pow(10, asDouble(significance));
    double result = 0;
    boolean match = false;
    int i = 0;
    while (!match && i < m) {
      double unique = Js.toNumber(uniques.get(i));
      if (Js.strictEquals(asDouble(x), unique)) {
        result = Js.divide(Js.plus(indexOf(values, unique), 1), n + 1);
        match = true;
      } else if (Js.greaterThanOrEqual(asDouble(x), unique)
          && (Js.lessThan(asDouble(x), Js.toNumber(Js.element(uniques, i + 1)))
              || i == m - 1)) {
        double next = Js.toNumber(Js.element(uniques, i + 1));
        result =
            Js.divide(
                Js.plus(
                    Js.plus(indexOf(values, unique), 1),
                    Js.divide(Js.minus(asDouble(x), unique), Js.minus(next, unique))),
                n + 1);
        match = true;
      }
      i++;
    }
    return Js.divide(Math.floor(Js.times(result, power)), power);
  }

  /** PERCENTRANK.INC. */
  public static Object PERCENTRANK_INC(Object[] args) {
    Object significance = args.length > 2 ? args[2] : Undefined.VALUE;
    if (significance instanceof Undefined) {
      significance = 3.0;
    }
    Object array = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object x = Common.parseNumber(arg(args, 1));
    significance = Common.parseNumber(significance);
    if (Common.anyIsError(array, x, significance)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) array;
    JStat.jsSort(values, true);
    Object uniquesValue = LookupReference.UNIQUE(((List<Object>) values).toArray());
    List<Object> uniques = (List<Object>) uniquesValue;
    int n = values.size();
    int m = uniques.size();
    double power = V8Math.pow(10, asDouble(significance));
    double result = 0;
    boolean match = false;
    int i = 0;
    while (!match && i < m) {
      double unique = Js.toNumber(uniques.get(i));
      if (Js.strictEquals(asDouble(x), unique)) {
        result = Js.divide(indexOf(values, unique), n - 1);
        match = true;
      } else if (Js.greaterThanOrEqual(asDouble(x), unique)
          && (Js.lessThan(asDouble(x), Js.toNumber(Js.element(uniques, i + 1)))
              || i == m - 1)) {
        double next = Js.toNumber(Js.element(uniques, i + 1));
        result =
            Js.divide(
                Js.plus(
                    indexOf(values, unique),
                    Js.divide(Js.minus(asDouble(x), unique), Js.minus(next, unique))),
                n - 1);
        match = true;
      }
      i++;
    }
    return Js.divide(Math.floor(Js.times(result, power)), power);
  }

  /** Array.prototype.indexOf of a double in a list of numbers. */
  private static double indexOf(List<Object> values, double value) {
    for (int i = 0; i < values.size(); i++) {
      if (Js.strictEquals(Js.toNumber(values.get(i)), value)) {
        return i;
      }
    }
    return -1;
  }

  /** PERMUT. */
  public static Object PERMUT(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object numberChosen = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(number, numberChosen)) {
      return Errors.VALUE;
    }
    return Js.divide(
        Js.toNumber(MathTrig.FACT(new Object[] {number})),
        Js.toNumber(MathTrig.FACT(new Object[] {Js.minus(asDouble(number), asDouble(numberChosen))})));
  }

  /** PERMUTATIONA. */
  public static Object PERMUTATIONA(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object numberChosen = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(number, numberChosen)) {
      return Errors.VALUE;
    }
    return V8Math.pow(asDouble(number), asDouble(numberChosen));
  }

  /** PHI. */
  public static Object PHI(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    if (x instanceof JsError) {
      return Errors.VALUE;
    }
    double xd = asDouble(x);
    return Js.divide(V8Math.exp(Js.times(-0.5, Js.times(xd, xd))), SQRT2PI);
  }

  /** POISSON.DIST. */
  public static Object POISSON_DIST(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object mean = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(x, mean)) {
      return Errors.VALUE;
    }
    return Js.toBoolean(arg(args, 2))
        ? JStat.Poisson.cdf(asDouble(x), asDouble(mean))
        : JStat.Poisson.pdf(asDouble(x), asDouble(mean));
  }

  /** PROB. */
  public static Object PROB(Object[] args) {
    Object lowerLimitValue = arg(args, 2);
    if (lowerLimitValue instanceof Undefined) {
      return 0.0;
    }
    Object upperLimitValue = args.length > 3 ? args[3] : Undefined.VALUE;
    if (upperLimitValue instanceof Undefined) {
      upperLimitValue = lowerLimitValue;
    }
    Object xRange = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object probRange = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    Object lowerLimit = Common.parseNumber(lowerLimitValue);
    Object upperLimit = Common.parseNumber(upperLimitValue);
    if (Common.anyIsError(xRange, probRange, lowerLimit, upperLimit)) {
      return Errors.VALUE;
    }
    List<Object> xValues = (List<Object>) xRange;
    List<Object> probValues = (List<Object>) probRange;
    if (asDouble(lowerLimit) == asDouble(upperLimit)) {
      double index = indexOf(xValues, asDouble(lowerLimit));
      return index >= 0 ? Js.toNumber(probValues.get((int) index)) : 0.0;
    }
    JStat.jsSort(xValues, true);
    List<Object> sorted = xValues;
    int n = sorted.size();
    double result = 0;
    for (int i = 0; i < n; i++) {
      double value = Js.toNumber(sorted.get(i));
      if (Js.greaterThanOrEqual(value, asDouble(lowerLimit))
          && Js.lessThanOrEqual(value, asDouble(upperLimit))) {
        result = Js.plus(result, Js.toNumber(probValues.get((int) indexOf(xValues, value))));
      }
    }
    return result;
  }

  /** QUARTILE.EXC. */
  public static Object QUARTILE_EXC(Object[] args) {
    Object range =
        Common.parseNumberArray(Common.numbers(Common.flatten(new Object[] {arg(args, 0)}).toArray()));
    Object quart = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(range, quart)) {
      return Errors.VALUE;
    }
    double quartValue = asDouble(quart);
    if (quartValue == 1) {
      return PERCENTILE_EXC(new Object[] {range, 0.25});
    }
    if (quartValue == 2) {
      return PERCENTILE_EXC(new Object[] {range, 0.5});
    }
    if (quartValue == 3) {
      return PERCENTILE_EXC(new Object[] {range, 0.75});
    }
    return Errors.NUM;
  }

  /** QUARTILE.INC. */
  public static Object QUARTILE_INC(Object[] args) {
    Object range =
        Common.parseNumberArray(Common.numbers(Common.flatten(new Object[] {arg(args, 0)}).toArray()));
    Object quart = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(range, quart)) {
      return Errors.VALUE;
    }
    double quartValue = asDouble(quart);
    if (quartValue == 1) {
      return PERCENTILE_INC(new Object[] {range, 0.25});
    }
    if (quartValue == 2) {
      return PERCENTILE_INC(new Object[] {range, 0.5});
    }
    if (quartValue == 3) {
      return PERCENTILE_INC(new Object[] {range, 0.75});
    }
    return Errors.NUM;
  }

  /** RANK.AVG. */
  public static Object RANK_AVG(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object ref = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(number, ref)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) ref;
    Object orderValue = args.length > 2 ? args[2] : Undefined.VALUE;
    boolean order = Js.toBoolean(orderValue);
    JStat.jsSort(values, order);
    int length = values.size();
    double count = 0;
    for (int i = 0; i < length; i++) {
      if (Js.strictEquals(Js.toNumber(values.get(i)), asDouble(number))) {
        count = Js.plus(count, 1);
      }
    }
    double index = indexOf(values, asDouble(number));
    return count > 1
        ? Js.divide(Js.plus(Js.plus(Js.times(2, index), count), 1), 2)
        : Js.plus(index, 1);
  }

  /** RANK.EQ. */
  public static Object RANK_EQ(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object ref = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(number, ref)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) ref;
    Object orderValue = args.length > 2 ? args[2] : Undefined.VALUE;
    boolean order = Js.toBoolean(orderValue);
    JStat.jsSort(values, order);
    return Js.plus(indexOf(values, asDouble(number)), 1);
  }

  /** ROW. */
  public static Object ROW(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object reference = arg(args, 0);
    Object index = arg(args, 1);
    if (Js.lessThan(index, 0.0)) {
      return Errors.NUM;
    }
    if (!(reference instanceof List) || !Js.isNumber(index)) {
      return Errors.VALUE;
    }
    if (((List<?>) reference).isEmpty()) {
      return Undefined.VALUE;
    }
    return JStat.row((List<Object>) reference, asDouble(index));
  }

  /** RSQ. */
  public static Object RSQ(Object[] args) {
    Object knownY = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object knownX = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    return V8Math.pow(
        asDouble(PEARSON(new Object[] {knownY, knownX})), 2);
  }

  /** SKEW. */
  public static Object SKEW(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> range = (List<Object>) parsed;
    double mean = JStat.mean(range);
    int n = range.size();
    double sigma = 0;
    for (int i = 0; i < n; i++) {
      sigma = Js.plus(sigma, V8Math.pow(Js.minus(JStat.number(range, i), mean), 3));
    }
    return Js.divide(
        Js.times(n, sigma),
        Js.times(
            Js.times(n - 1, (double) (n - 2)),
            V8Math.pow(JStat.stdev(range, true), 3)));
  }

  /** SKEW.P. */
  public static Object SKEW_P(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> range = (List<Object>) parsed;
    double mean = JStat.mean(range);
    int n = range.size();
    double m3 = 0;
    double m2 = 0;
    for (int i = 0; i < n; i++) {
      m3 = Js.plus(m3, V8Math.pow(Js.minus(JStat.number(range, i), mean), 3));
      m2 = Js.plus(m2, V8Math.pow(Js.minus(JStat.number(range, i), mean), 2));
    }
    m3 = Js.divide(m3, n);
    m2 = Js.divide(m2, n);
    return Js.divide(m3, V8Math.pow(m2, Js.divide(3, 2)));
  }

  /** SLOPE. */
  public static Object SLOPE(Object[] args) {
    Object knownY = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object knownX = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    List<Object> ys = (List<Object>) knownY;
    List<Object> xs = (List<Object>) knownX;
    double xmean = JStat.mean(xs);
    double ymean = JStat.mean(ys);
    double num = 0;
    double den = 0;
    for (int i = 0; i < xs.size(); i++) {
      num =
          Js.plus(
              num,
              Js.times(
                  Js.minus(JStat.number(xs, i), xmean),
                  Js.minus(JStat.number(ys, i), ymean)));
      den = Js.plus(den, V8Math.pow(Js.minus(JStat.number(xs, i), xmean), 2));
    }
    return Js.divide(num, den);
  }

  /** SMALL. */
  public static Object SMALL(Object[] args) {
    Object array = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object k = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(array, k)) {
      return array;
    }
    List<Object> values = (List<Object>) array;
    JStat.jsSort(values, true);
    // array.sort((a, b) => a - b)[k - 1]: the index is a property key
    return Js.elementOf(values, Js.minus(asDouble(k), 1));
  }

  /** STANDARDIZE. */
  public static Object STANDARDIZE(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object mean = Common.parseNumber(arg(args, 1));
    Object standardDev = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(x, mean, standardDev)) {
      return Errors.VALUE;
    }
    return Js.divide(Js.minus(asDouble(x), asDouble(mean)), asDouble(standardDev));
  }

  /** STDEV.P. */
  public static Object STDEV_P(Object[] args) {
    Object v = VAR_P(args);
    if (v instanceof JsError) {
      return v;
    }
    double result = Math.sqrt(asDouble(v));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** STDEV.S. */
  public static Object STDEV_S(Object[] args) {
    Object v = VAR_S(args);
    if (v instanceof JsError) {
      return v;
    }
    return Math.sqrt(asDouble(v));
  }

  /** STDEVA. */
  public static Object STDEVA(Object[] args) {
    Object v = VARA(args);
    if (v instanceof JsError) {
      return v;
    }
    return Math.sqrt(asDouble(v));
  }

  /** STDEVPA. */
  public static Object STDEVPA(Object[] args) {
    Object v = VARPA(args);
    if (v instanceof JsError) {
      return v;
    }
    double result = Math.sqrt(asDouble(v));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** STEYX. */
  public static Object STEYX(Object[] args) {
    Object knownY = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object knownX = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    List<Object> ys = (List<Object>) knownY;
    List<Object> xs = (List<Object>) knownX;
    double xmean = JStat.mean(xs);
    double ymean = JStat.mean(ys);
    int n = xs.size();
    double lft = 0;
    double num = 0;
    double den = 0;
    for (int i = 0; i < n; i++) {
      lft = Js.plus(lft, V8Math.pow(Js.minus(JStat.number(ys, i), ymean), 2));
      num =
          Js.plus(
              num,
              Js.times(
                  Js.minus(JStat.number(xs, i), xmean),
                  Js.minus(JStat.number(ys, i), ymean)));
      den = Js.plus(den, V8Math.pow(Js.minus(JStat.number(xs, i), xmean), 2));
    }
    return Math.sqrt(
        Js.divide(Js.minus(lft, Js.divide(Js.times(num, num), den)), n - 2));
  }

  /** T.DIST. */
  public static Object T_DIST(Object[] args) {
    Object cumulative = arg(args, 2);
    if (!Js.strictEquals(cumulative, 1.0) && !Js.strictEquals(cumulative, 2.0)) {
      return Errors.NUM;
    }
    // T.DIST.RT(x, deg_freedom) and T.DIST['2T'](x, deg_freedom) with exactly two arguments
    Object[] tail = {arg(args, 0), arg(args, 1)};
    return Js.strictEquals(cumulative, 1.0) ? T_DIST_RT(tail) : T_DIST_2T(tail);
  }

  /** T.DIST.2T. */
  public static Object T_DIST_2T(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object x = arg(args, 0);
    Object degFreedom = arg(args, 1);
    if (Js.lessThan(x, 0.0) || Js.lessThan(degFreedom, 1.0)) {
      return Errors.NUM;
    }
    if (!Js.isNumber(x) || !Js.isNumber(degFreedom)) {
      return Errors.VALUE;
    }
    return Js.times(Js.minus(1, JStat.StudentT.cdf(asDouble(x), asDouble(degFreedom))), 2);
  }

  /** T.DIST.RT. */
  public static Object T_DIST_RT(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object x = arg(args, 0);
    Object degFreedom = arg(args, 1);
    if (Js.lessThan(x, 0.0) || Js.lessThan(degFreedom, 1.0)) {
      return Errors.NUM;
    }
    if (!Js.isNumber(x) || !Js.isNumber(degFreedom)) {
      return Errors.VALUE;
    }
    return Js.minus(1, JStat.StudentT.cdf(asDouble(x), asDouble(degFreedom)));
  }

  /** T.INV. */
  public static Object T_INV(Object[] args) {
    Object probability = Common.parseNumber(arg(args, 0));
    Object degFreedom = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(probability, degFreedom)) {
      return Errors.VALUE;
    }
    return JStat.StudentT.inv(asDouble(probability), asDouble(degFreedom));
  }

  /** T.INV.2T. */
  public static Object T_INV_2T(Object[] args) {
    Object probability = Common.parseNumber(arg(args, 0));
    Object degFreedom = Common.parseNumber(arg(args, 1));
    if (Js.lessThanOrEqual(asDouble(probability), 0.0)
        || Js.greaterThan(asDouble(probability), 1.0)
        || Js.lessThan(asDouble(degFreedom), 1.0)) {
      return Errors.NUM;
    }
    if (Common.anyIsError(probability, degFreedom)) {
      return Errors.VALUE;
    }
    return Js.abs(JStat.StudentT.inv(Js.divide(asDouble(probability), 2), asDouble(degFreedom)));
  }

  /** T.TEST. */
  public static Object T_TEST(Object[] args) {
    Object array1 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object array2 = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    List<Object> first = (List<Object>) array1;
    List<Object> second = (List<Object>) array2;
    double meanX = JStat.mean(first);
    double meanY = JStat.mean(second);
    double sX = 0;
    double sY = 0;
    for (int i = 0; i < first.size(); i++) {
      sX = Js.plus(sX, V8Math.pow(Js.minus(JStat.number(first, i), meanX), 2));
    }
    for (int i = 0; i < second.size(); i++) {
      sY = Js.plus(sY, V8Math.pow(Js.minus(JStat.number(second, i), meanY), 2));
    }
    sX = Js.divide(sX, first.size() - 1);
    sY = Js.divide(sY, second.size() - 1);
    double t =
        Js.abs(Js.divide(
            Js.abs(Js.minus(meanX, meanY)),
            Math.sqrt(Js.plus(
                Js.divide(sX, first.size()), Js.divide(sY, second.size())))));
    return T_DIST_2T(
        new Object[] {t, Js.minus(Js.plus(first.size(), second.size()), 2)});
  }

  /** TREND. */
  public static Object TREND(Object[] args) {
    Object knownYs = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object knownXs = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    Object newXs = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 2)}));
    if (Common.anyIsError(knownYs, knownXs, newXs)) {
      return Errors.VALUE;
    }
    Object linest = LINEST(new Object[] {knownYs, knownXs});
    // const m = linest[0], b = linest[1]: the members of an error value are undefined
    double m = Js.toNumber(Js.readIndex(linest, 0));
    double b = Js.toNumber(Js.readIndex(linest, 1));
    double length = Js.toNumber(Js.readMember(newXs, "length"));
    JsArray result = new JsArray();
    for (double i = 0; i < length; i = Js.plus(i, 1)) {
      result.add(Js.plus(Js.times(m, Js.toNumber(Js.readIndex(newXs, i))), b));
    }
    return result;
  }

  /** TRIMMEAN. */
  public static Object TRIMMEAN(Object[] args) {
    Object range = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object percent = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(range, percent)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) range;
    Object floor = MathTrig.FLOOR(new Object[] {Js.times(values.size(), asDouble(percent)), 2.0});
    double trim = Js.divide(Js.toNumber(floor), 2);
    JStat.jsSort(values, true);
    Object trimmed =
        Common.initial(Common.rest(values, trim), trim);
    return JStat.mean((List<Object>) trimmed);
  }

  /** VAR.P. */
  public static Object VAR_P(Object[] args) {
    List<Object> range = Common.numbers(Common.flatten(args).toArray());
    int n = range.size();
    double sigma = 0;
    Object mean = AVERAGE(new Object[] {range});
    double result;
    for (int i = 0; i < n; i++) {
      sigma = Js.plus(sigma, V8Math.pow(Js.minus(JStat.number(range, i), asDouble(mean)), 2));
    }
    result = Js.divide(sigma, n);
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** VAR.S. */
  public static Object VAR_S(Object[] args) {
    List<Object> range = Common.numbers(Common.flatten(args).toArray());
    int n = range.size();
    double sigma = 0;
    Object mean = AVERAGE(new Object[] {range});
    for (int i = 0; i < n; i++) {
      sigma = Js.plus(sigma, V8Math.pow(Js.minus(JStat.number(range, i), asDouble(mean)), 2));
    }
    return Js.divide(sigma, n - 1);
  }

  /** VARA. */
  public static Object VARA(Object[] args) {
    List<Object> range = Common.flatten(args);
    int n = range.size();
    double sigma = 0;
    double count = 0;
    Object mean = AVERAGEA(new Object[] {range});
    for (int i = 0; i < n; i++) {
      Object el = range.get(i);
      if (Js.isNumber(el)) {
        sigma = Js.plus(sigma, V8Math.pow(Js.minus(Js.toNumber(el), asDouble(mean)), 2));
      } else if (Boolean.TRUE.equals(el)) {
        sigma = Js.plus(sigma, V8Math.pow(Js.minus(1, asDouble(mean)), 2));
      } else {
        sigma = Js.plus(sigma, V8Math.pow(Js.minus(0, asDouble(mean)), 2));
      }
      if (el != null) {
        count = Js.plus(count, 1);
      }
    }
    return Js.divide(sigma, count - 1);
  }

  /** VARPA. */
  public static Object VARPA(Object[] args) {
    List<Object> range = Common.flatten(args);
    int n = range.size();
    double sigma = 0;
    double count = 0;
    Object mean = AVERAGEA(new Object[] {range});
    for (int i = 0; i < n; i++) {
      Object el = range.get(i);
      if (Js.isNumber(el)) {
        sigma = Js.plus(sigma, V8Math.pow(Js.minus(Js.toNumber(el), asDouble(mean)), 2));
      } else if (Boolean.TRUE.equals(el)) {
        sigma = Js.plus(sigma, V8Math.pow(Js.minus(1, asDouble(mean)), 2));
      } else {
        sigma = Js.plus(sigma, V8Math.pow(Js.minus(0, asDouble(mean)), 2));
      }
      if (el != null) {
        count = Js.plus(count, 1);
      }
    }
    double result = Js.divide(sigma, count);
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** WEIBULL.DIST. */
  public static Object WEIBULL_DIST(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object alpha = Common.parseNumber(arg(args, 1));
    Object beta = Common.parseNumber(arg(args, 2));
    if (Common.anyIsError(x, alpha, beta)) {
      return Errors.VALUE;
    }
    if (Js.toBoolean(arg(args, 3))) {
      return Js.minus(1, V8Math.exp(Js.times(-1, V8Math.pow(Js.divide(asDouble(x), asDouble(beta)), asDouble(alpha)))));
    }
    return Js.divide(
        Js.times(
            Js.times(
                V8Math.pow(asDouble(x), Js.minus(asDouble(alpha), 1)),
                V8Math.exp(Js.times(-1, V8Math.pow(Js.divide(asDouble(x), asDouble(beta)), asDouble(alpha))))),
            asDouble(alpha)),
        V8Math.pow(asDouble(beta), asDouble(alpha)));
  }

  /** Z.TEST. */
  public static Object Z_TEST(Object[] args) {
    Object array = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object x = Common.parseNumber(arg(args, 1));
    if (Common.anyIsError(array, x)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) array;
    Object sigmaValue = args.length > 2 ? args[2] : Undefined.VALUE;
    double sigma;
    if (Js.toBoolean(sigmaValue)) {
      sigma = asDouble(sigmaValue);
    } else {
      Object stdev = STDEV_S(new Object[] {values});
      if (stdev instanceof JsError) {
        return stdev;
      }
      sigma = asDouble(stdev);
    }
    int n = values.size();
    return Js.minus(
        1,
        asDouble(
            NORM_S_DIST(
                new Object[] {
                  Js.divide(
                      Js.minus(asDouble(AVERAGE(new Object[] {values})), asDouble(x)),
                      Js.divide(sigma, Math.sqrt(n))),
                  Boolean.TRUE
                })));
  }

  private static Object arg(Object[] args, int index) {
    return Js.arg(args, index);
  }

  private static double asDouble(Object value) {
    return Js.toNumber(value);
  }

  private static int toInt32(double d) {
    return Js.toInt32(d);
  }

  private static int toInt32(boolean b) {
    return b ? 1 : 0;
  }

  private static double lengthAsDouble(Object value) {
    if (value instanceof List) {
      return ((List<?>) value).size();
    }
    return Double.NaN;
  }
}
