// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.LinkedHashMap;
import java.util.Map;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSNumber;
import org.formulajs.js.JSSort;
import org.formulajs.js.Undefined;

/** The statistical functions. */
public final class Statistical {
  private static final double SQRT2PI = 2.5066282746310002;

  private Statistical() {}

  /** The numbers of an array, for the many functions that work on parsed ranges. */
  private static double[] numbersOf(JSArray array) {
    double[] values = new double[array.length()];
    for (int i = 0; i < values.length; i++) {
      values[i] = JS.toNumber(array.get(i));
    }
    return values;
  }

  /** The {@code !value} of the original, as the bit it is combined as. */
  private static int falsy(Object value) {
    return JS.truthy(value) ? 0 : 1;
  }

  private static JSSort.Comparator ascending() {
    return (a, b) -> JS.toNumber(a) - JS.toNumber(b);
  }

  private static JSSort.Comparator descending() {
    return (a, b) -> JS.toNumber(b) - JS.toNumber(a);
  }

  public static Object AVEDEV(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    JSArray defined = flatArguments.filter(Common::isDefined);
    if (defined.length() == 0) {
      return Errors.NUM;
    }
    Object parsed = Common.parseNumberArray(defined);
    if (JS.isError(parsed)) {
      return parsed;
    }
    double[] range = numbersOf((JSArray) parsed);
    double mean = JStat.mean(range);
    double[] deviations = new double[range.length];
    for (int i = 0; i < range.length; i++) {
      deviations[i] = Math.abs(range[i] - mean);
    }
    return Double.valueOf(JStat.sum(deviations) / range.length);
  }

  public static Object AVERAGE(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    JSArray defined = flatArguments.filter(Common::isDefined);
    if (defined.length() == 0) {
      return Errors.DIV0;
    }
    Object someError = Common.anyError(defined.list().toArray());
    if (JS.truthy(someError)) {
      return someError;
    }
    JSArray range = Common.numbers(defined);
    int n = range.length();
    double sum = 0;
    double count = 0;
    for (int i = 0; i < n; i++) {
      sum += JS.toNumber(range.get(i));
      count += 1;
    }
    double result = sum / count;
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return Double.valueOf(result);
  }

  public static Object AVERAGEA(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    JSArray range = flatArguments.filter(Common::isDefined);
    if (range.length() == 0) {
      return Errors.DIV0;
    }
    Object someError = Common.anyError(range.list().toArray());
    if (JS.truthy(someError)) {
      return someError;
    }
    int n = range.length();
    double sum = 0;
    double count = 0;
    for (int i = 0; i < n; i++) {
      Object el = range.get(i);
      if (JS.isNumber(el)) {
        sum += JS.d(el);
      }
      if (Boolean.TRUE.equals(el)) {
        sum++;
      }
      if (el != null) {
        count++;
      }
    }
    double result = sum / count;
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return Double.valueOf(result);
  }

