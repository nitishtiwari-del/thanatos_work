package org.formulajs.formula;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsException;
import org.formulajs.js.Undefined;
import org.formulajs.js.V8Math;

/**
 * The parts of jStat 1.9.6 the library uses: its vector functions, its special functions and its
 * distributions, with their arithmetic and iteration as they are.
 *
 * <p>Copyright (c) 2012 jStat contributors, MIT licensed.
 */
final class JStat {
  private JStat() {}

  // -----------------------------------------------------------------------------------------
  // Vector functions
  // -----------------------------------------------------------------------------------------

  /** The length of a value as the vector functions of jStat read it. */
  static double lengthOf(Object arr) {
    return Js.toNumber(Js.readMember(arr, "length"));
  }

  /** jStat.sum: the sum from the last element down, or 0 without a length. */
  static double sum(Object arr) {
    double sum = 0;
    for (double i = Js.minus(lengthOf(arr), 1); Js.greaterThanOrEqual(i, 0);
        i = Js.minus(i, 1)) {
      sum = Js.plus(sum, Js.toNumber(Js.readIndex(arr, i)));
    }
    return sum;
  }

  static double sum(double[] arr) {
    double sum = 0;
    for (int i = arr.length - 1; i >= 0; i--) {
      sum = Js.plus(sum, arr[i]);
    }
    return sum;
  }

  /** jStat.sumsqerr. */
  static double sumsqerr(Object arr) {
    double mean = mean(arr);
    double sum = 0;
    for (double i = Js.minus(lengthOf(arr), 1); Js.greaterThanOrEqual(i, 0);
        i = Js.minus(i, 1)) {
      double tmp = Js.minus(Js.toNumber(Js.readIndex(arr, i)), mean);
      sum = Js.plus(sum, Js.times(tmp, tmp));
    }
    return sum;
  }

  /** jStat.mean. */
  static double mean(Object arr) {
    return Js.divide(sum(arr), lengthOf(arr));
  }

  /** jStat.geomean: arr.map(Math.log), whose mean is exponentiated. */
  static double geomean(Object arr) {
    if (!(arr instanceof List)) {
      throw JsException.type("arr.map is not a function");
    }
    List<Object> list = (List<Object>) arr;
    double[] logs = new double[list.size()];
    for (int k = 0; k < list.size(); k++) {
      logs[k] = V8Math.log(Js.toNumber(list.get(k)));
    }
    double sum = 0;
    for (int k = logs.length - 1; k >= 0; k--) {
      sum = Js.plus(sum, logs[k]);
    }
    return V8Math.exp(Js.divide(sum, logs.length));
  }

  /** jStat.median, with its ascending sort: the elements themselves, not their numbers. */
  static Object median(List<Object> arr) {
    int arrlen = arr.size();
    List<Object> sorted = new java.util.ArrayList<>(arr);
    JStat.jsSort(sorted, true);
    // The + of the two middle values uses JavaScript's own, which makes a string of a date.
    return (arrlen & 1) == 0
        ? (Object) Js.divide(
            Js.toNumber(Js.plus(Js.element(sorted, (arrlen / 2) - 1),
                Js.element(sorted, arrlen / 2))),
            2)
        : Js.element(sorted, (arrlen / 2) | 0);
  }

  /** jStat.variance: flag true is the sample variance. */
  static double variance(Object arr, boolean flag) {
    return Js.divide(sumsqerr(arr), Js.minus(lengthOf(arr), flag ? 1 : 0));
  }

  /** jStat.stdev. */
  static double stdev(Object arr, boolean flag) {
    return Math.sqrt(variance(arr, flag));
  }

  /** jStat.covariance. */
  static double covariance(Object arr1, Object arr2) {
    double u = mean(arr1);
    double v = mean(arr2);
    double arr1Len = lengthOf(arr1);
    int count = (int) Math.max(0, Math.min(arr1Len, 1000000));
    double[] sqDev = new double[count];
    for (int i = 0; i < count; i++) {
      sqDev[i] = Js.times(
          Js.minus(Js.toNumber(Js.readIndex(arr1, i)), u),
          Js.minus(Js.toNumber(Js.readIndex(arr2, i)), v));
    }
    double sqDevSum = 0;
    for (int i = sqDev.length - 1; i >= 0; i--) {
      sqDevSum = Js.plus(sqDevSum, sqDev[i]);
    }
    return Js.divide(sqDevSum, Js.minus(arr1Len, 1));
  }

