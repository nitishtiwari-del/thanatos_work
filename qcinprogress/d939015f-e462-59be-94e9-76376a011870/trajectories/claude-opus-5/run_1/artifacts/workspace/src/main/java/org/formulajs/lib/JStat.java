// The statistics this file computes are ported from jStat 1.9.6 (jstat.github.io), which the JavaScript library
// depends on, keeping its algorithms and iteration counts so that the answers agree bit for bit.
//
// Copyright (c) 2013 jStat
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated
// documentation files (the "Software"), to deal in the Software without restriction, including without limitation the
// rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to
// permit persons to whom the Software is furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all copies or substantial portions of the
// Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE
// WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
// COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR
// OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
package org.formulajs.lib;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSSort;
import org.formulajs.js.Undefined;

/** The parts of jStat the library uses. */
public final class JStat {
  private JStat() {}

  // ---------------------------------------------------------------- vector

  /** The element at an index, which is undefined and so NaN past the end as in JavaScript. */
  private static double at(double[] arr, int index) {
    return index < arr.length ? arr[index] : Double.NaN;
  }

  public static double sum(double[] arr) {
    double sum = 0;
    int i = arr.length;
    while (--i >= 0) {
      sum += arr[i];
    }
    return sum;
  }

  public static double mean(double[] arr) {
    return sum(arr) / arr.length;
  }

  public static double sumsqerr(double[] arr) {
    double mean = mean(arr);
    double sum = 0;
    int i = arr.length;
    while (--i >= 0) {
      double tmp = arr[i] - mean;
      sum += tmp * tmp;
    }
    return sum;
  }

  public static double variance(double[] arr, boolean sample) {
    return sumsqerr(arr) / (arr.length - (sample ? 1 : 0));
  }

  public static double stdev(double[] arr, boolean sample) {
    return Math.sqrt(variance(arr, sample));
  }

  public static double geomean(double[] arr) {
    double[] logs = new double[arr.length];
    for (int i = 0; i < arr.length; i++) {
      logs[i] = StrictMath.log(arr[i]);
    }
    return StrictMath.exp(mean(logs));
  }

  public static double covariance(double[] arr1, double[] arr2) {
    double u = mean(arr1);
    double v = mean(arr2);
    int arr1Len = arr1.length;
    double[] sqDev = new double[arr1Len];
    for (int i = 0; i < arr1Len; i++) {
      sqDev[i] = (arr1[i] - u) * (at(arr2, i) - v);
    }
    return sum(sqDev) / (arr1Len - 1);
  }

  public static double corrcoeff(double[] arr1, double[] arr2) {
    return covariance(arr1, arr2) / stdev(arr1, true) / stdev(arr2, true);
  }

  /** The median of values that need not be numbers, as the library may pass them. */
  public static Object median(JSArray arr) {
    int arrlen = arr.length();
    JSArray sorted = arr.slice(0);
    sorted.sort((a, b) -> JS.toNumber(a) - JS.toNumber(b));
    if ((arrlen & 1) == 0) {
      Object low = sorted.get(arrlen / 2 - 1);
      Object high = sorted.get(arrlen / 2);
      return Double.valueOf(JS.toNumber(JS.add(low, high)) / 2);
    }
    return sorted.get(arrlen / 2);
  }

  // ---------------------------------------------------------------- matrix

  public static Object rows(Object arr) {
    Object length = JS.lengthOf(arr);
    return JS.truthy(length) ? length : Double.valueOf(1);
  }

  public static Object cols(Object arr) {
    Object length = JS.lengthOf(JS.index(arr, 0));
    return JS.truthy(length) ? length : Double.valueOf(1);
  }

  public static Object row(Object arr, Object index) {
    if (index instanceof JSArray indexes) {
      return indexes.map(i -> row(arr, i));
    }
    return JS.index(arr, JS.toNumber(index));
  }

