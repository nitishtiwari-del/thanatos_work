// The Bessel functions in this file are ported from bessel.js 1.0.2 (C) 2013-present SheetJS -- http://sheetjs.com,
// which the JavaScript library depends on. Licensed under the Apache License, Version 2.0; a copy of the licence is at
// http://www.apache.org/licenses/LICENSE-2.0. The polynomial coefficients and the iteration are kept as they are so
// that the answers agree bit for bit.
package org.formulajs.lib;

import org.formulajs.js.JS;

/** The Bessel functions of the first and second kind, plain and modified. */
public final class Bessel {
  private Bessel() {}

  private static double horner(double[] arr, double v) {
    double z = 0;
    for (int i = 0; i < arr.length; ++i) {
      z = v * z + arr[i];
    }
    return z;
  }

  /** The sign {@code (n%2) ? -1 : 1} gives, with the truthiness of JavaScript. */
  private static double oddSign(double n) {
    return JS.truthy(Double.valueOf(n % 2)) ? -1 : 1;
  }

  private static double besselIter(double x, double n, double f0Arg, double f1Arg, double sign) {
    if (n == 0) {
      return f0Arg;
    }
    if (n == 1) {
      return f1Arg;
    }
    double tdx = 2 / x;
    double f0 = f0Arg;
    double f1 = f1Arg;
    double f2 = f1;
    for (int o = 1; o < n; ++o) {
      f2 = f1 * o * tdx + sign * f0;
      f0 = f1;
      f1 = f2;
    }
    return f2;
  }

  // ---------------------------------------------------------------- besselj

  private static final double W = 0.636619772;

  private static final double[] J0_A1A = {
    -184.9052456, 77392.33017, -11214424.18, 651619640.7, -13362590354.0, 57568490574.0
  };
  private static final double[] J0_A2A = {
    1.0, 267.8532712, 59272.64853, 9494680.718, 1029532985.0, 57568490411.0
  };
  private static final double[] J0_A1B = {
    0.2093887211e-6, -0.2073370639e-5, 0.2734510407e-4, -0.1098628627e-2, 1.0
  };
  private static final double[] J0_A2B = {
    -0.934935152e-7, 0.7621095161e-6, -0.6911147651e-5, 0.1430488765e-3, -0.1562499995e-1
  };

  private static double j0(double x) {
    double a;
    double a1;
    double a2;
    double y = x * x;
    if (x < 8) {
      a1 = horner(J0_A1A, y);
      a2 = horner(J0_A2A, y);
      a = a1 / a2;
    } else {
      double xx = x - 0.785398164;
      y = 64 / y;
      a1 = horner(J0_A1B, y);
      a2 = horner(J0_A2B, y);
      a = Math.sqrt(W / x) * (StrictMath.cos(xx) * a1 - StrictMath.sin(xx) * a2 * 8 / x);
    }
    return a;
  }

  private static final double[] J1_A1A = {
    -30.16036606, 15704.48260, -2972611.439, 242396853.1, -7895059235.0, 72362614232.0
  };
  private static final double[] J1_A2A = {
    1.0, 376.9991397, 99447.43394, 18583304.74, 2300535178.0, 144725228442.0
  };
  private static final double[] J1_A1B = {
    -0.240337019e-6, 0.2457520174e-5, -0.3516396496e-4, 0.183105e-2, 1.0
  };
  private static final double[] J1_A2B = {
    0.105787412e-6, -0.88228987e-6, 0.8449199096e-5, -0.2002690873e-3, 0.04687499995
  };

  private static double j1(double x) {
    double a;
    double a1;
    double a2;
    double y = x * x;
    double xx = Math.abs(x) - 2.356194491;
    if (Math.abs(x) < 8) {
      a1 = x * horner(J1_A1A, y);
      a2 = horner(J1_A2A, y);
      a = a1 / a2;
    } else {
      y = 64 / y;
      a1 = horner(J1_A1B, y);
      a2 = horner(J1_A2B, y);
      a = Math.sqrt(W / Math.abs(x))
          * (StrictMath.cos(xx) * a1 - StrictMath.sin(xx) * a2 * 8 / Math.abs(x));
      if (x < 0) {
        a = -a;
      }
    }
    return a;
  }