  /** jStat.corrcoeff. */
  static double corrcoeff(Object arr1, Object arr2) {
    return Js.divide(Js.divide(covariance(arr1, arr2), stdev(arr1, true)), stdev(arr2, true));
  }

  /** jStat.row. */
  static Object row(List<Object> arr, double index) {
    return Js.elementOf(arr, index);
  }

  /** jStat.rows, which is at least one. */
  static double rows(List<Object> arr) {
    double length = arr.size();
    return Js.toBoolean(length) ? length : 1;
  }

  /** jStat.cols, the length of the first row, which is at least one. */
  static double cols(List<Object> arr) {
    double length = Js.toNumber(Js.readMember(arr.get(0), "length"));
    return Js.toBoolean(length) ? length : 1;
  }

  /** jStat.col, the column at the index, as a list of one element rows. */
  static Object col(List<Object> arr, double index) {
    JsArray column = new JsArray(arr.size());
    for (int i = 0; i < arr.size(); i++) {
      JsArray row = new JsArray(1);
      row.add(Js.elementOf(Js.element(arr, i), index));
      column.add(row);
    }
    return column;
  }

  /** The JavaScript sort of the array, ascending, with the numeric comparator. */
  static double[] sortedAscending(List<Object> arr) {
    List<Object> copy = new ArrayList<>(arr);
    jsSort(copy, true);
    double[] out = new double[copy.size()];
    for (int i = 0; i < copy.size(); i++) {
      out[i] = Js.toNumber(copy.get(i));
    }
    return out;
  }

  /** Array.prototype.sort with the numeric comparator of the library's calls. */
  static void jsSort(List<Object> list, boolean ascending) {
    // Array.prototype.sort puts the undefined values behind the ones it compares.
    List<Object> defined = new ArrayList<>(list.size());
    for (Object value : list) {
      if (!(value instanceof Undefined)) {
        defined.add(value);
      }
    }
    defined.sort((a, b) -> {
      double left = Js.toNumber(a);
      double right = Js.toNumber(b);
      double cmp = ascending ? Js.minus(left, right) : Js.minus(right, left);
      if (Js.isNone(cmp)) {
        return 0;
      }
      return cmp < 0 ? -1 : (cmp > 0 ? 1 : 0);
    });
    for (int i = 0; i < defined.size(); i++) {
      list.set(i, defined.get(i));
    }
    for (int i = defined.size(); i < list.size(); i++) {
      list.set(i, Undefined.VALUE);
    }
  }

  /** The array sort of a copy, as the library's sort calls do. */
  static List<Object> sortedCopy(List<Object> arr, boolean ascending) {
    List<Object> copy = new ArrayList<>(arr);
    jsSort(copy, ascending);
    return copy;
  }

  static double number(List<Object> arr, int index) {
    // Reading past the end is undefined, whose arithmetic is NaN, as jStat computes it.
    return index < 0 || index >= arr.size() ? Double.NaN : Js.toNumber(arr.get(index));
  }

  // -----------------------------------------------------------------------------------------
  // Special functions
  // -----------------------------------------------------------------------------------------

  /** jStat.gammaln. */
  static double gammaln(double x) {
    double[] cof = {
      76.18009172947146, -86.50532032941677, 24.01409824083091,
      -1.231739572450155, 0.1208650973866179e-2, -0.5395239384953e-5
    };
    double ser = 1.000000000190015;
    double xx = x;
    double y = x;
    double tmp = x + 5.5;
    tmp = Js.minus(tmp, Js.times(xx + 0.5, V8Math.log(tmp)));
    for (int j = 0; j < 6; j++) {
      ser = Js.plus(ser, Js.divide(cof[j], ++y));
    }
    return Js.minus(V8Math.log(Js.divide(2.5066282746310005 * ser, xx)), tmp);
  }

  private static final double[] GAMMA_P = {
    -1.716185138865495, 24.76565080557592, -379.80425647094563,
    629.3311553128184, 866.9662027904133, -31451.272968848367,
    -36144.413418691176, 66456.14382024054
  };