  public static Object col(Object arr, Object index) {
    double size = JS.toNumber(JS.lengthOf(arr));
    if (index instanceof JSArray indexes) {
      JSArray submat = JSArray.empty();
      for (int j = 0; j < size; j++) {
        JSArray row = JSArray.empty();
        for (int i = 0; i < indexes.length(); i++) {
          row.push(Undefined.VALUE);
        }
        submat.push(row);
      }
      for (int i = 0; i < indexes.length(); i++) {
        for (int j = 0; j < size; j++) {
          ((JSArray) submat.get(j)).set(i, JS.index(JS.index(arr, j), JS.toNumber(indexes.get(i))));
        }
      }
      return submat;
    }
    JSArray column = JSArray.empty();
    for (int i = 0; i < size; i++) {
      column.push(JSArray.of(JS.index(JS.index(arr, i), JS.toNumber(index))));
    }
    return column;
  }

  // ---------------------------------------------------------------- special functions

  public static double gammaln(double x) {
    int j = 0;
    double[] cof = {
      76.18009172947146, -86.50532032941677, 24.01409824083091,
      -1.231739572450155, 0.1208650973866179e-2, -0.5395239384953e-5
    };
    double ser = 1.000000000190015;
    double xx = x;
    double y = x;
    double tmp = x + 5.5;
    tmp -= (xx + 0.5) * StrictMath.log(tmp);
    for (; j < 6; j++) {
      ser += cof[j] / ++y;
    }
    return StrictMath.log(2.5066282746310005 * ser / xx) - tmp;
  }

  public static double gammafn(double x) {
    double[] p = {
      -1.716185138865495, 24.76565080557592, -379.80425647094563,
      629.3311553128184, 866.9662027904133, -31451.272968848367,
      -36144.413418691176, 66456.14382024054
    };
    double[] q = {
      -30.8402300119739, 315.35062697960416, -1015.1563674902192,
      -3107.771671572311, 22538.118420980151, 4755.8462775278811,
      -134659.9598649693, -115132.2596755535
    };
    double fact = Double.NaN;
    boolean hasFact = false;
    int n = 0;
    double xden = 0;
    double xnum = 0;
    double y = x;
    double z;
    double yi;
    double res;
    if (x > 171.6243769536076) {
      return Double.POSITIVE_INFINITY;
    }
    if (y <= 0) {
      res = y % 1 + 3.6e-16;
      if (res != 0 && !Double.isNaN(res)) {
        fact = ((JS.toInt32(y) & 1) == 0 ? 1 : -1) * Math.PI / StrictMath.sin(Math.PI * res);
        hasFact = true;
        y = 1 - y;
      } else {
        return Double.POSITIVE_INFINITY;
      }
    }
    yi = y;
    if (y < 1) {
      z = y;
      y = y + 1;
    } else {
      n = JS.toInt32(y) - 1;
      y -= n;
      z = y - 1;
    }
    for (int i = 0; i < 8; ++i) {
      xnum = (xnum + p[i]) * z;
      xden = xden * z + q[i];
    }
    res = xnum / xden + 1;
    if (yi < y) {
      res /= yi;
    } else if (yi > y) {
      for (int i = 0; i < n; ++i) {
        res *= y;
        y++;
      }
    }
    if (hasFact) {
      res = fact / res;
    }
    return res;
  }

  /** The lower regularized incomplete gamma function. */
  public static double lowRegGamma(double a, double x) {
    double aln = gammaln(a);
    double ap = a;
    double sum = 1 / a;
    double del = sum;
    double b = x + 1 - a;
    double c = 1 / 1.0e-30;
    double d = 1 / b;
    double h = d;
    int i = 1;
    int itmax = JS.toInt32(StrictMath.log(a >= 1 ? a : 1 / a) * 8.5 + a * 0.4 + 17) + 1;
    double an;

    if (x < 0 || a <= 0) {
      return Double.NaN;
    } else if (x < a + 1) {
      for (; i <= itmax; i++) {
        sum += del *= x / ++ap;
      }
      return sum * StrictMath.exp(-x + a * StrictMath.log(x) - aln);
    }
    for (; i <= itmax; i++) {
      an = -i * (i - a);
      b += 2;
      d = an * d + b;
      c = b + an / c;
      d = 1 / d;
      h *= d * c;
    }
    return 1 - h * StrictMath.exp(-x + a * StrictMath.log(x) - aln);
  }

