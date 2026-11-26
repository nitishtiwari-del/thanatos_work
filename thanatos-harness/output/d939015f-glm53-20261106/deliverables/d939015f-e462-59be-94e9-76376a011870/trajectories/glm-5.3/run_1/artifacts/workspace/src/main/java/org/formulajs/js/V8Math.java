package org.formulajs.js;

/**
 * The transcendental functions V8 implements itself (src/numbers/ieee754.cc), with the fused
 * multiply-add operations the compiled code performs, so that the last bit matches Node.js 22.
 */
public final class V8Math {
  private V8Math() {}

  // exp ---------------------------------------------------------------------------
  private static final double LN2_HI = 0.6931471803691238; // 0x3fe62e42fee00000
  private static final double LN2_LO = 1.9082149292705877e-10; // 0x3dea39ef35793c76
  private static final double LOG2_E = 1.4426950408889634; // 0x3ff71547652b82fe
  private static final double OVERFLOW = 709.782712893384; // 0x40862e42fe000000
  private static final double UNDERFLOW = -745.1332191019411; // 0xc0874910d52d3051
  private static final double TWO_POW_M1000 = 9.332636185032189e-302; // 2^-1000
  private static final double P1 = 4.1381367970572385e-08;
  private static final double P2 = -1.6533902205465252e-06;
  private static final double P3 = 6.613756321437934e-05;
  private static final double P4 = -0.0027777777777015593;
  private static final double P5 = 0.16666666666666602;
  private static final double E = 2.718281828459045;
  private static final double ONE_E300 = 1e300;
  private static final double TWO_POW_1023 = 8.98846567431158e307; // 2^1023

  /** Math.exp as V8 computes it. */
  public static double exp(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int hx = (int) ((bits >>> 32) & 0x7fffffffL);
    int sign = (int) (bits >>> 63);
    if (hx > 0x40862e41) {
      if (hx > 0x7fefffff) {
        long mantissa = (bits & 0xffffffffL) | (bits >>> 32 & 0xfffffL);
        if (mantissa == 0) {
          return sign == 0 ? x + x : 0.0;
        }
        return x + x;
      }
      if (x > OVERFLOW) {
        return ONE_E300 * ONE_E300;
      }
      if (x < UNDERFLOW) {
        return TWO_POW_M1000 * TWO_POW_M1000;
      }
      return expGeneral(x, sign);
    }
    if (hx > 0x3fd62e42) {
      // |x| > ln(2)/2: reduce the argument.
      if (hx <= 0x3ff0a2b1) {
        // |x| < 1.5*ln(2): k = +-1.
        if (x == 1.0) {
          return E;
        }
        int k = 1 - 2 * sign;
        double hi = x - k * LN2_HI;
        double lo = k * LN2_LO;
        return expScaled(hi - lo, k, hi, lo);
      }
      return expGeneral(x, sign);
    }
    if (hx <= 0x3e2fffff) {
      // |x| < 2^-28.
      return 1.0 + x;
    }
    // k = 0.
    double t = x * x;
    double poly = Math.fma(t, P1, P2);
    poly = Math.fma(poly, t, P3);
    poly = Math.fma(poly, t, P4);
    poly = Math.fma(poly, t, P5);
    double c = Math.fma(-poly, t, x);
    return 1.0 - ((c * x) / (c - 2.0) - x);
  }

  /** The general reduction: k = (int)(x*log2e + +-0.5). */
  private static double expGeneral(double x, int sign) {
    double kf = Math.fma(x, LOG2_E, sign == 0 ? 0.5 : -0.5);
    int k = (int) kf;
    double kd = k;
    double hi = Math.fma(-kd, LN2_HI, x);
    double lo = kd * LN2_LO;
    double reduced = hi - lo;
    double t = reduced * reduced;
    double poly = Math.fma(t, P1, P2);
    poly = Math.fma(poly, t, P3);
    poly = Math.fma(poly, t, P4);
    poly = Math.fma(poly, t, P5);
    double c = Math.fma(-poly, t, reduced);
    double cx = c * reduced;
    double result = 1.0 - (lo - cx / (2.0 - c) - hi);
    if (k >= -1021) {
      if (k == 1024) {
        // 2^1024 is out of range: scale by 2 * 2^1023.
        return (result + result) * TWO_POW_1023;
      }
      return result * pow2(k);
    }
    return result * pow2(k + 1000) * TWO_POW_M1000;
  }

  /** The polynomial and the 2^k scaling for k = +-1. */
  private static double expScaled(double reduced, int k, double hi, double lo) {
    double t = reduced * reduced;
    double poly = Math.fma(t, P1, P2);
    poly = Math.fma(poly, t, P3);
    poly = Math.fma(poly, t, P4);
    poly = Math.fma(poly, t, P5);
    double c = Math.fma(-poly, t, reduced);
    double cx = c * reduced;
    double result = 1.0 - (lo - cx / (2.0 - c) - hi);
    return result * pow2(k);
  }

  /** 2^k for a small integer k. */
  private static double pow2(int k) {
    long bits = (0x3ffL + k) << 52;
    return Double.longBitsToDouble(bits);
  }

  // pow ---------------------------------------------------------------------------
  private static final double POW_L1 = 0.20697501780033842;
  private static final double POW_L2 = 0.23066074577556175;
  private static final double POW_L3 = 0.272728123808534;
  private static final double POW_L4 = 0.33333332981837743;
  private static final double POW_L5 = 0.4285714285785502;
  private static final double POW_L6 = 0.5999999999999946;
  private static final double POW_LG_LO = -7.028461650952758e-09;
  private static final double POW_LG_HI = 0.9617967009544373;
  private static final double POW_LG_MUL = 0.9617966939259756;
  private static final double POW_DP_H_15 = 0.5849624872207642; // log2(1.5) high part
  private static final double POW_DP_L_15 = 1.350039202129749e-08; // log2(1.5) low part
  private static final double POW_LN2_LO_CORR = -1.904654299957768e-09;
  private static final double POW_LN2_HI2 = 0.6931471824645996; // 0x3fe62e4300000000
  private static final double POW_LN2 = 0.6931471805599453; // 0x3fe62e42fefa39ef
  private static final double POW_OVF_C = 8.008566259537294e-17;
  private static final double TWO_POW_53 = 9007199254740992.0; // 2^53