  private static final double[] GAMMA_Q = {
    -30.8402300119739, 315.35062697960416, -1015.1563674902192,
    -3107.771671572311, 22538.118420980151, 4755.8462775278811,
    -134659.9598649693, -115132.2596755535
  };

  /** jStat.gammafn. */
  static double gammafn(double x) {
    if (x > 171.6243769536076) {
      return Double.POSITIVE_INFINITY;
    }
    double y = x;
    if (y <= 0) {
      double res = Js.plus(Js.mod(y, 1), 3.6e-16);
      if (!Js.toBoolean(res)) {
        return Double.POSITIVE_INFINITY;
      }
      // (!(y & 1) ? 1 : -1) is the sign of the ToInt32 of y's least significant bit
      double sign = (Js.toInt32(y) & 1) == 0 ? 1 : -1;
      double fact = Js.divide(Js.times(sign, Math.PI), V8Math.sin(Js.times(Math.PI, res)));
      y = 1 - y;
      return gammafnCore(y, Js.toBoolean(fact), fact);
    }
    return gammafnCore(y, false, Double.NaN);
  }

  /** The body of gammafn; fact is the reflection factor, whose truthiness the original tests. */
  private static double gammafnCore(double y, boolean hasFact, double fact) {
    long n = 0;
    double xden = 0;
    double xnum = 0;
    double yi = y;
    double z;
    if (y < 1) {
      z = y;
      y = y + 1;
    } else {
      n = (long) Js.toInt32(y) - 1;
      y -= n;
      z = y - 1;
    }
    for (int i = 0; i < 8; ++i) {
      xnum = Js.times(Js.plus(xnum, GAMMA_P[i]), z);
      xden = Js.plus(Js.times(xden, z), GAMMA_Q[i]);
    }
    double res = Js.plus(Js.divide(xnum, xden), 1);
    if (yi < y) {
      res = Js.divide(res, yi);
    } else if (yi > y) {
      for (int i = 0; i < n; ++i) {
        res = Js.times(res, y);
        y = Js.plus(y, 1);
      }
    }
    if (hasFact) {
      res = Js.divide(fact, res);
    }
    return res;
  }

  /** jStat.lowRegGamma. */
  static double lowRegGamma(double a, double x) {
    double aln = gammaln(a);
    double ap = a;
    double sum = Js.divide(1, a);
    double del = sum;
    double b = x + 1 - a;
    double c = Js.divide(1, 1.0e-30);
    double d = Js.divide(1, b);
    double h = d;
    // -~(V8Math.log((a >= 1) ? a : 1 / a) * 8.5 + a * 0.4 + 17)
    int itMax = -~(int) (Js.plus(Js.times(V8Math.log(a >= 1 ? a : Js.divide(1, a)), 8.5), a * 0.4 + 17));

    if (x < 0 || a <= 0) {
      return Double.NaN;
    } else if (x < a + 1) {
      for (int i = 1; i <= itMax; i++) {
        ap = ap + 1;
        del *= Js.divide(x, ap);
        sum += del;
      }
      return Js.times(sum, V8Math.exp(Js.plus(Js.plus(-x, Js.times(a, V8Math.log(x))), -aln)));
    }

    for (int i = 1; i <= itMax; i++) {
      double an = -i * (i - a);
      b += 2;
      d = an * d + b;
      c = b + an / c;
      d = 1 / d;
      h *= d * c;
    }

    return 1 - h * V8Math.exp(Js.plus(Js.plus(-x, Js.times(a, V8Math.log(x))), -aln));
  }

  /** jStat.factorial. */
  static double factorial(double n) {
    return n < 0 ? Double.NaN : gammafn(n + 1);
  }

  static double factorialln(double n) {
    return n < 0 ? Double.NaN : gammaln(n + 1);
  }

  /** jStat.combination. */
  static double combination(double n, double m) {
    return (n > 170 || m > 170)
        ? V8Math.exp(Js.plus(Js.minus(factorialln(n), factorialln(m)), -factorialln(n - m)))
        : Js.divide(Js.divide(factorial(n), factorial(m)), factorial(n - m));
  }