  public static double factorialln(double n) {
    return n < 0 ? Double.NaN : gammaln(n + 1);
  }

  public static double factorial(double n) {
    return n < 0 ? Double.NaN : gammafn(n + 1);
  }

  public static double combination(double n, double m) {
    return (n > 170 || m > 170)
        ? StrictMath.exp(combinationln(n, m))
        : (factorial(n) / factorial(m)) / factorial(n - m);
  }

  public static double combinationln(double n, double m) {
    return factorialln(n) - factorialln(m) - factorialln(n - m);
  }

  public static double betafn(double x, double y) {
    if (x <= 0 || y <= 0) {
      return Double.NaN;
    }
    return (x + y > 170) ? StrictMath.exp(betaln(x, y)) : gammafn(x) * gammafn(y) / gammafn(x + y);
  }

  public static double betaln(double x, double y) {
    return gammaln(x) + gammaln(y) - gammaln(x + y);
  }

  /** The continued fraction for the incomplete beta function, by modified Lentz's method. */
  public static double betacf(double x, double a, double b) {
    double fpmin = 1e-30;
    int m = 1;
    double qab = a + b;
    double qap = a + 1;
    double qam = a - 1;
    double c = 1;
    double d = 1 - qab * x / qap;
    double m2;
    double aa;
    double del;
    double h;

    if (Math.abs(d) < fpmin) {
      d = fpmin;
    }
    d = 1 / d;
    h = d;

    for (; m <= 100; m++) {
      m2 = 2 * m;
      aa = m * (b - m) * x / ((qam + m2) * (a + m2));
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
      del = d * c;
      h *= del;
      if (Math.abs(del - 1.0) < 3e-7) {
        break;
      }
    }
    return h;
  }

  /** The inverse of the lower regularized incomplete gamma function. */
  public static double gammapinv(double p, double a) {
    int j = 0;
    double a1 = a - 1;
    double eps = 1e-8;
    double gln = gammaln(a);
    double x;
    double err;
    double t;
    double u;
    double pp;
    double lna1 = 0;
    double afac = 0;

    if (p >= 1) {
      return Math.max(100, a + 100 * Math.sqrt(a));
    }
    if (p <= 0) {
      return 0;
    }
    if (a > 1) {
      lna1 = StrictMath.log(a1);
      afac = StrictMath.exp(a1 * (lna1 - 1) - gln);
      pp = (p < 0.5) ? p : 1 - p;
      t = Math.sqrt(-2 * StrictMath.log(pp));
      x = (2.30753 + t * 0.27061) / (1 + t * (0.99229 + t * 0.04481)) - t;
      if (p < 0.5) {
        x = -x;
      }
      x = Math.max(1e-3, a * StrictMath.pow(1 - 1 / (9 * a) - x / (3 * Math.sqrt(a)), 3));
    } else {
      t = 1 - a * (0.253 + a * 0.12);
      if (p < t) {
        x = StrictMath.pow(p / t, 1 / a);
      } else {
        x = 1 - StrictMath.log(1 - (p - t) / (1 - t));
      }
    }

    for (; j < 12; j++) {
      if (x <= 0) {
        return 0;
      }
      err = lowRegGamma(a, x) - p;
      if (a > 1) {
        t = afac * StrictMath.exp(-(x - a1) + a1 * (StrictMath.log(x) - lna1));
      } else {
        t = StrictMath.exp(-x + a1 * StrictMath.log(x) - gln);
      }
      u = err / t;
      t = u / (1 - 0.5 * Math.min(1, u * ((a - 1) / x - 1)));
      x -= t;
      if (x <= 0) {
        x = 0.5 * (x + t);
      }
      if (Math.abs(t) < eps * x) {
        break;
      }
    }
    return x;
  }