  /** Math.pow as V8 computes it. */
  public static double pow(double x, double y) {
    long yb = Double.doubleToRawLongBits(y);
    int hy = (int) (yb >>> 32);
    int ly = (int) yb;
    int hyAbs = hy & 0x7fffffff;
    if ((hyAbs | ly) == 0) {
      return 1.0; // pow(x, +-0) = 1
    }
    long xb = Double.doubleToRawLongBits(x);
    int hx = (int) (xb >>> 32);
    int lx = (int) xb;
    int hxAbs = hx & 0x7fffffff;
    // The IEEE 754 / ECMAScript special cases.
    if (hyAbs >= 0x7ff00000 || hxAbs >= 0x7ff00000 || (hxAbs == 0 && lx == 0)) {
      return powSpecial(x, y);
    }
    // The odd/even integer determination for a negative base.
    int n = 0;
    if (hx < 0) {
      if (hyAbs > 0x433fffff) {
        n = 2; // |y| >= 2^53: an even integer
      } else if (hyAbs <= 0x3fefffff) {
        n = 0; // |y| < 1: not an integer
      } else {
        int e = (hyAbs >> 20) - 0x3ff;
        long m = ((((long) (hy & 0xfffff)) | 0x100000L) << 32) | (ly & 0xffffffffL);
        long lowMask = (1L << (52 - e)) - 1;
        boolean isInt = (m & lowMask) == 0;
        boolean odd = ((m >> (52 - e)) & 1) == 1;
        n = isInt ? (odd ? 1 : 2) : 0;
      }
      if (n == 0) {
        return Double.NaN; // pow(negative, non-integer)
      }
    }
    double signMul = (hx < 0 && n == 1) ? -1.0 : 1.0;
    // The fast paths V8 takes for an exponent with a zero low word.
    if (ly == 0) {
      if (hyAbs == 0x3ff00000) {
        return hy >= 0 ? x : 1.0 / x; // y == 1 or -1
      }
      if (hy == 0x40000000) {
        return x * x; // y == 2
      }
      if (hx >= 0 && hy == 0x3fe00000) {
        return Math.sqrt(x); // y == 0.5 and x >= 0
      }
    }
    if (hyAbs > 0x41e00000) {
      // |y| > 2^31: the result is 0, infinity or 1.
      if (hyAbs > 0x43f00000) {
        if (lx == 0 && hxAbs == 0x3ff00000) { // |x| == 1
          return hx < 0 ? (n == 1 ? -1.0 : 1.0) : 1.0;
        }
        if (hxAbs > 0x3fefffff) { // |x| > 1
          return y > 0 ? signMul * Double.POSITIVE_INFINITY : negZero(signMul);
        }
        return y < 0 ? signMul * Double.POSITIVE_INFINITY : negZero(signMul);
      }
      if (hxAbs < 0x3fefffff) { // |x| < 1
        return y > 0 ? negZero(signMul) : signMul * Double.POSITIVE_INFINITY;
      }
      if (hxAbs > 0x3ff00000) { // |x| > 1
        return y > 0 ? signMul * Double.POSITIVE_INFINITY : negZero(signMul);
      }
      if (lx == 0 && hxAbs == 0x3ff00000) { // |x| == 1
        return hx < 0 ? (n == 1 ? -1.0 : 1.0) : 1.0;
      }
    }
    return powGeneral(Math.abs(x), y, signMul);
  }

  /** The IEEE special cases of pow for infinities, zeros and NaNs. */
  private static double powSpecial(double x, double y) {
    if (Double.isNaN(y)) {
      return Double.NaN;
    }
    if (Double.isNaN(x)) {
      return Double.NaN;
    }
    if (y == 0) {
      return 1.0;
    }
    boolean yOdd = y == Math.floor(y) && Math.abs(y) < 9007199254740992.0
        && (((long) Math.abs(y)) & 1) == 1;
    if (x == Double.POSITIVE_INFINITY) {
      return y > 0 ? Double.POSITIVE_INFINITY : 0.0;
    }
    if (x == Double.NEGATIVE_INFINITY) {
      if (y > 0) {
        return yOdd ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
      }
      return yOdd ? -0.0 : 0.0;
    }
    if (x == 0) {
      boolean neg = Double.doubleToRawLongBits(x) < 0;
      if (y > 0) {
        return neg && yOdd ? -0.0 : 0.0;
      }
      return neg && yOdd ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
    }
    if (Double.isInfinite(y)) {
      if (Math.abs(x) > 1) {
        return y > 0 ? Double.POSITIVE_INFINITY : 0.0;
      }
      if (Math.abs(x) == 1) {
        return Double.NaN;
      }
      return y > 0 ? 0.0 : Double.POSITIVE_INFINITY;
    }
    if (Math.abs(x) == 1) {
      return x;
    }
    return Double.NaN;
  }