  /** jStat.betafn, undefined when an argument is not positive. */
  static Double betafn(double x, double y) {
    if (x <= 0 || y <= 0) {
      return null;
    }
    return x + y > 170
        ? V8Math.exp(Js.plus(Js.minus(gammaln(x), gammaln(y)), -gammaln(x + y)))
        : Js.divide(Js.times(gammafn(x), gammafn(y)), gammafn(x + y));
  }

  static double betaln(double x, double y) {
    return Js.plus(Js.minus(gammaln(x), gammaln(y)), -gammaln(x + y));
  }

  /** jStat.betacf. */
  static double betacf(double x, double a, double b) {
    double fpmin = 1e-30;
    double qab = a + b;
    double qap = a + 1;
    double qam = a - 1;
    double c = 1;
    double d = 1 - qab * x / qap;
    double h;

    if (Math.abs(d) < fpmin) {
      d = fpmin;
    }
    d = 1 / d;
    h = d;

    for (int m = 1; m <= 100; m++) {
      double m2 = 2 * m;
      double aa = m * (b - m) * x / ((qam + m2) * (a + m2));
      d = 1 + aa * d;
      if (Math.abs(d) < fpmin) {
        d = fpmin;
      }
      c = 1 + aa / c;
      if (Math.abs(c) < fpmin) {
        c = fpmin;
      }
      d = 1 / d;
      h *= d * c;
      aa = -(a + m) * (qab + m) * x / ((a + m2) * (qap + m2));
      d = 1 + aa * d;
      if (Math.abs(d) < fpmin) {
        d = fpmin;
      }
      c = 1 + aa / c;
      if (Math.abs(c) < fpmin) {
        c = fpmin;
      }
      d = 1 / d;
      double del = d * c;
      h *= del;
      if (Math.abs(del - 1.0) < 3e-7) {
        break;
      }
    }

    return h;
  }

  /** jStat.ibeta, false outside its support as the original returns it. */
  static Object ibeta(double x, double a, double b) {
    double bt = (x == 0 || x == 1)
        ? 0
        : V8Math.exp(Js.plus(Js.plus(Js.minus(Js.minus(gammaln(a + b), gammaln(a)), gammaln(b)),
            Js.times(a, V8Math.log(x))), Js.times(b, V8Math.log(1 - x))));
    if (x < 0 || x > 1) {
      return Boolean.FALSE;
    }
    if (x < (a + 1) / (a + b + 2)) {
      return Js.divide(Js.times(bt, betacf(x, a, b)), a);
    }
    return 1 - Js.divide(Js.times(bt, betacf(1 - x, b, a)), b);
  }

  /** jStat.ibetainv. */
  static double ibetainv(double p, double a, double b) {
    double EPS = 1e-8;
    double a1 = a - 1;
    double b1 = b - 1;
    double lna;
    double lnb;
    double t;
    double u;
    double x;
    double al;
    double h;
    double w;
    if (p <= 0) {
      return 0;
    }
    if (p >= 1) {
      return 1;
    }
    if (a >= 1 && b >= 1) {
      double pp = (p < 0.5) ? p : 1 - p;
      t = Math.sqrt(-2 * V8Math.log(pp));
      x = (2.30753 + t * 0.27061) / (1 + t * (0.99229 + t * 0.04481)) - t;
      if (p < 0.5) {
        x = -x;
      }
      al = (x * x - 3) / 6;
      h = 2 / (1 / (2 * a - 1) + 1 / (2 * b - 1));
      w = (x * Math.sqrt(al + h) / h)
          - (1 / (2 * b - 1) - 1 / (2 * a - 1)) * (al + 5.0 / 6 - 2.0 / (3 * h));
      x = a / (a + b * V8Math.exp(2 * w));
    } else {
      lna = V8Math.log(a / (a + b));
      lnb = V8Math.log(b / (a + b));
      t = V8Math.exp(a * lna) / a;
      u = V8Math.exp(b * lnb) / b;
      w = t + u;
      if (p < t / w) {
        x = V8Math.pow(a * w * p, 1 / a);
      } else {
        x = 1 - V8Math.pow(b * w * (1 - p), 1 / b);
      }
    }
    double afac = -gammaln(a) - gammaln(b) + gammaln(a + b);
    for (int j = 0; j < 10; j++) {
      if (x == 0 || x == 1) {
        return x;
      }
      double err = Js.minus(Js.toNumber(ibeta(x, a, b)), p);
      t = V8Math.exp(Js.plus(Js.plus(Js.times(a1, V8Math.log(x)), Js.times(b1, V8Math.log(1 - x))), afac));
      u = err / t;
      x -= (t = u / (1 - 0.5 * Math.min(1, u * (a1 / x - b1 / (1 - x)))));
      if (x <= 0) {
        x = 0.5 * (x + t);
      }
      if (x >= 1) {
        x = 0.5 * (x + t + 1);
      }
      if (Math.abs(t) < EPS * x && j > 0) {
        break;
      }
    }
    return x;
  }