  public static Object AVERAGEIF(Object... arguments) {
    if (arguments.length <= 1) {
      return Errors.NA;
    }
    Object rangeArg = arguments[0];
    Object criteria = arguments[1];
    Object averageRangeArg = arguments.length > 2 ? arguments[2] : Undefined.VALUE;
    Object averageRange = JS.truthy(averageRangeArg) ? averageRangeArg : rangeArg;

    JSArray flatAverageRange = Common.flatten(averageRange);
    JSArray flatAverageRangeDefined = flatAverageRange.filter(Common::isDefined);
    Object parsedAverageRange = Common.parseNumberArray(flatAverageRangeDefined);
    JSArray range = Common.flatten(rangeArg);
    if (JS.isError(parsedAverageRange)) {
      return parsedAverageRange;
    }
    JSArray averages = (JSArray) parsedAverageRange;

    double averageCount = 0;
    Object result = Double.valueOf(0);
    boolean isWildcard = JS.isUndefined(criteria) || JS.strictEquals(criteria, "*");
    JSArray tokenizedCriteria = isWildcard ? null : CriteriaEval.parse(JS.toStr(JS.add(criteria, "")));
    for (int i = 0; i < range.length(); i++) {
      Object value = range.get(i);
      if (isWildcard) {
        result = JS.add(result, averages.get(i));
        averageCount++;
      } else {
        JSArray tokens = JSArray.of(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL))
            .concat(tokenizedCriteria);
        if (CriteriaEval.compute(tokens)) {
          result = JS.add(result, averages.get(i));
          averageCount++;
        }
      }
    }
    return Double.valueOf(JS.toNumber(result) / averageCount);
  }

  public static Object AVERAGEIFS(Object... arguments) {
    Object values = Common.applyCriteria(arguments);
    JSArray array = JS.arrayReceiver(values, "values.reduce", "reduce");
    Object sum = Double.valueOf(0);
    for (Object value : array) {
      sum = JS.add(sum, value);
    }
    double average = JS.toNumber(sum) / array.length();
    return Double.isNaN(average) ? Double.valueOf(0) : Double.valueOf(average);
  }

  public static Object betaDist(Object... arguments) {
    if (arguments.length < 4) {
      return Errors.VALUE;
    }
    Object xArg = arguments[0];
    Object alphaArg = arguments[1];
    Object betaArg = arguments[2];
    Object cumulative = arguments[3];
    Object aArg = arguments.length > 4 ? arguments[4] : Undefined.VALUE;
    Object bArg = arguments.length > 5 ? arguments[5] : Undefined.VALUE;
    Object a = JS.isUndefined(aArg) ? Double.valueOf(0) : aArg;
    Object b = JS.isUndefined(bArg) ? Double.valueOf(1) : bArg;

    Object x = Common.parseNumber(xArg);
    Object alpha = Common.parseNumber(alphaArg);
    Object beta = Common.parseNumber(betaArg);
    a = Common.parseNumber(a);
    b = Common.parseNumber(b);
    if (Common.anyIsError(x, alpha, beta, a, b)) {
      return Errors.VALUE;
    }
    double value = (JS.d(x) - JS.d(a)) / (JS.d(b) - JS.d(a));
    return JS.truthy(cumulative)
        ? JStat.betaCdf(value, JS.d(alpha), JS.d(beta))
        : Double.valueOf(JStat.betaPdf(value, JS.d(alpha), JS.d(beta)));
  }

  public static Object betaInv(Object probabilityArg, Object alphaArg, Object betaArg, Object aArg, Object bArg) {
    Object a = JS.isUndefined(aArg) ? Double.valueOf(0) : aArg;
    Object b = JS.isUndefined(bArg) ? Double.valueOf(1) : bArg;
    Object probability = Common.parseNumber(probabilityArg);
    Object alpha = Common.parseNumber(alphaArg);
    Object beta = Common.parseNumber(betaArg);
    a = Common.parseNumber(a);
    b = Common.parseNumber(b);
    if (Common.anyIsError(probability, alpha, beta, a, b)) {
      return Errors.VALUE;
    }
    return Double.valueOf(
        JStat.betaInv(JS.d(probability), JS.d(alpha), JS.d(beta)) * (JS.d(b) - JS.d(a)) + JS.d(a));
  }

  public static Object binomDist(Object numberSArg, Object trialsArg, Object probabilitySArg, Object cumulativeArg) {
    Object numberS = Common.parseNumber(numberSArg);
    Object trials = Common.parseNumber(trialsArg);
    Object probabilityS = Common.parseNumber(probabilitySArg);
    Object cumulative = Common.parseNumber(cumulativeArg);
    if (Common.anyIsError(numberS, trials, probabilityS, cumulative)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? Double.valueOf(JStat.binomialCdf(JS.d(numberS), JS.d(trials), JS.d(probabilityS)))
        : Double.valueOf(JStat.binomialPdf(JS.d(numberS), JS.d(trials), JS.d(probabilityS)));
  }

  public static Object binomDistRange(Object trialsArg, Object probabilitySArg, Object numberSArg,
      Object numberS2Arg) {
    Object numberS2 = JS.isUndefined(numberS2Arg) ? numberSArg : numberS2Arg;
    Object trials = Common.parseNumber(trialsArg);
    Object probabilityS = Common.parseNumber(probabilitySArg);
    Object numberS = Common.parseNumber(numberSArg);
    numberS2 = Common.parseNumber(numberS2);
    if (Common.anyIsError(trials, probabilityS, numberS, numberS2)) {
      return Errors.VALUE;
    }
    double result = 0;
    for (double i = JS.d(numberS); i <= JS.d(numberS2); i++) {
      result += JS.toNumber(MathTrig.COMBIN(trials, Double.valueOf(i)))
          * StrictMath.pow(JS.d(probabilityS), i)
          * StrictMath.pow(1 - JS.d(probabilityS), JS.d(trials) - i);
    }
    return Double.valueOf(result);
  }

  public static Object binomInv(Object trialsArg, Object probabilitySArg, Object alphaArg) {
    Object trials = Common.parseNumber(trialsArg);
    Object probabilityS = Common.parseNumber(probabilitySArg);
    Object alpha = Common.parseNumber(alphaArg);
    if (Common.anyIsError(trials, probabilityS, alpha)) {
      return Errors.VALUE;
    }
    double x = 0;
    while (x <= JS.d(trials)) {
      if (JStat.binomialCdf(x, JS.d(trials), JS.d(probabilityS)) >= JS.d(alpha)) {
        return Double.valueOf(x);
      }
      x++;
    }
    return Undefined.VALUE;
  }

  public static Object chisqDist(Object xArg, Object degFreedomArg, Object cumulative) {
    Object x = Common.parseNumber(xArg);
    Object degFreedom = Common.parseNumber(degFreedomArg);
    if (Common.anyIsError(x, degFreedom)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? Double.valueOf(JStat.chisquareCdf(JS.d(x), JS.d(degFreedom)))
        : Double.valueOf(JStat.chisquarePdf(JS.d(x), JS.d(degFreedom)));
  }

  public static Object chisqDistRt(Object x, Object degFreedom) {
    if ((falsy(x) | falsy(degFreedom)) != 0) {
      return Errors.NA;
    }
    if (JS.lt(x, 1.0) || JS.gt(degFreedom, StrictMath.pow(10, 10))) {
      return Errors.NUM;
    }
    if (!JS.isNumber(x) || !JS.isNumber(degFreedom)) {
      return Errors.VALUE;
    }
    return Double.valueOf(1 - JStat.chisquareCdf(JS.d(x), JS.d(degFreedom)));
  }

  public static Object chisqInv(Object probabilityArg, Object degFreedomArg) {
    Object probability = Common.parseNumber(probabilityArg);
    Object degFreedom = Common.parseNumber(degFreedomArg);
    if (Common.anyIsError(probability, degFreedom)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.chisquareInv(JS.d(probability), JS.d(degFreedom)));
  }

  public static Object chisqInvRt(Object probability, Object degFreedom) {
    if ((falsy(probability) | falsy(degFreedom)) != 0) {
      return Errors.NA;
    }
    if (JS.lt(probability, 0.0) || JS.gt(probability, 1.0) || JS.lt(degFreedom, 1.0)
        || JS.gt(degFreedom, StrictMath.pow(10, 10))) {
      return Errors.NUM;
    }
    if (!JS.isNumber(probability) || !JS.isNumber(degFreedom)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.chisquareInv(1.0 - JS.d(probability), JS.d(degFreedom)));
  }

  public static Object chisqTest(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object actualRangeArg = arguments[0];
    Object expectedRangeArg = arguments[1];
    if (!JS.isArray(actualRangeArg) || !JS.isArray(expectedRangeArg)) {
      return Errors.VALUE;
    }
    JSArray actualRange = (JSArray) actualRangeArg;
    JSArray expectedRange = (JSArray) expectedRangeArg;
    if (actualRange.length() != expectedRange.length()) {
      return Errors.VALUE;
    }
    if (JS.truthy(actualRange.get(0)) && JS.truthy(expectedRange.get(0))
        && !JS.strictEquals(JS.lengthOf(actualRange.get(0)), JS.lengthOf(expectedRange.get(0)))) {
      return Errors.VALUE;
    }
    int row = actualRange.length();
    for (int i = 0; i < row; i++) {
      if (!JS.isArray(actualRange.get(i))) {
        actualRange.set(i, JSArray.of(actualRange.get(i)));
      }
      if (!JS.isArray(expectedRange.get(i))) {
        expectedRange.set(i, JSArray.of(expectedRange.get(i)));
      }
    }
    int col = (int) JS.toNumber(JS.lengthOf(actualRange.get(0)));
    double dof = col == 1 ? row - 1 : (row - 1) * (col - 1);
    double xsqr = 0;
    for (int i = 0; i < row; i++) {
      for (int j = 0; j < col; j++) {
        double actual = JS.toNumber(JS.index(actualRange.get(i), j));
        double expected = JS.toNumber(JS.index(expectedRange.get(i), j));
        xsqr += StrictMath.pow(actual - expected, 2) / expected;
      }
    }
    return Double.valueOf(JS.round(chiSq(xsqr, dof) * 1000000) / 1000000);
  }

  private static double chiSq(double xsqr, double dof) {
    double p = StrictMath.exp(-0.5 * xsqr);
    if (dof % 2 == 1) {
      p = p * Math.sqrt((2 * xsqr) / Math.PI);
    }
    double k = dof;
    while (k >= 2) {
      p = (p * xsqr) / k;
      k = k - 2;
    }
    double t = p;
    double a = dof;
    while (t > 0.0000000001 * p) {
      a = a + 2;
      t = (t * xsqr) / a;
      p = p + t;
    }
    return 1 - p;
  }

  public static Object confidenceNorm(Object alphaArg, Object standardDevArg, Object sizeArg) {
    Object alpha = Common.parseNumber(alphaArg);
    Object standardDev = Common.parseNumber(standardDevArg);
    Object size = Common.parseNumber(sizeArg);
    if (Common.anyIsError(alpha, standardDev, size)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.normalci(1, JS.d(alpha), JS.d(standardDev), JS.d(size))[1] - 1);
  }

  public static Object confidenceT(Object alphaArg, Object standardDevArg, Object sizeArg) {
    Object alpha = Common.parseNumber(alphaArg);
    Object standardDev = Common.parseNumber(standardDevArg);
    Object size = Common.parseNumber(sizeArg);
    if (Common.anyIsError(alpha, standardDev, size)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.tci(1, JS.d(alpha), JS.d(standardDev), JS.d(size))[1] - 1);
  }

  public static Object CORREL(Object array1Arg, Object array2Arg) {
    Object array1 = Common.parseNumberArray(Common.flatten(array1Arg));
    Object array2 = Common.parseNumberArray(Common.flatten(array2Arg));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.corrcoeff(numbersOf((JSArray) array1), numbersOf((JSArray) array2)));
  }

  public static Object COUNT(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    return Double.valueOf(Common.numbers(flatArguments).length());
  }

  public static Object COUNTA(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    return Double.valueOf(flatArguments.length() - JS.toNumber(COUNTBLANK(flatArguments)));
  }

  public static Object COUNTBLANK(Object... arguments) {
    JSArray range = Common.flattenArgs(arguments);
    double blanks = 0;
    for (int i = 0; i < range.length(); i++) {
      Object element = range.get(i);
      if (JS.isNullish(element) || JS.strictEquals(element, "")) {
        blanks++;
      }
    }
    return Double.valueOf(blanks);
  }

  public static Object COUNTIF(Object rangeArg, Object criteria) {
    JSArray range = Common.flatten(rangeArg);
    boolean isWildcard = JS.isUndefined(criteria) || JS.strictEquals(criteria, "*");
    if (isWildcard) {
      return Double.valueOf(range.length());
    }
    double matches = 0;
    JSArray tokenizedCriteria = CriteriaEval.parse(JS.toStr(JS.add(criteria, "")));
    for (int i = 0; i < range.length(); i++) {
      Object value = range.get(i);
      JSArray tokens = JSArray.of(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL))
          .concat(tokenizedCriteria);
      if (CriteriaEval.compute(tokens)) {
        matches++;
      }
    }
    return Double.valueOf(matches);
  }

  public static Object COUNTIFS(Object... arguments) {
    JSArray args = Common.argsToArray(arguments);
    int size = Common.flatten(args.get(0)).length();
    Object[] results = new Object[size];
    for (int i = 0; i < size; i++) {
      results[i] = Boolean.TRUE;
    }
    for (int i = 0; i < args.length(); i += 2) {
      JSArray range = Common.flatten(args.get(i));
      Object criteria = args.get(i + 1);
      boolean isWildcard = JS.isUndefined(criteria) || JS.strictEquals(criteria, "*");
      if (!isWildcard) {
        JSArray tokenizedCriteria = CriteriaEval.parse(JS.toStr(JS.add(criteria, "")));
        for (int j = 0; j < range.length(); j++) {
          Object value = range.get(j);
          JSArray tokens = JSArray.of(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL))
              .concat(tokenizedCriteria);
          if (j < results.length) {
            results[j] = JS.truthy(results[j]) ? (Object) Boolean.valueOf(CriteriaEval.compute(tokens)) : results[j];
          }
        }
      }
    }
    double result = 0;
    for (Object value : results) {
      if (JS.truthy(value)) {
        result++;
      }
    }
    return Double.valueOf(result);
  }

  public static Object covarianceP(Object array1Arg, Object array2Arg) {
    Object array1 = Common.parseNumberArray(Common.flatten(array1Arg));
    Object array2 = Common.parseNumberArray(Common.flatten(array2Arg));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    double[] a = numbersOf((JSArray) array1);
    double[] b = numbersOf((JSArray) array2);
    double mean1 = JStat.mean(a);
    double mean2 = JStat.mean(b);
    double result = 0;
    int n = a.length;
    for (int i = 0; i < n; i++) {
      result += (a[i] - mean1) * (i < b.length ? b[i] - mean2 : Double.NaN);
    }
    return Double.valueOf(result / n);
  }

  public static Object covarianceS(Object array1Arg, Object array2Arg) {
    Object array1 = Common.parseNumberArray(Common.flatten(array1Arg));
    Object array2 = Common.parseNumberArray(Common.flatten(array2Arg));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    double[] a = numbersOf((JSArray) array1);
    double[] b = numbersOf((JSArray) array2);
    double u = JStat.mean(a);
    double v = JStat.mean(b);
    double[] sqDev = new double[a.length];
    for (int i = 0; i < a.length; i++) {
      sqDev[i] = (a[i] - u) * (i < b.length ? b[i] - v : Double.NaN);
    }
    return Double.valueOf(JStat.sum(sqDev) / (a.length - 1));
  }

  public static Object DEVSQ(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    double[] range = numbersOf((JSArray) parsed);
    double mean = JStat.mean(range);
    double result = 0;
    for (double value : range) {
      result += StrictMath.pow(value - mean, 2);
    }
    return Double.valueOf(result);
  }

  public static Object exponDist(Object xArg, Object lambdaArg, Object cumulative) {
    Object x = Common.parseNumber(xArg);
    Object lambda = Common.parseNumber(lambdaArg);
    if (Common.anyIsError(x, lambda)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? Double.valueOf(JStat.exponentialCdf(JS.d(x), JS.d(lambda)))
        : Double.valueOf(JStat.exponentialPdf(JS.d(x), JS.d(lambda)));
  }

  public static Object fDist(Object xArg, Object degFreedom1Arg, Object degFreedom2Arg, Object cumulative) {
    Object x = Common.parseNumber(xArg);
    Object degFreedom1 = Common.parseNumber(degFreedom1Arg);
    Object degFreedom2 = Common.parseNumber(degFreedom2Arg);
    if (Common.anyIsError(x, degFreedom1, degFreedom2)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? JStat.centralFCdf(JS.d(x), JS.d(degFreedom1), JS.d(degFreedom2))
        : Double.valueOf(JStat.centralFPdf(JS.d(x), JS.d(degFreedom1), JS.d(degFreedom2)));
  }

  public static Object fDistRt(Object... arguments) {
    if (arguments.length != 3) {
      return Errors.NA;
    }
    Object x = arguments[0];
    Object degFreedom1 = arguments[1];
    Object degFreedom2 = arguments[2];
    if (JS.lt(x, 0.0) || JS.lt(degFreedom1, 1.0) || JS.lt(degFreedom2, 1.0)) {
      return Errors.NUM;
    }
    if (!JS.isNumber(x) || !JS.isNumber(degFreedom1) || !JS.isNumber(degFreedom2)) {
      return Errors.VALUE;
    }
    return Double.valueOf(1 - JS.toNumber(JStat.centralFCdf(JS.d(x), JS.d(degFreedom1), JS.d(degFreedom2))));
  }

  public static Object fInv(Object probabilityArg, Object degFreedom1Arg, Object degFreedom2Arg) {
    Object probability = Common.parseNumber(probabilityArg);
    Object degFreedom1 = Common.parseNumber(degFreedom1Arg);
    Object degFreedom2 = Common.parseNumber(degFreedom2Arg);
    if (Common.anyIsError(probability, degFreedom1, degFreedom2)) {
      return Errors.VALUE;
    }
    if (JS.d(probability) <= 0.0 || JS.d(probability) > 1.0) {
      return Errors.NUM;
    }
    return Double.valueOf(JStat.centralFInv(JS.d(probability), JS.d(degFreedom1), JS.d(degFreedom2)));
  }

  public static Object fInvRt(Object... arguments) {
    if (arguments.length != 3) {
      return Errors.NA;
    }
    Object probability = arguments[0];
    Object degFreedom1 = arguments[1];
    Object degFreedom2 = arguments[2];
    if (JS.lt(probability, 0.0) || JS.gt(probability, 1.0) || JS.lt(degFreedom1, 1.0)
        || JS.gt(degFreedom1, StrictMath.pow(10, 10)) || JS.lt(degFreedom2, 1.0)
        || JS.gt(degFreedom2, StrictMath.pow(10, 10))) {
      return Errors.NUM;
    }
    if (!JS.isNumber(probability) || !JS.isNumber(degFreedom1) || !JS.isNumber(degFreedom2)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.centralFInv(1.0 - JS.d(probability), JS.d(degFreedom1), JS.d(degFreedom2)));
  }

  public static Object fTest(Object array1, Object array2) {
    if (!JS.truthy(array1) || !JS.truthy(array2)) {
      return Errors.NA;
    }
    if (!JS.isArray(array1) || !JS.isArray(array2)) {
      return Errors.NA;
    }
    JSArray a = (JSArray) array1;
    JSArray b = (JSArray) array2;
    if (a.length() < 2 || b.length() < 2) {
      return Errors.DIV0;
    }
    double x1 = JS.toNumber(MathTrig.SUM(a)) / a.length();
    double x2 = JS.toNumber(MathTrig.SUM(b)) / b.length();
    double sum1 = sumOfSquares(a, x1) / (a.length() - 1);
    double sum2 = sumOfSquares(b, x2) / (b.length() - 1);
    return Double.valueOf(sum1 / sum2);
  }

  private static double sumOfSquares(JSArray values, double x1) {
    double sum = 0;
    for (int i = 0; i < values.length(); i++) {
      sum += StrictMath.pow(JS.toNumber(values.get(i)) - x1, 2);
    }
    return sum;
  }

  public static Object FISHER(Object xArg) {
    Object x = Common.parseNumber(xArg);
    if (JS.isError(x)) {
      return x;
    }
    return Double.valueOf(StrictMath.log((1 + JS.d(x)) / (1 - JS.d(x))) / 2);
  }

  public static Object FISHERINV(Object yArg) {
    Object y = Common.parseNumber(yArg);
    if (JS.isError(y)) {
      return y;
    }
    double e2y = StrictMath.exp(2 * JS.d(y));
    return Double.valueOf((e2y - 1) / (e2y + 1));
  }

  public static Object FORECAST(Object xArg, Object knownYsArg, Object knownXsArg) {
    Object x = Common.parseNumber(xArg);
    Object knownYs = Common.parseNumberArray(Common.flatten(knownYsArg));
    Object knownXs = Common.parseNumberArray(Common.flatten(knownXsArg));
    if (Common.anyIsError(x, knownYs, knownXs)) {
      return Errors.VALUE;
    }
    double[] ys = numbersOf((JSArray) knownYs);
    double[] xs = numbersOf((JSArray) knownXs);
    double xmean = JStat.mean(xs);
    double ymean = JStat.mean(ys);
    int n = xs.length;
    double num = 0;
    double den = 0;
    for (int i = 0; i < n; i++) {
      num += (xs[i] - xmean) * ((i < ys.length ? ys[i] : Double.NaN) - ymean);
      den += StrictMath.pow(xs[i] - xmean, 2);
    }
    double b = num / den;
    double a = ymean - b * xmean;
    return Double.valueOf(a + b * JS.d(x));
  }

  public static Object FREQUENCY(Object dataArrayArg, Object binsArrayArg) {
    Object dataArray = Common.parseNumberArray(Common.flatten(dataArrayArg));
    Object binsArray = Common.parseNumberArray(Common.flatten(binsArrayArg));
    if (Common.anyIsError(dataArray, binsArray)) {
      return Errors.VALUE;
    }
    double[] data = numbersOf((JSArray) dataArray);
    double[] bins = numbersOf((JSArray) binsArray);
    int n = data.length;
    int b = bins.length;
    JSArray r = JSArray.empty();
    for (int i = 0; i <= b; i++) {
      r.set(i, Double.valueOf(0));
      for (int j = 0; j < n; j++) {
        if (i == 0) {
          if (data[j] <= bins[0]) {
            r.set(0, Double.valueOf(JS.toNumber(r.get(0)) + 1));
          }
        } else if (i < b) {
          if (data[j] > bins[i - 1] && data[j] <= bins[i]) {
            r.set(i, Double.valueOf(JS.toNumber(r.get(i)) + 1));
          }
        } else if (i == b) {
          if (data[j] > bins[b - 1]) {
            r.set(b, Double.valueOf(JS.toNumber(r.get(b)) + 1));
          }
        }
      }
    }
    return r;
  }

  public static Object GAMMA(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (n == 0) {
      return Errors.NUM;
    }
    if (JSNumber.parseInt(JSNumber.toStr(n), 10) == n && n < 0) {
      return Errors.NUM;
    }
    return Double.valueOf(JStat.gammafn(n));
  }

  public static Object gammaDist(Object... arguments) {
    if (arguments.length != 4) {
      return Errors.NA;
    }
    Object value = arguments[0];
    Object alpha = arguments[1];
    Object beta = arguments[2];
    Object cumulative = arguments[3];
    if (JS.lt(value, 0.0) || JS.le(alpha, 0.0) || JS.le(beta, 0.0)) {
      return Errors.VALUE;
    }
    if (!JS.isNumber(value) || !JS.isNumber(alpha) || !JS.isNumber(beta)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? Double.valueOf(JStat.gammaCdf(JS.d(value), JS.d(alpha), JS.d(beta)))
        : Double.valueOf(JStat.gammaPdf(JS.d(value), JS.d(alpha), JS.d(beta)));
  }

  public static Object gammaInv(Object... arguments) {
    if (arguments.length != 3) {
      return Errors.NA;
    }
    Object probability = arguments[0];
    Object alpha = arguments[1];
    Object beta = arguments[2];
    if (JS.lt(probability, 0.0) || JS.gt(probability, 1.0) || JS.le(alpha, 0.0) || JS.le(beta, 0.0)) {
      return Errors.NUM;
    }
    if (!JS.isNumber(probability) || !JS.isNumber(alpha) || !JS.isNumber(beta)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.gammaInv(JS.d(probability), JS.d(alpha), JS.d(beta)));
  }

  public static Object GAMMALN(Object xArg) {
    Object x = Common.parseNumber(xArg);
    if (JS.isError(x)) {
      return x;
    }
    return Double.valueOf(JStat.gammaln(JS.d(x)));
  }

  public static Object gammalnPrecise(Object... arguments) {
    if (arguments.length != 1) {
      return Errors.NA;
    }
    Object x = arguments[0];
    if (JS.le(x, 0.0)) {
      return Errors.NUM;
    }
    if (!JS.isNumber(x)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.gammaln(JS.d(x)));
  }

  public static Object GAUSS(Object zArg) {
    Object z = Common.parseNumber(zArg);
    if (JS.isError(z)) {
      return z;
    }
    return Double.valueOf(JStat.normalCdf(JS.d(z), 0, 1) - 0.5);
  }

  public static Object GEOMEAN(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    return Double.valueOf(JStat.geomean(numbersOf((JSArray) parsed)));
  }

  public static Object GROWTH(Object knownYArg, Object knownXArg, Object newXArg, Object useConstArg) {
    Object knownY = Common.parseNumberArray(Common.flatten(knownYArg));
    if (JS.isError(knownY)) {
      return knownY;
    }
    Object knownXValue = knownXArg;
    if (JS.isUndefined(knownXValue)) {
      JSArray xs = JSArray.empty();
      for (int i = 1; i <= ((JSArray) knownY).length(); i++) {
        xs.push(Double.valueOf(i));
      }
      knownXValue = xs;
    }
    Object newXValue = JS.isUndefined(newXArg) ? knownXValue : newXArg;
    Object knownX = Common.parseNumberArray(Common.flatten(knownXValue));
    Object newX = Common.parseNumberArray(Common.flatten(newXValue));
    if (Common.anyIsError(knownX, newX)) {
      return Errors.VALUE;
    }
    boolean useConst = JS.isUndefined(useConstArg) || JS.truthy(useConstArg);
    double[] ys = numbersOf((JSArray) knownY);
    double[] xs = numbersOf((JSArray) knownX);
    double[] news = numbersOf((JSArray) newX);
    int n = ys.length;
    double avgX = 0;
    double avgY = 0;
    double avgXy = 0;
    double avgXx = 0;
    for (int i = 0; i < n; i++) {
      double x = i < xs.length ? xs[i] : Double.NaN;
      double y = StrictMath.log(ys[i]);
      avgX += x;
      avgY += y;
      avgXy += x * y;
      avgXx += x * x;
    }
    avgX /= n;
    avgY /= n;
    avgXy /= n;
    avgXx /= n;
    double beta;
    double alpha;
    if (useConst) {
      beta = (avgXy - avgX * avgY) / (avgXx - avgX * avgX);
      alpha = avgY - beta * avgX;
    } else {
      beta = avgXy / avgXx;
      alpha = 0;
    }
    JSArray newY = JSArray.empty();
    for (double value : news) {
      newY.push(Double.valueOf(StrictMath.exp(alpha + beta * value)));
    }
    return newY;
  }

  public static Object HARMEAN(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    double[] range = numbersOf((JSArray) parsed);
    int n = range.length;
    double den = 0;
    for (double value : range) {
      den += 1 / value;
    }
    return Double.valueOf(n / den);
  }

  public static Object hypgeomDist(Object sampleSArg, Object numberSampleArg, Object populationSArg,
      Object numberPopArg, Object cumulative) {
    Object sampleS = Common.parseNumber(sampleSArg);
    Object numberSample = Common.parseNumber(numberSampleArg);
    Object populationS = Common.parseNumber(populationSArg);
    Object numberPop = Common.parseNumber(numberPopArg);
    if (Common.anyIsError(sampleS, numberSample, populationS, numberPop)) {
      return Errors.VALUE;
    }
    double x = JS.d(sampleS);
    double n = JS.d(numberSample);
    double m = JS.d(populationS);
    double bigN = JS.d(numberPop);
    if (JS.truthy(cumulative)) {
      double result = 0;
      for (double i = 0; i <= x; i++) {
        result += hypgeomPdf(i, n, m, bigN);
      }
      return Double.valueOf(result);
    }
    return Double.valueOf(hypgeomPdf(x, n, m, bigN));
  }

  private static double hypgeomPdf(double x, double n, double m, double bigN) {
    return (JS.toNumber(MathTrig.COMBIN(Double.valueOf(m), Double.valueOf(x)))
        * JS.toNumber(MathTrig.COMBIN(Double.valueOf(bigN - m), Double.valueOf(n - x))))
        / JS.toNumber(MathTrig.COMBIN(Double.valueOf(bigN), Double.valueOf(n)));
  }

  public static Object INTERCEPT(Object knownYArg, Object knownXArg) {
    Object knownY = Common.parseNumberArray(knownYArg);
    Object knownX = Common.parseNumberArray(knownXArg);
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    if (!JS.strictEquals(JS.lengthOf(knownY), JS.lengthOf(knownX))) {
      return Errors.NA;
    }
    return FORECAST(Double.valueOf(0), knownY, knownX);
  }

  public static Object KURT(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    double[] range = numbersOf((JSArray) parsed);
    double mean = JStat.mean(range);
    int n = range.length;
    double sigma = 0;
    for (double value : range) {
      sigma += StrictMath.pow(value - mean, 4);
    }
    sigma = sigma / StrictMath.pow(JStat.stdev(range, true), 4);
    double count = n;
    return Double.valueOf((count * (count + 1)) / ((count - 1) * (count - 2) * (count - 3)) * sigma
        - (3 * (count - 1) * (count - 1)) / ((count - 2) * (count - 3)));
  }

  public static Object LARGE(Object arrayArg, Object k) {
    Object someError = JS.isArray(arrayArg)
        ? Common.anyError(((JSArray) arrayArg).list().toArray())
        : Common.anyError(spreadForError(arrayArg));
    if (JS.truthy(someError)) {
      return someError;
    }
    if (Common.anyIsError(k)) {
      return k;
    }
    JSArray array = Common.numbers(Common.flatten(arrayArg));
    Object kValue = Common.parseNumber(k);
    if (JS.lt(kValue, 0.0) || JS.lt(Double.valueOf(array.length()), kValue)) {
      return Errors.VALUE;
    }
    return array.sort(descending()).getAt(JS.toNumber(kValue) - 1);
  }

  /**
   * The arguments {@code anyError.apply(undefined, value)} would see: only an object can be spread that way, and an
   * object without a length has no arguments at all.
   */
  private static Object[] spreadForError(Object value) {
    if (JS.isNullish(value)) {
      return new Object[0];
    }
    if (JS.isNumber(value) || JS.isString(value) || JS.isBoolean(value)) {
      throw org.formulajs.js.JSException.typeError("CreateListFromArrayLike called on non-object");
    }
    return new Object[0];
  }

  public static Object LINEST(Object knownYArg, Object knownXArg) {
    Object knownY = Common.parseNumberArray(Common.flatten(knownYArg));
    Object knownX = Common.parseNumberArray(Common.flatten(knownXArg));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    double[] ys = numbersOf((JSArray) knownY);
    double[] xs = numbersOf((JSArray) knownX);
    double ymean = JStat.mean(ys);
    double xmean = JStat.mean(xs);
    int n = xs.length;
    double num = 0;
    double den = 0;
    for (int i = 0; i < n; i++) {
      num += (xs[i] - xmean) * ((i < ys.length ? ys[i] : Double.NaN) - ymean);
      den += StrictMath.pow(xs[i] - xmean, 2);
    }
    double m = num / den;
    double b = ymean - m * xmean;
    return JSArray.of(Double.valueOf(m), Double.valueOf(b));
  }

  public static Object LOGEST(Object knownYArg, Object knownXArg) {
    Object knownY = Common.parseNumberArray(Common.flatten(knownYArg));
    Object knownX = Common.parseNumberArray(Common.flatten(knownXArg));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    JSArray ys = (JSArray) knownY;
    JSArray xs = (JSArray) knownX;
    if (ys.length() != xs.length()) {
      return Errors.VALUE;
    }
    for (int i = 0; i < ys.length(); i++) {
      ys.set(i, Double.valueOf(StrictMath.log(JS.toNumber(ys.get(i)))));
    }
    Object linest = LINEST(ys, xs);
    if (JS.isError(linest)) {
      return linest;
    }
    JSArray result = (JSArray) linest;
    result.set(0, Double.valueOf(JS.round(StrictMath.exp(JS.toNumber(result.get(0))) * 1000000) / 1000000));
    result.set(1, Double.valueOf(JS.round(StrictMath.exp(JS.toNumber(result.get(1))) * 1000000) / 1000000));
    return result;
  }

  public static Object lognormDist(Object xArg, Object meanArg, Object standardDevArg, Object cumulative) {
    Object x = Common.parseNumber(xArg);
    Object mean = Common.parseNumber(meanArg);
    Object standardDev = Common.parseNumber(standardDevArg);
    if (Common.anyIsError(x, mean, standardDev)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? Double.valueOf(JStat.lognormalCdf(JS.d(x), JS.d(mean), JS.d(standardDev)))
        : Double.valueOf(JStat.lognormalPdf(JS.d(x), JS.d(mean), JS.d(standardDev)));
  }

  public static Object lognormInv(Object probabilityArg, Object meanArg, Object standardDevArg) {
    Object probability = Common.parseNumber(probabilityArg);
    Object mean = Common.parseNumber(meanArg);
    Object standardDev = Common.parseNumber(standardDevArg);
    if (Common.anyIsError(probability, mean, standardDev)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.lognormalInv(JS.d(probability), JS.d(mean), JS.d(standardDev)));
  }

  public static Object MAX(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    Object someError = Common.anyError(flatArguments.list().toArray());
    if (JS.truthy(someError)) {
      return someError;
    }
    JSArray range = Common.numbers(flatArguments);
    return range.length() == 0 ? Double.valueOf(0) : Double.valueOf(maxOf(range));
  }

  private static double maxOf(JSArray range) {
    double result = Double.NEGATIVE_INFINITY;
    for (Object value : range) {
      double number = JS.toNumber(value);
      if (Double.isNaN(number)) {
        return Double.NaN;
      }
      if (number > result || (number == 0 && result == 0 && 1 / number > 1 / result)) {
        result = number;
      }
    }
    return result;
  }

  private static double minOf(JSArray range) {
    double result = Double.POSITIVE_INFINITY;
    for (Object value : range) {
      double number = JS.toNumber(value);
      if (Double.isNaN(number)) {
        return Double.NaN;
      }
      if (number < result || (number == 0 && result == 0 && 1 / number < 1 / result)) {
        result = number;
      }
    }
    return result;
  }

  public static Object MAXA(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    Object someError = Common.anyError(flatArguments.list().toArray());
    if (JS.truthy(someError)) {
      return someError;
    }
    JSArray range = Common.arrayValuesToNumbers(flatArguments);
    range = range.map(value -> JS.isNullish(value) ? Double.valueOf(0) : value);
    return range.length() == 0 ? Double.valueOf(0) : Double.valueOf(maxOf(range));
  }

  public static Object MAXIFS(Object... arguments) {
    Object values = Common.applyCriteria(arguments);
    if (JS.strictEquals(JS.lengthOf(values), Double.valueOf(0))) {
      return Double.valueOf(0);
    }
    if (!(values instanceof JSArray array)) {
      // An error value is an object without a length, which spreads to no arguments at all.
      return Double.valueOf(Double.NEGATIVE_INFINITY);
    }
    return Double.valueOf(maxOf(array));
  }

  public static Object MEDIAN(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    Object someError = Common.anyError(flatArguments.list().toArray());
    if (JS.truthy(someError)) {
      return someError;
    }
    JSArray range = Common.arrayValuesToNumbers(flatArguments);
    Object result = JStat.median(range);
    if (JS.isNaNLoose(result)) {
      return Errors.NUM;
    }
    return result;
  }

  public static Object MIN(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    Object someError = Common.anyError(flatArguments.list().toArray());
    if (JS.truthy(someError)) {
      return someError;
    }
    JSArray range = Common.numbers(flatArguments);
    return range.length() == 0 ? Double.valueOf(0) : Double.valueOf(minOf(range));
  }

  public static Object MINA(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    Object someError = Common.anyError(flatArguments.list().toArray());
    if (JS.truthy(someError)) {
      return someError;
    }
    JSArray range = Common.arrayValuesToNumbers(flatArguments);
    range = range.map(value -> JS.isNullish(value) ? Double.valueOf(0) : value);
    return range.length() == 0 ? Double.valueOf(0) : Double.valueOf(minOf(range));
  }

  public static Object MINIFS(Object... arguments) {
    Object values = Common.applyCriteria(arguments);
    if (JS.strictEquals(JS.lengthOf(values), Double.valueOf(0))) {
      return Double.valueOf(0);
    }
    if (!(values instanceof JSArray array)) {
      // An error value is an object without a length, which spreads to no arguments at all.
      return Double.valueOf(Double.POSITIVE_INFINITY);
    }
    return Double.valueOf(minOf(array));
  }

  public static Object modeMult(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    JSArray range = (JSArray) parsed;
    int n = range.length();
    Map<String, Double> count = new LinkedHashMap<>();
    JSArray maxItems = JSArray.empty();
    double max = 0;
    for (int i = 0; i < n; i++) {
      Object currentItem = range.get(i);
      String key = JS.toStr(currentItem);
      Double seen = count.get(key);
      count.put(key, seen != null && seen != 0 ? seen + 1 : 1);
      double times = count.get(key);
      if (times > max) {
        max = times;
        maxItems = JSArray.empty();
      }
      if (times == max) {
        maxItems.set(maxItems.length(), currentItem);
      }
    }
    return maxItems;
  }

  public static Object modeSngl(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    JSArray mult = JS.arrayReceiver(modeMult(parsed), "MODE.MULT(...).sort", "sort");
    return mult.sort(ascending()).get(0);
  }

  public static Object negbinomDist(Object numberFArg, Object numberSArg, Object probabilitySArg,
      Object cumulative) {
    Object numberF = Common.parseNumber(numberFArg);
    Object numberS = Common.parseNumber(numberSArg);
    Object probabilityS = Common.parseNumber(probabilitySArg);
    if (Common.anyIsError(numberF, numberS, probabilityS)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? JStat.negbinCdf(JS.d(numberF), JS.d(numberS), JS.d(probabilityS))
        : JStat.negbinPdf(JS.d(numberF), JS.d(numberS), JS.d(probabilityS));
  }

  public static Object normDist(Object xArg, Object meanArg, Object standardDevArg, Object cumulative) {
    Object x = Common.parseNumber(xArg);
    Object mean = Common.parseNumber(meanArg);
    Object standardDev = Common.parseNumber(standardDevArg);
    if (Common.anyIsError(x, mean, standardDev)) {
      return Errors.VALUE;
    }
    if (JS.d(standardDev) <= 0) {
      return Errors.NUM;
    }
    return JS.truthy(cumulative)
        ? Double.valueOf(JStat.normalCdf(JS.d(x), JS.d(mean), JS.d(standardDev)))
        : Double.valueOf(JStat.normalPdf(JS.d(x), JS.d(mean), JS.d(standardDev)));
  }

  public static Object normInv(Object probabilityArg, Object meanArg, Object standardDevArg) {
    Object probability = Common.parseNumber(probabilityArg);
    Object mean = Common.parseNumber(meanArg);
    Object standardDev = Common.parseNumber(standardDevArg);
    if (Common.anyIsError(probability, mean, standardDev)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.normalInv(JS.d(probability), JS.d(mean), JS.d(standardDev)));
  }

  public static Object normSDist(Object zArg, Object cumulative) {
    Object z = Common.parseNumber(zArg);
    if (JS.isError(z)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? Double.valueOf(JStat.normalCdf(JS.d(z), 0, 1))
        : Double.valueOf(JStat.normalPdf(JS.d(z), 0, 1));
  }

  public static Object normSInv(Object probabilityArg) {
    Object probability = Common.parseNumber(probabilityArg);
    if (JS.isError(probability)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.normalInv(JS.d(probability), 0, 1));
  }

  public static Object PEARSON(Object array1Arg, Object array2Arg) {
    Object array2 = Common.parseNumberArray(Common.flatten(array2Arg));
    Object array1 = Common.parseNumberArray(Common.flatten(array1Arg));
    if (Common.anyIsError(array2, array1)) {
      return Errors.VALUE;
    }
    double[] xs = numbersOf((JSArray) array1);
    double[] ys = numbersOf((JSArray) array2);
    double xmean = JStat.mean(xs);
    double ymean = JStat.mean(ys);
    int n = xs.length;
    double num = 0;
    double den1 = 0;
    double den2 = 0;
    for (int i = 0; i < n; i++) {
      double y = i < ys.length ? ys[i] : Double.NaN;
      num += (xs[i] - xmean) * (y - ymean);
      den1 += StrictMath.pow(xs[i] - xmean, 2);
      den2 += StrictMath.pow(y - ymean, 2);
    }
    return Double.valueOf(num / Math.sqrt(den1 * den2));
  }

  public static Object percentileExc(Object arrayArg, Object kArg) {
    Object parsed = Common.parseNumberArray(Common.flatten(arrayArg));
    Object k = Common.parseNumber(kArg);
    if (Common.anyIsError(parsed, k)) {
      return Errors.VALUE;
    }
    JSArray array = ((JSArray) parsed).sort(ascending());
    int n = array.length();
    double kValue = JS.d(k);
    if (kValue < 1.0 / (n + 1) || kValue > 1 - 1.0 / (n + 1)) {
      return Errors.NUM;
    }
    double l = kValue * (n + 1) - 1;
    double fl = Math.floor(l);
    double value = l == fl
        ? JS.toNumber(array.getAt(l))
        : JS.toNumber(array.getAt(fl)) + (l - fl) * (JS.toNumber(array.getAt(fl + 1)) - JS.toNumber(array.getAt(fl)));
    return Double.valueOf(Common.cleanFloat(value));
  }

  public static Object percentileInc(Object arrayArg, Object kArg) {
    Object parsed = Common.parseNumberArray(Common.flatten(arrayArg));
    Object k = Common.parseNumber(kArg);
    if (Common.anyIsError(parsed, k)) {
      return Errors.VALUE;
    }
    JSArray array = ((JSArray) parsed).sort(ascending());
    int n = array.length();
    double l = JS.d(k) * (n - 1);
    double fl = Math.floor(l);
    double value = l == fl
        ? JS.toNumber(array.getAt(l))
        : JS.toNumber(array.getAt(fl)) + (l - fl) * (JS.toNumber(array.getAt(fl + 1)) - JS.toNumber(array.getAt(fl)));
    return Double.valueOf(Common.cleanFloat(value));
  }

  public static Object percentrankExc(Object arrayArg, Object xArg, Object significanceArg) {
    Object significanceValue = JS.isUndefined(significanceArg) ? Double.valueOf(3) : significanceArg;
    Object parsed = Common.parseNumberArray(Common.flatten(arrayArg));
    Object x = Common.parseNumber(xArg);
    Object significance = Common.parseNumber(significanceValue);
    if (Common.anyIsError(parsed, x, significance)) {
      return Errors.VALUE;
    }
    JSArray array = ((JSArray) parsed).sort(ascending());
    JSArray uniques = (JSArray) LookupReference.UNIQUE(array.list().toArray());
    int n = array.length();
    int m = uniques.length();
    double power = StrictMath.pow(10, JS.d(significance));
    double result = 0;
    boolean match = false;
    int i = 0;
    while (!match && i < m) {
      if (JS.strictEquals(x, uniques.get(i))) {
        result = (array.indexOf(uniques.get(i)) + 1.0) / (n + 1);
        match = true;
      } else if (JS.ge(x, uniques.get(i))
          && (JS.lt(x, uniques.get(i + 1)) || i == m - 1)) {
        result = (array.indexOf(uniques.get(i)) + 1
            + (JS.d(x) - JS.toNumber(uniques.get(i)))
                / (JS.toNumber(uniques.get(i + 1)) - JS.toNumber(uniques.get(i)))) / (n + 1);
        match = true;
      }
      i++;
    }
    return Double.valueOf(Math.floor(result * power) / power);
  }

  public static Object percentrankInc(Object arrayArg, Object xArg, Object significanceArg) {
    Object significanceValue = JS.isUndefined(significanceArg) ? Double.valueOf(3) : significanceArg;
    Object parsed = Common.parseNumberArray(Common.flatten(arrayArg));
    Object x = Common.parseNumber(xArg);
    Object significance = Common.parseNumber(significanceValue);
    if (Common.anyIsError(parsed, x, significance)) {
      return Errors.VALUE;
    }
    JSArray array = ((JSArray) parsed).sort(ascending());
    JSArray uniques = (JSArray) LookupReference.UNIQUE(array.list().toArray());
    int n = array.length();
    int m = uniques.length();
    double power = StrictMath.pow(10, JS.d(significance));
    double result = 0;
    boolean match = false;
    int i = 0;
    while (!match && i < m) {
      if (JS.strictEquals(x, uniques.get(i))) {
        result = array.indexOf(uniques.get(i)) / (double) (n - 1);
        match = true;
      } else if (JS.ge(x, uniques.get(i))
          && (JS.lt(x, uniques.get(i + 1)) || i == m - 1)) {
        result = (array.indexOf(uniques.get(i))
            + (JS.d(x) - JS.toNumber(uniques.get(i)))
                / (JS.toNumber(uniques.get(i + 1)) - JS.toNumber(uniques.get(i)))) / (n - 1);
        match = true;
      }
      i++;
    }
    return Double.valueOf(Math.floor(result * power) / power);
  }

  public static Object PERMUT(Object numberArg, Object numberChosenArg) {
    Object number = Common.parseNumber(numberArg);
    Object numberChosen = Common.parseNumber(numberChosenArg);
    if (Common.anyIsError(number, numberChosen)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JS.toNumber(MathTrig.FACT(number))
        / JS.toNumber(MathTrig.FACT(Double.valueOf(JS.d(number) - JS.d(numberChosen)))));
  }

  public static Object PERMUTATIONA(Object numberArg, Object numberChosenArg) {
    Object number = Common.parseNumber(numberArg);
    Object numberChosen = Common.parseNumber(numberChosenArg);
    if (Common.anyIsError(number, numberChosen)) {
      return Errors.VALUE;
    }
    return Double.valueOf(StrictMath.pow(JS.d(number), JS.d(numberChosen)));
  }

  public static Object PHI(Object xArg) {
    Object x = Common.parseNumber(xArg);
    if (JS.isError(x)) {
      return Errors.VALUE;
    }
    return Double.valueOf(StrictMath.exp(-0.5 * JS.d(x) * JS.d(x)) / SQRT2PI);
  }

  public static Object poissonDist(Object xArg, Object meanArg, Object cumulative) {
    Object x = Common.parseNumber(xArg);
    Object mean = Common.parseNumber(meanArg);
    if (Common.anyIsError(x, mean)) {
      return Errors.VALUE;
    }
    return JS.truthy(cumulative)
        ? Double.valueOf(JStat.poissonCdf(JS.d(x), JS.d(mean)))
        : Double.valueOf(JStat.poissonPdf(JS.d(x), JS.d(mean)));
  }

  public static Object PROB(Object xRangeArg, Object probRangeArg, Object lowerLimitArg, Object upperLimitArg) {
    if (JS.isUndefined(lowerLimitArg)) {
      return Double.valueOf(0);
    }
    Object upperLimitValue = JS.isUndefined(upperLimitArg) ? lowerLimitArg : upperLimitArg;
    Object xRange = Common.parseNumberArray(Common.flatten(xRangeArg));
    Object probRange = Common.parseNumberArray(Common.flatten(probRangeArg));
    Object lowerLimit = Common.parseNumber(lowerLimitArg);
    Object upperLimit = Common.parseNumber(upperLimitValue);
    if (Common.anyIsError(xRange, probRange, lowerLimit, upperLimit)) {
      return Errors.VALUE;
    }
    JSArray xs = (JSArray) xRange;
    JSArray probs = (JSArray) probRange;
    if (JS.strictEquals(lowerLimit, upperLimit)) {
      return xs.indexOf(lowerLimit) >= 0 ? probs.get(xs.indexOf(lowerLimit)) : Double.valueOf(0);
    }
    JSArray sorted = xs.sort(ascending());
    int n = sorted.length();
    double result = 0;
    for (int i = 0; i < n; i++) {
      if (JS.ge(sorted.get(i), lowerLimit) && JS.le(sorted.get(i), upperLimit)) {
        result += JS.toNumber(probs.get(xs.indexOf(sorted.get(i))));
      }
    }
    return Double.valueOf(result);
  }

  public static Object quartileExc(Object rangeArg, Object quartArg) {
    Object range = Common.parseNumberArray(Common.numbers(Common.flatten(rangeArg)));
    Object quart = Common.parseNumber(quartArg);
    if (Common.anyIsError(range, quart)) {
      return Errors.VALUE;
    }
    double which = JS.d(quart);
    if (which == 1) {
      return percentileExc(range, Double.valueOf(0.25));
    } else if (which == 2) {
      return percentileExc(range, Double.valueOf(0.5));
    } else if (which == 3) {
      return percentileExc(range, Double.valueOf(0.75));
    }
    return Errors.NUM;
  }

  public static Object quartileInc(Object rangeArg, Object quartArg) {
    Object range = Common.parseNumberArray(Common.numbers(Common.flatten(rangeArg)));
    Object quart = Common.parseNumber(quartArg);
    if (Common.anyIsError(range, quart)) {
      return Errors.VALUE;
    }
    double which = JS.d(quart);
    if (which == 1) {
      return percentileInc(range, Double.valueOf(0.25));
    } else if (which == 2) {
      return percentileInc(range, Double.valueOf(0.5));
    } else if (which == 3) {
      return percentileInc(range, Double.valueOf(0.75));
    }
    return Errors.NUM;
  }

  public static Object rankAvg(Object numberArg, Object refArg, Object orderArg) {
    Object number = Common.parseNumber(numberArg);
    Object parsed = Common.parseNumberArray(Common.flatten(refArg));
    if (Common.anyIsError(number, parsed)) {
      return Errors.VALUE;
    }
    JSArray ref = Common.flatten(parsed);
    boolean order = JS.truthy(orderArg);
    ref = ref.sort(order ? ascending() : descending());
    int length = ref.length();
    double count = 0;
    for (int i = 0; i < length; i++) {
      if (JS.strictEquals(ref.get(i), number)) {
        count++;
      }
    }
    return count > 1
        ? Double.valueOf((2.0 * ref.indexOf(number) + count + 1) / 2)
        : Double.valueOf(ref.indexOf(number) + 1);
  }

  public static Object rankEq(Object numberArg, Object refArg, Object orderArg) {
    Object number = Common.parseNumber(numberArg);
    Object parsed = Common.parseNumberArray(Common.flatten(refArg));
    if (Common.anyIsError(number, parsed)) {
      return Errors.VALUE;
    }
    boolean order = JS.truthy(orderArg);
    JSArray ref = ((JSArray) parsed).sort(order ? ascending() : descending());
    return Double.valueOf(ref.indexOf(number) + 1);
  }

  public static Object ROW(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object reference = arguments[0];
    Object index = arguments[1];
    if (JS.lt(index, 0.0)) {
      return Errors.NUM;
    }
    if (!JS.isArray(reference) || !JS.isNumber(index)) {
      return Errors.VALUE;
    }
    if (((JSArray) reference).length() == 0) {
      return Undefined.VALUE;
    }
    return JStat.row(reference, index);
  }

  public static Object RSQ(Object knownYArg, Object knownXArg) {
    Object knownY = Common.parseNumberArray(Common.flatten(knownYArg));
    Object knownX = Common.parseNumberArray(Common.flatten(knownXArg));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    return Double.valueOf(StrictMath.pow(JS.toNumber(PEARSON(knownY, knownX)), 2));
  }

  public static Object SKEW(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    double[] range = numbersOf((JSArray) parsed);
    double mean = JStat.mean(range);
    double n = range.length;
    double sigma = 0;
    for (double value : range) {
      sigma += StrictMath.pow(value - mean, 3);
    }
    return Double.valueOf((n * sigma) / ((n - 1) * (n - 2) * StrictMath.pow(JStat.stdev(range, true), 3)));
  }

  public static Object skewP(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    double[] range = numbersOf((JSArray) parsed);
    double mean = JStat.mean(range);
    int n = range.length;
    double m2 = 0;
    double m3 = 0;
    for (double value : range) {
      m3 += StrictMath.pow(value - mean, 3);
      m2 += StrictMath.pow(value - mean, 2);
    }
    m3 = m3 / n;
    m2 = m2 / n;
    return Double.valueOf(m3 / StrictMath.pow(m2, 3.0 / 2));
  }

  public static Object SLOPE(Object knownYArg, Object knownXArg) {
    Object knownY = Common.parseNumberArray(Common.flatten(knownYArg));
    Object knownX = Common.parseNumberArray(Common.flatten(knownXArg));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    double[] ys = numbersOf((JSArray) knownY);
    double[] xs = numbersOf((JSArray) knownX);
    double xmean = JStat.mean(xs);
    double ymean = JStat.mean(ys);
    int n = xs.length;
    double num = 0;
    double den = 0;
    for (int i = 0; i < n; i++) {
      num += (xs[i] - xmean) * ((i < ys.length ? ys[i] : Double.NaN) - ymean);
      den += StrictMath.pow(xs[i] - xmean, 2);
    }
    return Double.valueOf(num / den);
  }

  public static Object SMALL(Object arrayArg, Object kArg) {
    Object array = Common.parseNumberArray(Common.flatten(arrayArg));
    Object k = Common.parseNumber(kArg);
    if (Common.anyIsError(array, k)) {
      return array;
    }
    return ((JSArray) array).sort(ascending()).getAt(JS.d(k) - 1);
  }

  public static Object STANDARDIZE(Object xArg, Object meanArg, Object standardDevArg) {
    Object x = Common.parseNumber(xArg);
    Object mean = Common.parseNumber(meanArg);
    Object standardDev = Common.parseNumber(standardDevArg);
    if (Common.anyIsError(x, mean, standardDev)) {
      return Errors.VALUE;
    }
    return Double.valueOf((JS.d(x) - JS.d(mean)) / JS.d(standardDev));
  }

  public static Object stdevP(Object... arguments) {
    Object v = varP(arguments);
    double result = Math.sqrt(JS.toNumber(v));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return Double.valueOf(result);
  }

  public static Object stdevS(Object... arguments) {
    Object v = varS(arguments);
    return Double.valueOf(Math.sqrt(JS.toNumber(v)));
  }

  public static Object STDEVA(Object... arguments) {
    Object v = VARA(arguments);
    return Double.valueOf(Math.sqrt(JS.toNumber(v)));
  }

  public static Object STDEVPA(Object... arguments) {
    Object v = VARPA(arguments);
    double result = Math.sqrt(JS.toNumber(v));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return Double.valueOf(result);
  }

  public static Object STEYX(Object knownYArg, Object knownXArg) {
    Object knownY = Common.parseNumberArray(Common.flatten(knownYArg));
    Object knownX = Common.parseNumberArray(Common.flatten(knownXArg));
    if (Common.anyIsError(knownY, knownX)) {
      return Errors.VALUE;
    }
    double[] ys = numbersOf((JSArray) knownY);
    double[] xs = numbersOf((JSArray) knownX);
    double xmean = JStat.mean(xs);
    double ymean = JStat.mean(ys);
    int n = xs.length;
    double lft = 0;
    double num = 0;
    double den = 0;
    for (int i = 0; i < n; i++) {
      double y = i < ys.length ? ys[i] : Double.NaN;
      lft += StrictMath.pow(y - ymean, 2);
      num += (xs[i] - xmean) * (y - ymean);
      den += StrictMath.pow(xs[i] - xmean, 2);
    }
    return Double.valueOf(Math.sqrt((lft - (num * num) / den) / (n - 2)));
  }

  public static Object tDist(Object x, Object degFreedom, Object cumulative) {
    if (!JS.strictEquals(cumulative, Double.valueOf(1)) && !JS.strictEquals(cumulative, Double.valueOf(2))) {
      return Errors.NUM;
    }
    return JS.strictEquals(cumulative, Double.valueOf(1))
        ? tDistRt(x, degFreedom)
        : tDist2T(x, degFreedom);
  }

  public static Object tDist2T(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object x = arguments[0];
    Object degFreedom = arguments[1];
    if (JS.lt(x, 0.0) || JS.lt(degFreedom, 1.0)) {
      return Errors.NUM;
    }
    if (!JS.isNumber(x) || !JS.isNumber(degFreedom)) {
      return Errors.VALUE;
    }
    return Double.valueOf((1 - JS.toNumber(JStat.studenttCdf(JS.d(x), JS.d(degFreedom)))) * 2);
  }

  public static Object tDistRt(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object x = arguments[0];
    Object degFreedom = arguments[1];
    if (JS.lt(x, 0.0) || JS.lt(degFreedom, 1.0)) {
      return Errors.NUM;
    }
    if (!JS.isNumber(x) || !JS.isNumber(degFreedom)) {
      return Errors.VALUE;
    }
    return Double.valueOf(1 - JS.toNumber(JStat.studenttCdf(JS.d(x), JS.d(degFreedom))));
  }

  public static Object tInv(Object probabilityArg, Object degFreedomArg) {
    Object probability = Common.parseNumber(probabilityArg);
    Object degFreedom = Common.parseNumber(degFreedomArg);
    if (Common.anyIsError(probability, degFreedom)) {
      return Errors.VALUE;
    }
    return Double.valueOf(JStat.studenttInv(JS.d(probability), JS.d(degFreedom)));
  }

  public static Object tInv2T(Object probabilityArg, Object degFreedomArg) {
    Object probability = Common.parseNumber(probabilityArg);
    Object degFreedom = Common.parseNumber(degFreedomArg);
    if (JS.le(probability, 0.0) || JS.gt(probability, 1.0) || JS.lt(degFreedom, 1.0)) {
      return Errors.NUM;
    }
    if (Common.anyIsError(probability, degFreedom)) {
      return Errors.VALUE;
    }
    return Double.valueOf(Math.abs(JStat.studenttInv(JS.d(probability) / 2, JS.d(degFreedom))));
  }

  public static Object tTest(Object array1Arg, Object array2Arg) {
    Object array1 = Common.parseNumberArray(Common.flatten(array1Arg));
    Object array2 = Common.parseNumberArray(Common.flatten(array2Arg));
    if (Common.anyIsError(array1, array2)) {
      return Errors.VALUE;
    }
    double[] a = numbersOf((JSArray) array1);
    double[] b = numbersOf((JSArray) array2);
    double meanX = JStat.mean(a);
    double meanY = JStat.mean(b);
    double sx = 0;
    double sy = 0;
    for (double value : a) {
      sx += StrictMath.pow(value - meanX, 2);
    }
    for (double value : b) {
      sy += StrictMath.pow(value - meanY, 2);
    }
    sx = sx / (a.length - 1);
    sy = sy / (b.length - 1);
    double t = Math.abs(meanX - meanY) / Math.sqrt(sx / a.length + sy / b.length);
    return tDist2T(Double.valueOf(t), Double.valueOf(a.length + b.length - 2));
  }

  public static Object TREND(Object knownYsArg, Object knownXsArg, Object newXsArg) {
    Object knownYs = Common.parseNumberArray(Common.flatten(knownYsArg));
    Object knownXs = Common.parseNumberArray(Common.flatten(knownXsArg));
    Object newXs = Common.parseNumberArray(Common.flatten(newXsArg));
    if (Common.anyIsError(knownYs, knownXs, newXs)) {
      return Errors.VALUE;
    }
    Object linest = LINEST(knownYs, knownXs);
    double m = JS.toNumber(JS.index(linest, 0));
    double b = JS.toNumber(JS.index(linest, 1));
    JSArray result = JSArray.empty();
    for (Object x : (JSArray) newXs) {
      result.push(Double.valueOf(m * JS.toNumber(x) + b));
    }
    return result;
  }

  public static Object TRIMMEAN(Object rangeArg, Object percentArg) {
    Object range = Common.parseNumberArray(Common.flatten(rangeArg));
    Object percent = Common.parseNumber(percentArg);
    if (Common.anyIsError(range, percent)) {
      return Errors.VALUE;
    }
    JSArray values = (JSArray) range;
    Object floor = MathTrig.FLOOR(Double.valueOf(values.length() * JS.d(percent)), Double.valueOf(2));
    double trim = JS.toNumber(floor) / 2;
    Object sorted = values.sort(ascending());
    JSArray trimmed = (JSArray) Common.initial(Common.rest(sorted, trim), trim);
    return Double.valueOf(JStat.mean(numbersOf(trimmed)));
  }

  public static Object varP(Object... arguments) {
    JSArray range = Common.numbers(Common.flattenArgs(arguments));
    int n = range.length();
    double sigma = 0;
    Object mean = AVERAGE(range);
    for (int i = 0; i < n; i++) {
      sigma += StrictMath.pow(JS.toNumber(range.get(i)) - JS.toNumber(mean), 2);
    }
    double result = sigma / n;
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return Double.valueOf(result);
  }

  public static Object varS(Object... arguments) {
    JSArray range = Common.numbers(Common.flattenArgs(arguments));
    int n = range.length();
    double sigma = 0;
    Object mean = AVERAGE(range);
    for (int i = 0; i < n; i++) {
      sigma += StrictMath.pow(JS.toNumber(range.get(i)) - JS.toNumber(mean), 2);
    }
    return Double.valueOf(sigma / (n - 1));
  }

  public static Object VARA(Object... arguments) {
    JSArray range = Common.flattenArgs(arguments);
    int n = range.length();
    double sigma = 0;
    double count = 0;
    Object mean = AVERAGEA(range);
    for (int i = 0; i < n; i++) {
      Object el = range.get(i);
      if (JS.isNumber(el)) {
        sigma += StrictMath.pow(JS.d(el) - JS.toNumber(mean), 2);
      } else if (Boolean.TRUE.equals(el)) {
        sigma += StrictMath.pow(1 - JS.toNumber(mean), 2);
      } else {
        sigma += StrictMath.pow(0 - JS.toNumber(mean), 2);
      }
      if (el != null) {
        count++;
      }
    }
    return Double.valueOf(sigma / (count - 1));
  }

  public static Object VARPA(Object... arguments) {
    JSArray range = Common.flattenArgs(arguments);
    int n = range.length();
    double sigma = 0;
    double count = 0;
    Object mean = AVERAGEA(range);
    for (int i = 0; i < n; i++) {
      Object el = range.get(i);
      if (JS.isNumber(el)) {
        sigma += StrictMath.pow(JS.d(el) - JS.toNumber(mean), 2);
      } else if (Boolean.TRUE.equals(el)) {
        sigma += StrictMath.pow(1 - JS.toNumber(mean), 2);
      } else {
        sigma += StrictMath.pow(0 - JS.toNumber(mean), 2);
      }
      if (el != null) {
        count++;
      }
    }
    double result = sigma / count;
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return Double.valueOf(result);
  }

  public static Object weibullDist(Object xArg, Object alphaArg, Object betaArg, Object cumulative) {
    Object x = Common.parseNumber(xArg);
    Object alpha = Common.parseNumber(alphaArg);
    Object beta = Common.parseNumber(betaArg);
    if (Common.anyIsError(x, alpha, beta)) {
      return Errors.VALUE;
    }
    double xv = JS.d(x);
    double a = JS.d(alpha);
    double b = JS.d(beta);
    return JS.truthy(cumulative)
        ? Double.valueOf(1 - StrictMath.exp(-StrictMath.pow(xv / b, a)))
        : Double.valueOf((StrictMath.pow(xv, a - 1) * StrictMath.exp(-StrictMath.pow(xv / b, a)) * a)
            / StrictMath.pow(b, a));
  }

  public static Object zTest(Object arrayArg, Object xArg, Object sigmaArg) {
    Object array = Common.parseNumberArray(Common.flatten(arrayArg));
    Object x = Common.parseNumber(xArg);
    if (Common.anyIsError(array, x)) {
      return Errors.VALUE;
    }
    Object sigma = JS.truthy(sigmaArg) ? sigmaArg : stdevS(array);
    int n = ((JSArray) array).length();
    return Double.valueOf(1 - JS.toNumber(normSDist(
        Double.valueOf((JS.toNumber(AVERAGE(array)) - JS.d(x)) / (JS.toNumber(sigma) / Math.sqrt(n))),
        Boolean.TRUE)));
  }
}
