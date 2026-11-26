package io.github.harmonica;

import java.math.BigInteger;

/**
 * Formats floating point numbers the way Go's {@code fmt} package formats them
 * with the default {@code %v} verb, that is like
 * {@code strconv.FormatFloat(f, 'g', -1, 64)}: the shortest decimal
 * representation that round-trips to the value, in fixed notation when the
 * decimal exponent is between -4 and 5, and in exponent notation otherwise.
 *
 * <p>This is a faithful port of the algorithms in Go's {@code strconv} package
 * (the exact decimal machinery, the shortest-rounding walk and the layout
 * code), so it produces the same characters as Go for every value.
 */
final class GoFormat {

    private static final int MANT_BITS = 52;
    private static final int BIAS = -1023;
    private static final int MIN_EXP = BIAS + 1;

    /** Powers of five used to turn binary fractions into exact decimals. */
    private static final BigInteger[] POW5 = buildPowersOfFive();

    private GoFormat() {
    }

    private static BigInteger[] buildPowersOfFive() {
        // 5^1076 is the largest power needed: the lower bound of the rounding
        // interval of the smallest normal power of two is (2^54-1) * 2^-1076.
        BigInteger[] table = new BigInteger[1077];
        table[0] = BigInteger.ONE;
        for (int i = 1; i < table.length; i++) {
            table[i] = table[i - 1].multiply(BigInteger.valueOf(5));
        }
        return table;
    }

    /** Formats {@code value} like Go's {@code fmt.Sprint} formats a float64. */
    static String format(double value) {
        long bits = Double.doubleToRawLongBits(value);
        boolean neg = bits < 0;
        int expField = (int) (bits >> MANT_BITS) & 0x7ff;
        long mant = bits & ((1L << MANT_BITS) - 1);

        if (expField == 0x7ff) {
            if (mant != 0) {
                return "NaN";
            }
            return neg ? "-Inf" : "+Inf";
        }
        int exp;
        if (expField == 0) {
            exp = 1;
        } else {
            exp = expField;
            mant |= 1L << MANT_BITS;
        }
        exp += BIAS;

        if (mant == 0) {
            return neg ? "-0" : "0";
        }

        Dec d = new Dec();
        d.assignShift(mant, exp - MANT_BITS);
        roundShortest(d, mant, exp);

        int decimalExp = d.dp - 1;
        if (decimalExp < -4 || decimalExp >= 6) {
            return fmtE(neg, d, d.nd - 1);
        }
        return fmtF(neg, d, Math.max(d.nd - d.dp, 0));
    }

    /**
     * An exact decimal number: the value equals {@code 0.d[0:nd] * 10^dp}.
     * Mirrors the {@code decimal} type of Go's strconv package.
     */
    private static final class Dec {
        final byte[] d = new byte[800];
        int nd;
        int dp;

        /** Sets this decimal to the exact value of {@code mant * 2^shift}. */
        void assignShift(long mant, int shift) {
            BigInteger v;
            int pointPos;
            if (shift >= 0) {
                v = BigInteger.valueOf(mant).shiftLeft(shift);
            } else {
                v = BigInteger.valueOf(mant).multiply(POW5[-shift]);
            }
            String s = v.toString();
            pointPos = shift >= 0 ? s.length() : s.length() + shift;
            int end = s.length();
            while (end > 0 && s.charAt(end - 1) == '0') {
                end--;
            }
            for (int i = 0; i < end; i++) {
                d[i] = (byte) s.charAt(i);
            }
            nd = end;
            dp = pointPos;
        }

        /** Rounds to {@code n} digits, nearest with ties to even. */
        void round(int n) {
            if (n < 0 || n >= nd) {
                return;
            }
            if (shouldRoundUp(n)) {
                roundUp(n);
            } else {
                roundDown(n);
            }
        }

        /** Rounds down (truncates) to {@code n} digits. */
        void roundDown(int n) {
            if (n < 0 || n >= nd) {
                return;
            }
            nd = n;
            trim();
        }

        /** Rounds up to {@code n} digits. */
        void roundUp(int n) {
            if (n < 0 || n >= nd) {
                return;
            }
            for (int i = n - 1; i >= 0; i--) {
                if (d[i] < '9') {
                    d[i]++;
                    nd = i + 1;
                    return;
                }
            }
            // Number is all 9s: change to single 1 with adjusted decimal point.
            d[0] = '1';
            nd = 1;
            dp++;
        }

        /** Whether rounding to {@code n} digits should go up. */
        boolean shouldRoundUp(int n) {
            if (n < 0 || n >= nd) {
                return false;
            }
            if (d[n] == '5' && n + 1 == nd) {
                // Exactly halfway: round to even.
                return n > 0 && (d[n - 1] - '0') % 2 != 0;
            }
            return d[n] >= '5';
        }

