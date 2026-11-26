package io.github.harmonica;

import java.math.BigDecimal;
import java.math.MathContext;
import java.math.RoundingMode;

/**
 * Renders {@code double} values the way Go renders {@code float64} values with the {@code %v} verb,
 * that is as {@code strconv.FormatFloat(v, 'g', -1, 64)} with Go's spelling of the non-finite
 * values. This keeps the text form of {@link Point}, {@link Vector} and {@link Projectile}
 * identical to the one of the original Go structs.
 */
final class GoFloat {

    private GoFloat() {
    }

    /**
     * Returns the Go {@code %v} rendering of the given value.
     *
     * @param value the value to render
     * @return the shortest decimal that parses back to {@code value}, in Go's {@code %g} layout
     */
    static String toString(double value) {
        if (Double.isNaN(value)) {
            return "NaN";
        }
        if (value == Double.POSITIVE_INFINITY) {
            return "+Inf";
        }
        if (value == Double.NEGATIVE_INFINITY) {
            return "-Inf";
        }

        String sign = Double.doubleToRawLongBits(value) < 0 ? "-" : "";
        if (value == 0.0) {
            return sign + "0";
        }

        // Double.toString gives the shortest decimal that round-trips, which is exactly the digit
        // string Go's shortest formatting produces. Normalize it to digits and a decimal point
        // position so that value = 0.<digits> * 10^pointPos.
        String shortest = Double.toString(Math.abs(value));
        int e = shortest.indexOf('E');
        int exponent = e < 0 ? 0 : Integer.parseInt(shortest.substring(e + 1));
        String mantissa = e < 0 ? shortest : shortest.substring(0, e);
        int dot = mantissa.indexOf('.');
        String all = mantissa.substring(0, dot) + mantissa.substring(dot + 1);
        int pointPos = dot + exponent;

        int first = 0;
        while (first < all.length() && all.charAt(first) == '0') {
            first++;
            pointPos--;
        }
        int last = all.length();
        while (last > first + 1 && all.charAt(last - 1) == '0') {
            last--;
        }
        String digits = all.substring(first, last);

        if (digits.length() == 2) {
            // Double.toString keeps a second digit when it brings the rendering closer to the
            // value, even though a single digit would already round-trip; Go always stops at the
            // shortest round-tripping decimal, so shorten whenever that is possible.
            BigDecimal single =
                    new BigDecimal(Math.abs(value)).round(new MathContext(1, RoundingMode.HALF_EVEN));
            if (single.doubleValue() == Math.abs(value)) {
                digits = single.unscaledValue().toString();
                pointPos = digits.length() - single.scale();
            }
        }

        // Go uses %e when the decimal exponent is below -4 or at least the default precision of 6.
        int decimalExponent = pointPos - 1;
        if (decimalExponent < -4 || decimalExponent >= 6) {
            return sign + scientific(digits, decimalExponent);
        }
        return sign + fixed(digits, pointPos);
    }

    private static String scientific(String digits, int decimalExponent) {
        StringBuilder out = new StringBuilder();
        out.append(digits.charAt(0));
        if (digits.length() > 1) {
            out.append('.').append(digits, 1, digits.length());
        }
        out.append('e').append(decimalExponent < 0 ? '-' : '+');
        int magnitude = Math.abs(decimalExponent);
        if (magnitude < 10) {
            out.append('0');
        }
        return out.append(magnitude).toString();
    }

    private static String fixed(String digits, int pointPos) {
        if (pointPos <= 0) {
            return "0." + "0".repeat(-pointPos) + digits;
        }
        if (pointPos >= digits.length()) {
            return digits + "0".repeat(pointPos - digits.length());
        }
        return digits.substring(0, pointPos) + "." + digits.substring(pointPos);
    }
}