  /** jStat.gammapinv. */
  static double gammapinv(double p, double a) {
    double a1 = a - 1;
    double EPS = 1e-8;
    double gln = gammaln(a);
    double x;
    double t;
    double u;
    double lna1 = 0;
    double afac = 0;

    if (p >= 1) {
      return Js.max(100, a + 100 * Math.sqrt(a));
    }
    if (p <= 0) {
      return 0;
    }
    if (a > 1) {
      lna1 = V8Math.log(a1);
      afac = V8Math.exp(Js.minus(Js.times(a1, lna1 - 1), gln));
      double pp = (p < 0.5) ? p : 1 - p;
      t = Math.sqrt(-2 * V8Math.log(pp));
      x = (2.30753 + t * 0.27061) / (1 + t * (0.99229 + t * 0.04481)) - t;
      if (p < 0.5) {
        x = -x;
      }
      x = Js.max(1e-3, a * V8Math.pow(1 - 1 / (9 * a) - x / (3 * Math.sqrt(a)), 3));
    } else {
      t = 1 - a * (0.253 + a * 0.12);
      if (p < t) {
        x = V8Math.pow(p / t, 1 / a);
      } else {
        x = 1 - V8Math.log(1 - (p - t) / (1 - t));
      }
    }

    for (int j = 0; j < 12; j++) {
      if (x <= 0) {
        return 0;
      }
      double err = lowRegGamma(a, x) - p;
      if (a > 1) {
        t = afac * V8Math.exp(Js.plus(-(x - a1), Js.times(a1, V8Math.log(x) - lna1)));
      } else {
        t = V8Math.exp(Js.plus(Js.plus(-x, Js.times(a1, V8Math.log(x))), -gln));
      }
      u = err / t;
      x -= (t = u / (1 - 0.5 * Math.min(1, u * ((a - 1) / x - 1))));
      if (x <= 0) {
        x = 0.5 * (x + t);
      }
      if (Math.abs(t) < EPS * x) {
        break;
      }
    }

    return x;
  }

  /** jStat.erf. */
  static double erf(Object xValue) {
    double[] cof = {
      -1.3026537197817094, 6.4196979235649026e-1, 1.9476473204185836e-2,
      -9.561514786808631e-3, -9.46595344482036e-4, 3.66839497852761e-4,
      4.2523324806907e-5, -2.0278578112534e-5, -1.624290004647e-6,
      1.303655835580e-6, 1.5626441722e-8, -8.5238095915e-8,
      6.529054439e-9, 5.059343495e-9, -9.91364156e-10,
      -2.27365122e-10, 9.6467911e-11, 2.394038e-12,
      -6.886027e-12, 8.94487e-13, 3.13092e-13,
      -1.12708e-13, 3.81e-16, 7.106e-15,
      -1.523e-15, -9.4e-17, 1.21e-16,
      -2.8e-17
    };
    int j = cof.length - 1;
    boolean isneg = false;
    double d = 0;
    double dd = 0;
    Object x = xValue;

    if (Js.lessThan(x, 0.0)) {
      x = (Object) (-Js.toNumber(x));
      isneg = true;
    }

    // 2 / (2 + x): the + concatenates an object, as JavaScript's does
    double t = Js.divide(2.0, Js.toNumber(Js.plus(2.0, x)));
    double xNumber = Js.toNumber(x);
    double ty = 4 * t - 2;

    for (; j > 0; j--) {
      double tmp = d;
      d = ty * d - dd + cof[j];
      dd = tmp;
    }

    double res = t * V8Math.exp(-xNumber * xNumber + 0.5 * (cof[0] + ty * d) - dd);
    return isneg ? res - 1 : 1 - res;
  }

