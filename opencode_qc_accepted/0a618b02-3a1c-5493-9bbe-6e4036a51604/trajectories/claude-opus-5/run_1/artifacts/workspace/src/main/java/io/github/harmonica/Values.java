package io.github.harmonica;

import java.math.BigDecimal;
import java.math.MathContext;
import java.math.RoundingMode;

/**
 * Helpers shared by the library's value types.
 *
 * <p>The text form and the equality of {@link Point} and {@link Vector} follow
 * the Go original, where both types are plain structs of three {@code float64}
 * fields: they are printed like Go prints a struct value and compared field by
 * field with {@code ==}.
 */
final class Values {

    private Values() {
    }

    /** Returns the text form Go's {@code fmt} gives a struct of three coordinates. */
    static String text(double x, double y, double z) {
        return "{" + format(x) + " " + format(y) + " " + format(z) + "}";
    }

    /**
     * Returns a hash code for three coordinates that is consistent with
     * comparing them using {@code ==}, under which {@code -0.0} and {@code 0.0}
     * are the same value.
     */
    static int hash(double x, double y, double z) {
        int result = Double.hashCode(normalize(x));
        result = 31 * result + Double.hashCode(normalize(y));
        result = 31 * result + Double.hashCode(normalize(z));
        return result;
    }

    private static double normalize(double v) {
        return v == 0.0 ? 0.0 : v;
    }

    /**
     * Formats a double the way Go's {@code fmt} formats a {@code float64} with
     * {@code %v}, that is, as the shortest decimal that parses back to the same
     * value, in {@code %e} form when its exponent is below -4 or at least 6 and
     * in {@code %f} form otherwise.
     */
    static String format(double v) {
        if (Double.isNaN(v)) {
            return "NaN";
        }
        if (v == Double.POSITIVE_INFINITY) {
            return "+Inf";
        }
        if (v == Double.NEGATIVE_INFINITY) {
            return "-Inf";
        }

        // Both zeros keep their sign, like Go prints them.
        String sign = Double.doubleToRawLongBits(v) < 0 ? "-" : "";
        if (v == 0.0) {
            return sign + "0";
        }

        // Java's Double.toString yields the same shortest round-tripping digits
        // Go computes; take them apart and lay them out Go's way. The digits are
        // read as 0.<digits> times ten to the power of pointPosition.
        String plain = Double.toString(Math.abs(v));
        int exponentIndex = plain.indexOf('E');
        int exponent = 0;
        if (exponentIndex >= 0) {
            exponent = Integer.parseInt(plain.substring(exponentIndex + 1));
            plain = plain.substring(0, exponentIndex);
        }
        int dotIndex = plain.indexOf('.');
        String digits = plain.substring(0, dotIndex) + plain.substring(dotIndex + 1);
        int pointPosition = dotIndex + exponent;

        int first = 0;
        while (first < digits.length() - 1 && digits.charAt(first) == '0') {
            first++;
            pointPosition--;
        }
        int last = digits.length();
        while (last > first + 1 && digits.charAt(last - 1) == '0') {
            last--;
        }
        digits = digits.substring(first, last);

        if (digits.length() == 2) {
            // Java never renders fewer than two significant digits, while Go
            // renders a single one when that still parses back to the value.
            BigDecimal single = singleDigit(Math.abs(v));
            if (single != null) {
                digits = single.unscaledValue().toString();
                pointPosition = single.precision() - single.scale();
            }
        }

        int exp = pointPosition - 1;
        if (exp < -4 || exp >= 6) {
            return sign + scientific(digits, exp);
        }
        return sign + decimal(digits, pointPosition);
    }

    /**
     * Returns the one significant digit decimal nearest to the given positive
     * value if that decimal parses back to it, or null if a single digit is not
     * enough to tell the value from its neighbours.
     */
    private static BigDecimal singleDigit(double value) {
        BigDecimal exact = new BigDecimal(value);
        BigDecimal down = exact.round(new MathContext(1, RoundingMode.FLOOR)).stripTrailingZeros();
        BigDecimal up = exact.round(new MathContext(1, RoundingMode.CEILING)).stripTrailingZeros();
        boolean downParses = down.doubleValue() == value;
        boolean upParses = up.doubleValue() == value;
        if (!downParses) {
            return upParses ? up : null;
        }
        if (!upParses) {
            return down;
        }
        int closer = exact.subtract(down).compareTo(up.subtract(exact));
        if (closer == 0) {
            // Pick the even digit on a tie, as the shortest conversions do.
            return down.unscaledValue().testBit(0) ? up : down;
        }
        return closer < 0 ? down : up;
    }

    private static String scientific(String digits, int exp) {
        StringBuilder out = new StringBuilder();
        out.append(digits.charAt(0));
        if (digits.length() > 1) {
            out.append('.').append(digits, 1, digits.length());
        }
        out.append('e').append(exp < 0 ? '-' : '+');
        int magnitude = Math.abs(exp);
        if (magnitude < 10) {
            out.append('0');
        }
        return out.append(magnitude).toString();
    }

    private static String decimal(String digits, int pointPosition) {
        StringBuilder out = new StringBuilder();
        if (pointPosition > 0) {
            int whole = Math.min(digits.length(), pointPosition);
            out.append(digits, 0, whole);
            out.append("0".repeat(pointPosition - whole));
        } else {
            out.append('0');
        }
        int fractionDigits = Math.max(digits.length() - pointPosition, 0);
        if (fractionDigits > 0) {
            out.append('.');
            for (int i = 0; i < fractionDigits; i++) {
                int index = pointPosition + i;
                out.append(index < 0 ? '0' : digits.charAt(index));
            }
        }
        return out.toString();
    }
}