        /** Drops trailing zero digits. */
        void trim() {
            while (nd > 0 && d[nd - 1] == '0') {
                nd--;
            }
            if (nd == 0) {
                dp = 0;
            }
        }
    }

    /**
     * Rounds the decimal to the shortest number of digits that still
     * identifies the original value. A faithful port of Go's roundShortest.
     */
    private static void roundShortest(Dec d, long mant, int exp) {
        // The number is already shortest when the closest shorter decimal is
        // further away than the bounds of the rounding interval.
        if (exp > MIN_EXP && 332L * (d.dp - d.nd) >= 100L * (exp - MANT_BITS)) {
            return;
        }

        // Any decimal between the lower and upper bounds (possibly inclusive)
        // round-trips to the original value.
        Dec upper = new Dec();
        upper.assignShift(mant * 2 + 1, exp - MANT_BITS - 1);

        long lowerMant;
        int lowerExp;
        if (mant > 1L << MANT_BITS || exp == MIN_EXP) {
            lowerMant = mant - 1;
            lowerExp = exp;
        } else {
            // The value is a power of two: the gap below is half as wide.
            lowerMant = mant * 2 - 1;
            lowerExp = exp - 1;
        }
        Dec lower = new Dec();
        lower.assignShift(lowerMant * 2 + 1, lowerExp - MANT_BITS - 1);

        // The bounds can only be outputs themselves when round-to-even would
        // round the halfway point back to the original mantissa.
        boolean inclusive = mant % 2 == 0;

        int upperDelta = 0;
        for (int ui = 0; ; ui++) {
            int mi = ui - upper.dp + d.dp;
            if (mi >= d.nd) {
                break;
            }
            int li = ui - upper.dp + lower.dp;
            byte l = '0';
            if (li >= 0 && li < lower.nd) {
                l = lower.d[li];
            }
            byte m = '0';
            if (mi >= 0) {
                m = d.d[mi];
            }
            byte u = '0';
            if (ui < upper.nd) {
                u = upper.d[ui];
            }

            boolean okDown = l != m || inclusive && li + 1 == lower.nd;

            if (upperDelta == 0 && m + 1 < u) {
                upperDelta = 2;
            } else if (upperDelta == 0 && m != u) {
                upperDelta = 1;
            } else if (upperDelta == 1 && (m != '9' || u != '0')) {
                upperDelta = 2;
            }
            boolean okUp = upperDelta > 0 && (inclusive || upperDelta > 1 || ui + 1 < upper.nd);

            if (okDown && okUp) {
                d.round(mi + 1);
                return;
            }
            if (okDown) {
                d.roundDown(mi + 1);
                return;
            }
            if (okUp) {
                d.roundUp(mi + 1);
                return;
            }
        }
    }

    /** Formats in exponent notation, like Go's fmtE: {@code d.ddde±dd}. */
    private static String fmtE(boolean neg, Dec d, int prec) {
        StringBuilder sb = new StringBuilder();
        if (neg) {
            sb.append('-');
        }
        sb.append(d.nd != 0 ? (char) d.d[0] : '0');
        if (prec > 0) {
            sb.append('.');
            int i = 1;
            int m = Math.min(d.nd, prec + 1);
            for (; i < m; i++) {
                sb.append((char) d.d[i]);
            }
            for (; i <= prec; i++) {
                sb.append('0');
            }
        }
        sb.append('e');
        int exp = d.dp - 1;
        if (d.nd == 0) {
            exp = 0;
        }
        sb.append(exp < 0 ? '-' : '+');
        if (exp < 0) {
            exp = -exp;
        }
        if (exp < 10) {
            sb.append('0').append((char) ('0' + exp));
        } else if (exp < 100) {
            sb.append((char) ('0' + exp / 10)).append((char) ('0' + exp % 10));
        } else {
            sb.append((char) ('0' + exp / 100))
                    .append((char) ('0' + exp / 10 % 10))
                    .append((char) ('0' + exp % 10));
        }
        return sb.toString();
    }

    /** Formats in fixed notation, like Go's fmtF. */
    private static String fmtF(boolean neg, Dec d, int prec) {
        StringBuilder sb = new StringBuilder();
        if (neg) {
            sb.append('-');
        }
        if (d.dp > 0) {
            int m = Math.min(d.nd, d.dp);
            for (int i = 0; i < m; i++) {
                sb.append((char) d.d[i]);
            }
            for (; m < d.dp; m++) {
                sb.append('0');
            }
        } else {
            sb.append('0');
        }
        if (prec > 0) {
            sb.append('.');
            for (int i = 0; i < prec; i++) {
                int j = d.dp + i;
                sb.append(j >= 0 && j < d.nd ? (char) d.d[j] : '0');
            }
        }
        return sb.toString();
    }
}