  static double erfc(Object x) {
    return 1 - erf(x);
  }

  /** jStat.erfcinv. */
  static double erfcinv(double p) {
    if (p >= 2) {
      return -100;
    }
    if (p <= 0) {
      return 100;
    }
    double pp = (p < 1) ? p : 2 - p;
    double t = Math.sqrt(-2 * V8Math.log(pp / 2));
    double x = -0.70711 * ((2.30753 + t * 0.27061) / (1 + t * (0.99229 + t * 0.04481)) - t);
    for (int j = 0; j < 2; j++) {
      double err = erfc(x) - pp;
      x += err / (1.12837916709551257 * V8Math.exp(-x * x) - x * err);
    }
    return (p < 1) ? x : -x;
  }

  /** The betinc of jStat's binomial cdf. */
  private static double betinc(double x, double a, double b, double eps) {
    double a0 = 0;
    double b0 = 1;
    double a1 = 1;
    double b1 = 1;
    double m9 = 0;
    double a2 = 0;

    while (Math.abs((a1 - a2) / a1) > eps) {
      a2 = a1;
      double c9 = -(a + m9) * (a + b + m9) * x / (a + 2 * m9) / (a + 2 * m9 + 1);
      a0 = a1 + c9 * a0;
      b0 = b1 + c9 * b0;
      m9 = m9 + 1;
      c9 = m9 * (b - m9) * x / (a + 2 * m9 - 1) / (a + 2 * m9);
      a1 = a0 + c9 * a1;
      b1 = b0 + c9 * b1;
      a0 = a0 / b1;
      b0 = b0 / b1;
      a1 = a1 / b1;
      b1 = 1;
    }

    return a1 / a;
  }

  // -----------------------------------------------------------------------------------------
  // Distributions
  // -----------------------------------------------------------------------------------------

  static final class Beta {
    static double pdf(double x, double alpha, double beta) {
      if (x > 1 || x < 0) {
        return 0;
      }
      if (alpha == 1 && beta == 1) {
        return 1;
      }
      if (alpha < 512 && beta < 512) {
        Double bf = betafn(alpha, beta);
        return Js.divide(Js.times(V8Math.pow(x, alpha - 1), V8Math.pow(1 - x, beta - 1)),
            bf == null ? Double.NaN : bf);
      }
      return V8Math.exp(Js.plus(Js.plus(Js.times(alpha - 1, V8Math.log(x)),
          Js.times(beta - 1, V8Math.log(1 - x))), -betaln(alpha, beta)));
    }

    static double cdf(double x, double alpha, double beta) {
      if (x > 1 || x < 0) {
        return x > 1 ? 1 : 0;
      }
      return Js.toNumber(ibeta(x, alpha, beta));
    }

    static double inv(double x, double alpha, double beta) {
      return ibetainv(x, alpha, beta);
    }
  }

  static final class CentralF {
    static double pdf(double x, double df1, double df2) {
      if (x < 0) {
        return 0;
      }
      if (df1 <= 2) {
        if (x == 0 && df1 < 2) {
          return Double.POSITIVE_INFINITY;
        }
        if (x == 0 && df1 == 2) {
          return 1;
        }
        Double bf = betafn(df1 / 2, df2 / 2);
        return Js.times(Js.times(Js.times(Js.divide(1, bf == null ? Double.NaN : bf),
            V8Math.pow(df1 / df2, df1 / 2)), V8Math.pow(x, (df1 / 2) - 1)),
            V8Math.pow(1 + (df1 / df2) * x, -(df1 + df2) / 2));
      }
      double p = (df1 * x) / (df2 + x * df1);
      double q = df2 / (df2 + x * df1);
      double f = df1 * q / 2.0;
      return f * Binomial.pdf((df1 - 2) / 2, (df1 + df2 - 2) / 2, p);
    }

    static double cdf(double x, double df1, double df2) {
      if (x < 0) {
        return 0;
      }
      return Js.toNumber(ibeta((df1 * x) / (df1 * x + df2), df1 / 2, df2 / 2));
    }

