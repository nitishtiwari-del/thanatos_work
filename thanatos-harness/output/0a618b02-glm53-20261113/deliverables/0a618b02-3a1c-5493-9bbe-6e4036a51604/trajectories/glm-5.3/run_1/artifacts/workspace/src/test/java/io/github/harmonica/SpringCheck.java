package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Shared logic for the spring tests: runs one ground-truth case from
 * {@link SpringCases} through the public API and compares the result with the
 * original's.
 *
 * <p>The comparison uses a tolerance well above the rounding noise of any
 * faithful implementation of the original's formulas, and well below the
 * effect of any behavioral change.
 */
final class SpringCheck {

    /** The machine epsilon of the original: {@code Nextafter(1, 2) - 1}. */
    static final double EPSILON = Math.nextUp(1.0) - 1.0;

    private static final double REL_TOLERANCE = 1e-12;
    private static final double ABS_TOLERANCE = 1e-13;

    private SpringCheck() {
    }

    /** Runs a table row ({@code chain} chained updates) and checks the results. */
    static void assertCase(long[] row) {
        double dt = SpringCases.d(row[0]);
        double af = SpringCases.d(row[1]);
        double dr = SpringCases.d(row[2]);
        double pos = SpringCases.d(row[3]);
        double vel = SpringCases.d(row[4]);
        double eq = SpringCases.d(row[5]);

        Spring spring = new Spring(dt, af, dr);
        double[] got = {pos, vel};
        for (int i = 0; i < row[8]; i++) {
            got = spring.update(pos, vel, eq);
            pos = got[0];
            vel = got[1];
        }

        String ctx = "dt=" + SpringCases.d(row[0]) + " angularFrequency=" + SpringCases.d(row[1])
                + " dampingRatio=" + SpringCases.d(row[2]) + " pos=" + SpringCases.d(row[3])
                + " vel=" + SpringCases.d(row[4]) + " equilibriumPos=" + SpringCases.d(row[5]);
        assertClose(SpringCases.d(row[6]), got[0], ctx + ": newPos");
        assertClose(SpringCases.d(row[7]), got[1], ctx + ": newVel");
    }

    /** Asserts that {@code got} is the original's value (NaN matches NaN). */
    static void assertClose(double want, double got, String context) {
        if (Double.isNaN(want)) {
            assertTrue(Double.isNaN(got), () -> context + ": want NaN, got " + describe(got));
            return;
        }
        if (Double.isNaN(got)) {
            throw new AssertionError(context + ": want " + describe(want) + ", got NaN");
        }
        if (want == got) {
            return;
        }
        if (Double.isInfinite(want) || Double.isInfinite(got)) {
            throw new AssertionError(context + ": want " + describe(want) + ", got " + describe(got));
        }
        double tolerance = REL_TOLERANCE * Math.max(Math.abs(want), Math.abs(got)) + ABS_TOLERANCE;
        if (Math.abs(want - got) > tolerance) {
            throw new AssertionError(context + ": want " + describe(want) + ", got " + describe(got));
        }
    }

    /** True when the original keeps the spring at rest: identity coefficients. */
    static boolean isIdentity(long[] row) {
        return Math.max(0.0, SpringCases.d(row[1])) < EPSILON;
    }

    /** True when the original takes the under-damped branch for this row. */
    static boolean isUnderdamped(long[] row) {
        if (isIdentity(row)) {
            return false;
        }
        double dr = Math.max(0.0, SpringCases.d(row[2]));
        return dr < 1.0 - EPSILON;
    }

    /** True when the original takes the critically damped branch for this row. */
    static boolean isCritical(long[] row) {
        if (isIdentity(row)) {
            return false;
        }
        double dr = Math.max(0.0, SpringCases.d(row[2]));
        return !(dr < 1.0 - EPSILON) && !(dr > 1.0 + EPSILON);
    }

    /** True when the original takes the over-damped branch for this row. */
    static boolean isOverdamped(long[] row) {
        if (isIdentity(row)) {
            return false;
        }
        double dr = Math.max(0.0, SpringCases.d(row[2]));
        return dr > 1.0 + EPSILON;
    }

    private static String describe(double value) {
        return value + " (" + Long.toHexString(Double.doubleToRawLongBits(value)) + ")";
    }
}
