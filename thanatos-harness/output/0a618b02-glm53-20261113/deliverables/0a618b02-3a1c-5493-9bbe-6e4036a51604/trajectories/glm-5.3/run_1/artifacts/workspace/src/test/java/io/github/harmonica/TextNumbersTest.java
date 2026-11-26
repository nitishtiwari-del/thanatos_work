package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the text form of finite non-zero numbers against the original's
 * {@code fmt.Sprint}: the shortest decimal that reads back as the value
 * (including 16 and 17 digit values), decimal or exponent form by decimal
 * exponent, the exponent's sign and two-digit padding for one-, two- and
 * three-digit exponents, the leading zero of values below one, and no decimal
 * point in integral values or one-digit mantissas.
 */
class TextNumbersTest {

    private static final double PI = 3.141592653589793;
    private static final double MAX = Double.MAX_VALUE;
    private static final double MIN_NORMAL = 2.2250738585072014e-308;
    private static final double MIN_SUBNORMAL = 5e-324;

    /** Checks one value in every component slot of Point, Vector and deltaTime. */
    private static void assertEverywhere(double v, String want) {
        assertEquals("{" + want + " 2 3}", new Point(v, 2, 3).toString(),
                "value in the x component");
        assertEquals("{1 " + want + " 3}", new Point(1, v, 3).toString(),
                "value in the y component");
        assertEquals("{1 2 " + want + "}", new Point(1, 2, v).toString(),
                "value in the z component");
        assertEquals("{" + want + " 2 3}", new Vector(v, 2, 3).toString(),
                "value in the x component");
        assertEquals("{1 " + want + " 3}", new Vector(1, v, 3).toString(),
                "value in the y component");
        assertEquals("{1 2 " + want + "}", new Vector(1, 2, v).toString(),
                "value in the z component");
        assertEquals("&{{1 2 3} {4 5 6} {7 8 9} " + want + "}",
                new Projectile(v, new Point(1, 2, 3), new Vector(4, 5, 6),
                        new Vector(7, 8, 9)).toString(),
                "value as the delta time");
    }

    @Test
    void testEveryTableValueAgainstTheOriginal() {
        int checked = 0;
        for (int i = 0; i < TextCases.BITS.length; i++) {
            double v = TextCases.d(TextCases.BITS[i]);
            if (Double.isNaN(v) || Double.isInfinite(v)) {
                continue; // covered by TextSpecialTest
            }
            assertEverywhere(v, TextCases.TEXT[i]);
            checked++;
        }
        assertTrue(checked > 100, "expected a broad table of finite values, got " + checked);
    }

    @Test
    void testShortestDecimalRoundTrips() {
        // The shortest decimal that reads back as the value.
        assertEverywhere(0.1, "0.1");
        assertEverywhere(0.5, "0.5");
        assertEverywhere(1.5, "1.5");
        assertEverywhere(3.0, "3");
        assertEverywhere(PI, "3.141592653589793");
        assertEverywhere(0.30000000000000004, "0.30000000000000004");
        assertEverywhere(1.0000000000000002, "1.0000000000000002");
        assertEverywhere(0.9999999999999999, "0.9999999999999999");
        assertEverywhere(0.9999999999999998, "0.9999999999999998");
        assertEverywhere(MAX, "1.7976931348623157e+308");
        assertEverywhere(-MAX, "-1.7976931348623157e+308");
    }

    @Test
    void testSixteenAndSeventeenDigitValues() {
        assertEverywhere(1234567890123456.0, "1.234567890123456e+15");
        assertEverywhere(12345678901234567.0, "1.2345678901234568e+16");
        assertEverywhere(0.1 + 0.2, "0.30000000000000004");
        assertEverywhere(MIN_NORMAL, "2.2250738585072014e-308");
        assertEverywhere(9.007199254740992e15, "9.007199254740992e+15");
        assertEverywhere(2.2250738585072011e-308, "2.225073858507201e-308");
        assertEverywhere(1.9999999999999998, "1.9999999999999998");
        assertEverywhere(0.5999999999999999, "0.5999999999999999");
        assertEverywhere(0.49999999999999994, "0.49999999999999994");
        assertEverywhere(0.5000000000000001, "0.5000000000000001");
        // A 16 digit decimal that rounds to a one digit value.
        assertEverywhere(9.999999999999999e22, "1e+23");
    }

    @Test
    void testExponentFormByDecimalExponent() {
        // Fixed form down to a decimal exponent of -4, exponent form below.
        assertEverywhere(0.0001, "0.0001");
        assertEverywhere(1e-5, "1e-05");
        assertEverywhere(0.00012, "0.00012");
        assertEverywhere(0.00001, "1e-05");
        // Fixed form up to a decimal exponent of 5, exponent form from 6.
        assertEverywhere(999999.5, "999999.5");
        assertEverywhere(1000000, "1e+06");
        assertEverywhere(1000001, "1.000001e+06");
        assertEverywhere(123456.789, "123456.789");
        assertEverywhere(1e6, "1e+06");
        assertEverywhere(1e7, "1e+07");
        assertEverywhere(1e10, "1e+10");
    }