  public static double erf(double xArg) {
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
    double x = xArg;
    double t;
    double ty;
    double tmp;
    double res;

    if (x < 0) {
      x = -x;
      isneg = true;
    }

    t = 2 / (2 + x);
    ty = 4 * t - 2;

    for (; j > 0; j--) {
      tmp = d;
      d = ty * d - dd + cof[j];
      dd = tmp;
    }

    res = t * StrictMath.exp(-x * x + 0.5 * (cof[0] + ty * d) - dd);
    return isneg ? res - 1 : 1 - res;
  }

  public static double erfc(double x) {
    return 1 - erf(x);
  }

  /**
   * The error function as ERFC reaches it, with an unparsed argument: the original adds two to the value, so a
   * numeric string is concatenated rather than added.
   */
  public static double erfLoose(Object xArg) {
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
    Object x = xArg;
    if (JS.lt(x, 0.0)) {
      x = Double.valueOf(-JS.toNumber(x));
      isneg = true;
    }
    double t = 2 / JS.toNumber(JS.add(Double.valueOf(2), x));
    double ty = 4 * t - 2;
    double tmp;
    for (; j > 0; j--) {
      tmp = d;
      d = ty * d - dd + cof[j];
      dd = tmp;
    }
    double xx = JS.toNumber(x);
    double res = t * StrictMath.exp(-xx * xx + 0.5 * (cof[0] + ty * d) - dd);
    return isneg ? res - 1 : 1 - res;
  }

  public static double erfcinv(double p) {
    int j = 0;
    double x;
    double err;
    double t;
    double pp;
    if (p >= 2) {
      return -100;
    }
    if (p <= 0) {
      return 100;
    }
    pp = (p < 1) ? p : 2 - p;
    t = Math.sqrt(-2 * StrictMath.log(pp / 2));
    x = -0.70711 * ((2.30753 + t * 0.27061) / (1 + t * (0.99229 + t * 0.04481)) - t);
    for (; j < 2; j++) {
      err = erfc(x) - pp;
      x += err / (1.12837916709551257 * StrictMath.exp(-x * x) - x * err);
    }
    return (p < 1) ? x : -x;
  }

  /** The inverse of the incomplete beta function. */
  public static double ibetainv(double p, double a, double b) {
    double eps = 1e-8;
    double a1 = a - 1;
    double b1 = b - 1;
    int j = 0;
    double lna;
    double lnb;
    double pp;
    double t;
    double u;
    double err;
    double x;
    double al;
    double h;
    double w;
    double afac;
    if (p <= 0) {
      return 0;
    }
    if (p >= 1) {
      return 1;
    }
    if (a >= 1 && b >= 1) {
      pp = (p < 0.5) ? p : 1 - p;
      t = Math.sqrt(-2 * StrictMath.log(pp));
      x = (2.30753 + t * 0.27061) / (1 + t * (0.99229 + t * 0.04481)) - t;
      if (p < 0.5) {
        x = -x;
      }
      al = (x * x - 3) / 6;
      h = 2 / (1 / (2 * a - 1) + 1 / (2 * b - 1));
      w = (x * Math.sqrt(al + h) / h) - (1 / (2 * b - 1) - 1 / (2 * a - 1)) * (al + 5.0 / 6 - 2 / (3 * h));
      x = a / (a + b * StrictMath.exp(2 * w));
    } else {
      lna = StrictMath.log(a / (a + b));
      lnb = StrictMath.log(b / (a + b));
      t = StrictMath.exp(a * lna) / a;
      u = StrictMath.exp(b * lnb) / b;
      w = t + u;
      if (p < t / w) {
        x = StrictMath.pow(a * w * p, 1 / a);
      } else {
        x = 1 - StrictMath.pow(b * w * (1 - p), 1 / b);
      }
    }
    afac = -gammaln(a) - gammaln(b) + gammaln(a + b);
    for (; j < 10; j++) {
      if (x == 0 || x == 1) {
        return x;
      }
      err = ibetaNum(x, a, b) - p;
      t = StrictMath.exp(a1 * StrictMath.log(x) + b1 * StrictMath.log(1 - x) + afac);
      u = err / t;
      t = u / (1 - 0.5 * Math.min(1, u * (a1 / x - b1 / (1 - x))));
      x -= t;
      if (x <= 0) {
        x = 0.5 * (x + t);
      }
      if (x >= 1) {
        x = 0.5 * (x + t + 1);
      }
      if (Math.abs(t) < eps * x && j > 0) {
        break;
      }
    }
    return x;
  }

