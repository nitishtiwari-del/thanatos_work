package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

/**
 * Tests the text form of the special values against the original's
 * {@code fmt.Sprint}: NaN (whatever its sign bit or payload), +Inf, -Inf,
 * 0 and -0.
 */
class TextSpecialTest {

    private static final double NAN = Double.NaN;
    private static final double P0 = 0.0;
    private static final double N0 = -0.0;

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
    void testNaNEverywhere() {
        assertEverywhere(NAN, "NaN");
        // The sign bit of a NaN is ignored.
        assertEverywhere(Double.longBitsToDouble(0xfff8000000000000L), "NaN");
        // Any payload is ignored.
        assertEverywhere(Double.longBitsToDouble(0x7ff0000000000001L), "NaN");
        assertEverywhere(Double.longBitsToDouble(0x7ff8000000abcdefL), "NaN");
        assertEverywhere(Double.longBitsToDouble(0xfff0000000123456L), "NaN");
        // NaN alone, in a whole struct, mixed with finite values.
        assertEquals("{NaN NaN NaN}", new Point(NAN, NAN, NAN).toString());
        assertEquals("{NaN NaN NaN}", new Vector(NAN, NAN, NAN).toString());
        assertEquals("{NaN +Inf 3}", new Point(NAN, Double.POSITIVE_INFINITY, 3).toString());
        assertEquals("{1 NaN -0}", new Vector(1, NAN, N0).toString());
        assertEquals("&{{NaN 2 3} {4 5 6} {7 8 9} 0.5}",
                new Projectile(0.5, new Point(NAN, 2, 3), new Vector(4, 5, 6),
                        new Vector(7, 8, 9)).toString());
    }

    @Test
    void testInfinitiesEverywhere() {
        assertEverywhere(Double.POSITIVE_INFINITY, "+Inf");
        assertEverywhere(Double.NEGATIVE_INFINITY, "-Inf");
        assertEquals("{+Inf -Inf +Inf}", new Point(Double.POSITIVE_INFINITY,
                Double.NEGATIVE_INFINITY, Double.POSITIVE_INFINITY).toString());
        assertEquals("{-Inf +Inf -Inf}", new Vector(Double.NEGATIVE_INFINITY,
                Double.POSITIVE_INFINITY, Double.NEGATIVE_INFINITY).toString());
        assertEquals("&{{1 2 3} {+Inf 5 6} {7 8 9} -Inf}",
                new Projectile(Double.NEGATIVE_INFINITY, new Point(1, 2, 3),
                        new Vector(Double.POSITIVE_INFINITY, 5, 6), new Vector(7, 8, 9))
                                .toString());
    }

    @Test
    void testZerosEverywhere() {
        assertEverywhere(P0, "0");
        assertEverywhere(N0, "-0");
        assertEquals("{0 0 0}", new Point(P0, P0, P0).toString());
        assertEquals("{-0 0 -0}", new Point(N0, P0, N0).toString());
        assertEquals("{0 -0 0}", new Vector(P0, N0, P0).toString());
        assertEquals("{-0 -0 -0}", new Vector(N0, N0, N0).toString());
        assertEquals("&{{0 0 0} {0 0 0} {0 0 0} 0}",
                new Projectile(P0, new Point(P0, P0, P0), new Vector(P0, P0, P0),
                        new Vector(P0, P0, P0)).toString());
        assertEquals("&{{1 2 3} {4 5 6} {7 8 9} -0}",
                new Projectile(N0, new Point(1, 2, 3), new Vector(4, 5, 6),
                        new Vector(7, 8, 9)).toString());
    }

    @Test
    void testSpecialsMixedWithNumbers() {
        assertEquals("{NaN 0.1 1e-05}", new Point(NAN, 0.1, 1e-5).toString());
        assertEquals("{+Inf 123456.789 -Inf}",
                new Point(Double.POSITIVE_INFINITY, 123456.789,
                        Double.NEGATIVE_INFINITY).toString());
        assertEquals("{-0 1.5e-10 2.2250738585072014e-308}",
                new Vector(N0, 1.5e-10, 2.2250738585072014e-308).toString());
        assertEquals("&{{NaN +Inf -0} {5e-324 1e+06 0.0001} {3.141592653589793 42 -1} 1e-100}",
                new Projectile(1e-100,
                        new Point(Double.longBitsToDouble(0x7ff8000000001234L),
                                Double.POSITIVE_INFINITY, N0),
                        new Vector(5e-324, 1e6, 0.0001),
                        new Vector(3.141592653589793, 42, -1)).toString());
    }
}