  /** The main path of pow for a positive base and a finite exponent. */
  private static double powGeneral(double ax, double y, double signMul) {
    long axBits = Double.doubleToRawLongBits(ax);
    int ahx = (int) (axBits >>> 32);
    int alx = (int) axBits;
    int adj = 0;
    if ((ahx & 0x7ff00000) == 0) {
      ax *= TWO_POW_53;
      axBits = Double.doubleToRawLongBits(ax);
      ahx = (int) (axBits >>> 32);
      alx = (int) axBits;
      adj = -53;
    }
    int e = (ahx >> 20) - 0x3ff + adj;
    int mant = ahx & 0xfffff;
    int mantWord = mant | 0x3ff00000;
    double bp = 1.0;
    double dpH = 0.0;
    double dpL = 0.0;
    int sqrtAdj = 0;
    if (mant <= 0x03988e) {
      bp = 1.0;
    } else if (mant <= 0x0bb679) {
      bp = 1.5;
      dpH = POW_DP_H_15;
      dpL = POW_DP_L_15;
      sqrtAdj = 0x40000;
    } else {
      // Halve the significand and raise the exponent.
      e += 1;
      mantWord -= 0x100000;
      bp = 1.0;
    }
    long zBits = (alx & 0xffffffffL) | (((long) mantWord) << 32);
    double z = Double.longBitsToDouble(zBits);
    double zPlus = z + bp;
    double zMinus = z - bp;
    double invZPlus = zPlus == 0.0 ? Double.POSITIVE_INFINITY : 1.0 / zPlus;
    double s = zMinus * invZPlus;
    double sHigh = highPart(s);
    double s2 = s * s;
    double s4 = s2 * s2;
    double eDouble = e;
    int sqrtHi = (mantWord >> 1) | 0x20000000;
    sqrtHi += 0x80000;
    sqrtHi += sqrtAdj;
    double sqrtZ = Double.longBitsToDouble(((long) sqrtHi) << 32);
    double sh = s + sHigh;
    double p1 = Math.fma(s2, POW_L1, POW_L2);
    double t0 = Math.fma(sHigh, sHigh, 3.0);
    double d18 = sqrtZ - bp;
    double d3 = Math.fma(-sHigh, sqrtZ, zMinus);
    double p2 = Math.fma(p1, s2, POW_L3);
    d18 = z - d18;
    d3 = Math.fma(-sHigh, d18, d3);
    double p3 = Math.fma(p2, s2, POW_L4);
    d3 = d3 * invZPlus;
    double p4 = Math.fma(p3, s2, POW_L5);
    double d0 = sh * d3;
    double p5 = Math.fma(p4, s2, POW_L6);
    d0 = Math.fma(s4, p5, d0);
    double t0High = highPart(t0 + d0);
    double t1 = Math.fma(-sHigh, sHigh, t0High - 3.0);
    d0 = d0 - t1;
    d0 = d0 * s;
    d0 = Math.fma(d3, t0High, d0);
    double u1 = Math.fma(sHigh, t0High, d0);
    double u1High = highPart(u1);
    double d2c = Math.fma(-sHigh, t0High, u1High);
    d0 = d0 - d2c;
    d0 = d0 * POW_LG_MUL;
    d0 = Math.fma(u1High, POW_LG_LO, d0);
    d0 = d0 + dpL;
    double logHigh = Math.fma(u1High, POW_LG_HI, d0);
    logHigh = logHigh + dpH;
    logHigh = logHigh + eDouble;
    double logHiPart = highPart(logHigh);
    double logLow = d0 - (logHiPart - eDouble - dpH - u1High * POW_LG_HI);
    // y * log2(x) with a double-double multiplication.
    double yHigh = highPart(y);
    double totalLow = logLow * y;
    double yRem = y - yHigh;
    double hiPart = yHigh * logHiPart;
    double loSum = Math.fma(yRem, logHiPart, totalLow);
    double total = hiPart + loSum;
    long totalBits = Double.doubleToRawLongBits(total);
    int totalHi = (int) (totalBits >>> 32);
    int totalHiAbs = totalHi & 0x7fffffff;
    int hyAbs = (int) ((Double.doubleToRawLongBits(y) >>> 32) & 0x7fffffffL);
    if (totalHi > 0x408fffff) {
      int w2 = 0xbf700000 + totalHi;
      if ((w2 | hyAbs) != 0) {
        return signMul * ONE_E300 * ONE_E300;
      }
      double rest = total - hiPart;
      if (loSum + POW_OVF_C > rest) {
        return signMul * ONE_E300 * ONE_E300;
      }
    } else if (totalHiAbs > 0x4090cbff) {
      int w2 = totalHi + 0x3f6f3400;
      if ((w2 | hyAbs) != 0) {
        return negZero(signMul);
      }
      double rest = total - hiPart;
      if (rest >= loSum) {
        return negZero(signMul);
      }
    }
    // Extract the integer part n and the fraction.
    int nExp = 0;
    int nAdj = 0;
    double fractionHigh;
    double fracBase;
    if (totalHiAbs <= 0x3fe00000) {
      fractionHigh = highPart(total);
      fracBase = hiPart;
    } else {
      int biased = (totalHi >> 20) & 0x7ff;
      int k = biased - 0x3fe;
      int rounded = (0x100000 >> k) + totalHi;
      int newExp = (rounded >> 20) & 0x7ff;
      int kk = newExp - 0x3ff;
      int sig = (rounded & 0xfffff) | 0x100000;
      int nWord = rounded & ~(0xfffff >> kk);
      double nDouble = Double.longBitsToDouble(((long) nWord) << 32);
      int nVal = sig >> (20 - kk);
      if (totalHi < 0) {
        nVal = -nVal;
      }
      nAdj = nVal << 20;
      nExp = nVal;
      fracBase = hiPart - nDouble;
      fractionHigh = highPart(fracBase + loSum);
    }
    double fracLow = fractionHigh - fracBase;
    double yLow2 = loSum - fracLow;
    double reducedLow = fractionHigh * POW_LN2_LO_CORR;
    double scaledLow = Math.fma(yLow2, POW_LN2, reducedLow);
    double reduced = Math.fma(fractionHigh, POW_LN2_HI2, scaledLow);
    double corr = reduced - fractionHigh * POW_LN2_HI2;
    double t = reduced * reduced;
    double poly = Math.fma(t, P1, P2);
    double corrTerm = scaledLow - corr;
    corrTerm = Math.fma(reduced, corrTerm, corrTerm);
    poly = Math.fma(poly, t, P3);
    poly = Math.fma(poly, t, P4);
    poly = Math.fma(poly, t, P5);
    double c = Math.fma(-t, poly, reduced);
    double cx = reduced * c;
    double den = (c - 2.0) - corrTerm;
    double quot;
    if (den != 0.0) {
      quot = cx / den;
    } else if (cx == 0.0) {
      return Double.NaN;
    } else {
      quot = sameSign(cx, den) ? Double.POSITIVE_INFINITY : Double.NEGATIVE_INFINITY;
    }
    double expPart = 1.0 - (quot - reduced);
    long expBits = Double.doubleToRawLongBits(expPart);
    int expHi = (int) (expBits >>> 32) + nAdj;
    if ((expHi >> 20) > 0) {
      return signMul * Double.longBitsToDouble(
          (expBits & 0xffffffffL) | (((long) expHi) << 32));
    }
    return signMul * scalbnSmall(expPart, nExp);
  }

  private static double negZero(double signMul) {
    return signMul < 0 ? -0.0 : 0.0;
  }

  private static boolean sameSign(double a, double b) {
    return (Double.doubleToRawLongBits(a) ^ Double.doubleToRawLongBits(b)) >= 0;
  }

  private static double highPart(double d) {
    return Double.longBitsToDouble(Double.doubleToRawLongBits(d) & 0xffffffff00000000L);
  }

  /** scalbn for the subnormal results of pow: x in [0.7, 1.5] times 2^n. */
  static double scalbnSmall(double x, int n) {
    long bits = Double.doubleToRawLongBits(x);
    int e = (int) ((bits >>> 52) & 0x7ff);
    long m = (bits & 0xfffffffffffffL) | (1L << 52);
    int exp = e - 1023 - 52 + n; // x = m * 2^exp
    long sign = bits & 0x8000000000000000L;
    if (exp < -1074) {
      int shift = -(exp + 1074);
      if (shift >= 64) {
        return Double.longBitsToDouble(sign);
      }
      long q = m >>> shift;
      long rem = m & ((1L << shift) - 1);
      long half = 1L << (shift - 1);
      if (rem > half || (rem == half && (q & 1) == 1)) {
        q++;
      }
      return Double.longBitsToDouble(sign | q);
    }
    // A normal result: adjust the exponent field.
    long newExp = e + n;
    if (newExp < 1) {
      // Not reachable for the values pow passes here.
      return Double.longBitsToDouble(sign);
    }
    return Double.longBitsToDouble((newExp << 52) | (bits & 0x800fffffffffffffL));
  }