  /** The incomplete beta function, which answers false outside the unit interval as the original does. */
  public static Object ibeta(double x, double a, double b) {
    double bt = (x == 0 || x == 1) ? 0
        : StrictMath.exp(gammaln(a + b) - gammaln(a) - gammaln(b) + a * StrictMath.log(x)
            + b * StrictMath.log(1 - x));
    if (x < 0 || x > 1) {
      return Boolean.FALSE;
    }
    if (x < (a + 1) / (a + b + 2)) {
      return Double.valueOf(bt * betacf(x, a, b) / a);
    }
    return Double.valueOf(1 - bt * betacf(1 - x, b, a) / b);
  }

  /** The incomplete beta function where the caller goes on to compute with it. */
  public static double ibetaNum(double x, double a, double b) {
    return JS.toNumber(ibeta(x, a, b));
  }

  // ---------------------------------------------------------------- distributions

  public static double betaPdf(double x, double alpha, double beta) {
    if (x > 1 || x < 0) {
      return 0;
    }
    if (alpha == 1 && beta == 1) {
      return 1;
    }
    if (alpha < 512 && beta < 512) {
      return (StrictMath.pow(x, alpha - 1) * StrictMath.pow(1 - x, beta - 1)) / betafn(alpha, beta);
    }
    return StrictMath.exp((alpha - 1) * StrictMath.log(x) + (beta - 1) * StrictMath.log(1 - x)
        - betaln(alpha, beta));
  }

  public static Object betaCdf(double x, double alpha, double beta) {
    return (x > 1 || x < 0) ? (Object) Double.valueOf(x > 1 ? 1 : 0) : ibeta(x, alpha, beta);
  }

  public static double betaInv(double x, double alpha, double beta) {
    return ibetainv(x, alpha, beta);
  }