  public static double besselj(double x, double nArg) {
    double n = JS.round(nArg);
    if (Double.isNaN(x) || Double.isInfinite(x)) {
      return Double.isNaN(x) ? x : 0;
    }
    if (n < 0) {
      return oddSign(n) * besselj(x, -n);
    }
    if (x < 0) {
      return oddSign(n) * besselj(-x, n);
    }
    if (n == 0) {
      return j0(x);
    }
    if (n == 1) {
      return j1(x);
    }
    if (x == 0) {
      return 0;
    }

    double ret = 0.0;
    if (x > n) {
      ret = besselIter(x, n, j0(x), j1(x), -1);
    } else {
      double m = 2 * Math.floor((n + Math.floor(Math.sqrt(40 * n))) / 2);
      boolean jsum = false;
      double bjp = 0.0;
      double sum = 0.0;
      double bj = 1.0;
      double bjm = 0.0;
      double tox = 2 / x;
      for (double j = m; j > 0; j--) {
        bjm = j * tox * bj - bjp;
        bjp = bj;
        bj = bjm;
        if (Math.abs(bj) > 1e10) {
          bj *= 1e-10;
          bjp *= 1e-10;
          ret *= 1e-10;
          sum *= 1e-10;
        }
        if (jsum) {
          sum += bj;
        }
        jsum = !jsum;
        if (j == n) {
          ret = bjp;
        }
      }
      sum = 2.0 * sum - bj;
      ret /= sum;
    }
    return ret;
  }

  // ---------------------------------------------------------------- bessely

  private static final double[] Y0_A1A = {
    228.4622733, -86327.92757, 10879881.29, -512359803.6, 7062834065.0, -2957821389.0
  };
  private static final double[] Y0_A2A = {
    1.0, 226.1030244, 47447.26470, 7189466.438, 745249964.8, 40076544269.0
  };
  private static final double[] Y0_A1B = {
    0.2093887211e-6, -0.2073370639e-5, 0.2734510407e-4, -0.1098628627e-2, 1.0
  };
  private static final double[] Y0_A2B = {
    -0.934945152e-7, 0.7621095161e-6, -0.6911147651e-5, 0.1430488765e-3, -0.1562499995e-1
  };

  private static double y0(double x) {
    double a;
    double a1;
    double a2;
    double y = x * x;
    double xx = x - 0.785398164;
    if (x < 8) {
      a1 = horner(Y0_A1A, y);
      a2 = horner(Y0_A2A, y);
      a = a1 / a2 + W * besselj(x, 0) * StrictMath.log(x);
    } else {
      y = 64 / y;
      a1 = horner(Y0_A1B, y);
      a2 = horner(Y0_A2B, y);
      a = Math.sqrt(W / x) * (StrictMath.sin(xx) * a1 + StrictMath.cos(xx) * a2 * 8 / x);
    }
    return a;
  }

  private static final double[] Y1_A1A = {
    0.8511937935e4, -0.4237922726e7, 0.7349264551e9, -0.5153438139e11, 0.1275274390e13, -0.4900604943e13
  };
  private static final double[] Y1_A2A = {
    1, 0.3549632885e3, 0.1020426050e6, 0.2245904002e8, 0.3733650367e10, 0.4244419664e12, 0.2499580570e14
  };
  private static final double[] Y1_A1B = {
    -0.240337019e-6, 0.2457520174e-5, -0.3516396496e-4, 0.183105e-2, 1.0
  };
  private static final double[] Y1_A2B = {
    0.105787412e-6, -0.88228987e-6, 0.8449199096e-5, -0.2002690873e-3, 0.04687499995
  };

  private static double y1(double x) {
    double a;
    double a1;
    double a2;
    double y = x * x;
    double xx = x - 2.356194491;
    if (x < 8) {
      a1 = x * horner(Y1_A1A, y);
      a2 = horner(Y1_A2A, y);
      a = a1 / a2 + W * (besselj(x, 1) * StrictMath.log(x) - 1 / x);
    } else {
      y = 64 / y;
      a1 = horner(Y1_A1B, y);
      a2 = horner(Y1_A2B, y);
      a = Math.sqrt(W / x) * (StrictMath.sin(xx) * a1 + StrictMath.cos(xx) * a2 * 8 / x);
    }
    return a;
  }

  public static double bessely(double x, double nArg) {
    if (x == 0) {
      return Double.NEGATIVE_INFINITY;
    } else if (x < 0) {
      return Double.NaN;
    }
    if (nArg == 0) {
      return y0(x);
    }
    if (nArg == 1) {
      return y1(x);
    }
    if (nArg < 0) {
      return Double.NaN;
    }
    double n = JS.toInt32(nArg);
    return besselIter(x, n, y0(x), y1(x), -1);
  }

  // ---------------------------------------------------------------- besseli