  // atan2 -------------------------------------------------------------------------
  private static final double TINY = 1e-300;
  private static final double PI_LO = 1.2246467991473532e-16; // 0x3ca1a62633145c07
  private static final double PI = 3.141592653589793;
  private static final double PI_O_2 = 1.5707963267948966;
  private static final double PI_O_4 = 0.7853981633974483;
  private static final double THREE_PI_O_4 = 2.356194490192345;

  /** Math.atan2 as V8 computes it. */
  public static double atan2(double y, double x) {
    long xb = Double.doubleToRawLongBits(x);
    long yb = Double.doubleToRawLongBits(y);
    int hx = (int) (xb >>> 32);
    int lx = (int) xb;
    int hy = (int) (yb >>> 32);
    int ly = (int) yb;
    int hxAbs = hx & 0x7fffffff;
    int hyAbs = hy & 0x7fffffff;
    // A NaN in either argument.
    if ((hxAbs | (lx != 0 ? 1 : 0)) > 0x7ff00000 || (hyAbs | (ly != 0 ? 1 : 0)) > 0x7ff00000) {
      return x + y;
    }
    if (hx == 0x3ff00000 && lx == 0) {
      return atan(y); // atan2(y, 1) = atan(y)
    }
    int m = ((hx >>> 31) << 1) | (hy >>> 31);
    if ((hyAbs | (ly != 0 ? 1 : 0)) == 0) {
      // y == +-0
      if (m == 2) {
        return TINY + PI;
      }
      if (m == 3) {
        return -PI - TINY;
      }
      return y;
    }
    if (hxAbs == 0 && lx == 0) {
      // x == +-0
      return y > 0 ? TINY + PI_O_2 : -PI_O_2 - TINY;
    }
    if (hxAbs == 0x7ff00000) {
      // x is infinite
      if (hyAbs == 0x7ff00000) {
        switch (m) {
          case 0: return TINY + PI_O_4;
          case 1: return -PI_O_4 - TINY;
          case 2: return TINY + THREE_PI_O_4;
          default: return -THREE_PI_O_4 - TINY;
        }
      }
      if (m == 2) {
        return PI + TINY;
      }
      if (m == 3) {
        return -PI - TINY;
      }
      return m == 1 ? -0.0 : 0.0;
    }
    if (hyAbs == 0x7ff00000) {
      // y is infinite
      return y > 0 ? TINY + PI_O_2 : -PI_O_2 - TINY;
    }
    int diff = (hyAbs - hxAbs) >> 20;
    if (diff > 60) {
      double half = Math.fma(PI_LO, 0.5, PI_O_2);
      return (m & 1) == 1 ? -half : half;
    }
    if (hx >= 0 || diff >= -60) {
      double z = atan(Math.abs(y / x));
      switch (m) {
        case 0: return z;
        case 1: return -z;
        case 2: return PI - (z - PI_LO);
        default: return (z - PI_LO) - PI;
      }
    }
    // x < 0 and |x| > 2^60 |y|
    switch (m) {
      case 2: return PI + PI_LO;
      case 3: return -PI - PI_LO;
      default: return 0.0;
    }
  }

  // atan --------------------------------------------------------------------------
  private static final double AT0 = 0.016285820115365782;
  private static final double AT1 = 0.049768779946159324;
  private static final double AT2 = -0.036531572744216916;
  private static final double AT3 = -0.058335701337905735;
  private static final double AT4 = 0.06661073137387531;
  private static final double AT5 = -0.0769187620504483;
  private static final double AT6 = 0.09090887133436507;
  private static final double AT7 = -0.11111110405462356;
  private static final double AT8 = 0.14285714272503466;
  private static final double AT9 = -0.19999999999876483;
  private static final double AT10 = 0.3333333333333293;
  private static final double ATAN_HI_0 = 0.4636476090008061; // atan(0.5)
  private static final double ATAN_HI_1 = 0.7853981633974483; // pi/4
  private static final double ATAN_HI_2 = 0.982793723247329; // atan(1.5)
  private static final double ATAN_LO_0 = 2.2698777452961687e-17;
  private static final double ATAN_LO_1 = 3.061616997868383e-17;
  private static final double ATAN_LO_2 = 1.3903311031230998e-17;
  private static final double ATAN_LO_3 = 6.123233995736766e-17;
  private static final double PI_LO_TINY = 6.123233995736766e-17;

  /** Math.atan as V8 computes it. */
  public static double atan(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int hx = (int) (bits >>> 32);
    int lx = (int) bits;
    int ix = hx & 0x7fffffff;
    if (ix >= 0x44100000) {
      if (ix > 0x7ff00000 || (ix == 0x7ff00000 && lx != 0)) {
        return x + x; // NaN
      }
      return hx > 0 ? PI_LO_TINY + PI_O_2 : -PI_O_2 - PI_LO_TINY;
    }
    if (ix <= 0x3e3fffff) {
      if (x + 1e300 > 1.0) {
        return x; // the argument is exact for |x| < 2^-29
      }
    }
    double z = x;
    double sHi = 0.0;
    double sLo = 0.0;
    int id = -1;
    if (ix > 0x3fdbffff) {
      double ax = Math.abs(x);
      if (ix > 0x40037fff) {
        z = -1.0 / ax;
        sLo = ATAN_LO_3;
        sHi = PI_O_2;
        id = 3;
      } else if (ix > 0x3ff2ffff) {
        z = (ax - 1.5) / Math.fma(ax, 1.5, 1.0);
        sLo = ATAN_LO_2;
        sHi = ATAN_HI_2;
        id = 2;
      } else if (ix > 0x3fe5ffff) {
        z = (ax - 1.0) / (ax + 1.0);
        sLo = ATAN_LO_1;
        sHi = ATAN_HI_1;
        id = 1;
      } else {
        z = Math.fma(ax, 2.0, -1.0) / (ax + 2.0);
        sLo = ATAN_LO_0;
        sHi = ATAN_HI_0;
        id = 0;
      }
    }
    double z2 = z * z;
    double z4 = z2 * z2;
    double p1 = Math.fma(z4, AT0, AT1);
    double p2 = Math.fma(z4, AT2, AT3);
    p1 = Math.fma(p1, z4, AT4);
    p2 = Math.fma(p2, z4, AT5);
    p1 = Math.fma(p1, z4, AT6);
    p2 = Math.fma(p2, z4, AT7);
    p1 = Math.fma(p1, z4, AT8);
    p2 = Math.fma(p2, z4, AT9);
    p1 = Math.fma(p1, z4, AT10);
    p2 = p2 * z4;
    double r = Math.fma(p1, z2, p2);
    double zr = z * r;
    if (id == -1) {
      return x - zr;
    }
    double result = sHi - ((zr - sLo) - z);
    return hx < 0 ? -result : result;
  }