    static double inv(double x, double df1, double df2) {
      return df2 / (df1 * (1 / ibetainv(x, df1 / 2, df2 / 2) - 1));
    }
  }

  static final class Chisquare {
    static double pdf(double x, double dof) {
      if (x < 0) {
        return 0;
      }
      return (x == 0 && dof == 2) ? 0.5 : V8Math.exp(
          Js.minus(Js.minus(Js.minus(Js.times(dof / 2 - 1, V8Math.log(x)), x / 2),
              Js.times(dof / 2, V8Math.log(2))), gammaln(dof / 2)));
    }

    static double cdf(double x, double dof) {
      if (x < 0) {
        return 0;
      }
      return lowRegGamma(dof / 2, x / 2);
    }

    static double inv(double p, double dof) {
      return 2 * gammapinv(p, 0.5 * dof);
    }
  }

  static final class Exponential {
    static double pdf(double x, double rate) {
      return x < 0 ? 0 : Js.times(rate, V8Math.exp(Js.times(-rate, x)));
    }

    static double cdf(double x, double rate) {
      return x < 0 ? 0 : 1 - V8Math.exp(-rate * x);
    }

    static double inv(double p, double rate) {
      return -V8Math.log(1 - p) / rate;
    }
  }

  static final class Gamma {
    static double pdf(double x, double shape, double scale) {
      if (x < 0) {
        return 0;
      }
      return (x == 0 && shape == 1) ? 1 / scale
          : V8Math.exp(Js.minus(Js.minus(Js.times(shape - 1, V8Math.log(x)), x / scale),
              gammaln(shape) + shape * V8Math.log(scale)));
    }

    static double cdf(double x, double shape, double scale) {
      if (x < 0) {
        return 0;
      }
      return lowRegGamma(shape, x / scale);
    }

    static double inv(double p, double shape, double scale) {
      return gammapinv(p, shape) * scale;
    }
  }

  static final class Lognormal {
    static double pdf(double x, double mu, double sigma) {
      if (x <= 0) {
        return 0;
      }
      return V8Math.exp(Js.minus(Js.minus(Js.minus(-V8Math.log(x), 0.5 * V8Math.log(2 * Math.PI)),
          V8Math.log(sigma)),
          V8Math.pow(V8Math.log(x) - mu, 2) / (2 * sigma * sigma)));
    }

    static double cdf(double x, double mu, double sigma) {
      if (x < 0) {
        return 0;
      }
      return 0.5 + 0.5 * erf((V8Math.log(x) - mu) / Math.sqrt(2 * sigma * sigma));
    }

    static double inv(double p, double mu, double sigma) {
      return V8Math.exp(-1.41421356237309505 * sigma * erfcinv(2 * p) + mu);
    }
  }

  static final class Normal {
    static double pdf(double x, double mean, double std) {
      return V8Math.exp(Js.minus(Js.minus(-0.5 * V8Math.log(2 * Math.PI), V8Math.log(std)),
          V8Math.pow(x - mean, 2) / (2 * std * std)));
    }

    static double cdf(double x, double mean, double std) {
      return 0.5 * (1 + erf((x - mean) / Math.sqrt(2 * std * std)));
    }

    static double inv(double p, double mean, double std) {
      return -1.41421356237309505 * std * erfcinv(2 * p) + mean;
    }
  }

  static final class StudentT {
    static double pdf(double x, double dof) {
      dof = dof > 1e100 ? 1e100 : dof;
      Double bf = betafn(0.5, dof / 2);
      return Js.times(Js.divide(1, Math.sqrt(dof) * (bf == null ? Double.NaN : bf)),
          V8Math.pow(1 + (x * x) / dof, -((dof + 1) / 2)));
    }

    static double cdf(double x, double dof) {
      double dof2 = dof / 2;
      return Js.toNumber(ibeta((x + Math.sqrt(x * x + dof)) / (2 * Math.sqrt(x * x + dof)), dof2, dof2));
    }

    static double inv(double p, double dof) {
      double x = ibetainv(2 * Math.min(p, 1 - p), 0.5 * dof, 0.5);
      x = Math.sqrt(dof * (1 - x) / x);
      return (p > 0.5) ? x : -x;
    }
  }