  private static final double[] I0_A = {
    0.45813e-2, 0.360768e-1, 0.2659732, 1.2067492, 3.0899424, 3.5156229, 1.0
  };
  private static final double[] I0_B = {
    0.392377e-2, -0.1647633e-1, 0.2635537e-1, -0.2057706e-1, 0.916281e-2, -0.157565e-2, 0.225319e-2,
    0.1328592e-1, 0.39894228
  };

  private static double i0(double x) {
    if (x <= 3.75) {
      return horner(I0_A, x * x / (3.75 * 3.75));
    }
    return StrictMath.exp(Math.abs(x)) / Math.sqrt(Math.abs(x)) * horner(I0_B, 3.75 / Math.abs(x));
  }

  private static final double[] I1_A = {
    0.32411e-3, 0.301532e-2, 0.2658733e-1, 0.15084934, 0.51498869, 0.87890594, 0.5
  };
  private static final double[] I1_B = {
    -0.420059e-2, 0.1787654e-1, -0.2895312e-1, 0.2282967e-1, -0.1031555e-1, 0.163801e-2, -0.362018e-2,
    -0.3988024e-1, 0.39894228
  };

  private static double i1(double x) {
    if (x < 3.75) {
      return x * horner(I1_A, x * x / (3.75 * 3.75));
    }
    return (x < 0 ? -1 : 1) * StrictMath.exp(Math.abs(x)) / Math.sqrt(Math.abs(x))
        * horner(I1_B, 3.75 / Math.abs(x));
  }

  public static double besseli(double x, double nArg) {
    double n = JS.round(nArg);
    if (n == 0) {
      return i0(x);
    }
    if (n == 1) {
      return i1(x);
    }
    if (n < 0) {
      return Double.NaN;
    }
    if (Math.abs(x) == 0) {
      return 0;
    }
    if (x == Double.POSITIVE_INFINITY) {
      return Double.POSITIVE_INFINITY;
    }

    double ret = 0.0;
    double tox = 2 / Math.abs(x);
    double bip = 0.0;
    double bi = 1.0;
    double bim = 0.0;
    double m = 2 * JS.round((n + JS.round(Math.sqrt(40 * n))) / 2);
    for (double j = m; j > 0; j--) {
      bim = j * tox * bi + bip;
      bip = bi;
      bi = bim;
      if (Math.abs(bi) > 1e10) {
        bi *= 1e-10;
        bip *= 1e-10;
        ret *= 1e-10;
      }
      if (j == n) {
        ret = bip;
      }
    }
    ret *= besseli(x, 0) / bi;
    return x < 0 && JS.truthy(Double.valueOf(n % 2)) ? -ret : ret;
  }

  // ---------------------------------------------------------------- besselk

  private static final double[] K0_A = {
    0.74e-5, 0.10750e-3, 0.262698e-2, 0.3488590e-1, 0.23069756, 0.42278420, -0.57721566
  };
  private static final double[] K0_B = {
    0.53208e-3, -0.251540e-2, 0.587872e-2, -0.1062446e-1, 0.2189568e-1, -0.7832358e-1, 1.25331414
  };

  private static double k0(double x) {
    if (x <= 2) {
      return -StrictMath.log(x / 2) * besseli(x, 0) + horner(K0_A, x * x / 4);
    }
    return StrictMath.exp(-x) / Math.sqrt(x) * horner(K0_B, 2 / x);
  }

  private static final double[] K1_A = {
    -0.4686e-4, -0.110404e-2, -0.1919402e-1, -0.18156897, -0.67278579, 0.15443144, 1.0
  };
  private static final double[] K1_B = {
    -0.68245e-3, 0.325614e-2, -0.780353e-2, 0.1504268e-1, -0.3655620e-1, 0.23498619, 1.25331414
  };

  private static double k1(double x) {
    if (x <= 2) {
      return StrictMath.log(x / 2) * besseli(x, 1) + (1 / x) * horner(K1_A, x * x / 4);
    }
    return StrictMath.exp(-x) / Math.sqrt(x) * horner(K1_B, 2 / x);
  }

  public static double besselk(double x, double nArg) {
    if (x == 0) {
      return Double.POSITIVE_INFINITY;
    } else if (x < 0) {
      return Double.NaN;
    }
    if (nArg == 0) {
      return k0(x);
    }
    if (nArg == 1) {
      return k1(x);
    }
    if (nArg < 0) {
      return Double.NaN;
    }
    double n = JS.toInt32(nArg);
    return besselIter(x, n, k0(x), k1(x), 1);
  }
}