  // sin, cos and tan ---------------------------------------------------------------
  private static final double SIN_S1 = -0.16666666666666632; // 0xbfc5555555555549
  private static final double SIN_S1_POS = 0.16666666666666632;
  private static final double SIN_S2 = 0.00833333333332249;
  private static final double SIN_S3 = -0.0001984126982985795;
  private static final double SIN_S4 = 2.7557313707070068e-06;
  private static final double SIN_S5 = -2.5050760253406863e-08;
  private static final double SIN_S6 = 1.58969099521155e-10;
  private static final double COS_C1 = 0.0416666666666666;
  private static final double COS_C2 = -0.001388888888887411;
  private static final double COS_C3 = 2.480158728947673e-05;
  private static final double COS_C4 = -2.7557314351390663e-07;
  private static final double COS_C5 = 2.087572321298175e-09;
  private static final double COS_C6 = -1.1359647557788195e-11;
  private static final double HALF = 0.5;
  private static final double PI_O_4_HI = 0.7853981633974483; // pi/4
  private static final double PI_O_4_LO = 3.061616997868383e-17;
  private static final double TWO_POW_24 = 1.6777216e7; // 2^24

  /** Math.sin as V8 computes it. */
  public static double sin(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int ix = (int) ((bits >>> 32) & 0x7fffffffL);
    if (ix > 0x3fe921fb) { // |x| > pi/4
      if (ix > 0x7fefffff) {
        return x - x; // NaN or infinity
      }
      if (needsKernelReduction(x)) {
        return StrictMath.sin(x);
      }
      double[] y = new double[2];
      int n = remPio2(x, y);
      switch (n & 3) {
        case 0:
          return kernelSin(y[0], y[1]);
        case 1:
          return kernelCos(y[0], y[1]);
        case 2:
          return -kernelSin(y[0], y[1]);
        default:
          return -kernelCos(y[0], y[1]);
      }
    }
    if (ix <= 0x3e3fffff && (int) x == 0) {
      return x; // |x| < 2^-27
    }
    double z2 = x * x;
    double p = Math.fma(z2, SIN_S6, SIN_S5);
    double x3 = z2 * x;
    p = Math.fma(z2, p, SIN_S4);
    p = Math.fma(z2, p, SIN_S3);
    p = Math.fma(z2, p, SIN_S2);
    double r = Math.fma(z2, p, SIN_S1);
    return Math.fma(x3, r, x);
  }

  private static double kernelSin(double x, double w) {
    long bits = Double.doubleToRawLongBits(x);
    int ix = (int) ((bits >>> 32) & 0x7fffffffL);
    if (ix <= 0x3e3fffff && (int) x == 0) {
      return x;
    }
    double z2 = x * x;
    double p = Math.fma(z2, SIN_S6, SIN_S5);
    double x3 = z2 * x;
    p = Math.fma(z2, p, SIN_S4);
    p = Math.fma(z2, p, SIN_S3);
    p = Math.fma(z2, p, SIN_S2);
    double v = x3 * p;
    // w/2 - x^3*p, then z^2 times that minus w, plus x^3/6, all subtracted from x
    double a = w * HALF - v;
    double b = Math.fma(z2, a, -w);
    double c = Math.fma(x3, SIN_S1_POS, b);
    return x - c;
  }

  /** Math.cos as V8 computes it. */
  public static double cos(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int ix = (int) ((bits >>> 32) & 0x7fffffffL);
    if (ix > 0x3fe921fb) { // |x| > pi/4
      if (ix > 0x7fefffff) {
        return x - x; // NaN or infinity
      }
      if (needsKernelReduction(x)) {
        return StrictMath.cos(x);
      }
      double[] y = new double[2];
      int n = remPio2(x, y);
      switch (n & 3) {
        case 0:
          return kernelCos(y[0], y[1]);
        case 1:
          return -kernelSin(y[0], y[1]);
        case 2:
          return -kernelCos(y[0], y[1]);
        default:
          return kernelSin(y[0], y[1]);
      }
    }
    return kernelCos(x, 0.0);
  }

  private static double kernelCos(double x, double w) {
    long bits = Double.doubleToRawLongBits(x);
    int ix = (int) ((bits >>> 32) & 0x7fffffffL);
    if (ix <= 0x3e3fffff) {
      if ((int) x == 0) {
        return 1.0; // |x| < 2^-27
      }
    }
    double z2 = x * x;
    double p = Math.fma(z2, COS_C6, COS_C5);
    p = Math.fma(z2, p, COS_C4);
    p = Math.fma(z2, p, COS_C3);
    p = Math.fma(z2, p, COS_C2);
    double r = Math.fma(z2, p, COS_C1);
    double polyC = z2 * r;
    double v = Math.fma(polyC, z2, -x * w); // z^2*poly - x*w
    if (ix <= 0x3fd33332) { // |x| < 0.3
      return 1.0 - (z2 * HALF - v);
    }
    // the value 1 - z^2/2 is computed without rounding, from the top bits of x
    double halfTrick;
    if (ix > 0x3fe90000) {
      halfTrick = 0.28125;
    } else {
      halfTrick = Double.longBitsToDouble((((long) (ix - 0x200000)) << 32) & 0xffffffff00000000L);
    }
    double u = Math.fma(z2, HALF, -halfTrick); // z^2/2 - halfTrick
    double t = u - v;
    return (1.0 - halfTrick) - t;
  }