  static final class Binomial {
    static double pdf(double k, double n, double p) {
      return (p == 0 || p == 1)
          ? (n * p == k ? 1 : 0)
          : Js.times(Js.times(combination(n, k), V8Math.pow(p, k)), V8Math.pow(1 - p, n - k));
    }

    static double cdf(double x, double n, double p) {
      if (x < 0) {
        return 0;
      }
      if (x >= n) {
        return 1;
      }
      if (p < 0 || p > 1 || n <= 0) {
        return Double.NaN;
      }
      double eps = 1e-10;
      x = Math.floor(x);
      double z = p;
      double a = x + 1;
      double b = n - x;
      double s = a + b;
      double bt = V8Math.exp(Js.plus(Js.plus(Js.minus(Js.minus(gammaln(s), gammaln(b)), gammaln(a)),
          Js.times(a, V8Math.log(z))), Js.times(b, V8Math.log(1 - z))));

      double betacdf;
      if (z < (a + 1) / (s + 2)) {
        betacdf = bt * betinc(z, a, b, eps);
      } else {
        betacdf = 1 - bt * betinc(1 - z, b, a, eps);
      }

      return Js.round((1 - betacdf) * (1 / eps)) / (1 / eps);
    }
  }

  static final class Negbin {
    static Object pdf(double k, double r, double p) {
      if (Js.toInt32(k) != k || k < 0) {
        return Boolean.FALSE;
      }
      return Js.times(Js.times(combination(k + r - 1, r - 1), V8Math.pow(1 - p, k)), V8Math.pow(p, r));
    }

    static double cdf(double x, double r, double p) {
      if (x < 0) {
        return 0;
      }
      double sum = 0;
      for (int k = 0; k <= x; k++) {
        sum += Js.toNumber(pdf(k, r, p));
      }
      return sum;
    }
  }

  static final class Poisson {
    static double pdf(double k, double l) {
      if (l < 0 || (k % 1) != 0 || k < 0) {
        return 0;
      }
      return Js.divide(Js.times(V8Math.pow(l, k), V8Math.exp(-l)), factorial(k));
    }

    static double cdf(double x, double l) {
      // The reference builds an array with the probability of every k from 0 to x and sums it
      // backwards; pushing past 2^32-1 elements throws, and the values from k = 171 are 0 or
      // NaN, because their factorial is infinite.
      if (x < 0) {
        return 0;
      }
      if (x >= 4294967295.0) {
        // The array the reference builds cannot hold more than 2^32-1 elements.
        throw JsException.range("Invalid array length");
      }
      double last = Math.floor(x);
      double sum = 0;
      if (last > 170 && infiniteBeyond(l, last)) {
        return Double.NaN;
      }
      for (double k = Math.min(last, 170); k >= 0; k = Js.minus(k, 1)) {
        sum = Js.plus(sum, pdf(k, l));
      }
      return sum;
    }

    /**
     * Whether the probabilities from k = 171 to {@code last} hold a NaN, which they do when
     * pow(l, k) * exp(-l) is not finite while the factorial in their denominator is infinite.
     */
    private static boolean infiniteBeyond(double l, double last) {
      if (l < 0 || l <= 1) {
        return false; // pdf returns 0, or pow(l, k) stays within [0, 1]
      }
      double factor = V8Math.exp(-l);
      double largest = V8Math.pow(l, last);
      return !Double.isFinite(Js.times(largest, factor));
    }
  }

  /** jStat.normalci with the (value, alpha, sd, n) parameters. */
  static double[] normalci(double value, double alpha, double sd, double n) {
    double change = Math.abs(Js.times(Js.times(Normal.inv(alpha / 2, 0, 1), sd), 1 / Math.sqrt(n)));
    return new double[] {value - change, value + change};
  }

  /** jStat.tci with the (value, alpha, sd, n) parameters. */
  static double[] tci(double value, double alpha, double sd, double n) {
    double change = Math.abs(Js.times(Js.times(StudentT.inv(alpha / 2, n - 1), sd), 1 / Math.sqrt(n)));
    return new double[] {value - change, value + change};
  }
}