    @Test
    void testExponentSignAndPadding() {
        // One-digit exponents are padded to two digits, with a sign.
        assertEverywhere(1e-5, "1e-05");
        assertEverywhere(1.5e-5, "1.5e-05");
        assertEverywhere(9.5e-5, "9.5e-05");
        assertEverywhere(1e-9, "1e-09");
        assertEverywhere(1.25e-9, "1.25e-09");
        assertEverywhere(1e6, "1e+06");
        assertEverywhere(1.5e6, "1.5e+06");
        assertEverywhere(1e9, "1e+09");
        assertEverywhere(1.25e9, "1.25e+09");
        // Two-digit exponents.
        assertEverywhere(1e-10, "1e-10");
        assertEverywhere(1.5e-10, "1.5e-10");
        assertEverywhere(1e-99, "1e-99");
        assertEverywhere(1e21, "1e+21");
        assertEverywhere(1e22, "1e+22");
        assertEverywhere(1.5e100, "1.5e+100");
        // Three-digit exponents.
        assertEverywhere(1e-100, "1e-100");
        assertEverywhere(1.5e-100, "1.5e-100");
        assertEverywhere(1e-308, "1e-308");
        assertEverywhere(1e100, "1e+100");
        assertEverywhere(1e308, "1e+308");
        assertEverywhere(MIN_SUBNORMAL, "5e-324");
    }

    @Test
    void testLeadingZeroOfValuesBelowOne() {
        assertEverywhere(0.1, "0.1");
        assertEverywhere(0.25, "0.25");
        assertEverywhere(0.125, "0.125");
        assertEverywhere(0.03333333333333333, "0.03333333333333333");
        assertEverywhere(0.001, "0.001");
        assertEverywhere(0.0009, "0.0009");
        assertEverywhere(0.0001, "0.0001");
    }

    @Test
    void testNoDecimalPointInIntegralValues() {
        assertEverywhere(1, "1");
        assertEverywhere(2, "2");
        assertEverywhere(3, "3");
        assertEverywhere(10, "10");
        assertEverywhere(100, "100");
        assertEverywhere(1000, "1000");
        assertEverywhere(12345, "12345");
        assertEverywhere(100000, "100000");
        assertEverywhere(999999, "999999");
        assertEverywhere(1024, "1024");
        assertEverywhere(4096, "4096");
        assertEverywhere(-42, "-42");
        // One-digit mantissas in exponent form have no decimal point either.
        assertEverywhere(1e-5, "1e-05");
        assertEverywhere(1e6, "1e+06");
        assertEverywhere(1e21, "1e+21");
        assertEverywhere(1e100, "1e+100");
        assertEverywhere(3e-5, "3e-05");
        assertEverywhere(7e6, "7e+06");
    }

    @Test
    void testNegativeValues() {
        assertEverywhere(-1, "-1");
        assertEverywhere(-1.5, "-1.5");
        assertEverywhere(-0.1, "-0.1");
        assertEverywhere(-0.0001, "-0.0001");
        assertEverywhere(-1e-5, "-1e-05");
        assertEverywhere(-12345.6789, "-12345.6789");
        assertEverywhere(-1e6, "-1e+06");
        assertEverywhere(-1.5e6, "-1.5e+06");
        assertEverywhere(-1e100, "-1e+100");
        assertEverywhere(-1e-100, "-1e-100");
        assertEverywhere(-PI, "-3.141592653589793");
        assertEverywhere(-123456.789, "-123456.789");
    }

    @Test
    void testPowersOfTwo() {
        // Exact binary fractions keep their shortest decimal form.
        assertEverywhere(0.5, "0.5");
        assertEverywhere(0.25, "0.25");
        assertEverywhere(0.125, "0.125");
        assertEverywhere(0.0625, "0.0625");
        assertEverywhere(0.03125, "0.03125");
        assertEverywhere(2.5, "2.5");
        assertEverywhere(6.25, "6.25");
        assertEverywhere(7.125, "7.125");
        assertEverywhere(2048, "2048");
    }

    @Test
    void testSubnormalValues() {
        assertEverywhere(MIN_SUBNORMAL, "5e-324");
        assertEverywhere(-MIN_SUBNORMAL, "-5e-324");
        assertEverywhere(1e-323, "1e-323");
        assertEverywhere(2e-323, "2e-323");
        assertEverywhere(1e-320, "1e-320");
        assertEverywhere(1.5e-320, "1.5e-320");
        assertEverywhere(1e-315, "1e-315");
        assertEverywhere(1e-310, "1e-310");
        assertEverywhere(2.5e-300, "2.5e-300");
        assertEverywhere(4.9e-324, "5e-324");
        assertEverywhere(4.9406564584124654e-323, "5e-323");
        assertEverywhere(MIN_NORMAL, "2.2250738585072014e-308");
    }
}