  /** Math.tan as V8 computes it. */
  public static double tan(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int ix = (int) ((bits >>> 32) & 0x7fffffffL);
    if (ix <= 0x3fe921fb) { // |x| <= pi/4
      if (ix <= 0x3e2fffff) {
        if ((int) x == 0) {
          return x; // |x| < 2^-29
        }
      } else if (ix > 0x3fe59427) { // 0.674 < |x| <= pi/4
        double ax = x < 0 ? -x : x;
        double z = (PI_O_4_HI - ax) + PI_O_4_LO;
        double corr = tanPoly(z, 0.0);
        double t = z + corr;
        double q = t * t / (t + 1.0);
        double res = 1.0 - 2.0 * (z - (q - corr));
        return x < 0 ? -res : res;
      }
      return x + tanPoly(x, 0.0);
    }
    if (ix > 0x7fefffff) {
      return x - x; // NaN or infinity
    }
    if (needsKernelReduction(x)) {
      return StrictMath.tan(x);
    }
    double[] y = new double[2];
    int n = remPio2(x, y);
    double z = y[0];
    double w = y[1];
    double octant = (n & 1) == 0 ? 1.0 : -1.0;
    long yBits = Double.doubleToRawLongBits(z);
    int yix = (int) ((yBits >>> 32) & 0x7fffffffL);
    if (yix <= 0x3e2fffff) {
      if ((int) z != 0) {
        return z + tanPoly(z, w);
      }
      // y[0] is tiny: tan(x) is either y[0], 1/|y[0]| or -1/(y[0]+y[1]) with compensation
      boolean zZero = ((yBits & 0xffffffffL) | ((yBits >>> 32) & 0x7fffffffL)) == 0;
      if (!zZero && (n & 1) == 0) {
        return z;
      }
      if (zZero && (n & 1) == 1) {
        return 1.0 / Math.abs(z);
      }
      double s = z + w;
      double r = -1.0 / s;
      double rh = highPart(r);
      double sh = highPart(s);
      double d = w - (sh - z);
      double q = Math.fma(sh, rh, 1.0);
      q = Math.fma(d, rh, q);
      return Math.fma(r, q, rh);
    }
    if (yix > 0x3fe59427) { // the reduced value is close to pi/4
      // the signs of y[0] and y[1] are flipped together, as the compiled code does
      double az = z < 0 ? -z : z;
      double aw = z < 0 ? -w : w;
      double zz = (PI_O_4_HI - az) + (PI_O_4_LO - aw);
      double corr = tanPoly(zz, 0.0);
      double t = zz + corr;
      double q = t * t / (t + octant);
      double res = octant - 2.0 * (zz - (q - corr));
      return z < 0 ? -res : res;
    }
    double corr = tanPoly(z, w);
    double t = z + corr;
    if ((n & 1) == 0) {
      return t;
    }
    double th = highPart(t);
    double r = -1.0 / t;
    double rh = highPart(r);
    double q = Math.fma(th, rh, 1.0);
    q = Math.fma(corr - (th - z), rh, q);
    return Math.fma(r, q, rh);
  }

  private static double tanPoly(double z, double w) {
    double z2 = z * z;
    double z4 = z2 * z2;
    double z3 = z * z2;
    double p1 = Math.fma(z4, TAN_T0, TAN_T1);
    double p2 = Math.fma(z4, TAN_T2, TAN_T3);
    p1 = Math.fma(z4, p1, TAN_T4);
    p2 = Math.fma(z4, p2, TAN_T5);
    p1 = Math.fma(z4, p1, TAN_T6);
    p2 = Math.fma(z4, p2, TAN_T7);
    p1 = Math.fma(z4, p1, TAN_T8);
    p2 = Math.fma(z4, p2, TAN_T9);
    p1 = Math.fma(z4, p1, TAN_T10);
    p2 = Math.fma(z4, p2, TAN_T11);
    double r = Math.fma(z2, p1, p2);
    double t = Math.fma(z3, r, w);
    double u = Math.fma(z2, t, w);
    return Math.fma(z3, TAN_T12, u);
  }

  // log ---------------------------------------------------------------------------
  // The constants of fdlibm's logarithm as V8's compiled code loads them.
  private static final double LOG_LG1 = 0.66666666666667351; // 3fe5555555555593
  private static final double LOG_LG2 = 0.39999999999409419; // 3fd999999997fa04
  private static final double LOG_LG3 = 0.28571428743662391; // 3fd2492494229359
  private static final double LOG_LG4 = 0.22222198432149784; // 3fcc71c51d8e78af
  private static final double LOG_LG5 = 0.1818357216161805; // 3fc7466496cb03de
  private static final double LOG_LG6 = 0.15313837699209373; // 3fc39a09d078c69f
  private static final double LOG_LG7 = 0.14798198605116586; // 3fc2f112df3e5244
  private static final double LOG_ONE_THIRD = 0.33333333333333331; // 0x3fd5555555555555

  /** Math.log as V8 computes it. */
  public static double log(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int hx = (int) (bits >>> 32);
    int ix = hx & 0x7fffffff;
    int expAdjust = 0;
    if (hx <= 0xfffff) {
      // x is negative, zero or subnormal
      if ((ix | ((int) bits)) == 0) {
        return Double.NEGATIVE_INFINITY;
      }
      if (hx < 0) {
        return Double.longBitsToDouble(0x7ff4000000000000L); // NaN
      }
      x = x * 18014398509481984.0; // 2^54, as the compiled code does
      bits = Double.doubleToRawLongBits(x);
      hx = (int) (bits >>> 32);
      ix = hx & 0x7fffffff;
      expAdjust = -54;
    }
    if (ix > 0x7fefffff) {
      return x + x; // infinity or NaN
    }
    int m = ix & 0xfffff;
    int carry = (m + 0x95f64) >>> 20; // 0x95f64 = 0x100000 - 0x6a09c, the sqrt(2) boundary
    int k = (ix >>> 20) - 1023 + expAdjust + carry;
    int newHigh = ((carry << 20) ^ 0x3ff00000) | m;
    double f = Double.longBitsToDouble(((long) newHigh << 32) | (bits & 0xffffffffL)) - 1.0;
    if (((m + 2) & 0xfffff) <= 2) {
      // x is very close to a power of two
      if (f == 0.0) {
        if (k == 0) {
          return 0.0;
        }
        double kd = (double) k;
        return Math.fma(kd, LN2_HI, kd * LN2_LO);
      }
      double t = f * f;
      double v = t * Math.fma(-f, LOG_ONE_THIRD, 0.5);
      if (k == 0) {
        return f - v;
      }
      double kd = (double) k;
      double d0 = Math.fma(-kd, LN2_LO, v) - f;
      return Math.fma(kd, LN2_HI, -d0);
    }
    double s = f / (2.0 + f);
    double z = s * s;
    double w = z * z;
    double t2 = Math.fma(w, LOG_LG7, LOG_LG5);
    double t1 = Math.fma(w, LOG_LG6, LOG_LG4);
    t2 = Math.fma(t2, w, LOG_LG3);
    t1 = Math.fma(t1, w, LOG_LG2);
    t2 = Math.fma(t2, w, LOG_LG1);
    double r = Math.fma(t1, w, t2 * z);
    if (((0x6b851 - m) | (m - 0x6147a)) <= 0) {
      double v = (f - r) * s;
      if (k == 0) {
        return f - v;
      }
      double kd = (double) k;
      double d0 = Math.fma(-kd, LN2_LO, v) - f;
      return Math.fma(kd, LN2_HI, -d0);
    }
    double hfsq = (f * 0.5) * f;
    double v = (r + hfsq) * s;
    if (k == 0) {
      return f - (hfsq - v);
    }
    double kd = (double) k;
    double d0 = hfsq - Math.fma(kd, LN2_LO, v);
    return Math.fma(kd, LN2_HI, -(d0 - f));
  }