  public static double centralFPdf(double x, double df1, double df2) {
    double p;
    double q;
    double f;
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
      return (1 / betafn(df1 / 2, df2 / 2)) * StrictMath.pow(df1 / df2, df1 / 2)
          * StrictMath.pow(x, (df1 / 2) - 1) * StrictMath.pow((1 + (df1 / df2) * x), -(df1 + df2) / 2);
    }
    p = (df1 * x) / (df2 + x * df1);
    q = df2 / (df2 + x * df1);
    f = df1 * q / 2.0;
    return f * binomialPdf((df1 - 2) / 2, (df1 + df2 - 2) / 2, p);
  }

  public static Object centralFCdf(double x, double df1, double df2) {
    if (x < 0) {
      return Double.valueOf(0);
    }
    return ibeta((df1 * x) / (df1 * x + df2), df1 / 2, df2 / 2);
  }

  public static double centralFInv(double x, double df1, double df2) {
    return df2 / (df1 * (1 / ibetainv(x, df1 / 2, df2 / 2) - 1));
  }

  public static double chisquarePdf(double x, double dof) {
    if (x < 0) {
      return 0;
    }
    return (x == 0 && dof == 2) ? 0.5
        : StrictMath.exp((dof / 2 - 1) * StrictMath.log(x) - x / 2 - (dof / 2) * StrictMath.log(2)
            - gammaln(dof / 2));
  }

  public static double chisquareCdf(double x, double dof) {
    if (x < 0) {
      return 0;
    }
    return lowRegGamma(dof / 2, x / 2);
  }

  public static double chisquareInv(double p, double dof) {
    return 2 * gammapinv(p, 0.5 * dof);
  }

  public static double exponentialPdf(double x, double rate) {
    return x < 0 ? 0 : rate * StrictMath.exp(-rate * x);
  }

  public static double exponentialCdf(double x, double rate) {
    return x < 0 ? 0 : 1 - StrictMath.exp(-rate * x);
  }

  public static double gammaPdf(double x, double shape, double scale) {
    if (x < 0) {
      return 0;
    }
    return (x == 0 && shape == 1) ? 1 / scale
        : StrictMath.exp((shape - 1) * StrictMath.log(x) - x / scale - gammaln(shape)
            - shape * StrictMath.log(scale));
  }

  public static double gammaCdf(double x, double shape, double scale) {
    if (x < 0) {
      return 0;
    }
    return lowRegGamma(shape, x / scale);
  }

  public static double gammaInv(double p, double shape, double scale) {
    return gammapinv(p, shape) * scale;
  }

  public static double lognormalPdf(double x, double mu, double sigma) {
    if (x <= 0) {
      return 0;
    }
    return StrictMath.exp(-StrictMath.log(x) - 0.5 * StrictMath.log(2 * Math.PI) - StrictMath.log(sigma)
        - StrictMath.pow(StrictMath.log(x) - mu, 2) / (2 * sigma * sigma));
  }

  public static double lognormalCdf(double x, double mu, double sigma) {
    if (x < 0) {
      return 0;
    }
    return 0.5 + (0.5 * erf((StrictMath.log(x) - mu) / Math.sqrt(2 * sigma * sigma)));
  }

  public static double lognormalInv(double p, double mu, double sigma) {
    return StrictMath.exp(-1.41421356237309505 * sigma * erfcinv(2 * p) + mu);
  }

  public static double normalPdf(double x, double mean, double std) {
    return StrictMath.exp(-0.5 * StrictMath.log(2 * Math.PI) - StrictMath.log(std)
        - StrictMath.pow(x - mean, 2) / (2 * std * std));
  }

  public static double normalCdf(double x, double mean, double std) {
    return 0.5 * (1 + erf((x - mean) / Math.sqrt(2 * std * std)));
  }

  public static double normalInv(double p, double mean, double std) {
    return -1.41421356237309505 * std * erfcinv(2 * p) + mean;
  }

  public static double studenttPdf(double x, double dofArg) {
    double dof = dofArg > 1e100 ? 1e100 : dofArg;
    return (1 / (Math.sqrt(dof) * betafn(0.5, dof / 2)))
        * StrictMath.pow(1 + ((x * x) / dof), -((dof + 1) / 2));
  }

  public static Object studenttCdf(double x, double dof) {
    double dof2 = dof / 2;
    return ibeta((x + Math.sqrt(x * x + dof)) / (2 * Math.sqrt(x * x + dof)), dof2, dof2);
  }

  public static double studenttInv(double p, double dof) {
    double x = ibetainv(2 * Math.min(p, 1 - p), 0.5 * dof, 0.5);
    x = Math.sqrt(dof * (1 - x) / x);
    return (p > 0.5) ? x : -x;
  }

  public static double binomialPdf(double k, double n, double p) {
    return (p == 0 || p == 1)
        ? ((n * p) == k ? 1 : 0)
        : combination(n, k) * StrictMath.pow(p, k) * StrictMath.pow(1 - p, n - k);
  }

  public static double binomialCdf(double xArg, double n, double p) {
    double betacdf;
    double eps = 1e-10;

    if (xArg < 0) {
      return 0;
    }
    if (xArg >= n) {
      return 1;
    }
    if (p < 0 || p > 1 || n <= 0) {
      return Double.NaN;
    }

    double x = Math.floor(xArg);
    double z = p;
    double a = x + 1;
    double b = n - x;
    double s = a + b;
    double bt = StrictMath.exp(gammaln(s) - gammaln(b) - gammaln(a) + a * StrictMath.log(z)
        + b * StrictMath.log(1 - z));

    if (z < (a + 1) / (s + 2)) {
      betacdf = bt * betinc(z, a, b, eps);
    } else {
      betacdf = 1 - bt * betinc(1 - z, b, a, eps);
    }
    return JS.round((1 - betacdf) * (1 / eps)) / (1 / eps);
  }

  private static double betinc(double x, double a, double b, double eps) {
    double a0 = 0;
    double b0 = 1;
    double a1 = 1;
    double b1 = 1;
    double m9 = 0;
    double a2 = 0;
    double c9;

    while (Math.abs((a1 - a2) / a1) > eps) {
      a2 = a1;
      c9 = -(a + m9) * (a + b + m9) * x / (a + 2 * m9) / (a + 2 * m9 + 1);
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

  /** The negative binomial density, which answers false for a non integral count as the original does. */
  public static Object negbinPdf(double k, double r, double p) {
    if (k != uint32(k)) {
      return Boolean.FALSE;
    }
    if (k < 0) {
      return Double.valueOf(0);
    }
    return Double.valueOf(combination(k + r - 1, r - 1) * StrictMath.pow(1 - p, k) * StrictMath.pow(p, r));
  }

  private static double uint32(double value) {
    if (Double.isNaN(value) || Double.isInfinite(value)) {
      return 0;
    }
    double truncated = value < 0 ? Math.ceil(value) : Math.floor(value);
    double remainder = truncated % 4294967296.0;
    if (remainder < 0) {
      remainder += 4294967296.0;
    }
    return remainder;
  }

  public static Object negbinCdf(double x, double r, double p) {
    double sum = 0;
    double k = 0;
    if (x < 0) {
      return Double.valueOf(0);
    }
    for (; k <= x; k++) {
      Object density = negbinPdf(k, r, p);
      sum = JS.toNumber(JS.add(Double.valueOf(sum), density));
    }
    return Double.valueOf(sum);
  }

  public static double poissonPdf(double k, double l) {
    if (l < 0 || (k % 1) != 0 || k < 0) {
      return 0;
    }
    return StrictMath.pow(l, k) * StrictMath.exp(-l) / factorial(k);
  }

  public static double poissonCdf(double x, double l) {
    List<Double> sumarr = new ArrayList<>();
    double k = 0;
    if (x < 0) {
      return 0;
    }
    for (; k <= x; k++) {
      sumarr.add(poissonPdf(k, l));
    }
    double[] values = new double[sumarr.size()];
    for (int i = 0; i < values.length; i++) {
      values[i] = sumarr.get(i);
    }
    return sum(values);
  }

  // ---------------------------------------------------------------- confidence intervals

  /** {@code jStat.normalci(value, alpha, standardDeviation, size)}. */
  public static double[] normalci(double value, double alpha, double standardDeviation, double size) {
    double change = Math.abs(normalInv(alpha / 2, 0, 1) * standardDeviation / Math.sqrt(size));
    return new double[] {value - change, value + change};
  }

  /** {@code jStat.tci(value, alpha, standardDeviation, size)}. */
  public static double[] tci(double value, double alpha, double standardDeviation, double size) {
    double change = Math.abs(studenttInv(alpha / 2, size - 1) * standardDeviation / Math.sqrt(size));
    return new double[] {value - change, value + change};
  }

  /** The sort comparator for ascending numbers, which jStat uses. */
  public static JSSort.Comparator ascending() {
    return (a, b) -> JS.toNumber(a) - JS.toNumber(b);
  }
}