  // asin and acos -----------------------------------------------------------------
  // The rational approximations V8's asin and acos use, transcribed from the compiled code.
  private static final double ASIN_A0 = 3.479331075960212e-05;
  private static final double ASIN_A1 = 0.0007915349942898145;
  private static final double ASIN_A2 = -0.04005553450067941;
  private static final double ASIN_A3 = 0.07703815055590194;
  private static final double ASIN_A4 = -0.6882839716054533;
  private static final double ASIN_A5 = 0.20121253213486293;
  private static final double ASIN_A6 = 2.0209457602335057;
  private static final double ASIN_A7 = -0.3255658186224009;
  private static final double ASIN_A8 = -2.403394911734414;
  private static final double ASIN_ONE_SIXTH = 0.16666666666666666;
  private static final double ASIN_PIO2_LO = 6.123233995736766e-17;
  private static final double ASIN_PIO4 = 0.7853981633974483;

  /** The rational approximation r = t*p(t)/q(t) that asin and acos share. */
  private static double asinRational(double t) {
    double p = Math.fma(t, ASIN_A0, ASIN_A1);
    double q = Math.fma(t, ASIN_A3, ASIN_A4);
    p = Math.fma(p, t, ASIN_A2);
    q = Math.fma(q, t, ASIN_A6);
    p = Math.fma(p, t, ASIN_A5);
    q = Math.fma(q, t, ASIN_A8);
    p = Math.fma(p, t, ASIN_A7);
    q = Math.fma(q, t, 1.0);
    p = Math.fma(p, t, ASIN_ONE_SIXTH);
    return p * t / q;
  }

  /** Math.asin as V8 computes it. */
  public static double asin(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int hx = (int) (bits >>> 32);
    int lx = (int) bits;
    int ix = hx & 0x7fffffff;
    if (ix > 0x3fefffff) { // |x| > 1
      if (((ix - 0x3ff00000) | lx) == 0) {
        // |x| == 1: asin(x) = x*pi/2 + x*pio2_lo
        return Math.fma(x, PI_O_2, x * ASIN_PIO2_LO);
      }
      return Double.longBitsToDouble(0x7ff4000000000000L); // NaN
    }
    if (ix < 0x3fe00000) { // |x| < 0.5
      if (ix <= 0x3e3fffff) {
        return x; // |x| < 2^-27
      }
      double r = asinRational(x * x);
      return Math.fma(x, r, x);
    }
    // 0.5 <= |x| < 1
    double ax = Math.abs(x);
    double t = (1.0 - ax) * 0.5;
    double r = asinRational(t);
    double s = Math.sqrt(t);
    if (ix > 0x3fef3332) { // |x| > 0.975
      double w = Math.fma(2.0, Math.fma(s, r, s), -ASIN_PIO2_LO);
      double res = PI_O_2 - w;
      return hx < 0 ? -res : res;
    }
    double sh = highPart(s);
    double c = Math.fma(-sh, sh, t);
    double shs = sh + s;
    double pi4Minus2sh = ASIN_PIO4 - 2.0 * sh;
    double v = ASIN_PIO2_LO - 2.0 * (c / shs);
    double d8 = Math.fma(s + s, r, -v);
    double res = ASIN_PIO4 - (d8 - pi4Minus2sh);
    return hx < 0 ? -res : res;
  }

  /** Math.acos as V8 computes it. */
  public static double acos(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int hx = (int) (bits >>> 32);
    int lx = (int) bits;
    int ix = hx & 0x7fffffff;
    if (ix > 0x3fefffff) { // |x| > 1
      if (((ix - 0x3ff00000) | lx) == 0) {
        return hx > 0 ? 0.0 : Math.PI;
      }
      return Double.longBitsToDouble(0x7ff4000000000000L); // NaN
    }
    if (ix < 0x3fe00000) { // |x| < 0.5
      if (ix <= 0x3c600000) { // |x| < 2^-55
        return PI_O_2;
      }
      double r = asinRational(x * x);
      double d2 = Math.fma(-r, x, ASIN_PIO2_LO);
      return PI_O_2 - (x - d2);
    }
    if (hx < 0) {
      double t = (x + 1.0) * 0.5;
      double r = asinRational(t);
      double s = Math.sqrt(t);
      double u = Math.fma(r, s, -ASIN_PIO2_LO);
      return Math.PI - 2.0 * (u + s);
    }
    double t = (1.0 - x) * 0.5;
    double s = Math.sqrt(t);
    double sh = highPart(s);
    double c = Math.fma(-sh, sh, t);
    double comp = c / (sh + s);
    double r = asinRational(t);
    return 2.0 * (sh + Math.fma(r, s, comp));
  }


  private static final double TAN_T0 = 2.590730518636337e-05;
  private static final double TAN_T1 = 7.140724913826082e-05;
  private static final double TAN_T2 = -1.8558637485527546e-05;
  private static final double TAN_T3 = 7.817944429395571e-05;
  private static final double TAN_T4 = 0.0002464631348184699;
  private static final double TAN_T5 = 0.0005880412408202641;
  private static final double TAN_T6 = 0.0014562094543252903;
  private static final double TAN_T7 = 0.0035920791075913124;
  private static final double TAN_T8 = 0.0088632398235993;
  private static final double TAN_T9 = 0.021869488294859542;
  private static final double TAN_T10 = 0.05396825397622605;
  private static final double TAN_T11 = 0.13333333333320124;
  private static final double TAN_T12 = 0.3333333333333341;

  // rem_pio2 -----------------------------------------------------------------------
  private static final double PIO2_HI = 1.5707963267341256; // 0x3ff921fb54400000
  private static final double PIO2_LO1 = 6.077100506506192e-11; // 0x3dd0b4611a626331
  private static final double PIO2_LO2 = 6.077100506303966e-11; // 0x3dd0b4611a600000
  private static final double PIO2_LO3 = 2.0222662487959506e-21; // 0x3ba3198a2e037073
  private static final double PIO2_LO4 = 2.0222662487111665e-21; // 0x3ba3198a2e000000
  private static final double PIO2_LO5 = 8.4784276603689e-32;
  private static final double INV_PIO2 = 0.6366197723675814; // 2/pi
  private static final double HALF_PI = 0.5;

  static int remPio2(double x, double[] y) {
    long bits = Double.doubleToRawLongBits(x);
    int hx = (int) (bits >>> 32);
    int ix = hx & 0x7fffffff;
    if (ix <= 0x3fe921fb) { // |x| <= pi/4
      y[0] = x;
      y[1] = 0.0;
      return 0;
    }
    if (ix <= 0x4002d97b) { // |x| <= 3*pi/4
      if (x > 0) {
        double t = x - PIO2_HI;
        if (ix != 0x3ff921fb) { // |x| not close to pi/2
          y[0] = t - PIO2_LO1;
          y[1] = (t - y[0]) - PIO2_LO1;
          return 1;
        }
        // |x| ~ pi/2: pi/2 in three parts
        t = t - PIO2_LO2;
        y[0] = t - PIO2_LO3;
        y[1] = (t - y[0]) - PIO2_LO3;
        return 1;
      }
      double t = x + PIO2_HI;
      if (ix != 0x3ff921fb) {
        y[0] = t + PIO2_LO1;
        y[1] = (t - y[0]) + PIO2_LO1;
        return -1;
      }
      t = t + PIO2_LO2;
      y[0] = t + PIO2_LO3;
      y[1] = (t - y[0]) + PIO2_LO3;
      return -1;
    }
    if (ix <= 0x413921fb) { // |x| <= 2^19*pi/2
      double ax = Math.abs(x);
      double nEst = Math.fma(ax, INV_PIO2, HALF_PI);
      int nn = (int) nEst;
      double dn = (double) nn;
      double t = Math.fma(-dn, PIO2_HI, ax);
      double prod = dn * PIO2_LO1;
      double r = t - prod;
      double y0 = r;
      double y1 = (t - y0) - prod;
      if (nn > 31 || ix == NPIO2_HW[nn - 1]) {
        // |x| is near a multiple of pi/2: use a three or four part pi/2
        int ex = ix >>> 20;
        int er = (int) ((Double.doubleToRawLongBits(r) >>> 52) & 0x7ff);
        if (ex - er > 16) {
          double r1 = Math.fma(-dn, PIO2_LO2, t);
          double r2 = Math.fma(-dn, PIO2_LO2, t - r1);
          double d2 = dn * PIO2_LO3 - r2;
          y0 = r1 - d2;
          int ey0 = (int) ((Double.doubleToRawLongBits(y0) >>> 52) & 0x7ff);
          if (ex - ey0 > 0x31) {
            // four part pi/2
            double d0 = Math.fma(-dn, PIO2_LO4, r1);
            double d4 = Math.fma(-dn, PIO2_LO4, r1 - d0);
            double e2 = dn * PIO2_LO5 - d4;
            y0 = d0 - e2;
            y1 = (d0 - y0) - e2;
          } else {
            y1 = (r1 - y0) - d2;
          }
        }
      }
      if (x < 0) {
        y[0] = -y0;
        y[1] = -y1;
        return -nn;
      }
      y[0] = y0;
      y[1] = y1;
      return nn;
    }
    if (ix > 0x7fefffff) {
      y[0] = x - x;
      y[1] = x - x;
      return 0;
    }
    // |x| > 2^19*pi/2 needs the multi precision argument reduction of fdlibm's __kernel_rem_pio2,
    // which is not reproduced here; the callers fall back to the platform library for such huge
    // arguments.
    y[0] = x - x;
    y[1] = x - x;
    return 0;
  }

  /** True when the argument is too large for the double precision argument reduction above. */
  static boolean needsKernelReduction(double x) {
    long bits = Double.doubleToRawLongBits(x);
    int ix = (int) ((bits >>> 32) & 0x7fffffffL);
    return ix > 0x413921fb && ix <= 0x7fefffff;
  }

  private static final int[] NPIO2_HW = {
      0x3ff921fb, 0x400921fb, 0x4012d97c, 0x401921fb, 0x401f6a7a, 0x4022d97c,
      0x4025fdbb, 0x402921fb, 0x402c463a, 0x402f6a7a, 0x4031475c, 0x4032d97c,
      0x40346b9c, 0x4035fdbb, 0x40378fdb, 0x403921fb, 0x403ab41b, 0x403c463a,
      0x403dd85a, 0x403f6a7a, 0x40407e4c, 0x4041475c, 0x4042106c, 0x4042d97c,
      0x4043a28c, 0x40446b9c, 0x404534ac, 0x4045fdbb, 0x4046c6cb, 0x40478fdb,
      0x404858eb, 0x404921fb,
  };

  private static final int[] TWO_OVER_PI = {
      0xA2F983, 0x6E4E44, 0x1529FC, 0x2757D1, 0xF534DD, 0xC0DB62, 0x95993C, 0x439041,
      0xFE5163, 0xABDEBB, 0xC561B7, 0x246E3A, 0x424DD2, 0xE00649, 0x2EEA09, 0xD1921C,
      0xFE1DEB, 0x1CB129, 0xA73EE8, 0x8235F5, 0x2EBB44, 0x84E99C, 0x7026B4, 0x5F7E41,
      0x3991D6, 0x398353, 0x39F49C, 0x845F8B, 0xBDF928, 0x3B1FF8, 0x97FFDE, 0x05980F,
      0xEF2F11, 0x8B5A0A, 0x6D1F6D, 0x367ECF, 0x27CB09, 0xB74F46, 0x3F669E, 0x5FEA2D,
      0x7527BA, 0xC7EBE5, 0xF17B3D, 0x0739F7, 0x8A5292, 0xEA6BFB, 0x5FB11F, 0x8D5D08,
      0x560330, 0x46FC7B, 0x6BABF0, 0xCFBC20, 0x9AF436, 0x1DA9E3, 0x91615E, 0xE61B08,
      0x659985, 0x5F14A0, 0x68408D, 0xFFD880, 0x4D7327, 0x310606, 0x1556CA, 0x73A8C9,
      0x60E27B, 0xC08C6B,
  };
}
